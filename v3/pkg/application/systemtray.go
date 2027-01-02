package application

import (
	"cmp"
	"errors"
	"runtime"
	"strings"
	"sync"
	"time"
)

// SystemTrayLabelPart is a segment of a system tray label with optional colour information.
// FgColor and BgColor are hex strings (e.g. "#ff0000") or empty strings when not set.
type SystemTrayLabelPart struct {
	Text    string
	FgColor string
	BgColor string
}

// SystemTrayLabelParser is a function that splits a raw label string into styled parts.
// It is called by the macOS system tray implementation when the label contains ANSI
// escape codes. The default implementation strips escape codes and returns plain text.
//
// Replace this variable with a custom function to render colours in your system tray
// labels. For example, wire in go-ansi-parser or any other ANSI library here.
var SystemTrayLabelParser func(label string) ([]SystemTrayLabelPart, error) = stripANSI

// stripANSI removes ANSI escape sequences from s and returns a single unstyled part.
func stripANSI(s string) ([]SystemTrayLabelPart, error) {
	// Remove all sequences matching \033[...m
	var buf strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '\033' && i+1 < len(s) && s[i+1] == '[' {
			end := strings.IndexByte(s[i:], 'm')
			if end == -1 {
				buf.WriteByte(s[i])
				i++
				continue
			}
			i += end + 1
			continue
		}
		buf.WriteByte(s[i])
		i++
	}
	return []SystemTrayLabelPart{{Text: buf.String()}}, nil
}

type IconPosition int

const (
	NSImageNone = iota
	NSImageOnly
	NSImageLeft
	NSImageRight
	NSImageBelow
	NSImageAbove
	NSImageOverlaps
	NSImageLeading
	NSImageTrailing
)

type systemTrayImpl interface {
	setLabel(label string)
	setTooltip(tooltip string)
	run()
	setIcon(icon []byte)
	setMenu(menu *Menu)
	setIconPosition(position IconPosition)
	setTemplateIcon(icon []byte)
	destroy()
	setDarkModeIcon(icon []byte)
	bounds() (*Rect, error)
	getScreen() (*Screen, error)
	positionWindow(window Window, offset int) error
	openMenu()
	Show()
	Hide()
}

// anyThreadIconSetter is implemented by a platform tray whose setIcon and
// setDarkModeIcon lock their own state, so SetIcon and SetDarkModeIcon call them
// on the caller's goroutine instead of the main thread. On Windows the update
// waits on Shell_NotifyIcon, which Explorer or a security product's hook can
// leave unanswered for hours; on the main thread that froze every window.
type anyThreadIconSetter interface {
	iconSettersRunOnAnyThread()
}

func iconSettersRunOnAnyThread(impl systemTrayImpl) bool {
	_, ok := impl.(anyThreadIconSetter)
	return ok
}

type SystemTray struct {
	id           uint
	textLock     sync.RWMutex // guards label and tooltip
	label        string
	tooltip      string
	icon         []byte
	darkModeIcon []byte
	iconPosition IconPosition

	clickHandlerLock        sync.RWMutex // guards clickHandler
	clickHandler            func()
	rightClickHandler       func()
	doubleClickHandler      func()
	rightDoubleClickHandler func()
	mouseEnterHandler       func()
	mouseLeaveHandler       func()
	onMenuOpen              func()
	onMenuClose             func()

	// Platform specific implementation
	impl           systemTrayImpl
	menu           *Menu
	isTemplateIcon bool
	attachedWindow WindowAttachConfig
}

func newSystemTray(id uint) *SystemTray {
	result := &SystemTray{
		id:           id,
		label:        "",
		tooltip:      "",
		iconPosition: NSImageLeading,
		attachedWindow: WindowAttachConfig{
			Window:   nil,
			Offset:   0,
			Debounce: 200 * time.Millisecond,
		},
	}
	return result
}

func (s *SystemTray) SetLabel(label string) {
	s.textLock.Lock()
	s.label = label
	s.textLock.Unlock()
	if s.impl == nil {
		return
	}
	InvokeSync(func() {
		s.impl.setLabel(label)
	})
}

func (s *SystemTray) Label() string {
	s.textLock.RLock()
	defer s.textLock.RUnlock()
	return s.label
}

// tooltipOrLabel is the text Windows shows on hover: the tooltip, or the label when
// no tooltip is set, since Windows has no text next to the tray icon.
func (s *SystemTray) tooltipOrLabel() string {
	s.textLock.RLock()
	defer s.textLock.RUnlock()
	return cmp.Or(s.tooltip, s.label)
}

func (s *SystemTray) Run() {
	if globalApplication == nil || globalApplication.running == false {
		return
	}

	s.applySmartDefaults()
	s.impl = makeSystemTrayImpl(s)
	InvokeSync(s.impl.run)
}

func (s *SystemTray) applySmartDefaults() {
	hasWindow := s.attachedWindow.Window != nil
	hasMenu := s.menu != nil

	s.clickHandlerLock.Lock()
	if s.clickHandler == nil && hasWindow {
		s.clickHandler = s.ToggleWindow
	}
	s.clickHandlerLock.Unlock()

	if s.rightClickHandler == nil && hasMenu {
		s.rightClickHandler = s.ShowMenu
	}
}

func (s *SystemTray) ToggleWindow() {
	if s.attachedWindow.Window == nil {
		return
	}

	s.attachedWindow.initialClick.Do(func() {
		s.attachedWindow.hasBeenShown = s.attachedWindow.Window.IsVisible()
	})

	if runtime.GOOS == "windows" && s.attachedWindow.justClosed {
		return
	}

	if s.attachedWindow.Window.IsVisible() {
		s.attachedWindow.Window.Hide()
	} else {
		s.attachedWindow.hasBeenShown = true
		_ = s.PositionWindow(s.attachedWindow.Window, s.attachedWindow.Offset)
		s.attachedWindow.Window.Show().Focus()
	}
}

func (s *SystemTray) defaultClickHandler() {
	if s.attachedWindow.Window == nil {
		s.OpenMenu()
		return
	}

	// Check the initial visibility state
	s.attachedWindow.initialClick.Do(func() {
		s.attachedWindow.hasBeenShown = s.attachedWindow.Window.IsVisible()
	})

	if runtime.GOOS == "windows" && s.attachedWindow.justClosed {
		return
	}

	if s.attachedWindow.Window.IsVisible() {
		s.attachedWindow.Window.Hide()
	} else {
		s.attachedWindow.hasBeenShown = true
		_ = s.PositionWindow(s.attachedWindow.Window, s.attachedWindow.Offset)
		s.attachedWindow.Window.Show().Focus()
	}
}

func (s *SystemTray) ShowMenu() {
	s.OpenMenu()
}

func (s *SystemTray) ShowWindow() {
	if s.attachedWindow.Window == nil {
		return
	}
	s.attachedWindow.hasBeenShown = true
	_ = s.PositionWindow(s.attachedWindow.Window, s.attachedWindow.Offset)
	s.attachedWindow.Window.Show().Focus()
}

func (s *SystemTray) HideWindow() {
	if s.attachedWindow.Window == nil {
		return
	}
	s.attachedWindow.Window.Hide()
}

func (s *SystemTray) PositionWindow(window Window, offset int) error {
	if s.impl == nil {
		return errors.New("system tray not running")
	}
	return InvokeSyncWithError(func() error {
		return s.impl.positionWindow(window, offset)
	})
}

// SetIcon sets the tray icon. On Windows the update runs on the calling
// goroutine, which waits until Explorer accepts it; the main thread does not.
func (s *SystemTray) SetIcon(icon []byte) *SystemTray {
	if s.impl == nil {
		s.icon = icon
	} else if iconSettersRunOnAnyThread(s.impl) {
		s.impl.setIcon(icon)
	} else {
		InvokeSync(func() {
			s.impl.setIcon(icon)
		})
	}
	return s
}

func (s *SystemTray) SetDarkModeIcon(icon []byte) *SystemTray {
	if s.impl == nil {
		s.darkModeIcon = icon
	} else if iconSettersRunOnAnyThread(s.impl) {
		s.impl.setDarkModeIcon(icon)
	} else {
		InvokeSync(func() {
			s.impl.setDarkModeIcon(icon)
		})
	}
	return s
}

func (s *SystemTray) SetMenu(menu *Menu) *SystemTray {
	if s.impl == nil {
		s.menu = menu
	} else {
		InvokeSync(func() {
			s.menu = menu
			s.impl.setMenu(menu)
		})
	}
	return s
}

func (s *SystemTray) SetIconPosition(iconPosition IconPosition) *SystemTray {
	if s.impl == nil {
		s.iconPosition = iconPosition
	} else {
		InvokeSync(func() {
			s.impl.setIconPosition(iconPosition)
		})
	}
	return s
}

func (s *SystemTray) SetTemplateIcon(icon []byte) *SystemTray {
	if s.impl == nil {
		s.icon = icon
		s.isTemplateIcon = true
	} else {
		InvokeSync(func() {
			s.impl.setTemplateIcon(icon)
		})
	}
	return s
}

func (s *SystemTray) SetTooltip(tooltip string) {
	s.textLock.Lock()
	s.tooltip = tooltip
	s.textLock.Unlock()
	if s.impl == nil {
		return
	}
	InvokeSync(func() {
		s.impl.setTooltip(tooltip)
	})
}

func (s *SystemTray) Destroy() {
	globalApplication.SystemTray.destroy(s)
}

func (s *SystemTray) destroy() {
	if s.impl == nil {
		return
	}
	s.impl.destroy()
}

func (s *SystemTray) currentClickHandler() func() {
	s.clickHandlerLock.RLock()
	defer s.clickHandlerLock.RUnlock()
	return s.clickHandler
}

func (s *SystemTray) OnClick(handler func()) *SystemTray {
	s.clickHandlerLock.Lock()
	s.clickHandler = handler
	s.clickHandlerLock.Unlock()
	// Linux tells the desktop whether a click opens the menu instead. OnClick
	// does not wait for that, so a service can call it while it shuts down.
	if impl, ok := s.impl.(interface{ clickHandlerChanged() }); ok {
		InvokeAsync(impl.clickHandlerChanged)
	}
	return s
}

func (s *SystemTray) OnRightClick(handler func()) *SystemTray {
	s.rightClickHandler = handler
	return s
}

func (s *SystemTray) OnDoubleClick(handler func()) *SystemTray {
	s.doubleClickHandler = handler
	return s
}

func (s *SystemTray) OnRightDoubleClick(handler func()) *SystemTray {
	s.rightDoubleClickHandler = handler
	return s
}

func (s *SystemTray) OnMouseEnter(handler func()) *SystemTray {
	s.mouseEnterHandler = handler
	return s
}

func (s *SystemTray) OnMouseLeave(handler func()) *SystemTray {
	s.mouseLeaveHandler = handler
	return s
}

func (s *SystemTray) Show() {
	if s.impl == nil {
		return
	}
	InvokeSync(func() {
		s.impl.Show()
	})
}

func (s *SystemTray) Hide() {
	if s.impl == nil {
		return
	}
	InvokeSync(func() {
		s.impl.Hide()
	})
}

type WindowAttachConfig struct {
	// Window is the window to attach to the system tray. If it's null, the request to attach will be ignored.
	Window Window

	// Offset indicates the gap in pixels between the system tray and the window
	Offset int

	// Debounce is used by Windows to indicate how long to wait before responding to a mouse
	// up event on the notification icon. See https://stackoverflow.com/questions/4585283/alternate-showing-hiding-window-when-notify-icon-is-clicked
	Debounce time.Duration

	// Indicates that the window has just been closed
	justClosed bool

	// Indicates that the window has been shown a first time
	hasBeenShown bool

	// Used to ensure that the window state is read on first click
	initialClick sync.Once
}

// AttachWindow attaches a window to the system tray. The window will be shown when the system tray icon is clicked.
// The window will be hidden when the system tray icon is clicked again, or when the window loses focus.
func (s *SystemTray) AttachWindow(window Window) *SystemTray {
	s.attachedWindow.Window = window
	return s
}

// WindowOffset sets the gap in pixels between the system tray and the window
func (s *SystemTray) WindowOffset(offset int) *SystemTray {
	s.attachedWindow.Offset = offset
	return s
}

// WindowDebounce is used by Windows to indicate how long to wait before responding to a mouse
// up event on the notification icon. This prevents the window from being hidden and then immediately
// shown when the user clicks on the system tray icon.
// See https://stackoverflow.com/questions/4585283/alternate-showing-hiding-window-when-notify-icon-is-clicked
func (s *SystemTray) WindowDebounce(debounce time.Duration) *SystemTray {
	s.attachedWindow.Debounce = debounce
	return s
}

func (s *SystemTray) OpenMenu() {
	if s.impl == nil {
		return
	}
	InvokeSync(func() {
		if s.menu != nil {
			s.impl.openMenu()
		}
	})
}

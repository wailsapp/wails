package application

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"
)

// Content is what a GPU window shows. A toolkit provides it, so that this package
// needs none of it: an application that opens no GPU window links no renderer.
// pkg/fluidui/window's Content and pkg/fluidui/view's Content are the usual ones.
//
// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
type Content interface {
	// NewWindow opens the window. It fills in options.NativeContent, the hook that
	// replaces a window's webview, may fill in what the caller left empty, and
	// creates the window with app.Window.NewWithOptions. An error means there is no
	// window, and NewFluidUIWindow takes it from there.
	NewWindow(app *App, options WebviewWindowOptions) (*WebviewWindow, error)
}

// FluidUIWindowOptions configures a window drawn by a GPU toolkit instead of a web page.
// A field here means what the field of the same name means in WebviewWindowOptions,
// with the same default, so moving a window from the web to the GPU changes the
// constructor and the content and nothing else. What only a web page can use, such as
// URL, HTML or Zoom, is not here.
//
// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
type FluidUIWindowOptions struct {
	// Content is what the window shows, and it is required.
	Content Content

	// SizeToContent opens the window at the size its content asks for, measured with
	// the fonts and display scale it will be drawn with, so it is the right size on
	// its first frame. It is the size of the content area: the title bar and any menu
	// bar go around it. A Width or Height you give stays as it is and only the other
	// side is calculated, so with a Width, text that wraps does so there and the height
	// follows.
	// MinWidth, MinHeight, MaxWidth and MaxHeight limit the result, and it fits the
	// screen. A side with no natural size, such as a page of nothing but Grow, gets the
	// default size. It applies once, as the window opens: the window can then be resized
	// freely, and does not follow what its content does later. A position or size
	// remembered from an earlier run of wails3 dev wins.
	SizeToContent bool

	// Name is a unique identifier that can be given to a window.
	Name string

	// Title is the title of the window.
	Title string

	// Width is the starting width of the window.
	Width int

	// Height is the starting height of the window.
	Height int

	// AlwaysOnTop will make the window float above other windows.
	AlwaysOnTop bool

	// DisableResize will disable the ability to resize the window.
	DisableResize bool

	// Frameless will remove the window frame.
	Frameless bool

	// MinWidth is the minimum width of the window.
	MinWidth int

	// MinHeight is the minimum height of the window.
	MinHeight int

	// MaxWidth is the maximum width of the window.
	MaxWidth int

	// MaxHeight is the maximum height of the window.
	MaxHeight int

	// StartState indicates the state of the window when it is first shown.
	// Default: WindowStateNormal
	StartState WindowState

	// BackgroundType is the type of background to use for the window.
	// Default: BackgroundTypeSolid
	BackgroundType BackgroundType

	// BackgroundColour is the colour to use for the window background.
	BackgroundColour RGBA

	// Initial Position
	InitialPosition WindowStartPosition

	// X is the starting X position of the window.
	X int

	// Y is the starting Y position of the window.
	Y int

	// Screen specifies the target screen for initial window placement.
	// See WebviewWindowOptions.Screen.
	Screen *Screen

	// Hidden will hide the window when it is first created.
	Hidden bool

	// ShowInactive shows the window behind what is in front, without taking focus.
	// See WebviewWindowOptions.ShowInactive.
	ShowInactive bool

	// EnableFileDrop accepts files dropped on the window from the system's file manager.
	// They reach the window's WindowFilesDropped event, and an element's OnFileDrop.
	EnableFileDrop bool

	// Mac options
	Mac MacWindow

	// Windows options
	Windows WindowsWindow

	// Linux options
	Linux LinuxWindow

	// Toolbar button states
	MinimiseButtonState   ButtonState
	MaximiseButtonState   ButtonState
	CloseButtonState      ButtonState
	FullscreenButtonState ButtonState

	// KeyBindings is a map of key bindings to functions
	KeyBindings map[string]func(window Window)

	// IgnoreMouseEvents will ignore mouse events in the window (Windows + Mac only)
	IgnoreMouseEvents bool

	// ContentProtectionEnabled specifies whether content protection is enabled,
	// preventing screen capture and recording. Effective on Windows and macOS only.
	ContentProtectionEnabled bool

	// HideOnFocusLost will hide the window when it loses focus.
	HideOnFocusLost bool

	// HideOnEscape will hide the window when the Escape key is pressed.
	HideOnEscape bool

	// UseApplicationMenu indicates this window should use the application menu set
	// via app.Menu.Set() instead of requiring a window-specific menu. On macOS this
	// has no effect as the application menu is always global.
	UseApplicationMenu bool
}

// webviewOptions is the window these options describe.
func (o FluidUIWindowOptions) webviewOptions() WebviewWindowOptions {
	return WebviewWindowOptions{
		sizeToContent:            contentAxes{width: o.SizeToContent && o.Width == 0, height: o.SizeToContent && o.Height == 0},
		Name:                     o.Name,
		Title:                    o.Title,
		Width:                    o.Width,
		Height:                   o.Height,
		AlwaysOnTop:              o.AlwaysOnTop,
		DisableResize:            o.DisableResize,
		Frameless:                o.Frameless,
		MinWidth:                 o.MinWidth,
		MinHeight:                o.MinHeight,
		MaxWidth:                 o.MaxWidth,
		MaxHeight:                o.MaxHeight,
		StartState:               o.StartState,
		BackgroundType:           o.BackgroundType,
		BackgroundColour:         o.BackgroundColour,
		InitialPosition:          o.InitialPosition,
		X:                        o.X,
		Y:                        o.Y,
		Screen:                   o.Screen,
		Hidden:                   o.Hidden,
		ShowInactive:             o.ShowInactive,
		EnableFileDrop:           o.EnableFileDrop,
		Mac:                      o.Mac,
		Windows:                  o.Windows,
		Linux:                    o.Linux,
		MinimiseButtonState:      o.MinimiseButtonState,
		MaximiseButtonState:      o.MaximiseButtonState,
		CloseButtonState:         o.CloseButtonState,
		FullscreenButtonState:    o.FullscreenButtonState,
		KeyBindings:              o.KeyBindings,
		IgnoreMouseEvents:        o.IgnoreMouseEvents,
		ContentProtectionEnabled: o.ContentProtectionEnabled,
		HideOnFocusLost:          o.HideOnFocusLost,
		HideOnEscape:             o.HideOnEscape,
		UseApplicationMenu:       o.UseApplicationMenu,
	}
}

// NewFluidUIWindow creates a window whose content is drawn by a GPU toolkit, and it is
// a Wails window like any other: GetByName, GetAll and Current find it, and events,
// menus, dialogs and tray attachment work as they do on a web window. Web-only calls
// such as ExecJS and SetURL do nothing and log a warning, as it has no web page.
//
// An application may have any number of windows, web and GPU together.
//
// A window that cannot open never returns nil. Before the application runs, app.Run
// returns the reason, and no window opens. Once it is running, the reason goes to
// ErrorHandler or the logger, and to stderr, and a dialog tells someone who started
// the application from a desktop. Either way the window returned is never shown, and
// calls on it do nothing.
//
// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
func (wm *WindowManager) NewFluidUIWindow(options FluidUIWindowOptions) *WebviewWindow {
	web := options.webviewOptions()
	wm.app.warnGPUPlatformOptions(options)
	if options.Content == nil {
		return wm.gpuWindowFailed(web, errors.New("FluidUIWindowOptions needs Content, such as window.Content from pkg/fluidui/window"))
	}
	window, err := options.Content.NewWindow(wm.app, web)
	if err == nil && window == nil {
		err = errors.New("its content opened no window")
	}
	if err != nil {
		return wm.gpuWindowFailed(web, err)
	}
	return window
}

// gpuWindowFailed reports err, and returns the window that will never open.
func (wm *WindowManager) gpuWindowFailed(options WebviewWindowOptions, err error) *WebviewWindow {
	name := options.Title
	if name == "" {
		name = options.Name
	}
	err = fmt.Errorf("window %q: %w", name, err)
	window := NewWindow(options)
	window.neverRun = true
	wm.app.gpuWindowFailed(err)
	return window
}

// gpuWindowFailed keeps err for Run if Run has not begun. After that there is nobody
// to return it to. The default logger discards in a production build, so it goes to
// stderr as well, and to a dialog when nobody is reading stderr.
func (a *App) gpuWindowFailed(err error) {
	a.runLock.Lock()
	started := a.starting
	if !started {
		a.gpuWindowFailure = errors.Join(a.gpuWindowFailure, err)
	}
	a.runLock.Unlock()
	if !started {
		return
	}
	a.handleError(err)
	fmt.Fprintln(os.Stderr, err)
	if stderrIsRead() {
		return
	}
	dialog := a.Dialog.Error().SetTitle(a.options.Name + " could not open a window").SetMessage(err.Error())
	go func() {
		defer handlePanic()
		dialog.Show()
	}()
}

// stderrIsRead reports a terminal, or a pipe into wails3 dev or a script.
func stderrIsRead() bool {
	info, err := os.Stderr.Stat()
	return err == nil && (info.Mode()&os.ModeNamedPipe != 0 || term.IsTerminal(int(os.Stderr.Fd())))
}

// FilesDropped reports files dropped on a window with native content: the same
// WindowFilesDropped event a web window has. x and y are logical pixels in the window,
// and elementID is what they landed on.
//
// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
func (w *WebviewWindow) FilesDropped(paths []string, x, y int, elementID string) {
	w.handleDragAndDropMessage(paths, &DropTargetDetails{X: x, Y: y, ElementID: elementID})
}

// ErrNoWebContent is what a call that needs a web page returns on a window that has
// none, such as a GPU window.
//
// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
var ErrNoWebContent = errors.New("this window has no web content")

// webOnly reports whether this window has no web page for a call to act on, and
// warns about it. A window with native content has a platform webview that was never
// set up, so such a call must not reach it.
func (w *WebviewWindow) webOnly(call string) bool {
	if w.options.NativeContent == nil {
		return false
	}
	w.webOnlyNote(call)
	return true
}

func (w *WebviewWindow) webOnlyNote(call string) {
	globalApplication.handleWarning(fmt.Sprintf("%s does nothing on window %q: its content is native, with no web page", call, w.Name()))
}

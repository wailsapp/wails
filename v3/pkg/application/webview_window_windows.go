//go:build windows && !server

package application

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/assetserver"
	"github.com/wailsapp/wails/v3/internal/assetserver/webview"
	"github.com/wailsapp/wails/v3/internal/capabilities"
	"github.com/wailsapp/wails/v3/internal/debounce"
	"github.com/wailsapp/wails/v3/internal/runtime"
	"github.com/wailsapp/wails/v3/internal/sliceutil"
	"github.com/wailsapp/wails/v3/internal/webview2/webviewloader"

	"github.com/wailsapp/wails/v3/internal/webview2/pkg/edge"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

var edgeMap = map[string]uintptr{
	"n-resize":  w32.HTTOP,
	"ne-resize": w32.HTTOPRIGHT,
	"e-resize":  w32.HTRIGHT,
	"se-resize": w32.HTBOTTOMRIGHT,
	"s-resize":  w32.HTBOTTOM,
	"sw-resize": w32.HTBOTTOMLEFT,
	"w-resize":  w32.HTLEFT,
	"nw-resize": w32.HTTOPLEFT,
}

type windowsWebviewWindow struct {
	requestCancellation      *windowsRequestCancellation
	windowImpl               unsafe.Pointer
	parent                   *WebviewWindow
	hwnd                     w32.HWND
	menu                     *Win32Menu
	currentlyOpenContextMenu *Win32Menu
	ignoreDPIChangeResizing  bool

	// Fullscreen flags
	isCurrentlyFullscreen   bool
	previousWindowStyle     uint32
	previousWindowExStyle   uint32
	previousWindowPlacement w32.WINDOWPLACEMENT

	// Webview
	chromium                   *edge.Chromium
	webviewNavigationCompleted bool
	// monitorScaleDetectionOn records that ShouldDetectMonitorScaleChanges
	// was successfully re-enabled on the controller, making WebView2 the
	// sole owner of the rasterization scale. While set, the host-side
	// resyncWebviewRasterizationScale is a no-op — two writers racing on
	// the scale during a mixed-DPI monitor cross is exactly the transient
	// the re-enable exists to avoid. Main-thread only.
	monitorScaleDetectionOn bool
	// contentFailed is that NativeContent could not attach.
	contentFailed bool

	// lastNavigatedURL is the most recent URL passed to setURL. It is what
	// setupChromium restores after a WebView2 process failure: the live
	// webview cannot be queried at that point (its COM objects are dead),
	// so the last host-requested navigation is the only reliable record.
	// Main-thread only, like the rest of the webview state.
	lastNavigatedURL string
	// webviewRecoveryAttempts counts consecutive process-failure recoveries
	// that have not yet produced a completed navigation. navigationCompleted
	// resets it, so a recovery that works costs nothing; a controller that
	// dies again on every rebuild gives up after maxWebviewRecoveryAttempts
	// rather than respawning WebView2 processes forever.
	// Main-thread only, like the rest of the webview state.
	webviewRecoveryAttempts int
	webviewRecoveryPending  bool

	// Window visibility management - robust fallback for issue #2861
	showRequested     bool        // Track if show() was called before navigation completed
	visibilityTimeout *time.Timer // Timeout to show window if navigation is delayed
	windowShown       bool        // Track if window container has been shown
	// Track whether content protection has been applied to the native window yet
	contentProtectionApplied bool

	focusingChromium bool
	// focusHandoff records that focus was deliberately moved from the WebView
	// to the host window by tabbing out of the page (#3783).
	focusHandoff focusHandoff
	onceDo       sync.Once

	// Window move debouncer
	moveDebouncer func(func())

	// isMinimizing indicates whether the window is currently being minimized
	// Used to prevent unnecessary redraws during minimize/restore operations
	isMinimizing bool

	// lastSizeWParam is the wParam from the most-recent WM_SIZE message.
	// Gate the dark-menubar force-repaint on a state transition so it does not fire
	// on every SIZE_RESTORED during live drag-resize. WM_ENTERSIZEMOVE/WM_EXITSIZEMOVE
	// cannot be used for this because keyboard snap (Win+Left) bypasses those messages.
	lastSizeWParam uintptr

	nonClientHitTest nonClientHitTestState
	// Tracks the caption button currently pressed through forwarded non-client input.
	// Once capture is active, Windows reports movement as normal client mouse input,
	// so we need this state to keep WebView hover/pressed transitions native-like.
	activeNonClientButton        uintptr
	activeNonClientButtonHovered bool
	compositionCursor            w32.HCURSOR

	// lastKnownDPI is the window's DPI the last time it was in a non-minimised
	// state. It is used on the un-minimise path to decide whether the WebView2
	// rasterization scale actually needs resyncing: when the DPI is unchanged
	// (the common case — same monitor, fixed DPI) we must avoid making any COM
	// call into the controller, which can be fatal if WebView2 suspended or its
	// render/GPU process died while minimised (#5605). It is read with the Win32
	// GetDpiForWindow, never via COM, and only updated while not minimised so it
	// never captures the parked minimised position's DPI (while minimised the
	// window is repositioned off the monitor it will restore to).
	lastKnownDPI w32.UINT

	// menubarTheme is the theme for the menubar
	menubarTheme *w32.MenuBarTheme

	// Modal window tracking
	parentHWND w32.HWND // Parent window HWND when this window is a modal
}

func (w *windowsWebviewWindow) setMenu(menu *Menu) {
	if w.parent.options.Windows.DisableMenu {
		return
	}
	if menu == nil {
		w.removeMenu()
		return
	}
	// The menu being replaced owns an HMENU, the HBITMAPs SetMenuIcons
	// allocated while building it, and the submenu handles detached for hidden
	// rows. Win32Menu.Update frees those, but only for the same object, and
	// this builds a new one - so without freeing it here nothing ever does
	// (#6102). Its runtime bitmaps are taken first, because building the
	// replacement reassigns item.impl and would put them out of reach.
	previous := w.menu
	previousImpls := make(map[*MenuItem]menuItemImpl)
	if previous != nil {
		previous.takeRuntimeBitmaps()
		for _, item := range previous.menuMapping {
			previousImpls[item] = item.impl
		}
	}
	menu.Update()

	replacement := NewApplicationMenu(w, menu)
	if !w32.SetMenu(w.hwnd, replacement.menu) {
		replacement.Destroy()
		// Restore retained bindings and clear items from the rejected menu.
		for _, item := range replacement.menuMapping {
			item.impl = previousImpls[item]
		}
		return
	}
	w.menu = replacement

	// Only once the window has been given the new menu: destroying one that is
	// still assigned to a window leaves it pointing at a freed handle. Its
	// accelerators go too, except those the replacement still holds.
	if previous != nil {
		w.parent.removeMenuBindingsOf(itemsOnlyIn(previous, replacement))
		previous.Destroy()
	}

	// Set menu background if theme is active
	if w.menubarTheme != nil {
		globalApplication.debug("Applying menubar theme in setMenu", "window", w.parent.id)
		w.menubarTheme.SetMenuBackground(w.menu.menu)
		// Force a repaint of the menu area
		w32.InvalidateRect(w.hwnd, nil, true)
	} else {
		globalApplication.debug("No menubar theme to apply in setMenu", "window", w.parent.id)
	}

	// Outside the branch above: the bar has to be redrawn whenever the menu
	// changes, not only when a menubar theme happens to be set, or the window
	// goes on showing the old one until something else forces a repaint
	// (#6103).
	w32.DrawMenuBar(w.hwnd)

	// Check if using translucent background with Mica - this makes menubars invisible
	if w.parent.options.BackgroundType == BackgroundTypeTranslucent &&
		(w.parent.options.Windows.BackdropType == Mica ||
			w.parent.options.Windows.BackdropType == Acrylic ||
			w.parent.options.Windows.BackdropType == Tabbed) {
		// Log warning about menubar visibility issue
		globalApplication.debug("Warning: Menubars may be invisible when using translucent backgrounds with Mica/Acrylic/Tabbed effects", "window", w.parent.id)
	}
}

// removeMenu takes the menu bar off the window (SetMenu(nil)): the window
// shows no bar, and the removed menu's accelerators stop working in it.
func (w *windowsWebviewWindow) removeMenu() {
	previous := w.menu
	if previous == nil {
		return
	}
	// The window must let go of the menu before it is destroyed: one still
	// assigned to a window leaves it pointing at a freed handle.
	if !w32.SetMenu(w.hwnd, 0) {
		return
	}
	previous.takeRuntimeBitmaps()
	w.menu = nil
	w.parent.removeMenuBindingsOf(itemsOnlyIn(previous, nil))
	previous.Destroy()
	w32.DrawMenuBar(w.hwnd)
	// The client area grows by the bar's height: resize the webview into it.
	if w.chromium != nil {
		w.chromium.Resize()
	}
}

// itemsOnlyIn returns the items of menu that replacement (which may be nil)
// does not also hold.
func itemsOnlyIn(menu, replacement *Win32Menu) []*MenuItem {
	kept := make(map[*MenuItem]bool)
	if replacement != nil {
		for _, item := range replacement.menuMapping {
			kept[item] = true
		}
	}
	var items []*MenuItem
	for _, item := range menu.menuMapping {
		if !kept[item] {
			items = append(items, item)
		}
	}
	return items
}

func (w *windowsWebviewWindow) cut() {
	w.execJS("document.execCommand('cut')")
}

func (w *windowsWebviewWindow) paste() {
	w.execJS(`
		(async () => {
			try {
				// Try to read all available formats
				const clipboardItems = await navigator.clipboard.read();
				
				for (const clipboardItem of clipboardItems) {
					// Check for image types
					for (const type of clipboardItem.types) {
						if (type.startsWith('image/')) {
							const blob = await clipboardItem.getType(type);
							const url = URL.createObjectURL(blob);
							document.execCommand('insertHTML', false, '<img src="' + url + '">');
							return;
						}
					}
					
					// If no image found, try text
					if (clipboardItem.types.includes('text/plain')) {
						const text = await navigator.clipboard.readText();
						document.execCommand('insertText', false, text);
						return;
					}
				}
			} catch(err) {
				// Fallback to text-only paste if clipboard access fails
				try {
					const text = await navigator.clipboard.readText();
					document.execCommand('insertText', false, text);
				} catch(fallbackErr) {
					console.error('Failed to paste:', err, fallbackErr);
				}
			}
		})()
	`)
}

func (w *windowsWebviewWindow) copy() {
	w.execJS(`
		(async () => {
			try {
				const selection = window.getSelection();
				if (!selection.rangeCount) return;

				const range = selection.getRangeAt(0);
				const container = document.createElement('div');
				container.appendChild(range.cloneContents());

				// Check if we have any images in the selection
				const images = container.getElementsByTagName('img');
				if (images.length > 0) {
					// Handle image copy
					const img = images[0]; // Take the first image
					const response = await fetch(img.src);
					const blob = await response.blob();
					await navigator.clipboard.write([
						new ClipboardItem({
							[blob.type]: blob
						})
					]);
				} else {
					// Handle text copy
					const text = selection.toString();
					if (text) {
						await navigator.clipboard.writeText(text);
					}
				}
			} catch(err) {
				console.error('Failed to copy:', err);
			}
		})()
	`)
}

func (w *windowsWebviewWindow) selectAll() {
	w.execJS("document.execCommand('selectAll')")
}

func (w *windowsWebviewWindow) undo() {
	w.execJS("document.execCommand('undo')")
}

func (w *windowsWebviewWindow) redo() {
	w.execJS("document.execCommand('redo')")
}

func (w *windowsWebviewWindow) delete() {
	w.execJS("document.execCommand('delete')")
}

func (w *windowsWebviewWindow) handleKeyEvent(_ string) {
	// Unused on windows
}

func (w *windowsWebviewWindow) setEnabled(enabled bool) {
	w32.EnableWindow(w.hwnd, enabled)
}

func (w *windowsWebviewWindow) print() error {
	w.execJS("window.print();")
	return nil
}

func (w *windowsWebviewWindow) startResize(border string) error {
	if !w32.ReleaseCapture() {
		return errors.New("unable to release mouse capture")
	}
	// Use PostMessage because we don't want to block the caller until resizing has been finished.
	w32.PostMessage(w.hwnd, w32.WM_NCLBUTTONDOWN, edgeMap[border], 0)
	return nil
}

func (w *windowsWebviewWindow) startDrag() error {
	if !w32.ReleaseCapture() {
		return errors.New("unable to release mouse capture")
	}
	// Use PostMessage because we don't want to block the caller until dragging has been finished.
	w32.PostMessage(w.hwnd, w32.WM_NCLBUTTONDOWN, w32.HTCAPTION, 0)
	return nil
}

func (w *windowsWebviewWindow) attachModal(modalWindow *WebviewWindow) {
	if modalWindow == nil || modalWindow.impl == nil || modalWindow.isDestroyed() {
		return
	}

	// Get the modal window's Windows implementation
	modalWindowsImpl, ok := modalWindow.impl.(*windowsWebviewWindow)
	if !ok {
		return
	}

	parentHWND := w.hwnd
	modalHWND := modalWindowsImpl.hwnd

	// Set parent-child relationship using GWLP_HWNDPARENT
	// This ensures the modal stays above parent and moves with it
	w32.SetWindowLongPtr(modalHWND, w32.GWLP_HWNDPARENT, uintptr(parentHWND))

	// Track the parent HWND in the modal window for cleanup
	modalWindowsImpl.parentHWND = parentHWND

	// Disable the parent window to block interaction (Microsoft's recommended approach)
	// This follows Windows modal dialog best practices
	w32.EnableWindow(parentHWND, false)

	// Ensure modal window is shown and brought to front
	w32.ShowWindow(modalHWND, w32.SW_SHOW)
	w32.SetForegroundWindow(modalHWND)
	w32.BringWindowToTop(modalHWND)
}

func (w *windowsWebviewWindow) nativeWindow() unsafe.Pointer {
	return unsafe.Pointer(w.hwnd)
}

func (w *windowsWebviewWindow) setTitle(title string) {
	w32.SetWindowText(w.hwnd, title)
}

func (w *windowsWebviewWindow) setAlwaysOnTop(alwaysOnTop bool) {
	var hwndInsertAfter uintptr
	if alwaysOnTop {
		hwndInsertAfter = w32.HWND_TOPMOST
	} else {
		hwndInsertAfter = w32.HWND_NOTOPMOST
	}
	w32.SetWindowPos(w.hwnd,
		hwndInsertAfter,
		0,
		0,
		0,
		0,
		uint(w32.SWP_NOMOVE|w32.SWP_NOSIZE))
}

func (w *windowsWebviewWindow) setURL(url string) {
	// Navigate to the given URL in the webview
	w.webviewNavigationCompleted = false
	w.lastNavigatedURL = url
	w.chromium.Navigate(url)
}

func (w *windowsWebviewWindow) setResizable(resizable bool) {
	w.setStyle(resizable, w32.WS_THICKFRAME)
	w.execJS(fmt.Sprintf("window._wails.setResizable(%v);", resizable))
}

func (w *windowsWebviewWindow) setMinSize(width, height int) {
	w.parent.options.MinWidth = width
	w.parent.options.MinHeight = height
}

func (w *windowsWebviewWindow) setMaxSize(width, height int) {
	w.parent.options.MaxWidth = width
	w.parent.options.MaxHeight = height
}

func (w *windowsWebviewWindow) execJS(js string) {
	if w.chromium == nil || w.parent.options.NativeContent != nil {
		return
	}
	globalApplication.dispatchOnMainThread(func() {
		w.chromium.Eval(js)
	})
}

func (w *windowsWebviewWindow) setBackgroundColour(color RGBA) {
	if w.parent.options.NativeContent != nil {
		w32.SetBackgroundColour(w.hwnd, color.Red, color.Green, color.Blue)
		return
	}
	switch w.parent.options.BackgroundType {
	case BackgroundTypeSolid:
		w32.SetBackgroundColour(w.hwnd, color.Red, color.Green, color.Blue)
		w.chromium.SetBackgroundColour(color.Red, color.Green, color.Blue, color.Alpha)
	case BackgroundTypeTransparent, BackgroundTypeTranslucent:
		w.chromium.SetBackgroundColour(0, 0, 0, 0)
	}
}

func (w *windowsWebviewWindow) framelessWithDecorations() bool {
	options := w.parent.options
	// Over nothing, the frame the decorations extend is a line around the window.
	if options.NativeContent != nil && options.BackgroundType == BackgroundTypeTransparent {
		return false
	}
	return options.Frameless && !options.Windows.DisableFramelessWindowDecorations
}

func (w *windowsWebviewWindow) extendFrameIntoClientArea(extend bool) error {
	if !extend || !w.chromium.CompositionControllerEnabled {
		return w32.ExtendFrameIntoClientArea(w.hwnd, extend)
	}

	// Leave the top edge unextended for composition-hosted non-client regions so
	// the Windows 11 Snap Layout flyout does not cover custom HTMAXBUTTON areas.
	return w32.ExtendFrameIntoClientAreaWithMargins(w.hwnd, w32.MARGINS{
		CxLeftWidth:    1,
		CxRightWidth:   1,
		CyTopHeight:    0,
		CyBottomHeight: 1,
	})
}

// newChromium creates a Chromium instance configured from this window's
// options. Everything set here has to be set *before* Embed, so it cannot live
// in setupChromium. Both start-up and the post-process-failure rebuild go
// through this one function: when the rebuild carried its own copy of this
// construction the two drifted, and a rebuilt window silently lost non-client
// region support, composition hosting and cursor handling.
func (w *windowsWebviewWindow) newChromium() *edge.Chromium {
	options := w.parent.options

	chromium := edge.NewChromium()
	chromium.NonClientRegionSupportEnabled = options.Windows.NonClientRegionSupport
	chromium.CompositionControllerEnabled = options.Windows.WebView2CompositionHosting
	chromium.SetCursorChangedCallback(w.applyCompositionCursor)
	if globalApplication.options.ErrorHandler != nil {
		chromium.SetErrorCallback(globalApplication.options.ErrorHandler)
	}
	return chromium
}

func (w *windowsWebviewWindow) run() {
	// Creating one window handles messages, so the application can quit while
	// others are still waiting to be created.
	if getNativeApplication().quitting {
		return
	}

	options := w.parent.options

	// Initialize showRequested based on whether window should be hidden
	// Non-hidden windows should be shown by default
	w.showRequested = !options.Hidden

	w.chromium = w.newChromium()

	exStyle := w32.WS_EX_CONTROLPARENT
	if options.BackgroundType != BackgroundTypeSolid {
		if w.parent.options.IgnoreMouseEvents {
			// WS_EX_TRANSPARENT makes WM_NCHITTEST return HTTRANSPARENT, so the window
			// passes mouse input through to whatever is behind it. Only apply it when
			// the caller explicitly opts in via IgnoreMouseEvents — applying it to every
			// frameless + transparent window causes clicks to fall through to the desktop
			// in any area the child WebView2 HWND does not currently cover (issue #4871).
			exStyle |= w32.WS_EX_TRANSPARENT | w32.WS_EX_LAYERED
		} else {
			// Transparent/translucent composition via DirectComposition.
			exStyle |= w32.WS_EX_NOREDIRECTIONBITMAP
		}
	}
	if options.AlwaysOnTop {
		exStyle |= w32.WS_EX_TOPMOST
	}
	// WS_EX_TOOLWINDOW hides the window from the taskbar without blocking keyboard focus.
	// WS_EX_NOACTIVATE (previously used here) prevents the window from being activated,
	// which blocks keyboard focus and causes click-through issues after Win+D or Alt+Tab.
	if options.Windows.HiddenOnTaskbar {
		exStyle |= w32.WS_EX_TOOLWINDOW
	} else {
		exStyle |= w32.WS_EX_APPWINDOW
	}

	if options.Windows.ExStyle != 0 {
		exStyle = options.Windows.ExStyle
	}

	bounds := Rect{
		X:      options.X,
		Y:      options.Y,
		Width:  options.Width,
		Height: options.Height,
	}
	initialScreen := ScreenNearestDipRect(bounds)
	physicalBounds := initialScreen.dipToPhysicalRect(bounds)

	// Default window position applied by the system
	// TODO: provide a way to set (0,0) as an initial position?
	if options.X == 0 && options.Y == 0 {
		physicalBounds.X = w32.CW_USEDEFAULT
		physicalBounds.Y = w32.CW_USEDEFAULT
	}

	var appMenu w32.HMENU

	// Process Menu
	if !options.Frameless && !options.Windows.DisableMenu {
		userMenu := w.parent.options.Windows.Menu
		if userMenu != nil {
			// Explicit window menu takes priority
			userMenu.Update()
			w.menu = NewApplicationMenu(w, userMenu)
			w.menu.parentWindow = w
			appMenu = w.menu.menu
		} else if options.UseApplicationMenu && !w.parent.menuRemoved && globalApplication.applicationMenu != nil {
			// Use the global application menu if opted in
			globalApplication.applicationMenu.Update()
			w.menu = NewApplicationMenu(w, globalApplication.applicationMenu)
			w.menu.parentWindow = w
			appMenu = w.menu.menu
		}
	}

	var parent w32.HWND

	var style uint = w32.WS_OVERLAPPEDWINDOW
	// If the window should be hidden initially, exclude WS_VISIBLE from the style
	// This prevents the white window flash reported in issue #4611
	if options.Hidden {
		style = style &^ uint(w32.WS_VISIBLE)
	}

	w.hwnd = w32.CreateWindowEx(
		uint(exStyle),
		w32.MustStringToUTF16Ptr(globalApplication.options.Windows.WndClass),
		w32.MustStringToUTF16Ptr(options.Title),
		style,
		physicalBounds.X,
		physicalBounds.Y,
		physicalBounds.Width,
		physicalBounds.Height,
		parent,
		appMenu,
		w32.GetModuleHandle(""),
		nil)

	if w.hwnd == 0 {
		globalApplication.fatal("unable to create window")
	}

	// Seed the last-known DPI so the first un-minimise has a baseline to compare
	// against (it is otherwise refreshed on every non-minimised WM_SIZE). See
	// resyncWebviewDPIAfterUnminimiseIfDPIChanged (#5605).
	if dpi, _ := w.DPI(); dpi != 0 {
		w.lastKnownDPI = dpi
	}

	// Ensure correct window size in case the scale factor of current screen is different from the initial one.
	// This could happen when using the default window position and the window launches on a secondary monitor.
	currentScreen, _ := w.getScreen()
	if currentScreen.ScaleFactor != initialScreen.ScaleFactor {
		w.setSize(options.Width, options.Height)
	}
	if options.NativeContent != nil && !options.Frameless {
		w.fitContent(currentScreen, options.Width, options.Height)
	}

	if options.NativeContent == nil && !w.setupChromium(false) {
		if w.closedWhileStarting() {
			// The window was closed, or the application quit, while WebView2 was
			// starting. The window was not registered yet, so finish closing it.
			w.destroy()
			w.chromium.Close()
			globalApplication.Window.Remove(w.parent.id)
			getNativeApplication().unregisterWindow(w)
			return
		}
		globalApplication.fatal("unable to initialise WebView2 for window %q", options.Title)
		return
	}

	if options.Windows.WindowDidMoveDebounceMS == 0 {
		options.Windows.WindowDidMoveDebounceMS = 50
	}
	w.moveDebouncer = debounce.New(
		time.Duration(options.Windows.WindowDidMoveDebounceMS) * time.Millisecond,
	)

	// Initialise the window buttons
	w.setMinimiseButtonState(options.MinimiseButtonState)
	w.setMaximiseButtonState(options.MaximiseButtonState)
	w.setCloseButtonState(options.CloseButtonState)

	// Register the window with the application
	getNativeApplication().registerWindow(w)

	w.setResizable(!options.DisableResize)

	w.setIgnoreMouseEvents(options.IgnoreMouseEvents)

	if options.Frameless {
		// Inform the application of the frame change this is needed to trigger the WM_NCCALCSIZE event.
		// => https://learn.microsoft.com/en-us/windows/win32/dwm/customframe#removing-the-standard-frame
		// This is normally done in WM_CREATE but we can't handle that there because that is emitted during CreateWindowEx
		// and at that time we can't yet register the window for calling our WndProc method.
		// This must be called after setResizable above!
		rcClient := w32.GetWindowRect(w.hwnd)
		w32.SetWindowPos(w.hwnd,
			0,
			int(rcClient.Left),
			int(rcClient.Top),
			int(rcClient.Right-rcClient.Left),
			int(rcClient.Bottom-rcClient.Top),
			w32.SWP_FRAMECHANGED)

		// The decorations are otherwise only applied on WM_ACTIVATE. setupChromium
		// pumps messages, so a Show() dispatched while WebView2 initialises
		// activates the window before registerWindow lets WndProc route to it.
		// That activation is lost, and the window has no border, shadow or rounded
		// corners until the next one. A Fullscreen() dispatched there has already
		// removed the decorations, and they stay off until it is undone.
		if w.framelessWithDecorations() && !w.isFullscreen() {
			if err := w.extendFrameIntoClientArea(true); err != nil {
				globalApplication.handleFatalError(err)
			}
		}
	}

	// Icon
	if !options.Windows.DisableIcon {
		// App icon ID is 3
		icon, err := NewIconFromResource(w32.GetModuleHandle(""), uint16(3))
		if err != nil {
			// Try loading from the given icon
			if globalApplication.options.Icon != nil {
				icon, _ = w32.CreateLargeHIconFromImage(globalApplication.options.Icon)
			}
		}
		if icon != 0 {
			w.setIcon(icon)
		}
	} else {
		w.disableIcon()
	}

	// Apply last used custom icon to new windows, if any
	windowsApp := globalApplication.impl.(*windowsApp)
	if windowsApp.currentIcon != 0 {
		windowsApp.applyIcon(w, windowsApp.currentIcon)
	}

	// Process the theme
	switch options.Windows.Theme {
	case SystemDefault:
		isDark := w32.IsCurrentlyDarkMode()
		if isDark {
			w.applyDarkMode()
		}
		w.updateTheme(isDark)
		// Don't initialize default dark theme here if custom theme might be set
		// The updateTheme call above will handle both default and custom themes
		w.parent.onApplicationEvent(events.Windows.SystemThemeChanged, func(*ApplicationEvent) {
			InvokeAsync(func() {
				w.updateTheme(w32.IsCurrentlyDarkMode())
			})
		})
	case Light:
		w.updateTheme(false)
	case Dark:
		w.applyDarkMode()
		w.updateTheme(true)
		// Don't initialize default dark theme here if custom theme might be set
		// The updateTheme call above will handle custom themes
	}

	w.setBackgroundColour(options.BackgroundColour)
	if options.BackgroundType == BackgroundTypeTranslucent {
		w.setBackdropType(w.parent.options.Windows.BackdropType)
	}

	// Process StartState
	switch options.StartState {
	case WindowStateMaximised:
		if w.parent.Resizable() {
			w.maximise()
		}
	case WindowStateMinimised:
		// Native content needs a size to attach to, so it minimises after that.
		if options.NativeContent == nil {
			w.minimise()
		}
	case WindowStateFullscreen:
		w.fullscreen()
	case WindowStateNormal:
	}

	// Process window mask
	if options.Windows.WindowMask != nil {
		w.setWindowMask(options.Windows.WindowMask)
	}

	// A window with native content that fills its screen has nowhere to be placed.
	switch {
	case options.NativeContent != nil && (w.isMaximised() || w.isFullscreen()):
	case options.Screen != nil:
		if options.InitialPosition == WindowCentered {
			w.centerOnScreen(options.Screen)
		} else {
			workArea := options.Screen.WorkArea
			w.setPosition(workArea.X+options.X, workArea.Y+options.Y)
		}
	case options.InitialPosition == WindowCentered:
		w.center()
	default:
		w.setPosition(options.X, options.Y)
	}

	if options.NativeContent != nil {
		w.attachNativeContent()
	}

	if options.Frameless {
		// Trigger a resize to ensure the window is sized correctly
		w.chromium.Resize()
	}
}

func (w *windowsWebviewWindow) center() {
	w32.CenterWindow(w.hwnd)
}

func (w *windowsWebviewWindow) disableSizeConstraints() {
	// Startup fullscreen bypasses the public Fullscreen method, so save here too.
	w.parent.saveSizeConstraintOptions()
	w.setMaxSize(0, 0)
	w.setMinSize(0, 0)
}

func (w *windowsWebviewWindow) enableSizeConstraints() {
	w.parent.restoreSavedSizeConstraintOptions()
	options := w.parent.options
	if options.MinWidth > 0 || options.MinHeight > 0 {
		w.setMinSize(options.MinWidth, options.MinHeight)
	}
	if options.MaxWidth > 0 || options.MaxHeight > 0 {
		w.setMaxSize(options.MaxWidth, options.MaxHeight)
	}
}

func (w *windowsWebviewWindow) update() {
	w32.UpdateWindow(w.hwnd)
}

// getBorderSizes returns the extended border size for the window
func (w *windowsWebviewWindow) getBorderSizes() *LRTB {
	var result LRTB
	var frame w32.RECT
	w32.DwmGetWindowAttribute(
		w.hwnd,
		w32.DWMWA_EXTENDED_FRAME_BOUNDS,
		unsafe.Pointer(&frame),
		unsafe.Sizeof(frame),
	)
	rect := w32.GetWindowRect(w.hwnd)
	result.Left = int(frame.Left - rect.Left)
	result.Top = int(frame.Top - rect.Top)
	result.Right = int(rect.Right - frame.Right)
	result.Bottom = int(rect.Bottom - frame.Bottom)
	return &result
}

// convertWindowToWebviewCoordinates converts window-relative coordinates to webview-relative coordinates
func (w *windowsWebviewWindow) convertWindowToWebviewCoordinates(windowX, windowY int) (int, int) {
	// Get the client area of the window (this excludes borders, title bar, etc.)
	clientRect := w32.GetClientRect(w.hwnd)
	if clientRect == nil {
		// Fallback: return coordinates as-is if we can't get client rect
		globalApplication.debug("[DragDropDebug] convertWindowToWebviewCoordinates: Failed to get client rect, returning original coordinates", "windowX", windowX, "windowY", windowY)
		return windowX, windowY
	}

	// Get the window rect to calculate the offset
	windowRect := w32.GetWindowRect(w.hwnd)

	globalApplication.debug("[DragDropDebug] convertWindowToWebviewCoordinates: Input window coordinates", "windowX", windowX, "windowY", windowY)
	globalApplication.debug("[DragDropDebug] convertWindowToWebviewCoordinates: Window rect",
		"left", windowRect.Left, "top", windowRect.Top, "right", windowRect.Right, "bottom", windowRect.Bottom,
		"width", windowRect.Right-windowRect.Left, "height", windowRect.Bottom-windowRect.Top)
	globalApplication.debug("[DragDropDebug] convertWindowToWebviewCoordinates: Client rect",
		"left", clientRect.Left, "top", clientRect.Top, "right", clientRect.Right, "bottom", clientRect.Bottom,
		"width", clientRect.Right-clientRect.Left, "height", clientRect.Bottom-clientRect.Top)

	// Convert client (0,0) to screen coordinates to find where the client area starts
	var point w32.POINT
	point.X = 0
	point.Y = 0

	// Convert client (0,0) to screen coordinates
	clientX, clientY := w32.ClientToScreen(w.hwnd, int(point.X), int(point.Y))

	// The window coordinates from drag drop are relative to the window's top-left
	// But we need them relative to the client area's top-left
	// So we need to subtract the difference between window origin and client origin
	windowOriginX := int(windowRect.Left)
	windowOriginY := int(windowRect.Top)

	globalApplication.debug("[DragDropDebug] convertWindowToWebviewCoordinates: Client (0,0) in screen coordinates", "clientX", clientX, "clientY", clientY)
	globalApplication.debug("[DragDropDebug] convertWindowToWebviewCoordinates: Window origin in screen coordinates", "windowOriginX", windowOriginX, "windowOriginY", windowOriginY)

	// Calculate the offset from window origin to client origin
	offsetX := clientX - windowOriginX
	offsetY := clientY - windowOriginY

	globalApplication.debug("[DragDropDebug] convertWindowToWebviewCoordinates: Calculated offset", "offsetX", offsetX, "offsetY", offsetY)

	// Convert window-relative coordinates to webview-relative coordinates
	webviewPhysicalX := windowX - offsetX
	webviewPhysicalY := windowY - offsetY

	globalApplication.debug("[DragDropDebug] convertWindowToWebviewCoordinates: Webview coordinates before DPI Scaling", "webviewPhysicalX", webviewPhysicalX, "webviewPhysicalY", webviewPhysicalY)

	// Get DPI for this window
	dpi := w32.GetDpiForWindow(w.hwnd)
	if dpi == 0 {
		globalApplication.debug("[DragDropDebug] convertWindowToWebviewCoordinates: Failed to get dpi, returning physical coordinates", "webviewPhysicalX", webviewPhysicalX, "webviewPhysicalY", webviewPhysicalY)
		return webviewPhysicalX, webviewPhysicalY
	}

	// Convert to scale factor: 96 DPI == 1.0 (100%)
	scaleFactor := float64(dpi) / 96.0
	globalApplication.debug("[DragDropDebug] convertWindowToWebviewCoordinates: DPI info", "dpi", dpi, "scaleFactor", scaleFactor)

	// Convert physical pixels -> logical/CSS pixels by dividing by the scale factor
	// Use rounding to avoid truncation artefacts
	webviewLogicalX := int(math.Round(float64(webviewPhysicalX) / scaleFactor))
	webviewLogicalY := int(math.Round(float64(webviewPhysicalY) / scaleFactor))
	globalApplication.debug("[DragDropDebug] convertWindowToWebviewCoordinates: Final webview coordinates (logical/CSS pixels)",
		"webviewLogicalX", webviewLogicalX, "webviewLogicalY", webviewLogicalY)

	return webviewLogicalX, webviewLogicalY
}

func (w *windowsWebviewWindow) physicalBounds() Rect {
	// var rect w32.RECT
	// // Get the extended frame bounds instead of the window rect to offset the invisible borders in Windows 10
	// w32.DwmGetWindowAttribute(w.hwnd, w32.DWMWA_EXTENDED_FRAME_BOUNDS, unsafe.Pointer(&rect), unsafe.Sizeof(rect))
	rect := w32.GetWindowRect(w.hwnd)
	return Rect{
		X:      int(rect.Left),
		Y:      int(rect.Top),
		Width:  int(rect.Right - rect.Left),
		Height: int(rect.Bottom - rect.Top),
	}
}

func (w *windowsWebviewWindow) setPhysicalBounds(physicalBounds Rect) {
	// // Offset invisible borders
	// borderSize := w.getBorderSizes()
	// physicalBounds.X -= borderSize.Left
	// physicalBounds.Y -= borderSize.Top
	// physicalBounds.Width += borderSize.Left + borderSize.Right
	// physicalBounds.Height += borderSize.Top + borderSize.Bottom

	// Set flag to ignore resizing the window with DPI change because we already calculated the correct size
	// for the target position, this prevents double resizing issue when the window is moved between screens
	previousFlag := w.ignoreDPIChangeResizing
	w.ignoreDPIChangeResizing = true
	w32.SetWindowPos(
		w.hwnd,
		0,
		physicalBounds.X,
		physicalBounds.Y,
		physicalBounds.Width,
		physicalBounds.Height,
		w32.SWP_NOZORDER|w32.SWP_NOACTIVATE,
	)
	w.ignoreDPIChangeResizing = previousFlag

	// For WS_EX_LAYERED windows (frameless+transparent or IgnoreMouseEvents), the hit-test
	// region is not updated by SetWindowPos alone. Calling SetLayeredWindowAttributes refreshes
	// the layered region so that the full new window area responds to mouse events.
	if exStyle := w32.GetWindowLong(w.hwnd, w32.GWL_EXSTYLE); exStyle&w32.WS_EX_LAYERED != 0 {
		w32.SetLayeredWindowAttributes(w.hwnd, 0, 255, w32.LWA_ALPHA)
	}
}

// Get window dip bounds
func (w *windowsWebviewWindow) bounds() Rect {
	return PhysicalToDipRect(w.physicalBounds())
}

// Set window dip bounds
func (w *windowsWebviewWindow) setBounds(bounds Rect) {
	w.setPhysicalBounds(DipToPhysicalRect(bounds))
}

func (w *windowsWebviewWindow) size() (int, int) {
	bounds := w.bounds()
	return bounds.Width, bounds.Height
}

func (w *windowsWebviewWindow) width() int {
	return w.bounds().Width
}

func (w *windowsWebviewWindow) height() int {
	return w.bounds().Height
}

// fitContent makes a FluidUI window's content width by height, as it is on macOS and
// Linux and as Constructor draws it. A Windows window's size has always been its outer
// size, frame and title bar included, so a view would open with its content short by
// them, and scroll what reached the bottom. The frame is measured rather than worked
// out, so the screen's scale and a menu are counted as they are.
func (w *windowsWebviewWindow) fitContent(screen *Screen, width, height int) {
	if screen == nil || width <= 0 || height <= 0 {
		return
	}
	outer, client := w32.GetWindowRect(w.hwnd), w32.GetClientRect(w.hwnd)
	if outer == nil || client == nil {
		return
	}
	frameWidth := int(outer.Right-outer.Left) - int(client.Right-client.Left)
	frameHeight := int(outer.Bottom-outer.Top) - int(client.Bottom-client.Top)
	if frameWidth <= 0 && frameHeight <= 0 {
		return
	}
	content := screen.dipToPhysicalRect(Rect{X: screen.Bounds.X, Y: screen.Bounds.Y, Width: width, Height: height})
	w32.SetWindowPos(w.hwnd, 0, 0, 0, content.Width+frameWidth, content.Height+frameHeight,
		w32.SWP_NOMOVE|w32.SWP_NOZORDER|w32.SWP_NOACTIVATE)
}

func (w *windowsWebviewWindow) setSize(width, height int) {
	bounds := w.bounds()
	bounds.Width = width
	bounds.Height = height

	w.setBounds(bounds)
}

func (w *windowsWebviewWindow) position() (int, int) {
	bounds := w.bounds()
	return bounds.X, bounds.Y
}

func (w *windowsWebviewWindow) setPosition(x int, y int) {
	bounds := w.bounds()
	bounds.X = x
	bounds.Y = y

	w.setBounds(bounds)
}

func (w *windowsWebviewWindow) centerOnScreen(screen *Screen) {
	workArea := screen.WorkArea
	width, height := w.size()
	x := workArea.X + (workArea.Width-width)/2
	y := workArea.Y + (workArea.Height-height)/2
	w.setPosition(x, y)
}

// Get window position relative to the screen WorkArea on which it is
func (w *windowsWebviewWindow) relativePosition() (int, int) {
	screen, _ := w.getScreen()
	pos := screen.absoluteToRelativeDipPoint(w.bounds().Origin())
	// Relative to WorkArea origin
	pos.X -= (screen.WorkArea.X - screen.X)
	pos.Y -= (screen.WorkArea.Y - screen.Y)
	return pos.X, pos.Y
}

// Set window position relative to the screen WorkArea on which it is
func (w *windowsWebviewWindow) setRelativePosition(x int, y int) {
	screen, _ := w.getScreen()
	pos := screen.relativeToAbsoluteDipPoint(Point{X: x, Y: y})
	// Relative to WorkArea origin
	pos.X += (screen.WorkArea.X - screen.X)
	pos.Y += (screen.WorkArea.Y - screen.Y)
	w.setPosition(pos.X, pos.Y)
}

// closedWhileStarting reports whether the window was closed before it was
// registered. Until then Windows handles a click on the close button itself and
// destroys the window without telling us.
func (w *windowsWebviewWindow) closedWhileStarting() bool {
	return w.parent.isDestroyed() || !w32.IsWindow(w.hwnd)
}

func (w *windowsWebviewWindow) destroy() {
	w.requestCancellation.close()
	// Re-enable parent window if this was a modal window
	if w.parentHWND != 0 {
		w32.EnableWindow(w.parentHWND, true)
		w.parentHWND = 0
	}

	w.parent.markAsDestroyed()
	// destroy the window
	w32.DestroyWindow(w.hwnd)
}

func (w *windowsWebviewWindow) reload() {
	w.execJS("window.location.reload();")
}

func (w *windowsWebviewWindow) forceReload() {
	// noop
}

func (w *windowsWebviewWindow) zoomReset() {
	w.setZoom(1.0)
}

func (w *windowsWebviewWindow) zoomIn() {
	// Increase the zoom level by 0.05
	currentZoom := w.getZoom()
	if currentZoom == -1 {
		return
	}
	w.setZoom(currentZoom + 0.05)
}

func (w *windowsWebviewWindow) zoomOut() {
	// Decrease the zoom level by 0.05
	currentZoom := w.getZoom()
	if currentZoom == -1 {
		return
	}
	if currentZoom > 1.05 {
		// Decrease the zoom level by 0.05
		w.setZoom(currentZoom - 0.05)
	} else {
		// Set the zoom level to 1.0
		w.setZoom(1.0)
	}
}

func (w *windowsWebviewWindow) getZoom() float64 {
	controller := w.chromium.GetController()
	if controller == nil {
		return -1
	}
	factor, err := controller.GetZoomFactor()
	if err != nil {
		return -1
	}
	return factor
}

func (w *windowsWebviewWindow) setZoom(zoom float64) {
	zoom, ok := zoomFactor(zoom, w.parent.options.Frameless)
	if !ok {
		return
	}
	w.chromium.PutZoomFactor(zoom)
}

func (w *windowsWebviewWindow) close() {
	// Send WM_CLOSE message to trigger the same flow as clicking the X button
	w32.SendMessage(w.hwnd, w32.WM_CLOSE, 0, 0)
}

func (w *windowsWebviewWindow) zoom() {
	// Noop
}

func (w *windowsWebviewWindow) setHTML(html string) {
	// Render the given HTML in the webview window
	w.execJS(fmt.Sprintf("document.documentElement.innerHTML = %q;", html))
}

// on is used to indicate that a particular event should be listened for
func (w *windowsWebviewWindow) on(_ uint) {
	// We don't need to worry about this in Windows as we do not need
	// to optimise cgo calls
}

func (w *windowsWebviewWindow) minimise() {
	w32.ShowWindow(w.hwnd, w32.SW_MINIMIZE)
}

func (w *windowsWebviewWindow) unminimise() {
	w.restore()
}

func (w *windowsWebviewWindow) maximise() {
	w32.ShowWindow(w.hwnd, w32.SW_MAXIMIZE)
	if w.chromium.GetController() != nil {
		w.chromium.Focus()
	}
}

func (w *windowsWebviewWindow) unmaximise() {
	w.restore()
	w.parent.emit(events.Windows.WindowUnMaximise)
}

func (w *windowsWebviewWindow) restore() {
	w32.ShowWindow(w.hwnd, w32.SW_RESTORE)
	if w.chromium.GetController() != nil {
		w.chromium.Focus()
	}
	w.enforceMinSizeConstraints()
}

func (w *windowsWebviewWindow) enforceMinSizeConstraints() {
	options := w.parent.options
	if options.MinWidth <= 0 && options.MinHeight <= 0 {
		return
	}
	b := w.bounds()
	changed := false
	if options.MinWidth > 0 && b.Width < options.MinWidth {
		b.Width = options.MinWidth
		changed = true
	}
	if options.MinHeight > 0 && b.Height < options.MinHeight {
		b.Height = options.MinHeight
		changed = true
	}
	if changed {
		w.setBounds(b)
	}
}

func (w *windowsWebviewWindow) fullscreen() {
	if w.isFullscreen() {
		return
	}
	if w.framelessWithDecorations() {
		err := w.extendFrameIntoClientArea(false)
		if err != nil {
			globalApplication.handleFatalError(err)
		}
	}
	w.disableSizeConstraints()
	w.previousWindowStyle = uint32(w32.GetWindowLongPtr(w.hwnd, w32.GWL_STYLE))
	w.previousWindowExStyle = uint32(w32.GetWindowLong(w.hwnd, w32.GWL_EXSTYLE))
	monitor := w32.MonitorFromWindow(w.hwnd, w32.MONITOR_DEFAULTTOPRIMARY)
	var monitorInfo w32.MONITORINFO
	monitorInfo.CbSize = uint32(unsafe.Sizeof(monitorInfo))
	if !w32.GetMonitorInfo(monitor, &monitorInfo) {
		return
	}
	if !w32.GetWindowPlacement(w.hwnd, &w.previousWindowPlacement) {
		return
	}
	// According to https://devblogs.microsoft.com/oldnewthing/20050505-04/?p=35703 one should use w32.WS_POPUP | w32.WS_VISIBLE
	w32.SetWindowLong(
		w.hwnd,
		w32.GWL_STYLE,
		w.previousWindowStyle & ^uint32(w32.WS_OVERLAPPEDWINDOW) | (w32.WS_POPUP|w32.WS_VISIBLE),
	)
	w32.SetWindowLong(
		w.hwnd,
		w32.GWL_EXSTYLE,
		w.previousWindowExStyle & ^uint32(w32.WS_EX_DLGMODALFRAME|w32.WS_EX_TRANSPARENT),
	)
	w.isCurrentlyFullscreen = true
	w32.SetWindowPos(w.hwnd, w32.HWND_TOP,
		int(monitorInfo.RcMonitor.Left),
		int(monitorInfo.RcMonitor.Top),
		int(monitorInfo.RcMonitor.Right-monitorInfo.RcMonitor.Left),
		int(monitorInfo.RcMonitor.Bottom-monitorInfo.RcMonitor.Top),
		w32.SWP_NOOWNERZORDER|w32.SWP_FRAMECHANGED)

	// Hide the menubar in fullscreen mode
	w32.SetMenu(w.hwnd, 0)

	if w.chromium.GetController() != nil {
		w.chromium.Focus()
	}
	w.parent.emit(events.Windows.WindowFullscreen)
}

func (w *windowsWebviewWindow) unfullscreen() {
	if !w.isFullscreen() {
		return
	}
	if w.framelessWithDecorations() {
		err := w.extendFrameIntoClientArea(true)
		if err != nil {
			globalApplication.handleFatalError(err)
		}
	}
	w32.SetWindowLong(w.hwnd, w32.GWL_STYLE, w.previousWindowStyle)
	w32.SetWindowLong(w.hwnd, w32.GWL_EXSTYLE, w.previousWindowExStyle)
	w32.SetWindowPlacement(w.hwnd, &w.previousWindowPlacement)
	w.isCurrentlyFullscreen = false

	// Restore the menubar when exiting fullscreen
	if w.menu != nil {
		w32.SetMenu(w.hwnd, w.menu.menu)
	}

	w32.SetWindowPos(w.hwnd, 0, 0, 0, 0, 0,
		w32.SWP_NOMOVE|w32.SWP_NOSIZE|w32.SWP_NOZORDER|w32.SWP_NOOWNERZORDER|w32.SWP_FRAMECHANGED)
	w.enableSizeConstraints()
	w.parent.emit(events.Windows.WindowUnFullscreen)
}

func (w *windowsWebviewWindow) isMinimised() bool {
	style := uint32(w32.GetWindowLong(w.hwnd, w32.GWL_STYLE))
	return style&w32.WS_MINIMIZE != 0
}

func (w *windowsWebviewWindow) isMaximised() bool {
	style := uint32(w32.GetWindowLong(w.hwnd, w32.GWL_STYLE))
	return style&w32.WS_MAXIMIZE != 0
}

func (w *windowsWebviewWindow) isFocused() bool {
	// Returns true if the window is currently focused
	return w32.GetForegroundWindow() == w.hwnd
}

func (w *windowsWebviewWindow) isFullscreen() bool {
	// TODO: Actually calculate this based on size of window against screen size
	// => stffabi: This flag is essential since it indicates that we are in fullscreen mode even before the native properties
	//             reflect this, e.g. when needing to know if we are in fullscreen during a wndproc message.
	//             That's also why this flag is set before SetWindowPos in v2 in fullscreen/unfullscreen.
	return w.isCurrentlyFullscreen
}

func (w *windowsWebviewWindow) isNormal() bool {
	return !w.isMinimised() && !w.isMaximised() && !w.isFullscreen()
}

func (w *windowsWebviewWindow) isVisible() bool {
	style := uint32(w32.GetWindowLong(w.hwnd, w32.GWL_STYLE))
	return style&w32.WS_VISIBLE != 0
}

func (w *windowsWebviewWindow) focus() {
	w32.SetForegroundWindow(w.hwnd)

	if w.isDisabled() {
		return
	}
	if w.isMinimised() {
		w.unminimise()
	}

	// Guard against calling Focus when the WebView2 controller is not yet
	// initialized or has already been torn down (e.g. during dev hot-reload).
	// go-webview2's Focus() calls os.Exit(1) on any MoveFocus error, so we
	// must not call it when the controller is in a nil/invalid state.
	if w.chromium.GetController() == nil {
		return
	}

	w.focusingChromium = true
	w.chromium.Focus()
	w.focusingChromium = false
}

// wmDeferredWebviewFocus is posted to the host window so webview focus is
// restored after the window activation sequence has finished, instead of
// synchronously inside WM_ACTIVATE/WM_SETFOCUS handling. Calling
// MoveFocus(PROGRAMMATIC) while Windows is still activating the window leaves
// the webview runtime's IME/TSF input state broken: the IME composition and
// candidate windows lose caret anchoring and appear at the screen origin.
const wmDeferredWebviewFocus = w32.WM_APP + 0x101

// deferRestoreWebviewFocus posts wmDeferredWebviewFocus. When restoreHostFocus
// is true the deferred handler runs the full window focus path
// (SetForegroundWindow + MoveFocus), otherwise it only moves focus into the
// WebView.
func (w *windowsWebviewWindow) deferRestoreWebviewFocus(restoreHostFocus bool) {
	wparam := uintptr(0)
	if restoreHostFocus {
		wparam = 1
	}
	w32.PostMessage(w.hwnd, wmDeferredWebviewFocus, wparam, 0)
}

// restoreWebviewFocus moves focus back into the WebView when the window is
// activated (Alt+Tab, taskbar, title bar click). Windows restores focus to the
// WebView's child HWND on activation without the host receiving WM_SETFOCUS,
// so the WebView controller is never told and the page stays unfocused.
func (w *windowsWebviewWindow) restoreWebviewFocus() {
	if !w.focusHandoff.shouldRestoreWebview() || w.isDisabled() || w.isMinimised() {
		return
	}
	if w.chromium == nil || w.chromium.GetController() == nil {
		return
	}
	w.focusingChromium = true
	w.chromium.Focus()
	w.focusingChromium = false
}

// moveFocusRequested handles the user tabbing out of the WebView. WebView2
// would otherwise wrap focus inside the page, trapping the keyboard there
// (#3783). Focus is handed to the native window; the next Tab re-enters.
func (w *windowsWebviewWindow) moveFocusRequested(reason edge.COREWEBVIEW2_MOVE_FOCUS_REASON) bool {
	next := reason == edge.COREWEBVIEW2_MOVE_FOCUS_REASON_NEXT
	previous := reason == edge.COREWEBVIEW2_MOVE_FOCUS_REASON_PREVIOUS
	if !w.focusHandoff.tabOut(next, previous) {
		return false
	}
	w32.SetFocus(w.hwnd)
	return true
}

// printStyle takes a windows style and prints it in a human-readable format
// This is for debugging window style issues
func (w *windowsWebviewWindow) printStyle() {
	style := uint32(w32.GetWindowLong(w.hwnd, w32.GWL_STYLE))
	fmt.Printf("Style: ")
	if style&w32.WS_BORDER != 0 {
		fmt.Printf("WS_BORDER ")
	}
	if style&w32.WS_CAPTION != 0 {
		fmt.Printf("WS_CAPTION ")
	}
	if style&w32.WS_CHILD != 0 {
		fmt.Printf("WS_CHILD ")
	}
	if style&w32.WS_CLIPCHILDREN != 0 {
		fmt.Printf("WS_CLIPCHILDREN ")
	}
	if style&w32.WS_CLIPSIBLINGS != 0 {
		fmt.Printf("WS_CLIPSIBLINGS ")
	}
	if style&w32.WS_DISABLED != 0 {
		fmt.Printf("WS_DISABLED ")
	}
	if style&w32.WS_DLGFRAME != 0 {
		fmt.Printf("WS_DLGFRAME ")
	}
	if style&w32.WS_GROUP != 0 {
		fmt.Printf("WS_GROUP ")
	}
	if style&w32.WS_HSCROLL != 0 {
		fmt.Printf("WS_HSCROLL ")
	}
	if style&w32.WS_MAXIMIZE != 0 {
		fmt.Printf("WS_MAXIMIZE ")
	}
	if style&w32.WS_MAXIMIZEBOX != 0 {
		fmt.Printf("WS_MAXIMIZEBOX ")
	}
	if style&w32.WS_MINIMIZE != 0 {
		fmt.Printf("WS_MINIMIZE ")
	}
	if style&w32.WS_MINIMIZEBOX != 0 {
		fmt.Printf("WS_MINIMIZEBOX ")
	}
	if style&w32.WS_OVERLAPPED != 0 {
		fmt.Printf("WS_OVERLAPPED ")
	}
	if style&w32.WS_POPUP != 0 {
		fmt.Printf("WS_POPUP ")
	}
	if style&w32.WS_SYSMENU != 0 {
		fmt.Printf("WS_SYSMENU ")
	}
	if style&w32.WS_TABSTOP != 0 {
		fmt.Printf("WS_TABSTOP ")
	}
	if style&w32.WS_THICKFRAME != 0 {
		fmt.Printf("WS_THICKFRAME ")
	}
	if style&w32.WS_VISIBLE != 0 {
		fmt.Printf("WS_VISIBLE ")
	}
	if style&w32.WS_VSCROLL != 0 {
		fmt.Printf("WS_VSCROLL ")
	}
	fmt.Printf("\n")

	// Do the same for the extended style
	extendedStyle := uint32(w32.GetWindowLong(w.hwnd, w32.GWL_EXSTYLE))
	fmt.Printf("Extended Style: ")
	if extendedStyle&w32.WS_EX_ACCEPTFILES != 0 {
		fmt.Printf("WS_EX_ACCEPTFILES ")
	}
	if extendedStyle&w32.WS_EX_APPWINDOW != 0 {
		fmt.Printf("WS_EX_APPWINDOW ")
	}
	if extendedStyle&w32.WS_EX_CLIENTEDGE != 0 {
		fmt.Printf("WS_EX_CLIENTEDGE ")
	}
	if extendedStyle&w32.WS_EX_COMPOSITED != 0 {
		fmt.Printf("WS_EX_COMPOSITED ")
	}
	if extendedStyle&w32.WS_EX_CONTEXTHELP != 0 {
		fmt.Printf("WS_EX_CONTEXTHELP ")
	}
	if extendedStyle&w32.WS_EX_CONTROLPARENT != 0 {
		fmt.Printf("WS_EX_CONTROLPARENT ")
	}
	if extendedStyle&w32.WS_EX_DLGMODALFRAME != 0 {
		fmt.Printf("WS_EX_DLGMODALFRAME ")
	}
	if extendedStyle&w32.WS_EX_LAYERED != 0 {
		fmt.Printf("WS_EX_LAYERED ")
	}
	if extendedStyle&w32.WS_EX_LAYOUTRTL != 0 {
		fmt.Printf("WS_EX_LAYOUTRTL ")
	}
	if extendedStyle&w32.WS_EX_LEFT != 0 {
		fmt.Printf("WS_EX_LEFT ")
	}
	if extendedStyle&w32.WS_EX_LEFTSCROLLBAR != 0 {
		fmt.Printf("WS_EX_LEFTSCROLLBAR ")
	}
	if extendedStyle&w32.WS_EX_LTRREADING != 0 {
		fmt.Printf("WS_EX_LTRREADING ")
	}
	if extendedStyle&w32.WS_EX_MDICHILD != 0 {
		fmt.Printf("WS_EX_MDICHILD ")
	}
	if extendedStyle&w32.WS_EX_NOACTIVATE != 0 {
		fmt.Printf("WS_EX_NOACTIVATE ")
	}
	if extendedStyle&w32.WS_EX_NOINHERITLAYOUT != 0 {
		fmt.Printf("WS_EX_NOINHERITLAYOUT ")
	}
	if extendedStyle&w32.WS_EX_NOPARENTNOTIFY != 0 {
		fmt.Printf("WS_EX_NOPARENTNOTIFY ")
	}
	if extendedStyle&w32.WS_EX_NOREDIRECTIONBITMAP != 0 {
		fmt.Printf("WS_EX_NOREDIRECTIONBITMAP ")
	}
	if extendedStyle&w32.WS_EX_OVERLAPPEDWINDOW != 0 {
		fmt.Printf("WS_EX_OVERLAPPEDWINDOW ")
	}
	if extendedStyle&w32.WS_EX_PALETTEWINDOW != 0 {
		fmt.Printf("WS_EX_PALETTEWINDOW ")
	}
	if extendedStyle&w32.WS_EX_RIGHT != 0 {
		fmt.Printf("WS_EX_RIGHT ")
	}
	if extendedStyle&w32.WS_EX_RIGHTSCROLLBAR != 0 {
		fmt.Printf("WS_EX_RIGHTSCROLLBAR ")
	}
	if extendedStyle&w32.WS_EX_RTLREADING != 0 {
		fmt.Printf("WS_EX_RTLREADING ")
	}
	if extendedStyle&w32.WS_EX_STATICEDGE != 0 {
		fmt.Printf("WS_EX_STATICEDGE ")
	}
	if extendedStyle&w32.WS_EX_TOOLWINDOW != 0 {
		fmt.Printf("WS_EX_TOOLWINDOW ")
	}
	if extendedStyle&w32.WS_EX_TOPMOST != 0 {
		fmt.Printf("WS_EX_TOPMOST ")
	}
	if extendedStyle&w32.WS_EX_TRANSPARENT != 0 {
		fmt.Printf("WS_EX_TRANSPARENT ")
	}
	if extendedStyle&w32.WS_EX_WINDOWEDGE != 0 {
		fmt.Printf("WS_EX_WINDOWEDGE ")
	}
	fmt.Printf("\n")

}

func (w *windowsWebviewWindow) show() {
	// Always show the window container immediately (decouple from WebView state)
	// This fixes issue #2861 where efficiency mode prevents window visibility
	command := w32.SW_SHOW
	if w.parent.options.ShowInactive {
		command = w32.SW_SHOWNOACTIVATE
	}
	w32.ShowWindow(w.hwnd, command)
	if w.parent.options.ShowInactive {
		w32.SetWindowPos(w.hwnd, w32.HWND_BOTTOM, 0, 0, 0, 0, w32.SWP_NOMOVE|w32.SWP_NOSIZE|w32.SWP_NOACTIVATE)
	} else if w.parent.options.NativeContent != nil && !w.windowShown {
		// Showing does not take the foreground from what started a slow first frame. This
		// succeeds where the process has the right to it, and does nothing where it has not.
		w32.SetForegroundWindow(w.hwnd)
	}
	w.windowShown = true
	w.showRequested = true
	w.updateContentProtection()
	if w.parent.options.NativeContent != nil {
		return
	}

	// Show WebView if navigation has completed
	if w.webviewNavigationCompleted {
		w.chromium.Show()
		// Cancel timeout since we can show immediately
		if w.visibilityTimeout != nil {
			w.visibilityTimeout.Stop()
			w.visibilityTimeout = nil
		}
	} else {
		// Start timeout to show WebView if navigation is delayed (fallback for efficiency mode)
		if w.visibilityTimeout == nil {
			w.visibilityTimeout = time.AfterFunc(3*time.Second, func() {
				// Show WebView even if navigation hasn't completed
				// This prevents permanent invisibility in efficiency mode
				if !w.webviewNavigationCompleted && w.chromium != nil {
					w.chromium.Show()
				}
				w.visibilityTimeout = nil
			})
		}
	}
}

func (w *windowsWebviewWindow) hide() {
	w32.ShowWindow(w.hwnd, w32.SW_HIDE)
	w.windowShown = false
	w.showRequested = false

	// Symmetric with show()'s chromium.Show(): under UseVisualHosting a bare
	// SW_HIDE leaves the DirectComposition input surface hit-testing where the
	// window was (a desktop right-click "dead zone"). Restore is always
	// programmatic via Show() -> show() -> chromium.Show().
	// The controller can still be nil while WebView2 creation is in flight
	// (a background-goroutine Hide() is dispatched inside Embed's nested
	// message pump), so guard like the other controller call sites do.
	if w.chromium != nil && w.chromium.GetController() != nil {
		_ = w.chromium.Hide()
	}

	// Cancel any pending visibility timeout
	if w.visibilityTimeout != nil {
		w.visibilityTimeout.Stop()
		w.visibilityTimeout = nil
	}
}

// Get the screen for the current window
func (w *windowsWebviewWindow) getScreen() (*Screen, error) {
	return getScreenForWindow(w)
}

func (w *windowsWebviewWindow) setFrameless(b bool) {
	if w.isFullscreen() {
		// Avoid disrupting fullscreen (WS_POPUP) styling; frame trimming will be handled on exit.
		return
	}
	// Keep the full overlapped-window style in both states and let the
	// WM_NCCALCSIZE handler — keyed on options.Frameless, which the caller
	// has already updated — trim the frame, exactly like Frameless: true at
	// window creation. The previous implementation switched frameless
	// windows to a bare WS_POPUP style, which silently loses the styles DWM
	// animations are keyed on: minimise/restore/maximise transitions, Aero
	// snap and the resize borders all stopped working after
	// SetFrameless(true), unlike creation-time frameless windows (#5541).
	//
	// Preserve the live state/button bits rather than overwriting GWL_STYLE
	// wholesale: a blanket WS_VISIBLE|WS_OVERLAPPEDWINDOW would clear the
	// WS_MAXIMIZE/WS_MINIMIZE state bits and re-enable the minimise/maximise/
	// close buttons even when they were disabled via options or the runtime
	// setMinimiseButtonState/setMaximiseButtonState/setCloseButtonState calls.
	const preserve = w32.WS_VISIBLE | w32.WS_DISABLED | w32.WS_MAXIMIZE | w32.WS_MINIMIZE |
		w32.WS_MINIMIZEBOX | w32.WS_MAXIMIZEBOX | w32.WS_SYSMENU | w32.WS_THICKFRAME
	current := uint(w32.GetWindowLongPtr(w.hwnd, w32.GWL_STYLE))
	style := (uint(w32.WS_OVERLAPPEDWINDOW) &^ preserve) | (current & preserve)
	w32.SetWindowLongPtr(w.hwnd, w32.GWL_STYLE, uintptr(style))
	// Inform the application of the frame change to trigger WM_NCCALCSIZE.
	w32.SetWindowPos(
		w.hwnd,
		0,
		0,
		0,
		0,
		0,
		w32.SWP_NOMOVE|w32.SWP_NOSIZE|w32.SWP_NOZORDER|w32.SWP_FRAMECHANGED,
	)
}

func newWindowImpl(parent *WebviewWindow) *windowsWebviewWindow {
	result := &windowsWebviewWindow{
		parent: parent,
		// Initialize visibility tracking fields
		showRequested:     false,
		visibilityTimeout: nil,
		windowShown:       false,
	}

	return result
}

func (w *windowsWebviewWindow) openContextMenu(menu *Menu, _ *ContextMenuData) {
	// Destroy previous context menu if it exists to prevent memory leak
	if w.currentlyOpenContextMenu != nil {
		w.currentlyOpenContextMenu.Destroy()
	}
	// Create the menu from current Go-side menu state
	thisMenu := NewPopupMenu(w.hwnd, menu)
	thisMenu.Update()
	w.currentlyOpenContextMenu = thisMenu
	thisMenu.ShowAtCursor()
}

func (w *windowsWebviewWindow) setStyle(b bool, style int) {
	currentStyle := int(w32.GetWindowLongPtr(w.hwnd, w32.GWL_STYLE))
	if currentStyle != 0 {
		if b {
			currentStyle = currentStyle | style
		} else {
			currentStyle = currentStyle &^ style
		}
		w32.SetWindowLongPtr(w.hwnd, w32.GWL_STYLE, uintptr(currentStyle))
	}
}
func (w *windowsWebviewWindow) setExStyle(b bool, style int) {
	currentStyle := int(w32.GetWindowLongPtr(w.hwnd, w32.GWL_EXSTYLE))
	if currentStyle != 0 {
		if b {
			currentStyle = currentStyle | style
		} else {
			currentStyle = currentStyle &^ style
		}
		w32.SetWindowLongPtr(w.hwnd, w32.GWL_EXSTYLE, uintptr(currentStyle))
	}
}

func (w *windowsWebviewWindow) setBackdropType(backdropType BackdropType) {
	if !w32.SupportsBackdropTypes() {
		var accent = w32.ACCENT_POLICY{
			AccentState: w32.ACCENT_ENABLE_BLURBEHIND,
		}
		var data w32.WINDOWCOMPOSITIONATTRIBDATA
		data.Attrib = w32.WCA_ACCENT_POLICY
		data.PvData = w32.PVOID(&accent)
		data.CbData = unsafe.Sizeof(accent)

		w32.SetWindowCompositionAttribute(w.hwnd, &data)
	} else {
		w32.EnableTranslucency(w.hwnd, uint32(backdropType))
	}
}

func (w *windowsWebviewWindow) setIcon(icon w32.HICON) {
	w32.SendMessage(w.hwnd, w32.WM_SETICON, w32.ICON_BIG, icon)
}

func (w *windowsWebviewWindow) disableIcon() {

	// TODO: If frameless, return
	exStyle := w32.GetWindowLong(w.hwnd, w32.GWL_EXSTYLE)
	w32.SetWindowLong(w.hwnd, w32.GWL_EXSTYLE, uint32(exStyle|w32.WS_EX_DLGMODALFRAME))
	w32.SetWindowPos(w.hwnd, 0, 0, 0, 0, 0,
		uint(
			w32.SWP_FRAMECHANGED|
				w32.SWP_NOMOVE|
				w32.SWP_NOSIZE|
				w32.SWP_NOZORDER),
	)
}

// applyDarkMode opts the window into dark mode via the uxtheme
// AllowDarkModeForWindow export. That export is only loaded on Windows builds
// that provide it (>= 17763); on older builds it is nil, so this guards the
// call to avoid a nil-pointer panic on startup.
func (w *windowsWebviewWindow) applyDarkMode() {
	if w32.AllowDarkModeForWindow != nil {
		w32.AllowDarkModeForWindow(w.hwnd, true)
	}
}

func (w *windowsWebviewWindow) processThemeColour(fn func(w32.HWND, uint32), value *uint32) {
	if value == nil {
		return
	}
	fn(w.hwnd, *value)
}

func (w *windowsWebviewWindow) isDisabled() bool {
	style := uint32(w32.GetWindowLong(w.hwnd, w32.GWL_STYLE))
	return style&w32.WS_DISABLED != 0
}

func (w *windowsWebviewWindow) updateTheme(isDarkMode bool) {

	if w32.IsCurrentlyHighContrastMode() {
		return
	}

	if !w32.SupportsThemes() {
		return
	}

	w32.SetTheme(w.hwnd, isDarkMode)
	// Native popup-menu text follows Windows' process-level colour policy, not
	// the per-window DWM theme. Do not paint a dark menu background when that
	// policy is light, otherwise Windows draws dark text on dark backgrounds.
	menuIsDarkMode := useDarkNativeWindowsMenu(isDarkMode, w32.ShouldAppsUseDarkMode)

	// Clear any existing theme first
	if w.menubarTheme != nil && !menuIsDarkMode {
		// Reset menu to default Windows theme when switching to light mode
		w.menubarTheme = nil
		if w.menu != nil {
			// Clear the menu background by setting it to default
			var mi w32.MENUINFO
			mi.CbSize = uint32(unsafe.Sizeof(mi))
			mi.FMask = w32.MIIM_BACKGROUND | w32.MIIM_APPLYTOSUBMENUS
			mi.HbrBack = 0 // NULL brush resets to default
			w32.SetMenuInfo(w.menu.menu, &mi)
		}
	}

	// Custom theme processing
	customTheme := w.parent.options.Windows.CustomTheme
	// Custom theme
	if w32.SupportsCustomThemes() {
		var userTheme *MenuBarTheme
		if menuIsDarkMode {
			userTheme = customTheme.DarkModeMenuBar
		} else {
			userTheme = customTheme.LightModeMenuBar
		}

		if userTheme != nil {
			modeStr := "light"
			if menuIsDarkMode {
				modeStr = "dark"
			}
			globalApplication.debug("Setting custom "+modeStr+" menubar theme", "window", w.parent.id)
			w.menubarTheme = &w32.MenuBarTheme{
				TitleBarBackground:     userTheme.Default.Background,
				TitleBarText:           userTheme.Default.Text,
				MenuBarBackground:      userTheme.Default.Background, // Use default background for menubar
				MenuHoverBackground:    userTheme.Hover.Background,
				MenuHoverText:          userTheme.Hover.Text,
				MenuSelectedBackground: userTheme.Selected.Background,
				MenuSelectedText:       userTheme.Selected.Text,
			}
			w.menubarTheme.Init()

			// If menu is already set, update it
			if w.menu != nil {
				w.menubarTheme.SetMenuBackground(w.menu.menu)
				w32.DrawMenuBar(w.hwnd)
				w32.InvalidateRect(w.hwnd, nil, true)
			}
		} else if userTheme == nil && menuIsDarkMode {
			// Use default dark theme if no custom theme provided
			globalApplication.debug("Setting default dark menubar theme", "window", w.parent.id)
			w.menubarTheme = &w32.MenuBarTheme{
				TitleBarBackground:     w32.RGBptr(45, 45, 45),    // Dark titlebar
				TitleBarText:           w32.RGBptr(222, 222, 222), // Slightly muted white
				MenuBarBackground:      w32.RGBptr(33, 33, 33),    // Standard dark mode (#212121)
				MenuHoverBackground:    w32.RGBptr(48, 48, 48),    // Slightly lighter for hover (#303030)
				MenuHoverText:          w32.RGBptr(222, 222, 222), // Slightly muted white
				MenuSelectedBackground: w32.RGBptr(48, 48, 48),    // Same as hover
				MenuSelectedText:       w32.RGBptr(222, 222, 222), // Slightly muted white
			}
			w.menubarTheme.Init()

			// If menu is already set, update it
			if w.menu != nil {
				w.menubarTheme.SetMenuBackground(w.menu.menu)
				w32.DrawMenuBar(w.hwnd)
				w32.InvalidateRect(w.hwnd, nil, true)
			}
		} else if userTheme == nil && !menuIsDarkMode && w.menu != nil {
			// No custom theme for light mode - ensure menu is reset to default
			globalApplication.debug("Resetting menu to default light theme", "window", w.parent.id)
			var mi w32.MENUINFO
			mi.CbSize = uint32(unsafe.Sizeof(mi))
			mi.FMask = w32.MIIM_BACKGROUND | w32.MIIM_APPLYTOSUBMENUS
			mi.HbrBack = 0 // NULL brush resets to default
			w32.SetMenuInfo(w.menu.menu, &mi)
			w32.DrawMenuBar(w.hwnd)
			w32.InvalidateRect(w.hwnd, nil, true)
		}
		// Define a map for theme selection
		themeMap := map[bool]map[bool]*WindowTheme{
			true: { // Window is active
				true:  customTheme.DarkModeActive,  // Dark mode
				false: customTheme.LightModeActive, // Light mode
			},
			false: { // Window is inactive
				true:  customTheme.DarkModeInactive,  // Dark mode
				false: customTheme.LightModeInactive, // Light mode
			},
		}

		// Select the appropriate theme
		theme := themeMap[w.isActive()][isDarkMode]

		// Apply theme colors
		if theme != nil {
			w.processThemeColour(w32.SetTitleBarColour, theme.TitleBarColour)
			w.processThemeColour(w32.SetTitleTextColour, theme.TitleTextColour)
			w.processThemeColour(w32.SetBorderColour, theme.BorderColour)
		}
	}
}

func (w *windowsWebviewWindow) isActive() bool {
	return w32.GetForegroundWindow() == w.hwnd
}

func (w *windowsWebviewWindow) WndProc(msg uint32, wparam, lparam uintptr) uintptr {

	// Use the original implementation that works perfectly for maximized
	processed, code := w32.MenuBarWndProc(w.hwnd, msg, wparam, lparam, w.menubarTheme)
	if processed {
		return code
	}

	if msg == w32.WM_NCHITTEST && w.isCurrentlyFullscreen {
		return w32.HTCLIENT
	}

	if w.parent.options.Windows.WebView2CompositionHosting && w.chromium != nil && w.chromium.CompositionControllerReady() {
		if result, handled := w.routeNonClientInput(msg, wparam, lparam); handled {
			return result
		}

		if w.routeCompositionMouseInput(msg, wparam, lparam) {
			return 0
		}
	}

	switch msg {
	case w32.WM_ACTIVATE:
		if int(wparam&0xffff) == w32.WA_INACTIVE {
			// Re-activating the window should return focus to the WebView.
			w.focusHandoff.reset()
			w.parent.emit(events.Windows.WindowInactive)
		}
		if int(wparam&0xffff) == w32.WA_ACTIVE {
			getNativeApplication().currentWindowID = w.parent.id
			w.deferRestoreWebviewFocus(false)
			w.parent.emit(events.Windows.WindowActive)
		}
		if int(wparam&0xffff) == w32.WA_CLICKACTIVE {
			getNativeApplication().currentWindowID = w.parent.id
			w.deferRestoreWebviewFocus(false)
			w.parent.emit(events.Windows.WindowClickActive)
		}
		// If we want to have a frameless window but with the default frame decorations, extend the DWM client area.
		// This Option is not affected by returning 0 in WM_NCCALCSIZE.
		// As a result we have hidden the titlebar but still have the default window frame styling.
		// See: https://docs.microsoft.com/en-us/windows/win32/api/dwmapi/nf-dwmapi-dwmextendframeintoclientarea#remarks
		if w.framelessWithDecorations() {
			err := w.extendFrameIntoClientArea(true)
			if err != nil {
				globalApplication.handleFatalError(err)
			}
		}
	case w32.WM_CLOSE:

		if atomic.LoadUint32(&w.parent.unconditionallyClose) == 0 {
			// We were called by `Close()` or pressing the close button on the window
			w.parent.emit(events.Windows.WindowClosing)
			return 0
		}

		defer func() {
			// Re-enable parent window if this was a modal window
			if w.parentHWND != 0 {
				w32.EnableWindow(w.parentHWND, true)
				w.parentHWND = 0
			}

			windowsApp := globalApplication.impl.(*windowsApp)
			windowsApp.unregisterWindow(w)

		}()

		// Now do the actual close
		w.requestCancellation.close()
		w.chromium.ShuttingDown()
		return w32.DefWindowProc(w.hwnd, w32.WM_CLOSE, 0, 0)
	case w32.WM_SETCURSOR:
		if w.compositionCursor != 0 && w32.LOWORD(uint32(lparam)) == w32.HTCLIENT {
			w32.SetCursor(w.compositionCursor)
			return 1
		}
	case w32.WM_KILLFOCUS:
		// The host no longer owns focus, including when the user clicks the page.
		w.focusHandoff.reset()
		if w.focusingChromium {
			return 0
		}
		w.parent.emit(events.Windows.WindowKillFocus)
	case w32.WM_ENTERSIZEMOVE:
		// This is needed to close open dropdowns when moving the window https://github.com/MicrosoftEdge/WebView2Feedback/issues/2290
		w32.SetFocus(w.hwnd)
		if int(w32.GetKeyState(w32.VK_LBUTTON))&(0x8000) != 0 {
			// Left mouse button is down - window is being moved
			w.parent.emit(events.Windows.WindowStartMove)
		} else {
			// Window is being resized
			w.parent.emit(events.Windows.WindowStartResize)
		}
	case w32.WM_EXITSIZEMOVE:
		if int(w32.GetKeyState(w32.VK_LBUTTON))&0x8000 != 0 {
			w.parent.emit(events.Windows.WindowEndMove)
		} else {
			w.parent.emit(events.Windows.WindowEndResize)
		}
	case w32.WM_SETFOCUS:
		if w.focusHandoff.shouldRestoreWebview() {
			w.deferRestoreWebviewFocus(true)
		}
		w.parent.emit(events.Windows.WindowSetFocus)
	case wmDeferredWebviewFocus:
		// Posted from WM_ACTIVATE/WM_SETFOCUS so MoveFocus happens after the
		// activation sequence has completed. Only restore focus if this window
		// (or one of its child windows, e.g. the webview's own HWND) still owns
		// keyboard focus. GetFocus returns 0 when the focus window belongs to
		// another thread's message queue; a nonzero result from another window
		// of ours means focus moved on before this message was processed. Also
		// recheck the Tab hand-off, which may have changed while the message
		// was queued.
		if focusWnd := w32.GetFocus(); focusWnd != 0 && w32.GetAncestor(focusWnd, w32.GA_ROOT) == w.hwnd && w.focusHandoff.shouldRestoreWebview() {
			if wparam == 1 {
				w.focus()
			} else {
				w.restoreWebviewFocus()
			}
		}
	case w32.WM_MOVE, w32.WM_MOVING:
		_ = w.chromium.NotifyParentWindowPositionChanged()
		w.moveDebouncer(func() {
			w.parent.emit(events.Windows.WindowDidMove)
		})
	case w32.WM_SHOWWINDOW:
		if wparam == 1 {
			w.parent.emit(events.Windows.WindowShow)
			w.updateContentProtection()
		} else {
			w.parent.emit(events.Windows.WindowHide)
		}
	case w32.WM_WINDOWPOSCHANGED:
		windowPos := (*w32.WINDOWPOS)(unsafe.Pointer(lparam))
		if windowPos.Flags&w32.SWP_NOZORDER == 0 {
			w.parent.emit(events.Windows.WindowZOrderChanged)
		}
	case w32.WM_PAINT:
		w.parent.emit(events.Windows.WindowPaint)
	case w32.WM_ERASEBKGND:
		w.parent.emit(events.Windows.WindowBackgroundErase)
		// Paint the background with the configured colour so that areas not yet
		// covered by WebView2 during a resize show the correct colour instead of white.
		if w.parent.options.BackgroundType == BackgroundTypeSolid {
			col := w.parent.options.BackgroundColour
			hdc := w32.HDC(wparam)
			// GetClientRect can legitimately return nil for a window in a
			// transient state (minimise/restore transitions are especially
			// prone to triggering it). FillRect with a nil rect crashes, so it
			// must be checked before painting.
			if rc := w32.GetClientRect(w.hwnd); rc != nil {
				colorRef := w32.COLORREF(uint32(col.Red) | uint32(col.Green)<<8 | uint32(col.Blue)<<16)
				hbrush := w32.CreateSolidBrush(colorRef)
				w32.FillRect(hdc, rc, hbrush)
				w32.DeleteObject(w32.HGDIOBJ(hbrush))
			}
		}
		return 1
	// WM_UAHDRAWMENUITEM is handled by MenuBarWndProc at the top of this function
	// Check for keypress
	case w32.WM_SYSCOMMAND:
		switch wparam {
		case w32.SC_KEYMENU:
			if lparam == 0 {
				// F10 or plain Alt key
				if w.processKeyBinding(w32.VK_F10) {
					return 0
				}
			} else {
				// Alt + key combination
				// The character code is in the low word of lparam
				char := byte(lparam & 0xFF)
				// Convert ASCII to virtual key code if needed
				vkey := w32.VkKeyScan(uint16(char))
				if w.processKeyBinding(uint(vkey)) {
					return 0
				}
			}
		}
	case w32.WM_SYSKEYDOWN:
		globalApplication.debug("w32.WM_SYSKEYDOWN", "wparam", uint(wparam))
		w.parent.emit(events.Windows.WindowKeyDown)
		if w.processKeyBinding(uint(wparam)) {
			return 0
		}
	case w32.WM_SYSKEYUP:
		w.parent.emit(events.Windows.WindowKeyUp)
	case w32.WM_KEYDOWN:
		if wparam == w32.VK_TAB && w.chromium != nil && w.chromium.IsReady() {
			// Focus is on the host window after tabbing out of the WebView;
			// Tab / Shift+Tab re-enters it at the first / last element.
			// Plain Tab re-entry takes precedence over user-defined Tab bindings;
			// Ctrl+Tab remains available to shortcuts.
			shift := int(w32.GetKeyState(w32.VK_SHIFT))&0x8000 != 0
			ctrl := int(w32.GetKeyState(w32.VK_CONTROL))&0x8000 != 0
			if previous, ok := w.focusHandoff.tabIn(shift, ctrl); ok {
				var reason edge.COREWEBVIEW2_MOVE_FOCUS_REASON = edge.COREWEBVIEW2_MOVE_FOCUS_REASON_NEXT
				if previous {
					reason = edge.COREWEBVIEW2_MOVE_FOCUS_REASON_PREVIOUS
				}
				w.focusingChromium = true
				w.chromium.MoveFocus(reason)
				w.focusingChromium = false
				return 0
			}
		}
		w.parent.emit(events.Windows.WindowKeyDown)
		w.processKeyBinding(uint(wparam))
	case w32.WM_KEYUP:
		w.parent.emit(events.Windows.WindowKeyUp)
	case w32.WM_SIZE:
		switch wparam {
		case w32.SIZE_MAXIMIZED:
			if w.isMinimizing {
				// A maximised window leaving the minimised state arrives
				// here (not at SIZE_RESTORED), and needs the same DPI
				// resync as the restore path below (#5544).
				w.resyncWebviewDPIAfterUnminimiseIfDPIChanged()
				// Undo the SIZE_MINIMIZED chromium.Hide() so the
				// (visual-hosted) window does not restore blank. Skip it for
				// logically hidden windows (Hide() called while minimised):
				// re-showing their controller would resurrect the invisible
				// input surface ("dead zone") that hiding it avoids.
				if (w.windowShown || w.showRequested) && w.webviewNavigationCompleted &&
					w.chromium != nil && w.chromium.GetController() != nil {
					_ = w.chromium.Show()
				}
				w.parent.emit(events.Windows.WindowUnMinimise)
			}
			w.isMinimizing = false
			w.parent.emit(events.Windows.WindowMaximise)
			if w.menu != nil && w.menubarTheme != nil {
				w32.RedrawWindow(w.hwnd, nil, 0, w32.RDW_FRAME|w32.RDW_INVALIDATE)
			}
		case w32.SIZE_RESTORED:
			restoredFromMaximised := w.lastSizeWParam == w32.SIZE_MAXIMIZED
			if restoredFromMaximised {
				// Native caption drag from a maximised frameless window bypasses UnMaximise(),
				// so we need to restore the saved constraints here before the next resize.
				w.parent.restoreSavedSizeConstraintOptions()
			}
			if w.isMinimizing {
				// While minimised the window is repositioned off the monitor it
				// will restore to (Windows parks it off-screen / at the primary
				// monitor's corner), which on mixed-DPI systems can re-associate
				// it with another monitor's DPI. Nothing corrects WebView2's
				// rasterization scale on restore, so window.devicePixelRatio
				// keeps the wrong monitor's value until a manual resize (#5544).
				w.resyncWebviewDPIAfterUnminimiseIfDPIChanged()
				// Undo the SIZE_MINIMIZED chromium.Hide() so the
				// (visual-hosted) window does not restore blank. Skip it for
				// logically hidden windows (Hide() called while minimised):
				// re-showing their controller would resurrect the invisible
				// input surface ("dead zone") that hiding it avoids.
				if (w.windowShown || w.showRequested) && w.webviewNavigationCompleted &&
					w.chromium != nil && w.chromium.GetController() != nil {
					_ = w.chromium.Show()
				}
				w.parent.emit(events.Windows.WindowUnMinimise)
			}
			w.isMinimizing = false
			w.parent.emit(events.Windows.WindowRestore)
			// Repaint the dark menubar only when leaving a maximized/snapped state.
			// SIZE_RESTORED fires on every WM_SIZE during live drag-resize; gating on the
			// previous state avoids per-frame invalidations and the associated flicker.
			// WM_ENTERSIZEMOVE/WM_EXITSIZEMOVE cannot guard this because keyboard snap
			// (Win+Left) bypasses those messages entirely.
			if restoredFromMaximised && w.menu != nil && w.menubarTheme != nil {
				w32.RedrawWindow(w.hwnd, nil, 0, w32.RDW_FRAME|w32.RDW_INVALIDATE)
			}
		case w32.SIZE_MINIMIZED:
			w.isMinimizing = true
			w.parent.emit(events.Windows.WindowMinimise)
			// Under UseVisualHosting (WINDOW_TO_VISUAL) the WebView2 content is a
			// DirectComposition visual whose input surface keeps hit-testing at the
			// window's last on-screen rectangle after a bare SW_MINIMIZE — leaving a
			// desktop right-click "dead zone". Tell the controller to become
			// invisible (also the WebView2-recommended action on minimize); the
			// SIZE_RESTORED/SIZE_MAXIMIZED un-minimize branches re-assert it.
			// The controller can be nil while creation is in flight; guard like
			// the other controller call sites.
			if w.chromium != nil && w.chromium.GetController() != nil {
				_ = w.chromium.Hide()
			}
		}
		w.lastSizeWParam = wparam

		// Keep the last-known DPI current while the window is in a normal
		// (non-minimised) state. The un-minimise transitions above read this to
		// decide whether a WebView2 rasterization resync is actually needed; it
		// must never be sampled while minimised, where the window is repositioned
		// off its restore monitor and GetDpiForWindow can report a different
		// monitor's DPI (#5605, #5544).
		if wparam != w32.SIZE_MINIMIZED {
			if dpi, _ := w.DPI(); dpi != 0 {
				w.lastKnownDPI = dpi
			}
		}

		if !(w.parent.options.Frameless && wparam == w32.SIZE_MINIMIZED) {
			// If the window is frameless and minimizing, suppress the WebView2 resize.
			// Without this, restoring has wrong dimensions during the animation.
			// See https://github.com/MicrosoftEdge/WebView2Feedback/issues/2549
			width := int32(lparam & 0xFFFF)
			height := int32((lparam >> 16) & 0xFFFF)
			bounds := &edge.Rect{Left: 0, Top: 0, Right: width, Bottom: height}
			InvokeSync(func() {
				time.Sleep(1 * time.Nanosecond)
				w.chromium.ResizeWithBounds(bounds)
				w.parent.emit(events.Windows.WindowDidResize)
			})
		}
		return 0

	case w32.WM_GETMINMAXINFO:
		mmi := (*w32.MINMAXINFO)(unsafe.Pointer(lparam))
		hasConstraints := false
		options := w.parent.options
		// Using ScreenManager to get the closest screen and scale according to its DPI is problematic
		// here because in multi-monitor setup, when dragging the window between monitors with the mouse
		// on the side with the higher DPI, the DPI change point is offset beyond the mid point, causing
		// wrong scaling and unwanted resizing when using the monitor DPI. To avoid this issue, we use
		// scaleWithWindowDPI() instead which retrieves the correct DPI with GetDpiForWindow().
		if options.MinWidth > 0 || options.MinHeight > 0 {
			hasConstraints = true

			width, height := w.scaleWithWindowDPI(options.MinWidth, options.MinHeight)
			if width > 0 {
				mmi.PtMinTrackSize.X = int32(width)
			}
			if height > 0 {
				mmi.PtMinTrackSize.Y = int32(height)
			}
		}
		if options.MaxWidth > 0 || options.MaxHeight > 0 {
			hasConstraints = true

			width, height := w.scaleWithWindowDPI(options.MaxWidth, options.MaxHeight)
			if width > 0 {
				mmi.PtMaxTrackSize.X = int32(width)
			}
			if height > 0 {
				mmi.PtMaxTrackSize.Y = int32(height)
			}
		}
		if hasConstraints {
			return 0
		}

	case w32.WM_DPICHANGED:
		// While minimised the window is repositioned off its restore monitor; a
		// DPI change in that state delivers a suggested rect scaled for whatever
		// monitor the parked position maps to. Applying it resizes the
		// window's restore bookkeeping (e.g. a maximised 1920x1080 window
		// restored at 3072x1728 after crossing a 200%→125% boundary while
		// minimised, #5544). Skip the resize; a fresh WM_DPICHANGED with a
		// correct rect arrives if the DPI really differs on restore.
		if !w.ignoreDPIChangeResizing && !w.isMinimizing {
			newWindowRect := (*w32.RECT)(unsafe.Pointer(lparam))
			flags := w32.SWP_NOZORDER | w32.SWP_NOACTIVATE
			// For frameless windows, include SWP_FRAMECHANGED to trigger WM_NCCALCSIZE
			// and recalculate hit-test regions for proper mouse interaction after DPI change.
			// See: https://github.com/wailsapp/wails/issues/4691
			if w.parent.options.Frameless {
				flags |= w32.SWP_FRAMECHANGED
			}
			w32.SetWindowPos(w.hwnd,
				uintptr(0),
				int(newWindowRect.Left),
				int(newWindowRect.Top),
				int(newWindowRect.Right-newWindowRect.Left),
				int(newWindowRect.Bottom-newWindowRect.Top),
				uint(flags))
			// For frameless windows with decorations, re-extend the frame into client area
			// to ensure proper window frame styling after DPI change.
			if w.framelessWithDecorations() {
				if err := w.extendFrameIntoClientArea(true); err != nil {
					globalApplication.handleFatalError(err)
				}
			}
			// Refresh the layered hit-test region after DPI resize, same as setPhysicalBounds.
			if exStyle := w32.GetWindowLong(w.hwnd, w32.GWL_EXSTYLE); exStyle&w32.WS_EX_LAYERED != 0 {
				w32.SetLayeredWindowAttributes(w.hwnd, 0, 255, w32.LWA_ALPHA)
			}
		}
		// When ShouldDetectMonitorScaleChanges is disabled (the webview2
		// module's raw-pixels default), the rasterization scale must follow
		// DPI changes manually — but only while non-minimised. When detection
		// was re-enabled in setupChromium, the resync below is a no-op (Edge
		// owns the scale) and only lastKnownDPI tracking runs.
		// While minimised the window sits off its restore monitor, so
		// GetDpiForWindow can report a different monitor's DPI, which would
		// push a wrong scale onto the controller (one the restore-time DPI gate
		// then won't correct, since DPI == lastKnownDPI) and would make a COM
		// call into a possibly
		// suspended controller (#5605). A genuine DPI difference is instead
		// caught on restore by resyncWebviewDPIAfterUnminimiseIfDPIChanged.
		if !w.isMinimizing {
			if w.resyncWebviewRasterizationScale() {
				// A scale re-put alone does not make WebView2 re-lay out content
				// whose bounds are unchanged — the page keeps reporting sizes
				// computed with the stale scale until the bounds are re-asserted.
				// Dragging across a mixed-DPI boundary (e.g. 150%→100%) hits this:
				// content renders shrunk, then disappears, until restart (#5677).
				// Mirror the un-minimise path (resyncWebviewDPIAfterMinimise, #5544)
				// and re-assert the bounds. Gating on the resync return value keeps
				// this off an unavailable controller (#5605): a true return is proof
				// PutRasterizationScale just succeeded, so the controller is live.
				// chromium.Resize() reads w32.GetClientRect, the real pixel
				// dimensions, not the stale options size.
				w.chromium.Resize()
			}
			// Track the new DPI so the un-minimise comparison stays accurate.
			if dpi, _ := w.DPI(); dpi != 0 {
				w.lastKnownDPI = dpi
			}
		}
		w.parent.emit(events.Windows.WindowDPIChanged)
	}

	if w.parent.options.Windows.WindowMask != nil {
		switch msg {
		case w32.WM_NCHITTEST:
			if w.parent.options.Windows.WindowMaskDraggable {
				return w32.HTCAPTION
			}
			w.parent.emit(events.Windows.WindowNonClientHit)
			return w32.HTCLIENT
		case w32.WM_NCLBUTTONDOWN:
			w.parent.emit(events.Windows.WindowNonClientMouseDown)
		case w32.WM_NCLBUTTONUP:
			w.parent.emit(events.Windows.WindowNonClientMouseUp)
		case w32.WM_NCMOUSEMOVE:
			w.parent.emit(events.Windows.WindowNonClientMouseMove)
		case w32.WM_NCMOUSELEAVE:
			w.parent.emit(events.Windows.WindowNonClientMouseLeave)
		}
	}

	if w.menu != nil || w.currentlyOpenContextMenu != nil {
		switch msg {
		case w32.WM_COMMAND:
			cmdMsgID := int(wparam & 0xffff)
			switch cmdMsgID {
			default:
				var processed bool
				if w.currentlyOpenContextMenu != nil {
					processed = w.currentlyOpenContextMenu.ProcessCommand(cmdMsgID)
					w.currentlyOpenContextMenu = nil

				}
				if !processed && w.menu != nil {
					processed = w.menu.ProcessCommand(cmdMsgID)
				}
			}
		}
	}

	if options := w.parent.options; options.Frameless {
		switch msg {
		case w32.WM_ACTIVATE:
			// If we want to have a frameless window but with the default frame decorations, extend the DWM client area.
			// This Option is not affected by returning 0 in WM_NCCALCSIZE.
			// As a result we have hidden the titlebar but still have the default window frame styling.
			// See: https://docs.microsoft.com/en-us/windows/win32/api/dwmapi/nf-dwmapi-dwmextendframeintoclientarea#remarks
			if w.framelessWithDecorations() {
				err := w.extendFrameIntoClientArea(true)
				if err != nil {
					globalApplication.handleFatalError(err)
				}
			}

		case w32.WM_NCCALCSIZE:
			// Disable the standard frame by allowing the client area to take the full
			// window size.
			// See: https://docs.microsoft.com/en-us/windows/win32/winmsg/wm-nccalcsize#remarks
			// This hides the titlebar and also disables the resizing from user interaction because the standard frame is not
			// shown. We still need the WS_THICKFRAME style to enable resizing from the frontend.
			if wparam != 0 {
				rgrc := (*w32.RECT)(unsafe.Pointer(lparam))
				if w.isCurrentlyFullscreen {
					// In Full-Screen mode we don't need to adjust anything
					// It essential we have the flag here, that is set before SetWindowPos in fullscreen/unfullscreen
					// because the native size might not yet reflect we are in fullscreen during this event!
					w.setPadding(edge.Rect{})
				} else if w.isMaximised() {
					// If the window is maximized we must adjust the client area to the work area of the monitor. Otherwise
					// some content goes beyond the visible part of the monitor.
					// Make sure to use the provided RECT to get the monitor, because during maximizig there might be
					// a wrong monitor returned in multiscreen mode when using MonitorFromWindow.
					// See: https://github.com/MicrosoftEdge/WebView2Feedback/issues/2549
					screen := ScreenNearestPhysicalRect(Rect{
						X:      int(rgrc.Left),
						Y:      int(rgrc.Top),
						Width:  int(rgrc.Right - rgrc.Left),
						Height: int(rgrc.Bottom - rgrc.Top),
					})

					rect := screen.PhysicalWorkArea

					maxWidth := options.MaxWidth
					maxHeight := options.MaxHeight

					if maxWidth > 0 {
						maxWidth = screen.scale(maxWidth, false)
						if rect.Width > maxWidth {
							rect.Width = maxWidth
						}
					}

					if maxHeight > 0 {
						maxHeight = screen.scale(maxHeight, false)
						if rect.Height > maxHeight {
							rect.Height = maxHeight
						}
					}

					*rgrc = w32.RECT{
						Left:   int32(rect.X),
						Top:    int32(rect.Y),
						Right:  int32(rect.X + rect.Width),
						Bottom: int32(rect.Y + rect.Height),
					}
					w.setPadding(edge.Rect{})
				} else {
					// This is needed to work around the resize flickering in frameless mode with WindowDecorations
					// See: https://stackoverflow.com/a/6558508
					// The workaround from the SO answer suggests to reduce the bottom of the window by 1px.
					// However, this would result in losing 1px of the WebView content.
					// Increasing the bottom also worksaround the flickering, but we would lose 1px of the WebView content
					// therefore let's pad the content with 1px at the bottom.
					rgrc.Bottom += 1
					w.setPadding(edge.Rect{Bottom: 1})
				}
				return 0
			}
		}
	}
	return w32.DefWindowProc(w.hwnd, msg, wparam, lparam)
}

// resyncWebviewRasterizationScale re-asserts the window's actual DPI on the
// WebView2 controller and reports whether the scale was out of sync. Wails
// keeps this as a fallback for controllers where monitor-scale detection could
// not be re-enabled; when WebView2 owns monitor scale detection, the host-side
// resync stands down.
func (w *windowsWebviewWindow) resyncWebviewRasterizationScale() bool {
	// With monitor-scale detection re-enabled (setupChromium), WebView2 owns
	// the rasterization scale and updates it on monitor crossings itself. A
	// concurrent host write here would race Edge's own update mid-transition
	// — the mixed-DPI degenerate-transform window this hardening targets —
	// so the host resync stands down entirely. Callers treat false as
	// "nothing to re-lay-out", which is correct: Edge re-lays out after its
	// own scale update.
	if w.monitorScaleDetectionOn {
		return false
	}
	// The #5605 restore crash is prevented by the DPI-change gate in
	// resyncWebviewDPIAfterUnminimiseIfDPIChanged, which keeps us off the
	// controller entirely when the DPI is unchanged. The GetController nil
	// check below covers the early-initialisation / unavailable-controller
	// window. (A chromium.IsReady() guard was considered, but that method is
	// not in the released webview2 module v3 depends on, so it cannot be used
	// here yet.)
	controller := w.chromium.GetController()
	if controller == nil {
		return false
	}
	controller3 := controller.GetICoreWebView2Controller3()
	if controller3 == nil {
		return false
	}
	dpiX, _ := w.DPI()
	if dpiX == 0 {
		return false
	}
	scale := float64(dpiX) / 96.0
	// Compare with a tolerance: GetRasterizationScale returns a float that may
	// not be bit-identical to dpi/96 for non-25% DPI steps, and an exact ==
	// would re-Put the scale on every resync.
	if current, err := controller3.GetRasterizationScale(); err == nil && math.Abs(current-scale) < 0.001 {
		return false
	}
	if err := controller3.PutRasterizationScale(scale); err != nil {
		globalApplication.error("failed to update WebView2 rasterization scale: %s", err)
		return false
	}
	return true
}

// resyncWebviewDPIAfterMinimise runs when the window leaves the minimised
// state (whether it comes back as restored or maximised). If the rasterization
// scale had drifted while the window was minimised off its restore monitor, a
// scale re-put alone does not make WebView2 re-lay out content whose bounds are
// unchanged — the page keeps reporting sizes computed with the stale scale
// until the bounds are re-asserted (#5544, reporter verification round 2).
func (w *windowsWebviewWindow) resyncWebviewDPIAfterMinimise() {
	if w.resyncWebviewRasterizationScale() {
		w.chromium.Resize()
	}
}

// resyncWebviewDPIAfterUnminimiseIfDPIChanged is the un-minimise entry point for
// the DPI resync. It only touches the WebView2 controller when the window's DPI
// actually differs from the last value seen while non-minimised — the mixed-DPI
// case #5544 was meant to fix. In the common case (same monitor, unchanged DPI)
// it makes zero COM calls, which is what prevents the restore crash in #5605:
// after a window has been minimised long enough for WebView2 to suspend or for
// its render/GPU process to be torn down, any COM call into the controller can
// be fatal, and the resync's GetRasterizationScale probe previously ran on every
// restore. DPI is read with the Win32 GetDpiForWindow, never via COM.
func (w *windowsWebviewWindow) resyncWebviewDPIAfterUnminimiseIfDPIChanged() {
	dpi, _ := w.DPI()
	if dpi == 0 || dpi == w.lastKnownDPI {
		// DPI unchanged (or unreadable): nothing to resync. Critically, do not
		// call into the WebView2 controller here.
		return
	}
	w.resyncWebviewDPIAfterMinimise()
}

// crossPermissionToWebView2Kind maps a cross-platform PermissionType to the
// WebView2 permission-kind enum. Unknown types map to UnknownPermission.
func crossPermissionToWebView2Kind(p PermissionType) edge.CoreWebView2PermissionKind {
	switch p {
	case PermissionMicrophone:
		return edge.CoreWebView2PermissionKind(CoreWebView2PermissionKindMicrophone)
	case PermissionCamera:
		return edge.CoreWebView2PermissionKind(CoreWebView2PermissionKindCamera)
	case PermissionGeolocation:
		return edge.CoreWebView2PermissionKind(CoreWebView2PermissionKindGeolocation)
	case PermissionNotifications:
		return edge.CoreWebView2PermissionKind(CoreWebView2PermissionKindNotifications)
	case PermissionClipboardRead:
		return edge.CoreWebView2PermissionKind(CoreWebView2PermissionKindClipboardRead)
	default:
		return edge.CoreWebView2PermissionKind(CoreWebView2PermissionKindUnknownPermission)
	}
}

func (w *windowsWebviewWindow) DPI() (w32.UINT, w32.UINT) {
	if w32.HasGetDpiForWindowFunc() {
		// GetDpiForWindow is supported beginning with Windows 10, 1607 and is the most accurate
		// one, especially it is consistent with the WM_DPICHANGED event.
		dpi := w32.GetDpiForWindow(w.hwnd)
		return dpi, dpi
	}

	if w32.HasGetDPIForMonitorFunc() {
		// GetDpiForWindow is supported beginning with Windows 8.1
		monitor := w32.MonitorFromWindow(w.hwnd, w32.MONITOR_DEFAULTTONEAREST)
		if monitor == 0 {
			return 0, 0
		}
		var dpiX, dpiY w32.UINT
		w32.GetDPIForMonitor(monitor, w32.MDT_EFFECTIVE_DPI, &dpiX, &dpiY)
		return dpiX, dpiY
	}

	// If none of the above is supported fallback to the System DPI.
	screen := w32.GetDC(0)
	x := w32.GetDeviceCaps(screen, w32.LOGPIXELSX)
	y := w32.GetDeviceCaps(screen, w32.LOGPIXELSY)
	w32.ReleaseDC(0, screen)
	return w32.UINT(x), w32.UINT(y)
}

func (w *windowsWebviewWindow) scaleWithWindowDPI(width, height int) (int, int) {
	dpix, dpiy := w.DPI()
	scaledWidth := ScaleWithDPI(width, dpix)
	scaledHeight := ScaleWithDPI(height, dpiy)

	return scaledWidth, scaledHeight
}

func ScaleWithDPI(pixels int, dpi uint) int {
	return (pixels * int(dpi)) / 96
}

func (w *windowsWebviewWindow) setWindowMask(imageData []byte) {
	if w.parent.options.NativeContent != nil {
		w.setContentMask(imageData)
		return
	}

	// Set the window to a WS_EX_LAYERED window
	newStyle := w32.GetWindowLong(w.hwnd, w32.GWL_EXSTYLE) | w32.WS_EX_LAYERED

	if w.isAlwaysOnTop() {
		newStyle |= w32.WS_EX_TOPMOST
	}
	// Save the current window style
	w.previousWindowExStyle = uint32(w32.GetWindowLong(w.hwnd, w32.GWL_EXSTYLE))

	w32.SetWindowLong(w.hwnd, w32.GWL_EXSTYLE, uint32(newStyle))

	data, err := pngToImage(imageData)
	if err != nil {
		globalApplication.fatal("fatal error in callback setWindowMask: %w", err)
	}

	bitmap, err := w32.CreateHBITMAPFromImage(data)
	hdc := w32.CreateCompatibleDC(0)
	defer w32.DeleteDC(hdc)

	oldBitmap := w32.SelectObject(hdc, bitmap)
	defer w32.SelectObject(hdc, oldBitmap)

	screenDC := w32.GetDC(0)
	defer w32.ReleaseDC(0, screenDC)

	size := w32.SIZE{CX: int32(data.Bounds().Dx()), CY: int32(data.Bounds().Dy())}
	ptSrc := w32.POINT{X: 0, Y: 0}
	ptDst := w32.POINT{X: int32(w.width()), Y: int32(w.height())}
	blend := w32.BLENDFUNCTION{
		BlendOp:             w32.AC_SRC_OVER,
		BlendFlags:          0,
		SourceConstantAlpha: 255,
		AlphaFormat:         w32.AC_SRC_ALPHA,
	}
	w32.UpdateLayeredWindow(w.hwnd, screenDC, &ptDst, &size, hdc, &ptSrc, 0, &blend, w32.ULW_ALPHA)
}

func (w *windowsWebviewWindow) isAlwaysOnTop() bool {
	return w32.GetWindowLong(w.hwnd, w32.GWL_EXSTYLE)&w32.WS_EX_TOPMOST != 0
}

// processMessage is given a message sent from JS via the postMessage API
// We put it on the global window message buffer to be processed centrally
func (w *windowsWebviewWindow) processMessage(message string, sender *edge.ICoreWebView2, args *edge.ICoreWebView2WebMessageReceivedEventArgs) {
	topSource, err := sender.GetSource()
	if err != nil {
		globalApplication.error("Unable to get source from sender: %s", err.Error())
		topSource = ""
	}

	senderSource, err := args.GetSource()
	if err != nil {
		globalApplication.error("Unable to get source from args: %s", err.Error())
		senderSource = ""
	}

	// We send all messages to the centralised window message buffer
	windowMessageBuffer <- &windowMessage{
		windowId: w.parent.id,
		message:  message,
		originInfo: &OriginInfo{
			Origin:    senderSource,
			TopOrigin: topSource,
		},
	}
}

func (w *windowsWebviewWindow) processRequest(
	req *edge.ICoreWebView2WebResourceRequest,
	args *edge.ICoreWebView2WebResourceRequestedEventArgs,
) {

	// Setting the UserAgent on the CoreWebView2Settings clears the whole default UserAgent of the Edge browser, but
	// we want to just append our ApplicationIdentifier. So we adjust the UserAgent for every request.
	if reqHeaders, err := req.GetHeaders(); err == nil {
		useragent, _ := reqHeaders.GetHeader(assetserver.HeaderUserAgent)
		useragent = strings.Join([]string{useragent, assetserver.WailsUserAgentValue}, " ")
		err = reqHeaders.SetHeader(assetserver.HeaderUserAgent, useragent)
		if err != nil {
			globalApplication.fatal("error setting UserAgent header: %w", err)
		}
		err = reqHeaders.SetHeader(
			webViewRequestHeaderWindowId,
			strconv.FormatUint(uint64(w.parent.id), 10),
		)
		if err != nil {
			globalApplication.fatal("error setting WindowId header: %w", err)
		}
		reqHeaders.Release()
	}

	if globalApplication.assets == nil {
		// We are using the devServer let the WebView2 handle the request with its default handler
		return
	}

	//Get the request
	uri, _ := req.GetUri()
	reqUri, err := url.ParseRequestURI(uri)
	if err != nil {
		globalApplication.error("unable to parse request uri: uri='%s' error='%w'", uri, err)
		return
	}

	if reqUri.Scheme != "http" {
		// Let the WebView2 handle the request with its default handler
		return
	} else if !strings.HasPrefix(reqUri.Host, "wails.localhost") {
		// Let the WebView2 handle the request with its default handler
		return
	}

	webviewRequest, err := webview.NewRequest(
		w.chromium.Environment(),
		args,
		func(fn func()) {
			InvokeSync(fn)
		})
	if err != nil {
		globalApplication.error("%s: NewRequest failed: %w", uri, err)
		return
	}

	if w.requestCancellation != nil && !w.requestCancellation.closed {
		webviewRequest = w.requestCancellation.tracker.Wrap(webviewRequest)
	}
	webviewRequests <- &webViewAssetRequest{
		Request:    webviewRequest,
		windowId:   w.parent.id,
		windowName: w.parent.options.Name,
	}
}

// setupChromiumConfigError reports a WebView2 configuration failure from
// inside setupChromium. Initial startup keeps the existing fatal behaviour —
// a controller that cannot be configured cannot serve the window at all.
// During post-recovery reconfiguration (recovering) it instead returns to
// rebuildWebView so the partially configured replacement controller can be
// discarded and retried within the existing attempt budget, rather than a
// single failed settings COM call taking down the whole host (#6167).
func (w *windowsWebviewWindow) setupChromiumConfigError(recovering bool, err error) bool {
	if !recovering {
		globalApplication.handleFatalError(err)
		return false
	}
	globalApplication.error("webview2: controller recovery configuration failed: %v", err)
	return false
}

func (w *windowsWebviewWindow) setupChromium(recovering bool) (ready bool) {
	chromium := w.chromium
	defer func() {
		if recovering && !ready {
			chromium.Close()
		}
	}()
	debugMode := globalApplication.isDebugMode

	opts := w.parent.options.Windows

	webview2version, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString(
		globalApplication.options.Windows.WebviewBrowserPath,
	)
	if err != nil {
		globalApplication.error("error getting WebView2 version: %w", err)
		return false
	}
	globalApplication.capabilities = capabilities.NewCapabilities(webview2version)

	// Browser flags apply globally to the shared WebView2 environment
	// Use application-level options, not per-window options
	appOpts := globalApplication.options.Windows

	// We disable this by default. Can be overridden with the `EnableFraudulentWebsiteWarnings` option
	disabledFeatures := append([]string{"msSmartScreenProtection"}, appOpts.DisabledFeatures...)

	if len(disabledFeatures) > 0 {
		disabledFeatures = sliceutil.Unique(disabledFeatures)
		arg := fmt.Sprintf("--disable-features=%s", strings.Join(disabledFeatures, ","))
		chromium.AdditionalBrowserArgs = append(chromium.AdditionalBrowserArgs, arg)
	}

	if len(appOpts.EnabledFeatures) > 0 {
		enabledFeatures := sliceutil.Unique(appOpts.EnabledFeatures)
		arg := fmt.Sprintf("--enable-features=%s", strings.Join(enabledFeatures, ","))
		chromium.AdditionalBrowserArgs = append(chromium.AdditionalBrowserArgs, arg)
	}

	if len(appOpts.AdditionalBrowserArgs) > 0 {
		chromium.AdditionalBrowserArgs = append(chromium.AdditionalBrowserArgs, appOpts.AdditionalBrowserArgs...)
	}

	chromium.DataPath = globalApplication.options.Windows.WebviewUserDataPath
	chromium.BrowserPath = globalApplication.options.Windows.WebviewBrowserPath
	chromium.AllowSingleSignOnUsingOSPrimaryAccount = appOpts.AllowSingleSignOnUsingOSPrimaryAccount

	// Apply the cross-platform Permissions map first; the WebView2-specific
	// Windows.Permissions map below can override individual kinds.
	hasPermissionPolicy := len(w.parent.options.Permissions) > 0 || len(opts.Permissions) > 0
	for permission, state := range w.parent.options.Permissions {
		chromium.SetPermission(crossPermissionToWebView2Kind(permission),
			edge.CoreWebView2PermissionState(state))
	}

	if opts.Permissions != nil {
		for permission, state := range opts.Permissions {
			chromium.SetPermission(edge.CoreWebView2PermissionKind(permission),
				edge.CoreWebView2PermissionState(state))
		}
	}

	chromium.MessageCallback = w.processMessage
	chromium.MessageWithAdditionalObjectsCallback = w.processMessageWithAdditionalObjects
	chromium.WebResourceRequestedCallback = w.processRequest
	chromium.ContainsFullScreenElementChangedCallback = w.fullscreenChanged
	chromium.NavigationStartingCallback = w.navigationStarting
	chromium.NavigationCompletedCallback = w.navigationCompleted
	chromium.AcceleratorKeyCallback = w.processKeyBinding
	chromium.MoveFocusRequestedCallback = w.moveFocusRequested
	chromium.ProcessFailedCallback = w.processFailed

	err = chromium.EmbedWithError(w.hwnd)
	// Embedding handles messages, so the window may have been closed meanwhile.
	// That aborts it, which is not a WebView2 failure.
	if !recovering && w.closedWhileStarting() {
		return false
	}
	if err != nil {
		if recovering {
			globalApplication.error("webview2: controller recovery failed: %v", err)
		} else {
			chromium.Fatal(err)
		}
		return false
	}

	// Configure who owns the WebView2 rasterization scale on a monitor-DPI
	// change. Two hosting modes need opposite answers:
	//
	// Windowed (HWND-child) hosting — the default: enable automatic
	// monitor-scale detection. Published webview2 module versions up to
	// v1.0.27 disabled ShouldDetectMonitorScaleChanges at controller creation
	// (the in-repo module no longer does), leaving rasterization-scale updates
	// entirely to the host's WM_DPICHANGED handling. In that host-managed mode,
	// dragging the window across a mixed-DPI monitor boundary can make the
	// embedded browser compute a degenerate scale(0,0) transform
	// (ui/gfx/geometry/transform.cc NOTREACHED "is not invertible"); the
	// resulting compositor frame is rejected by the viz process as a malformed
	// Mojo message, which kills the GPU process, and after enough repeat kills
	// the browser process gives up ("GPU process isn't usable. Goodbye.")
	// taking the controller with it. Detection-on is the WebView2 default and
	// keeps monitor-cross scale updates inside Edge, where that path is
	// actually exercised; bounds stay raw-pixels. While detection is on, the
	// host-side WM_DPICHANGED / un-minimise scale resyncs stand down (see
	// monitorScaleDetectionOn) so the scale has exactly one writer.
	//
	// Visual hosting (UseVisualHosting -> COREWEBVIEW2_HOSTING_MODE_WINDOW_TO_VISUAL):
	// the content is a DirectComposition visual, decoupled from the child HWND
	// that automatic detection tracks. Across a mixed-DPI boundary detection
	// then reads the wrong monitor and settles the visual on a stale scale, so
	// the whole UI renders shrunk. There the host must own the scale via
	// resyncWebviewRasterizationScale (correct per WebView2Feedback #3665, and
	// reliable now that the by-value PutRasterizationScale bug is fixed). The
	// module leaves detection at its platform default (enabled), so visual
	// hosting must disable it *explicitly* — merely skipping the enable would
	// leave detection on AND the host resync running, i.e. two writers racing,
	// which is the scale(0,0) crash above. With detection off the host owns the
	// scale via resyncWebviewRasterizationScale.
	//
	// Whichever mode: monitorScaleDetectionOn is set from the controller's
	// *actual* ShouldDetectMonitorScaleChanges after the Put, never from the
	// value we asked for. A failed Put can leave detection at its platform
	// default (enabled) while we intended off; keying the flag off intent would
	// then run the host resync against a detecting Edge — the exact two-writer
	// race this guards against. The host stands down whenever detection is on so
	// the rasterization scale keeps exactly one writer.
	if controller := chromium.GetController(); controller != nil {
		if c3 := controller.GetICoreWebView2Controller3(); c3 != nil {
			wantDetection := !globalApplication.options.Windows.UseVisualHosting
			if err := c3.PutShouldDetectMonitorScaleChanges(wantDetection); err != nil {
				globalApplication.error("webview2: set monitor scale detection to %v: %v", wantDetection, err)
			}
			if on, err := c3.GetShouldDetectMonitorScaleChanges(); err == nil {
				w.monitorScaleDetectionOn = on
			} else {
				// Can't confirm the state: assume detection may be on and stand
				// the host resync down. A cosmetic stale scale beats risking the
				// two-writer GPU-process crash.
				globalApplication.error("webview2: query monitor scale detection: %v", err)
				w.monitorScaleDetectionOn = true
			}
		}
	}

	// Prevent efficiency mode by keeping WebView2 visible (fixes issue #2861)
	// Microsoft recommendation: keep IsVisible = true to avoid efficiency mode
	// See: https://github.com/MicrosoftEdge/WebView2Feedback/discussions/4021
	// TODO: Re-enable when PutIsVisible method is available in go-webview2 package
	// err := chromium.PutIsVisible(true)
	// if err != nil {
	//	globalApplication.error("Failed to set WebView2 visibility for efficiency mode prevention: %v", err)
	// }

	if chromium.HasCapability(edge.SwipeNavigation) {
		err := chromium.PutIsSwipeNavigationEnabled(opts.EnableSwipeGestures)
		if err != nil {
			return w.setupChromiumConfigError(recovering, err)
		}
	}

	// File drop handling on Windows:
	// WebView2's AllowExternalDrop controls ALL drag-and-drop (both external file drops
	// AND internal HTML5 drag-and-drop). We cannot disable it without breaking HTML5 DnD.
	//
	// When EnableFileDrop is true:
	// - JS dragenter/dragover/drop events fire for external file drags
	// - JS calls preventDefault() to stop the browser from navigating to the file
	// - JS uses chrome.webview.postMessageWithAdditionalObjects to send file paths to Go
	// - Go receives paths via processMessageWithAdditionalObjects
	//
	// When EnableFileDrop is false:
	// - We cannot use AllowExternalDrag(false) as it breaks HTML5 internal drag-and-drop
	// - JS runtime checks window._wails.flags.enableFileDrop and shows "no drop" cursor
	// - The enableFileDrop flag is injected in navigationCompleted callback

	err = chromium.PutIsGeneralAutofillEnabled(opts.GeneralAutofillEnabled)
	if err != nil {
		if errors.Is(err, edge.UnsupportedCapabilityError) {
			globalApplication.warning("unsupported capability: GeneralAutofillEnabled")
		} else {
			return w.setupChromiumConfigError(recovering, err)
		}
	}

	err = chromium.PutIsPasswordAutosaveEnabled(opts.PasswordAutosaveEnabled)
	if err != nil {
		if errors.Is(err, edge.UnsupportedCapabilityError) {
			globalApplication.warning("unsupported capability: PasswordAutosaveEnabled")
		} else {
			return w.setupChromiumConfigError(recovering, err)
		}
	}

	chromium.Resize()
	settings, err := chromium.GetSettings()
	if err != nil {
		return w.setupChromiumConfigError(recovering, err)
	}
	if settings == nil {
		return w.setupChromiumConfigError(recovering, errors.New("error getting settings"))
	}
	defer settings.Release()
	err = settings.PutAreDefaultContextMenusEnabled(
		debugMode || !w.parent.options.DefaultContextMenuDisabled,
	)
	if err != nil {
		return w.setupChromiumConfigError(recovering, err)
	}

	if err := w.enableDevTools(settings); err != nil {
		return w.setupChromiumConfigError(recovering, err)
	}

	if w.parent.options.Zoom > 0.0 {
		chromium.PutZoomFactor(w.parent.options.Zoom)
	}
	err = settings.PutIsZoomControlEnabled(w.parent.options.ZoomControlEnabled)
	if err != nil {
		return w.setupChromiumConfigError(recovering, err)
	}

	err = settings.PutIsStatusBarEnabled(false)
	if err != nil {
		return w.setupChromiumConfigError(recovering, err)
	}
	err = settings.PutAreBrowserAcceleratorKeysEnabled(false)
	if err != nil {
		return w.setupChromiumConfigError(recovering, err)
	}
	err = settings.PutIsSwipeNavigationEnabled(false)
	if err != nil {
		return w.setupChromiumConfigError(recovering, err)
	}

	if debugMode && w.parent.options.OpenInspectorOnStartup {
		chromium.OpenDevToolsWindow()
	}

	// Keep the native window and WebView backgrounds consistent on recovery.
	colour := w.parent.options.BackgroundColour
	switch w.parent.options.BackgroundType {
	case BackgroundTypeSolid:
		w32.SetBackgroundColour(w.hwnd, colour.Red, colour.Green, colour.Blue)
	case BackgroundTypeTransparent, BackgroundTypeTranslucent:
		colour = RGBA{}
	}
	if err := chromium.SetBackgroundColourWithError(colour.Red, colour.Green, colour.Blue, colour.Alpha); err != nil {
		return w.setupChromiumConfigError(recovering, err)
	}

	// WebView2's PermissionRequested handler checks the global permission
	// before the per-kind map, so the blanket "allow all" must only be set
	// when no per-kind policy is configured — otherwise it would override the
	// Permissions map and a configured PermissionDeny would be ignored. When a
	// policy is present, unset kinds fall through to PermissionDefault (the
	// platform's native prompt).
	if !hasPermissionPolicy {
		chromium.SetGlobalPermission(edge.CoreWebView2PermissionStateAllow)
	}
	if err := chromium.AddWebResourceRequestedFilterWithError("*", edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_ALL); err != nil {
		return w.setupChromiumConfigError(recovering, err)
	}

	w.startRequestCancellation(w.navigateInitialPage)
	return true
}

func (w *windowsWebviewWindow) navigateInitialPage() {
	chromium := w.chromium

	// Restore the last URL directly after a rebuild. Reset navigation state in
	// every branch so the replacement receives the visibility workaround.
	switch {
	case w.lastNavigatedURL != "":
		w.setURL(w.lastNavigatedURL)
	case w.parent.options.HTML != "":
		var script string
		if w.parent.options.JS != "" {
			script = w.parent.options.JS
		}
		if w.parent.options.CSS != "" {
			script += fmt.Sprintf(
				"; addEventListener(\"DOMContentLoaded\", (event) => { document.head.appendChild(document.createElement('style')).innerHTML=\"%s\"; });",
				strings.ReplaceAll(w.parent.options.CSS, `"`, `\"`),
			)
		}
		if script != "" {
			chromium.Init(script)
		}
		w.webviewNavigationCompleted = false
		chromium.NavigateToString(w.parent.options.HTML)
	default:
		startURL, err := assetserver.GetStartURL(w.parent.options.URL)
		if err != nil {
			globalApplication.handleFatalError(err)
		}
		w.setURL(startURL)
	}

}

func (w *windowsWebviewWindow) fullscreenChanged(
	sender *edge.ICoreWebView2,
	_ *edge.ICoreWebView2ContainsFullScreenElementChangedEventArgs,
) {
	isFullscreen, err := sender.GetContainsFullScreenElement()
	if err != nil {
		globalApplication.fatal("fatal error in callback fullscreenChanged: %w", err)
	}
	if isFullscreen {
		w.fullscreen()
	} else {
		w.unfullscreen()
	}
}

func (w *windowsWebviewWindow) flash(enabled bool) {
	w32.FlashWindow(w.hwnd, enabled)
}

func (w *windowsWebviewWindow) navigationStarting(_ *edge.ICoreWebView2) {
	w.setNonClientHitTestRegions(nil)
}

func (w *windowsWebviewWindow) navigationCompleted(
	sender *edge.ICoreWebView2,
	args *edge.ICoreWebView2NavigationCompletedEventArgs,
) {
	// Only a *successful* load means recovery worked. A dead render process
	// leaves WebView2 on an error page, and that error page fires this callback
	// too — resetting on it would hand a crash-looping renderer a fresh budget
	// on every cycle and the attempt bound would never trip, which is the
	// runaway it exists to stop. Treat an unreadable IsSuccess as unsuccessful
	// for the same reason.
	isSuccess, navigationErr := args.GetIsSuccess()
	if navigationErr != nil {
		globalApplication.error("webview2: reading navigation success: %v", navigationErr)
	}
	if shouldResetWebviewRecoveryBudget(isSuccess, navigationErr) {
		w.resetWebviewRecoveryBudget()
	}

	// Inject runtime core and window-specific flags together so side-effect
	// runtime modules see a consistent _wails configuration at startup.
	js := runtime.Core(globalApplication.impl.GetFlags(globalApplication.options))
	js += fmt.Sprintf(
		"window._wails.flags.enableFileDrop = %v; window._wails.flags.nonClientRegionTracking = %v;",
		w.parent.options.EnableFileDrop,
		w.parent.options.Windows.WebView2CompositionHosting,
	)
	w.execJS(js)

	// EmitEvent DomReady ApplicationEvent
	windowEvents <- &windowEvent{EventID: uint(events.Windows.WebViewNavigationCompleted), WindowID: w.parent.id}

	if w.webviewNavigationCompleted {
		// NavigationCompleted is triggered for every Load. If an application uses reloads the Hide/Show will trigger
		// a flickering of the window with every reload. So we only do this once for the first NavigationCompleted.
		return
	}
	w.webviewNavigationCompleted = true

	// Cancel any pending visibility timeout since navigation completed
	if w.visibilityTimeout != nil {
		w.visibilityTimeout.Stop()
		w.visibilityTimeout = nil
	}

	wasFocused := w.isFocused()
	// Hack to make it visible: https://github.com/MicrosoftEdge/WebView2Feedback/issues/1077#issuecomment-825375026
	err := w.chromium.Hide()
	if err != nil {
		globalApplication.handleFatalError(err)
	}
	err = w.chromium.Show()
	if err != nil {
		globalApplication.handleFatalError(err)
	}
	if wasFocused {
		w.focus()
	}

	// Only call parent.Show() if not hidden and show was requested but window wasn't shown yet
	// The new robust show() method handles window visibility independently
	if !w.parent.options.Hidden {
		if w.showRequested && !w.windowShown {
			w.parent.Show()
		}
		w.update()
	}

	// The first-paint nudge above ends with the controller IsVisible=true. For
	// any window that is not logically visible at this point — one created
	// Hidden and never shown (e.g. a pre-created tray popup), or one the app
	// hid before this first NavigationCompleted arrived — that leaves a live
	// WINDOW_TO_VISUAL DirectComposition input surface hit-testing at the
	// window's location: an invisible desktop right-click "dead zone".
	// Re-hide the controller so a hidden window has no live surface; show()
	// re-asserts IsVisible(true) when the window is actually shown.
	// showRequested is initialised to !options.Hidden and only show()/hide()
	// flip it, so these two flags alone identify both cases.
	if !w.windowShown && !w.showRequested {
		_ = w.chromium.Hide()
	}
}

func (w *windowsWebviewWindow) processKeyBinding(vkey uint) bool {

	globalApplication.debug("Processing key binding", "vkey", vkey)

	// Get the keyboard state and convert to an accelerator
	var keyState [256]byte
	if !w32.GetKeyboardState(keyState[:]) {
		globalApplication.error("error getting keyboard state")
		return false
	}

	var acc accelerator
	// Check if CTRL is pressed
	if keyState[w32.VK_CONTROL]&0x80 != 0 {
		acc.Modifiers = append(acc.Modifiers, ControlKey)
	}
	// Check if ALT is pressed
	if keyState[w32.VK_MENU]&0x80 != 0 {
		acc.Modifiers = append(acc.Modifiers, OptionOrAltKey)
	}
	// Check if SHIFT is pressed
	if keyState[w32.VK_SHIFT]&0x80 != 0 {
		acc.Modifiers = append(acc.Modifiers, ShiftKey)
	}
	// Check if WIN is pressed
	if keyState[w32.VK_LWIN]&0x80 != 0 || keyState[w32.VK_RWIN]&0x80 != 0 {
		acc.Modifiers = append(acc.Modifiers, SuperKey)
	}

	if vkey != w32.VK_CONTROL && vkey != w32.VK_MENU && vkey != w32.VK_SHIFT &&
		vkey != w32.VK_LWIN &&
		vkey != w32.VK_RWIN {
		// Convert the vkey to a string
		accKey, ok := VirtualKeyCodes[vkey]
		if !ok {
			return false
		}
		acc.Key = accKey
	}

	accKey := acc.String()
	globalApplication.debug("Processing key binding", "vkey", vkey, "acc", accKey)

	// Process the key binding
	if w.parent.processKeyBinding(accKey) {
		return true
	}

	if accKey == "alt+f4" {
		w32.PostMessage(w.hwnd, w32.WM_CLOSE, 0, 0)
		return true
	}

	return false
}

func (w *windowsWebviewWindow) processMessageWithAdditionalObjects(
	message string,
	sender *edge.ICoreWebView2,
	args *edge.ICoreWebView2WebMessageReceivedEventArgs,
) {
	if strings.HasPrefix(message, "file:drop:") {
		objs, err := args.GetAdditionalObjects()
		if err != nil {
			globalApplication.handleError(err)
			return
		}

		defer objs.Release()

		count, err := objs.GetCount()
		if err != nil {
			globalApplication.error("cannot get count: %w", err)
			return
		}

		var filenames []string
		for i := uint32(0); i < count; i++ {
			_file, err := objs.GetValueAtIndex(i)
			if err != nil {
				globalApplication.error("cannot get value at %d: %w", i, err)
				return
			}

			file := (*edge.ICoreWebView2File)(unsafe.Pointer(_file))

			// TODO: Fix this
			defer file.Release()

			filepath, err := file.GetPath()
			if err != nil {
				globalApplication.error("cannot get path for object at %d: %w", i, err)
				return
			}

			filenames = append(filenames, filepath)
		}

		// Extract X/Y coordinates from message - format is "file:drop:x:y"
		var x, y int
		parts := strings.Split(message, ":")
		if len(parts) >= 4 {
			if parsedX, err := strconv.Atoi(parts[2]); err == nil {
				x = parsedX
			}
			if parsedY, err := strconv.Atoi(parts[3]); err == nil {
				y = parsedY
			}
		}

		globalApplication.debug("[DragDropDebug] processMessageWithAdditionalObjects: Raw WebView2 coordinates", "x", x, "y", y)

		// Convert webview-relative coordinates to window-relative coordinates, then to webview-relative coordinates
		// Note: The coordinates from WebView2 are already webview-relative, but let's log them for debugging
		webviewX, webviewY := x, y

		globalApplication.debug("[DragDropDebug] processMessageWithAdditionalObjects: Using coordinates as-is (already webview-relative)", "webviewX", webviewX, "webviewY", webviewY)

		w.parent.InitiateFrontendDropProcessing(filenames, webviewX, webviewY)
		return
	}
}

func (w *windowsWebviewWindow) setMaximiseButtonEnabled(enabled bool) {
	w.setStyle(enabled, w32.WS_MAXIMIZEBOX)
}

func (w *windowsWebviewWindow) setMinimiseButtonEnabled(enabled bool) {
	w.setStyle(enabled, w32.WS_MINIMIZEBOX)
}

func (w *windowsWebviewWindow) toggleMenuBar() {
	if w.parent.options.Windows.DisableMenu {
		return
	}
	if w.menu != nil {
		if w32.GetMenu(w.hwnd) == 0 {
			w32.SetMenu(w.hwnd, w.menu.menu)
		} else {
			w32.SetMenu(w.hwnd, 0)
		}

		// Get the bounds of the client area
		//bounds := w32.GetClientRect(w.hwnd)

		// Resize the webview
		w.chromium.Resize()

		// Update size of webview
		w.update()
		// Restore focus to the webview after toggling menu
		w.focus()
	}
}

func (w *windowsWebviewWindow) enableRedraw() {
	w32.SendMessage(w.hwnd, w32.WM_SETREDRAW, 1, 0)
	w32.RedrawWindow(
		w.hwnd,
		nil,
		0,
		w32.RDW_ERASE|w32.RDW_FRAME|w32.RDW_INVALIDATE|w32.RDW_ALLCHILDREN,
	)
}

func (w *windowsWebviewWindow) disableRedraw() {
	w32.SendMessage(w.hwnd, w32.WM_SETREDRAW, 0, 0)
}

func (w *windowsWebviewWindow) disableRedrawWithCallback(callback func()) {
	w.disableRedraw()
	callback()
	w.enableRedraw()

}

func (w *windowsWebviewWindow) setMinimiseButtonState(state ButtonState) {
	switch state {
	case ButtonDisabled, ButtonHidden:
		w.setStyle(false, w32.WS_MINIMIZEBOX)
	case ButtonEnabled:
		w.setStyle(true, w32.WS_SYSMENU)
		w.setStyle(true, w32.WS_MINIMIZEBOX)

	}
}

func (w *windowsWebviewWindow) setMaximiseButtonState(state ButtonState) {
	switch state {
	case ButtonDisabled, ButtonHidden:
		w.setStyle(false, w32.WS_MAXIMIZEBOX)
	case ButtonEnabled:
		w.setStyle(true, w32.WS_SYSMENU)
		w.setStyle(true, w32.WS_MAXIMIZEBOX)
	}
}

func (w *windowsWebviewWindow) setCloseButtonState(state ButtonState) {
	switch state {
	case ButtonEnabled:
		w.setStyle(true, w32.WS_SYSMENU)
		_ = w32.EnableCloseButton(w.hwnd)
	case ButtonDisabled:
		w.setStyle(true, w32.WS_SYSMENU)
		_ = w32.DisableCloseButton(w.hwnd)
	case ButtonHidden:
		w.setStyle(false, w32.WS_SYSMENU)
	}
}

func (w *windowsWebviewWindow) setFullscreenButtonState(_ ButtonState) {
	// Windows has no dedicated fullscreen button in the standard title bar; no-op.
}

func (w *windowsWebviewWindow) setGWLStyle(style int) {
	w32.SetWindowLong(w.hwnd, w32.GWL_STYLE, uint32(style))
}

func (w *windowsWebviewWindow) isIgnoreMouseEvents() bool {
	exStyle := w32.GetWindowLong(w.hwnd, w32.GWL_EXSTYLE)
	return exStyle&w32.WS_EX_TRANSPARENT != 0
}

func (w *windowsWebviewWindow) setIgnoreMouseEvents(ignore bool) {
	exStyle := w32.GetWindowLong(w.hwnd, w32.GWL_EXSTYLE)
	if ignore {
		exStyle |= w32.WS_EX_LAYERED | w32.WS_EX_TRANSPARENT
	} else {
		exStyle &^= w32.WS_EX_TRANSPARENT
	}
	w32.SetWindowLong(w.hwnd, w32.GWL_EXSTYLE, uint32(exStyle))
}

func (w *windowsWebviewWindow) setPadding(padding edge.Rect) {
	// Skip SetPadding if window is being minimized to prevent flickering
	if w.isMinimizing {
		return
	}
	w.chromium.SetPadding(padding)
}

func (w *windowsWebviewWindow) showMenuBar() {
	if w.parent.options.Windows.DisableMenu {
		return
	}
	if w.menu != nil {
		w32.SetMenu(w.hwnd, w.menu.menu)
	}
}

func (w *windowsWebviewWindow) hideMenuBar() {
	if w.menu != nil {
		w32.SetMenu(w.hwnd, 0)
	}
}

func (w *windowsWebviewWindow) snapAssist() {
	// Simulate Win+Z key combination to trigger Snap Assist
	// Press Windows key
	w32.KeybdEvent(byte(w32.VK_LWIN), 0, 0, 0)
	// Press Z key
	w32.KeybdEvent(byte('Z'), 0, 0, 0)
	// Release Z key
	w32.KeybdEvent(byte('Z'), 0, w32.KEYEVENTF_KEYUP, 0)
	// Release Windows key
	w32.KeybdEvent(byte(w32.VK_LWIN), 0, w32.KEYEVENTF_KEYUP, 0)
}

func (w *windowsWebviewWindow) setContentProtection(enabled bool) {
	// Ensure the option reflects the requested state for future show() calls
	w.parent.options.ContentProtectionEnabled = enabled
	w.updateContentProtection()
}

func (w *windowsWebviewWindow) updateContentProtection() {
	if w.hwnd == 0 {
		return
	}

	if !w.isVisible() {
		// Defer updates until the window is visible to avoid affinity glitches.
		return
	}

	desired := w.parent.options.ContentProtectionEnabled

	if desired {
		if w.applyDisplayAffinity(w32.WDA_EXCLUDEFROMCAPTURE) {
			w.contentProtectionApplied = true
		}
		return
	}

	if w.applyDisplayAffinity(w32.WDA_NONE) {
		w.contentProtectionApplied = false
	}
}

func (w *windowsWebviewWindow) applyDisplayAffinity(affinity uint32) bool {
	if ok := w32.SetWindowDisplayAffinity(w.hwnd, affinity); !ok {
		// Note: wrapper already falls back to WDA_MONITOR on older Windows.
		globalApplication.warning("SetWindowDisplayAffinity failed: window=%v, affinity=%v", w.parent.id, affinity)
		return false
	}
	return true
}

// webviewRecoveryAction is what a WebView2 process failure calls for.
type webviewRecoveryAction int

const (
	// webviewRecoveryNone leaves the failure to the browser process.
	webviewRecoveryNone webviewRecoveryAction = iota
	// webviewRecoveryRenavigate re-navigates the existing controller.
	webviewRecoveryRenavigate
	// webviewRecoveryRebuild replaces the controller entirely.
	webviewRecoveryRebuild
)

// maxWebviewRecoveryAttempts bounds consecutive recovery attempts that never
// reach a completed navigation. Without a bound, a controller that dies again
// as soon as it is rebuilt turns recovery into a hot loop spawning WebView2
// processes; with one, a permanently broken runtime costs a few attempts and
// then leaves the window as it would have been without any recovery at all.
const maxWebviewRecoveryAttempts = 3

// webviewRecoveryActionFor maps a WebView2 process-failure kind to the recovery
// it needs.
//
// A browser-process exit invalidates the whole controller — every subsequent
// COM call returns ERROR_INVALID_STATE (0x8007139F) — so nothing short of a new
// controller recovers it. Renderer failures leave the controller usable and a
// re-navigation is enough.
//
// Everything else is deliberately left alone. GPU, utility and sandbox-helper
// processes are restarted by Chromium itself, and if it gives up on them it
// exits the browser process, which arrives back here as
// BROWSER_PROCESS_EXITED. An out-of-process iframe (FRAME_RENDER_PROCESS_EXITED)
// is likewise the browser's to re-create, and reloading the whole window over
// one dead subframe would be far more destructive than the failure.
func webviewRecoveryActionFor(kind edge.COREWEBVIEW2_PROCESS_FAILED_KIND) webviewRecoveryAction {
	switch kind {
	case edge.COREWEBVIEW2_PROCESS_FAILED_KIND_BROWSER_PROCESS_EXITED:
		return webviewRecoveryRebuild
	case edge.COREWEBVIEW2_PROCESS_FAILED_KIND_RENDER_PROCESS_EXITED,
		edge.COREWEBVIEW2_PROCESS_FAILED_KIND_RENDER_PROCESS_UNRESPONSIVE:
		return webviewRecoveryRenavigate
	default:
		return webviewRecoveryNone
	}
}

// beginWebviewRecovery reports whether another recovery attempt is allowed,
// counting it when it is. The counter is cleared by navigationCompleted, so it
// only ever accumulates across failures that never managed to load anything —
// which is exactly the runaway case maxWebviewRecoveryAttempts exists to stop.
// RENDER_PROCESS_UNRESPONSIVE in particular re-fires for as long as the
// renderer stays hung, so the bound applies to re-navigation as well as to
// rebuilds.
func (w *windowsWebviewWindow) beginWebviewRecovery() bool {
	if w.webviewRecoveryAttempts >= maxWebviewRecoveryAttempts {
		return false
	}
	w.webviewRecoveryAttempts++
	return true
}

// resetWebviewRecoveryBudget restores the full attempt budget. Called from
// navigationCompleted: the webview loaded something, so whatever recovery led
// there worked, and a later unrelated failure should get a full set of attempts
// of its own rather than inheriting a spent counter.
func (w *windowsWebviewWindow) resetWebviewRecoveryBudget() {
	w.webviewRecoveryAttempts = 0
}

// shouldResetWebviewRecoveryBudget reports whether a navigation completion
// represents a successful recovery and can replenish the retry budget.
func shouldResetWebviewRecoveryBudget(isSuccess bool, err error) bool {
	return err == nil && isSuccess
}

// processFailed handles WebView2 process-failure notifications. Without a
// handler, a dead browser process leaves the controller in a permanent
// invalid state: every subsequent COM call fails with ERROR_INVALID_STATE
// (0x8007139F), the window renders blank, and only an app restart recovers.
// Work is deferred out of the callback via InvokeAsync, per WebView2 guidance
// about not calling controller methods reentrantly from an event handler.
func (w *windowsWebviewWindow) processFailed(_ *edge.ICoreWebView2, args *edge.ICoreWebView2ProcessFailedEventArgs) {
	if w.webviewRecoveryPending || w.parent.isDestroyed() || w.hwnd == 0 {
		return
	}
	kind, err := args.GetProcessFailedKind()
	if err != nil {
		globalApplication.error("webview2: process failed and failure kind unavailable: %v", err)
		return
	}

	action := webviewRecoveryActionFor(kind)
	if action == webviewRecoveryNone {
		globalApplication.info("webview2: process failed (kind=%d); leaving recovery to the browser process", kind)
		return
	}

	// Work out what recovery would actually do before spending an attempt from
	// the budget, so a no-op does not eat into it.
	var restore func()
	switch action {
	case webviewRecoveryRebuild:
		restore = w.rebuildWebView
	case webviewRecoveryRenavigate:
		if w.lastNavigatedURL == "" && w.parent.options.HTML == "" {
			globalApplication.error("webview2: no navigation available for renderer recovery")
			return
		}
		restore = func() {
			if w.parent.isDestroyed() || w.hwnd == 0 {
				return
			}
			if w.lastNavigatedURL != "" {
				w.setURL(w.lastNavigatedURL)
			} else {
				w.webviewNavigationCompleted = false
				w.chromium.NavigateToString(w.parent.options.HTML)
			}
		}
	}

	if !w.beginWebviewRecovery() {
		globalApplication.error(
			"webview2: process failed (kind=%d) and %d consecutive recovery attempts have not restored the webview; giving up, the window will stay blank until the application restarts",
			kind, maxWebviewRecoveryAttempts,
		)
		return
	}
	globalApplication.error("webview2: process failed (kind=%d); recovery attempt %d of %d",
		kind, w.webviewRecoveryAttempts, maxWebviewRecoveryAttempts)

	// InvokeAsync runs inline on the UI thread; the goroutine forces a post
	// so controller creation happens after the WebView2 event handler returns.
	w.webviewRecoveryPending = true
	go InvokeAsync(func() {
		defer func() { w.webviewRecoveryPending = false }()
		restore()
	})
}

// rebuildWebView replaces a dead WebView2 controller with a fresh one.
// setupChromium re-applies every setting and restores lastNavigatedURL, so
// this only has to supply the controller.
//
// The old Chromium instance is abandoned rather than re-embedded: after a
// browser-process exit every COM reference it holds is dangling, and
// edge.Chromium.Embed's init-wait loop keys on a per-instance flag that a used
// instance has already set, so re-embedding the same instance would return
// before the new controller exists.
//
// A replacement that fails setupChromium is abandoned the same way, never
// restored: it is already shut down, and edge.Chromium.ProcessFailed no-ops
// once ShuttingDown has run, so putting it back in place of w.chromium would
// silently swallow every future process failure and leave the window blank
// until the application restarts. Instead, while the recovery attempt budget
// allows, a fresh instance is tried in its place (#6167).
func (w *windowsWebviewWindow) rebuildWebView() {
	for {
		// A window destroyed between the failure and this callback has no HWND to
		// embed into — shutting the app down kills the WebView2 processes, so a
		// process failure racing teardown is expected rather than exceptional.
		if w.parent.isDestroyed() || w.hwnd == 0 {
			return
		}
		globalApplication.info("webview2: rebuilding controller after browser process exit")
		// The abandoned instance's DComp target stays bound to the HWND, and an
		// HWND can only carry one: without this release the replacement fails
		// composition setup with DCOMPOSITION_ERROR_WINDOW_ALREADY_COMPOSED and
		// silently falls back to windowed hosting, so a WebView2CompositionHosting
		// window would come back with the wrong hosting mode.
		w.requestCancellation.close()
		w.chromium.Close()
		w.chromium = w.newChromium()
		if w.setupChromium(true) {
			return
		}
		if !w.beginWebviewRecovery() {
			globalApplication.error(
				"webview2: %d consecutive recovery attempts have not restored the webview; giving up, the window will stay blank until the application restarts",
				maxWebviewRecoveryAttempts,
			)
			return
		}
		globalApplication.error("webview2: controller rebuild failed; recovery attempt %d of %d",
			w.webviewRecoveryAttempts, maxWebviewRecoveryAttempts)
	}
}

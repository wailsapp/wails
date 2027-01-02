//go:build linux && !android && !server

package application

import (
	"fmt"
	"time"

	"unsafe"

	"github.com/wailsapp/wails/v3/internal/assetserver"
	"github.com/wailsapp/wails/v3/internal/capabilities"
	"github.com/wailsapp/wails/v3/internal/debounce"
	"github.com/wailsapp/wails/v3/internal/runtime"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func init() {
	shouldSkipHideOnFocusLost = detectFocusFollowsMouse
}

type dragInfo struct {
	XRoot       int
	YRoot       int
	DragTime    uint32
	MouseButton uint
}

type linuxWebviewWindow struct {
	id            uint
	application   pointer
	window        pointer
	webview       pointer
	parent        *WebviewWindow
	menubar       pointer
	vbox          pointer
	accels        pointer
	lastWidth     int
	lastHeight    int
	windowState   linuxWindowState
	stateObserved bool
	drag          dragInfo
	lastX, lastY  int
	// placeOnShow is set when the window is created hidden. GTK 4 cannot move a
	// window before it has a surface, so the first show applies the initial
	// placement, as run() does after show() for a visible window.
	placeOnShow bool
	gtkmenu     pointer
	// pendingX and pendingY hold a position requested before the window is
	// shown. GTK4 has no gtk_window_move, so move() stores it and applies it
	// when the window is shown.
	pendingX           int
	pendingY           int
	hasPendingPosition bool
	// menuInstalled is the explicit menu whose bar is shown in the window, so
	// a later setMenu knows which accelerators to unregister. nil when the
	// window shows no menu or the application menu.
	menuInstalled       *Menu
	menuActionsDisabled bool
	ctxMenuOpened       bool

	moveDebouncer     func(func())
	resizeDebouncer   func(func())
	ignoreMouseEvents bool
}

type linuxWindowState struct {
	minimised  bool
	maximised  bool
	fullscreen bool
}

func changedLinuxWindowStateEvents(previous, current linuxWindowState, observed bool) []events.WindowEventType {
	var result []events.WindowEventType
	if !observed {
		if current.maximised {
			result = append(result, events.Common.WindowMaximise)
		}
		if current.minimised {
			result = append(result, events.Common.WindowMinimise)
		}
		if current.fullscreen {
			result = append(result, events.Common.WindowFullscreen)
		}
		return result
	}

	if previous.maximised != current.maximised {
		if current.maximised {
			result = append(result, events.Common.WindowMaximise)
		} else {
			result = append(result, events.Common.WindowUnMaximise)
		}
	}
	if previous.minimised != current.minimised {
		if current.minimised {
			result = append(result, events.Common.WindowMinimise)
		} else {
			result = append(result, events.Common.WindowUnMinimise)
		}
	}
	if previous.fullscreen != current.fullscreen {
		if current.fullscreen {
			result = append(result, events.Common.WindowFullscreen)
		} else {
			result = append(result, events.Common.WindowUnFullscreen)
		}
	}
	return result
}

var (
	registered bool = false // avoid 'already registered message' about 'wails://'
)

func (w *linuxWebviewWindow) endDrag(button uint, x, y int) {
	w.drag.XRoot = 0.0
	w.drag.YRoot = 0.0
	w.drag.DragTime = 0
}

func (w *linuxWebviewWindow) connectSignals() {
	cb := func(e events.WindowEventType) {
		w.parent.emit(e)
	}
	w.setupSignalHandlers(cb)
}

func (w *linuxWebviewWindow) openContextMenu(menu *Menu, data *ContextMenuData) {
	// Create the menu manually because we don't want a gtk_menu_bar
	// as the top-level item
	ctxMenu := &linuxMenu{
		menu: menu,
	}
	if menu.impl == nil {
		ctxMenu.update()

		native := ctxMenu.menu.impl.(*linuxMenu).native
		w.contextMenuSignals(native)
	}

	native := ctxMenu.menu.impl.(*linuxMenu).native
	w.contextMenuShow(native, data)
}

func (w *linuxWebviewWindow) focus() {
	w.present()
}

func (w *linuxWebviewWindow) isNormal() bool {
	return !w.isMinimised() && !w.isMaximised() && !w.isFullscreen()
}

func (w *linuxWebviewWindow) setCloseButtonEnabled(enabled bool) {
	//	C.enableCloseButton(w.nsWindow, C.bool(enabled))
}

func (w *linuxWebviewWindow) setMinimiseButtonEnabled(enabled bool) {
	//C.enableMinimiseButton(w.nsWindow, C.bool(enabled))
}

func (w *linuxWebviewWindow) setMaximiseButtonEnabled(enabled bool) {
	//C.enableMaximiseButton(w.nsWindow, C.bool(enabled))
}

func (w *linuxWebviewWindow) disableSizeConstraints() {
	_, _, width, height, scaleFactor := w.getCurrentMonitorGeometry()
	w.setMinMaxSize(0, 0, int(float64(width)*scaleFactor), int(float64(height)*scaleFactor))
}

func (w *linuxWebviewWindow) unminimise() {
	w.present()
}

func (w *linuxWebviewWindow) on(eventID uint) {
	// TODO: Test register/unregister listener for linux events
	//C.registerListener(C.uint(eventID))
}

func (w *linuxWebviewWindow) zoom() {
	// Zoom toggles between maximized and normal state (like macOS green button)
	if w.isMaximised() {
		w.unmaximise()
	} else {
		w.maximise()
	}
}

func (w *linuxWebviewWindow) windowZoom() {
	w.zoom()
}

func (w *linuxWebviewWindow) forceReload() {
	w.reload()
}

func (w *linuxWebviewWindow) center() {
	x, y, width, height, _ := w.getCurrentMonitorGeometry()
	if x == -1 && y == -1 && width == -1 && height == -1 {
		return
	}
	windowWidth, windowHeight := w.size()

	newX := ((width - windowWidth) / 2) + x
	newY := ((height - windowHeight) / 2) + y

	// Place the window at the center of the monitor
	w.move(newX, newY)
}

func (w *linuxWebviewWindow) restore() {
	// restore window to normal size
	// FIXME: never called!  - remove from webviewImpl interface
}

func newWindowImpl(parent *WebviewWindow) *linuxWebviewWindow {
	//	(*C.struct__GtkWidget)(m.native)
	//var menubar *C.struct__GtkWidget
	result := &linuxWebviewWindow{
		application: getNativeApplication().application,
		parent:      parent,
		//		menubar:     menubar,
	}
	return result
}

func (w *linuxWebviewWindow) setMinMaxSize(minWidth, minHeight, maxWidth, maxHeight int) {
	// Setting geometry hints as opposed to hard limits based on physical size of the monitor
	// using the monitor size as limits breaks when monitors are not scaled to 100%
	windowSetGeometryHints(w.window, minWidth, minHeight, maxWidth, maxHeight)
}

func (w *linuxWebviewWindow) setMinSize(width, height int) {
	w.setMinMaxSize(width, height, w.parent.options.MaxWidth, w.parent.options.MaxHeight)
}

func (w *linuxWebviewWindow) getBorderSizes() *LRTB {
	return &LRTB{}
}

func (w *linuxWebviewWindow) setMaxSize(width, height int) {
	w.setMinMaxSize(w.parent.options.MinWidth, w.parent.options.MinHeight, width, height)
}

func (w *linuxWebviewWindow) setRelativePosition(x, y int) {
	mx, my, _, _, _ := w.getCurrentMonitorGeometry()
	w.move(x+mx, y+my)
}

func (w *linuxWebviewWindow) width() int {
	width, _ := w.size()
	return width
}

func (w *linuxWebviewWindow) height() int {
	_, height := w.size()
	return height
}

func (w *linuxWebviewWindow) setPosition(x int, y int) {
	// Set the window's absolute position
	w.move(x, y)
}

func (w *linuxWebviewWindow) applyScreenPlacement() {
	// Read the placement fields in place. Copying the whole struct would also
	// read DisableResize without resizableLock.
	opts := &w.parent.options
	if opts.Screen != nil {
		if opts.InitialPosition == WindowCentered {
			w.centerOnScreen(opts.Screen)
		} else {
			workArea := opts.Screen.WorkArea
			w.setPosition(workArea.X+opts.X, workArea.Y+opts.Y)
		}
	} else if opts.InitialPosition == WindowCentered {
		w.center()
	} else {
		w.setRelativePosition(opts.X, opts.Y)
	}
}

func (w *linuxWebviewWindow) centerOnScreen(screen *Screen) {
	workArea := screen.WorkArea
	width, height := w.size()
	x := workArea.X + (workArea.Width-width)/2
	y := workArea.Y + (workArea.Height-height)/2
	w.setPosition(x, y)
}

func (w *linuxWebviewWindow) bounds() Rect {
	// DOTO: do it in a single step + proper DPI scaling
	x, y := w.position()
	width, height := w.size()

	return Rect{
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
	}
}

func (w *linuxWebviewWindow) setBounds(bounds Rect) {
	// DOTO: do it in a single step + proper DPI scaling
	w.move(bounds.X, bounds.Y)
	w.setSize(bounds.Width, bounds.Height)

}

func (w *linuxWebviewWindow) physicalBounds() Rect {
	// TODO: proper DPI scaling
	return w.bounds()
}

func (w *linuxWebviewWindow) setPhysicalBounds(physicalBounds Rect) {
	// TODO: proper DPI scaling
	w.setBounds(physicalBounds)
}

func (w *linuxWebviewWindow) setMenu(menu *Menu) {
	if w.window != nilPointer {
		// Realised window: swap the menu bar in place. A destroyed window has
		// no widgets left to change.
		if !w.parent.isDestroyed() {
			InvokeSync(func() {
				w.replaceMenuBar(menu)
			})
		}
		return
	}
	// Not realised yet: run() builds the menu bar from options.Linux.Menu.
	if menu == nil {
		w.gtkmenu = nilPointer
		return
	}
	// NewMenu leaves impl nil until Update. Callers must not have to know
	// that sequence: initialize on the GTK thread before reading native (#6232).
	InvokeSync(func() {
		menu.Update()
	})
	impl, ok := menu.impl.(*linuxMenu)
	if !ok || impl == nil {
		return
	}
	w.gtkmenu = impl.native
}

func (w *linuxWebviewWindow) setMenuActions(enabled bool) {
	if w.menuActionsDisabled == !enabled {
		return
	}
	setWindowMenuActions(w.window, enabled)
	w.menuActionsDisabled = !enabled
}

// replaceMenuBar shows menu as the menu bar of a realised window, replacing
// the bar it had, or removes the bar when menu is nil. The previous explicit
// menu's accelerators are unregistered unless another window or the
// application menu still uses that menu. GTK thread only.
func (w *linuxWebviewWindow) replaceMenuBar(menu *Menu) {
	w.setMenuActions(menu != nil)
	previous := w.menuInstalled
	style := w.parent.options.Linux.MenuStyle
	if w.menubar != nilPointer {
		windowDetachMenuBar(w.window, w.vbox, w.menubar, style)
		w.menubar = nilPointer
	}
	w.gtkmenu = nilPointer
	w.menuInstalled = nil
	if previous != nil && !menuInUseElsewhere(previous, w.parent) {
		clearMenuAccelerators(previous)
	}
	if menu == nil {
		return
	}
	w.gtkmenu = windowMenuNative(menu)
	if w.gtkmenu == nilPointer {
		return
	}
	w.menubar = windowAttachMenuBar(w.window, w.vbox, w.gtkmenu, style)
	w.menuInstalled = menu
}

// menuInUseElsewhere reports whether menu is the application menu or the
// explicit menu of a window other than self. Its accelerators must stay
// registered then. GTK thread only.
func menuInUseElsewhere(menu *Menu, self *WebviewWindow) bool {
	if globalApplication == nil {
		return false
	}
	if globalApplication.applicationMenu == menu {
		return true
	}
	globalApplication.windowsLock.RLock()
	defer globalApplication.windowsLock.RUnlock()
	for _, win := range globalApplication.windows {
		if other, ok := win.(*WebviewWindow); ok && other != self && other.options.Linux.Menu == menu {
			return true
		}
	}
	return false
}

// clearMenuAccelerators unregisters the accelerators of every item in menu,
// submenus included.
func clearMenuAccelerators(menu *Menu) {
	for _, item := range menu.items {
		unregisterMenuItemAccelerator(item.id)
		if item.submenu != nil {
			clearMenuAccelerators(item.submenu)
		}
	}
}

func (w *linuxWebviewWindow) run() {
	if w.parent.options.NativeContent != nil {
		w.runNativeContent()
		return
	}
	for eventId := range w.parent.eventListeners {
		w.on(eventId)
	}

	if w.moveDebouncer == nil {
		debounceMS := w.parent.options.Linux.WindowDidMoveDebounceMS
		if debounceMS == 0 {
			debounceMS = 50 // Default value
		}
		w.moveDebouncer = debounce.New(time.Duration(debounceMS) * time.Millisecond)
	}
	if w.resizeDebouncer == nil {
		debounceMS := w.parent.options.Linux.WindowDidMoveDebounceMS
		if debounceMS == 0 {
			debounceMS = 50 // Default value
		}
		w.resizeDebouncer = debounce.New(time.Duration(debounceMS) * time.Millisecond)
	}

	// Register the capabilities
	globalApplication.capabilities = capabilities.NewCapabilities()

	app := getNativeApplication()

	var menu = w.parent.options.Linux.Menu
	if menu == nil && !w.parent.menuRemoved {
		menu = globalApplication.applicationMenu
	}
	if menu != nil {
		// Explicit window menu takes priority
		InvokeSync(func() {
			w.gtkmenu = windowMenuNative(menu)
		})
	} else if w.parent.options.UseApplicationMenu && !w.parent.menuRemoved && globalApplication.applicationMenu != nil {
		// Use the global application menu if opted in
		InvokeSync(func() {
			w.gtkmenu = windowMenuNative(globalApplication.applicationMenu)
		})
	}

	w.window, w.webview, w.vbox, w.menubar = windowNew(app.application, w.gtkmenu, w.parent.options.Linux.MenuStyle, w.parent.id, w.parent.options.Linux.WebviewGpuPolicy)
	if explicit := w.parent.options.Linux.Menu; explicit != nil && w.menubar != nilPointer {
		w.menuInstalled = explicit
	}
	if w.parent.menuRemoved {
		w.setMenuActions(false)
	}
	app.registerWindow(w.window, w.parent.id) // record our mapping
	w.connectSignals()
	if w.parent.options.EnableFileDrop {
		w.enableDND()
	} else {
		w.disableDND()
	}
	title := w.parent.options.Title
	if title == "" {
		title = w.parent.options.Name
	}
	w.setTitle(title)
	w.setIcon(app.icon)
	w.setAlwaysOnTop(w.parent.options.AlwaysOnTop)
	w.setResizable(w.parent.Resizable())
	// Set min/max size with defaults
	// Default min: 1x1 (smallest possible)
	// Default max: 0x0 (uses screen size)
	minWidth := w.parent.options.MinWidth
	if minWidth == 0 {
		minWidth = 1
	}
	minHeight := w.parent.options.MinHeight
	if minHeight == 0 {
		minHeight = 1
	}
	maxWidth := w.parent.options.MaxWidth
	maxHeight := w.parent.options.MaxHeight

	w.setMinMaxSize(minWidth, minHeight, maxWidth, maxHeight)
	w.setDefaultSize(w.parent.options.Width, w.parent.options.Height)
	w.setSize(w.parent.options.Width, w.parent.options.Height)
	w.setZoom(w.parent.options.Zoom)
	if w.parent.options.BackgroundType != BackgroundTypeSolid {
		w.setTransparent()
		w.setBackgroundColour(w.parent.options.BackgroundColour)
	} else if w.parent.options.BackgroundColour.Alpha == 255 {
		// Pin the webview's base colour for a solid window with an explicit opaque
		// background, here — before setURL() below starts the first paint. WebKitGTK
		// latches the base as the accelerated-compositing clear colour at first
		// composite and does NOT refresh it from a later set_background_color call,
		// so a base left at the WebKitGTK default (opaque white) is briefly exposed
		// whenever the compositor re-tiles during animation: a periodic light flash
		// on a dark page. (The page's own runtime theme repaint arrives after that
		// first composite, so it can't fix the already-latched clear colour — the
		// colour must be set now.) A zero/non-opaque colour is left to the WebKitGTK
		// default so a solid window is never made accidentally see-through.
		w.setBackgroundColour(w.parent.options.BackgroundColour)
	}

	w.setFrameless(w.parent.options.Frameless)

	w.applyScreenPlacement()

	switch w.parent.options.StartState {
	case WindowStateMaximised:
		w.maximise()
	case WindowStateMinimised:
		w.minimise()
	case WindowStateFullscreen:
		w.fullscreen()
	case WindowStateNormal:
	}

	// Ignore mouse events if requested
	w.setIgnoreMouseEvents(w.parent.options.IgnoreMouseEvents)

	startURL, err := assetserver.GetStartURL(w.parent.options.URL)
	if err != nil {
		globalApplication.handleFatalError(err)
	}

	w.setURL(startURL)
	w.parent.OnWindowEvent(events.Linux.WindowLoadFinished, func(_ *WindowEvent) {
		gtkDispatch(func() {
			if w.parent.options.JS != "" {
				w.execJS(w.parent.options.JS)
			}
			if w.parent.options.CSS != "" {
				js := fmt.Sprintf("(function() { var style = document.createElement('style'); style.appendChild(document.createTextNode('%s')); document.head.appendChild(style); })();", w.parent.options.CSS)
				w.execJS(js)
			}
		})
	})

	w.parent.RegisterHook(events.Linux.WindowLoadFinished, func(e *WindowEvent) {
		// Inject runtime core and EnableFileDrop flag together
		js := runtime.Core(globalApplication.impl.GetFlags(globalApplication.options))
		js += fmt.Sprintf("window._wails.flags.enableFileDrop=%v;", w.parent.options.EnableFileDrop)
		js += fmt.Sprintf("if(window._wails&&window._wails.flags)window._wails.flags.frameless=%v;", w.parent.options.Frameless)
		js += fmt.Sprintf("if(window._wails&&window._wails.setResizable)window._wails.setResizable(%v);", w.parent.Resizable())
		w.execJS(js)
	})
	if w.parent.options.HTML != "" {
		w.setHTML(w.parent.options.HTML)
	}
	if !w.parent.options.Hidden {
		w.show()
		w.applyScreenPlacement()
	} else {
		w.placeOnShow = true
	}
	if w.parent.options.DevToolsEnabled || globalApplication.isDebugMode {
		w.enableDevTools()
		if w.parent.options.OpenInspectorOnStartup {
			w.openDevTools()
		}
	}
}

func (w *linuxWebviewWindow) nativeWindow() unsafe.Pointer {
	return unsafe.Pointer(w.window)
}

func (w *linuxWebviewWindow) attachModal(modalWindow *WebviewWindow) {
	// Modal windows are not supported on Linux
}

func (w *linuxWebviewWindow) print() error {
	w.execJS("window.print();")
	return nil
}

func (w *linuxWebviewWindow) handleKeyEvent(acceleratorString string) {
	if !w.parent.processKeyBinding(acceleratorString) {
		// No registered binding: apply built-in editing command fallbacks so that
		// standard shortcuts work even in fresh projects without an Edit menu.
		switch acceleratorString {
		case "Ctrl+Z":
			w.undo()
		case "Ctrl+Shift+Z":
			w.redo()
		}
	}
}

// SetMinimiseButtonState is unsupported on Linux
func (w *linuxWebviewWindow) setMinimiseButtonState(state ButtonState) {}

// SetMaximiseButtonState is unsupported on Linux
func (w *linuxWebviewWindow) setMaximiseButtonState(state ButtonState) {}

// SetCloseButtonState is unsupported on Linux
func (w *linuxWebviewWindow) setCloseButtonState(state ButtonState) {}

// SetFullscreenButtonState is unsupported on Linux
func (w *linuxWebviewWindow) setFullscreenButtonState(state ButtonState) {}

func (w *linuxWebviewWindow) isIgnoreMouseEvents() bool {
	return w.ignoreMouseEvents
}

func (w *linuxWebviewWindow) setIgnoreMouseEvents(ignore bool) {
	w.ignoreMouse(w.ignoreMouseEvents)
}

func (w *linuxWebviewWindow) show() {
	// Linux implementation is robust - window shows immediately
	// This is the preferred pattern that Windows should follow
	w.windowShow()
	if w.placeOnShow {
		w.placeOnShow = false
		w.applyScreenPlacement()
	}
}

func (w *linuxWebviewWindow) hide() {
	// Save position before hiding (consistent with CGO implementation)
	w.lastX, w.lastY = w.position()
	w.windowHide()
}

func (w *linuxWebviewWindow) showMenuBar()                      {}
func (w *linuxWebviewWindow) hideMenuBar()                      {}
func (w *linuxWebviewWindow) toggleMenuBar()                    {}
func (w *linuxWebviewWindow) snapAssist()                       {} // No-op on Linux
func (w *linuxWebviewWindow) setContentProtection(enabled bool) {}
func (w *linuxWebviewWindow) setNonClientHitTestRegions([]nonClientHitTestRegion) {
}

func (w *linuxWebviewWindow) flash(_ bool) {}

func (w *linuxWebviewWindow) zoomReset() {
	w.setZoom(1.0)
}

// getLinuxWebviewWindow safely extracts a linuxWebviewWindow from a Window interface
func getLinuxWebviewWindow(window Window) *linuxWebviewWindow {
	if window == nil {
		return nil
	}

	webviewWindow, ok := window.(*WebviewWindow)
	if !ok {
		return nil
	}

	lw, ok := webviewWindow.impl.(*linuxWebviewWindow)
	if !ok {
		return nil
	}

	return lw
}

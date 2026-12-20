//go:build cef && linux

package application

/*
#cgo pkg-config: gtk4
#cgo LDFLAGS: -lX11

#include <stdlib.h>
#include "cef_shim_linux.h"
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/assetserver"

	"github.com/wailsapp/wails/v3/internal/runtime"
)

// A CEF window on Linux is a GTK4 toplevel with an X child window inside it,
// and a CEF browser parented to that child. Both live in cef_shim_linux.c: the
// browser needs an X window with the display's default visual, which GTK will
// not give us, so the window and the child are made together rather than the
// window here and the child there.
//
// The toolkit is GTK4, matching the default Linux build. None of that build's
// GTK code is reachable from here - every Linux GTK file in the package is
// tagged !cef - so this is a fresh implementation that happens to use the same
// toolkit.

var (
	cefWindowRegistryLock sync.RWMutex
	cefWindowRegistry     = map[uint]*cefWebviewWindow{}
)

func cefWindowByID(id uint) *cefWebviewWindow {
	cefWindowRegistryLock.RLock()
	defer cefWindowRegistryLock.RUnlock()
	return cefWindowRegistry[id]
}

// cefAllWindows returns every live window. The application uses it to answer
// questions that belong to the toolkit rather than the window manager.
func cefAllWindows() []*cefWebviewWindow {
	cefWindowRegistryLock.RLock()
	defer cefWindowRegistryLock.RUnlock()
	windows := make([]*cefWebviewWindow, 0, len(cefWindowRegistry))
	for _, w := range cefWindowRegistry {
		windows = append(windows, w)
	}
	return windows
}

// newWindowImpl creates a webview window implementation backed by a CEF
// browser hosted in a GTK4 window.
func newWindowImpl(parent *WebviewWindow) *cefWebviewWindow {
	w := &cefWebviewWindow{parent: parent}
	cefWindowRegistryLock.Lock()
	cefWindowRegistry[parent.id] = w
	cefWindowRegistryLock.Unlock()
	return w
}

type cefWebviewWindow struct {
	parent *WebviewWindow

	// handle points at the C side wails_window_t that ties the GTK toplevel,
	// the X child and the browser together. Only touched on the main thread.
	handle unsafe.Pointer

	browserReady bool
	// runtimeReady records whether the Wails JavaScript runtime has been
	// announced to the parent window.
	runtimeReady bool
	// pendingJS holds JavaScript submitted before the browser existed.
	pendingJS []string

	// menu is this window's own menu, if it was given one. A window without
	// one shows the application menu instead.
	menu *Menu
}

func cstr(s string) *C.char { return C.CString(s) }

func freeStr(p *C.char) { C.free(unsafe.Pointer(p)) }

func (w *cefWebviewWindow) run() {
	options := w.parent.options

	title := cstr(options.Title)
	defer freeStr(title)

	frameless := C.int(0)
	if options.Frameless {
		frameless = 1
	}

	width := options.Width
	if width <= 0 {
		width = 800
	}
	height := options.Height
	if height <= 0 {
		height = 600
	}

	w.handle = C.wails_cef_window_create(C.uint(w.parent.id), C.int(width),
		C.int(height), title, frameless)
	if w.handle == nil {
		globalApplication.fatal("cef: unable to create window")
		return
	}

	if options.DisableResize {
		C.wails_cef_window_set_resizable(w.handle, 0)
	}
	if options.AlwaysOnTop {
		C.wails_cef_window_set_always_on_top(w.handle, 1)
	}
	if options.EnableFileDrop {
		C.wails_cef_window_enable_drops(w.handle)
	}
	if options.MinWidth > 0 || options.MinHeight > 0 {
		w.setMinSize(options.MinWidth, options.MinHeight)
	}
	if options.MaxWidth > 0 || options.MaxHeight > 0 {
		w.setMaxSize(options.MaxWidth, options.MaxHeight)
	}

	// The window must be on screen before the browser is attached: CEF paints
	// into an X child of it, and a child of an unmapped window is not shown
	// when the parent later is.
	if !options.Hidden {
		C.wails_cef_window_show(w.handle)
	}

	// Placement, in the same order the system webview backend decides it: a
	// screen named in the options wins, then centring, then the position asked
	// for.
	switch {
	case options.Screen != nil && options.InitialPosition == WindowCentered:
		w.centerOnScreen(options.Screen)
	case options.Screen != nil:
		area := options.Screen.WorkArea
		w.setPosition(area.X+options.X, area.Y+options.Y)
	case options.InitialPosition == WindowCentered:
		w.center()
	default:
		if options.X != 0 || options.Y != 0 {
			w.setPosition(options.X, options.Y)
		}
	}

	w.attachMenu()

	// CEF cannot create browsers until its context is initialised. Windows
	// created before that point are queued and created from the callback.
	if cefContextReady {
		w.createBrowser()
	} else {
		cefPending = append(cefPending, w)
	}
}

// createBrowser attaches a CEF browser to the window. Main thread only.
func (w *cefWebviewWindow) createBrowser() {
	if w.handle == nil {
		return // closed while it waited for CEF
	}
	startURL, err := assetserver.GetStartURL(w.parent.options.URL)
	if err != nil {
		w.parent.Error("cef: cannot resolve start URL: %s", err)
		return
	}
	url := cstr(startURL)
	defer freeStr(url)

	globalApplication.debug("cef: creating browser", "id", w.parent.id, "url", startURL)
	if C.wails_cef_browser_create(w.handle, url) != 1 {
		w.parent.Error("cef: failed to create browser")
	}
}

// onBrowserCreated runs when CEF reports the browser is live.
func (w *cefWebviewWindow) onBrowserCreated() {
	globalApplication.debug("cef: browser created", "id", w.parent.id)
	w.browserReady = true

	for _, js := range w.pendingJS {
		w.execJSNow(js)
	}
	w.pendingJS = nil

	if js := w.parent.options.JS; js != "" {
		w.execJSNow(js)
	}
	if w.parent.options.EnableFileDrop {
		// Now that the browser's windows exist, take XDND away from them: an
		// XDND source picks the deepest aware window, and Chromium marks one
		// deeper than the toplevel GTK is listening on.
		C.wails_cef_window_claim_drops(w.handle)
	}

	if !w.parent.options.Hidden {
		C.wails_cef_window_show(w.handle)
	}
}

// onLoadEnd runs when the main frame has finished loading.
//
// The Wails JavaScript runtime announces itself with "wails:runtime:ready"
// over the host webview's message bridge (WebView2's chrome.webview or
// WKWebView's messageHandlers). CEF exposes neither, so the page has no way to
// send it and the window would queue every outbound call forever. The main
// frame finishing its load is the equivalent signal here.
func (w *cefWebviewWindow) onLoadEnd() {
	// The window can be active before there is a browser to give focus to, and
	// Chromium does not keep what it is told before it has a page.
	if w.handle != nil && C.wails_cef_window_is_focused(w.handle) == 1 {
		C.wails_cef_browser_set_focus(w.handle, 1)
	}
	w.injectRuntimeState()
	if w.runtimeReady {
		return
	}
	w.runtimeReady = true
	w.parent.HandleMessage("wails:runtime:ready")
}

func (w *cefWebviewWindow) injectRuntimeState() {
	flags := globalApplication.impl.GetFlags(globalApplication.options)
	if flags == nil {
		flags = map[string]any{}
	}
	flags["enableFileDrop"] = w.parent.options.EnableFileDrop
	flags["frameless"] = w.parent.options.Frameless

	encoded, err := json.Marshal(flags)
	if err != nil {
		w.parent.Error("cef: could not encode runtime flags: %s", err)
		return
	}
	// cefWindowID tells the injected message bridge which window it belongs
	// to; see cef_bridge.go.
	// The environment matters as much as the flags: without it IsLinux, IsMac
	// and IsWindows all answer false in the JavaScript runtime, so anything
	// keyed on the platform - application code included - is quietly wrong.
	// ConfigReady then tells the parts of the runtime that already gave up
	// looking to try again: a CEF build injects once the document has loaded,
	// by which time those modules have evaluated and found nothing.
	w.execJS(fmt.Sprintf(
		"window._wails=window._wails||{};window._wails.cefWindowID=%d;"+
			"window._wails.flags=Object.assign(window._wails.flags||{},%s);",
		w.parent.id, encoded) + runtime.Environment() + runtime.ConfigReady())
}

func (w *cefWebviewWindow) execJSNow(js string) {
	code := cstr(js)
	defer freeStr(code)
	C.wails_cef_exec_js(w.handle, code)
}

// --- content --------------------------------------------------------------

func (w *cefWebviewWindow) setURL(url string) {
	if w.handle == nil {
		return
	}
	target, err := assetserver.GetStartURL(url)
	if err != nil {
		w.parent.Error("cef: cannot resolve URL: %s", err)
		return
	}
	c := cstr(target)
	defer freeStr(c)
	C.wails_cef_browser_load_url(w.handle, c)
}

func (w *cefWebviewWindow) execJS(js string) {
	if w.handle == nil {
		return
	}
	if !w.browserReady {
		w.pendingJS = append(w.pendingJS, js)
		return
	}
	w.execJSNow(js)
}

func (w *cefWebviewWindow) setHTML(html string) {
	// CEF has no direct "load this string" call that keeps the wails:// origin,
	// and a data: URL would lose it - and with it the runtime. Writing the
	// document from script keeps the page where it is.
	encoded, err := json.Marshal(html)
	if err != nil {
		w.parent.Error("cef: could not encode HTML: %s", err)
		return
	}
	w.execJS(fmt.Sprintf("document.open();document.write(%s);document.close();", encoded))
}

func (w *cefWebviewWindow) reload() {
	if w.handle == nil {
		return
	}
	C.wails_cef_reload(w.handle, 0)
}

func (w *cefWebviewWindow) forceReload() {
	if w.handle == nil {
		return
	}
	C.wails_cef_reload(w.handle, 1)
}

// --- lifetime -------------------------------------------------------------

func (w *cefWebviewWindow) destroy() {
	w.close()
}

func (w *cefWebviewWindow) close() {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_destroy(w.handle)
	w.handle = nil
	w.browserReady = false

	cefWindowRegistryLock.Lock()
	delete(cefWindowRegistry, w.parent.id)
	remaining := len(cefWindowRegistry)
	cefWindowRegistryLock.Unlock()
	quitAfterLastWindow(remaining)
}

// --- geometry -------------------------------------------------------------

func (w *cefWebviewWindow) setTitle(title string) {
	if w.handle == nil {
		return
	}
	c := cstr(title)
	defer freeStr(c)
	C.wails_cef_window_set_title(w.handle, c)
}

func (w *cefWebviewWindow) setSize(width, height int) {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_set_size(w.handle, C.int(width), C.int(height))
}

func (w *cefWebviewWindow) size() (int, int) {
	if w.handle == nil {
		return w.parent.options.Width, w.parent.options.Height
	}
	var width, height C.int
	C.wails_cef_window_get_size(w.handle, &width, &height)
	return int(width), int(height)
}

func (w *cefWebviewWindow) width() int {
	width, _ := w.size()
	return width
}

func (w *cefWebviewWindow) height() int {
	_, height := w.size()
	return height
}

func (w *cefWebviewWindow) position() (int, int) {
	if w.handle == nil {
		return 0, 0
	}
	var x, y C.int
	C.wails_cef_window_get_position(w.handle, &x, &y)
	return int(x), int(y)
}

func (w *cefWebviewWindow) setPosition(x int, y int) {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_set_position(w.handle, C.int(x), C.int(y))
}

func (w *cefWebviewWindow) relativePosition() (int, int) { return w.position() }

func (w *cefWebviewWindow) setRelativePosition(x, y int) { w.setPosition(x, y) }

func (w *cefWebviewWindow) bounds() Rect {
	x, y := w.position()
	width, height := w.size()
	return Rect{X: x, Y: y, Width: width, Height: height}
}

func (w *cefWebviewWindow) setBounds(bounds Rect) {
	w.setPosition(bounds.X, bounds.Y)
	w.setSize(bounds.Width, bounds.Height)
}

// GTK reports sizes in device-independent pixels and applies integer scaling
// itself, so the physical bounds are the same numbers on this backend.
func (w *cefWebviewWindow) physicalBounds() Rect { return w.bounds() }

func (w *cefWebviewWindow) setPhysicalBounds(bounds Rect) { w.setBounds(bounds) }

func (w *cefWebviewWindow) setMinSize(width, height int) {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_set_min_size(w.handle, C.int(width), C.int(height))
}

func (w *cefWebviewWindow) setMaxSize(width, height int) {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_set_max_size(w.handle, C.int(width), C.int(height))
}

// --- visibility and state -------------------------------------------------

func (w *cefWebviewWindow) show() {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_show(w.handle)
}

func (w *cefWebviewWindow) hide() {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_hide(w.handle)
}

func (w *cefWebviewWindow) isVisible() bool {
	if w.handle == nil {
		return false
	}
	return C.wails_cef_window_is_visible(w.handle) == 1
}

func (w *cefWebviewWindow) minimise() {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_minimise(w.handle)
}

func (w *cefWebviewWindow) unminimise() {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_unminimise(w.handle)
}

func (w *cefWebviewWindow) maximise() {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_maximise(w.handle)
}

func (w *cefWebviewWindow) unmaximise() {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_unmaximise(w.handle)
}

func (w *cefWebviewWindow) fullscreen() {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_fullscreen(w.handle)
}

func (w *cefWebviewWindow) unfullscreen() {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_unfullscreen(w.handle)
}

// isMinimised has no direct answer under GTK4, which reports maximised and
// fullscreen but not minimised. A window that is not visible and not otherwise
// accounted for is the closest honest reading.
func (w *cefWebviewWindow) isMinimised() bool {
	if w.handle == nil {
		return false
	}
	return !w.isVisible()
}

func (w *cefWebviewWindow) isMaximised() bool {
	if w.handle == nil {
		return false
	}
	return C.wails_cef_window_is_maximised(w.handle) == 1
}

func (w *cefWebviewWindow) isFullscreen() bool {
	if w.handle == nil {
		return false
	}
	return C.wails_cef_window_is_fullscreen(w.handle) == 1
}

func (w *cefWebviewWindow) isNormal() bool {
	return !w.isMinimised() && !w.isMaximised() && !w.isFullscreen()
}

func (w *cefWebviewWindow) setResizable(resizable bool) {
	if w.handle == nil {
		return
	}
	value := C.int(0)
	if resizable {
		value = 1
	}
	C.wails_cef_window_set_resizable(w.handle, value)
}

func (w *cefWebviewWindow) setAlwaysOnTop(alwaysOnTop bool) {
	if w.handle == nil {
		return
	}
	value := C.int(0)
	if alwaysOnTop {
		value = 1
	}
	C.wails_cef_window_set_always_on_top(w.handle, value)
}

func (w *cefWebviewWindow) setBackgroundColour(colour RGBA) {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_set_background_colour(w.handle, C.int(colour.Red),
		C.int(colour.Green), C.int(colour.Blue), C.int(colour.Alpha))
}

func (w *cefWebviewWindow) center() {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_center(w.handle)
}

func (w *cefWebviewWindow) centerOnScreen(screen *Screen) {
	if screen == nil {
		w.center()
		return
	}
	width, height := w.size()
	area := screen.WorkArea
	w.setPosition(area.X+(area.Width-width)/2, area.Y+(area.Height-height)/2)
}

func (w *cefWebviewWindow) focus() {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_focus(w.handle)
	// The browser gets the focus when the window does; see on_window_active. This
	// is for a window that is active already.
	C.wails_cef_browser_set_focus(w.handle, 1)
}

func (w *cefWebviewWindow) isFocused() bool {
	if w.handle == nil {
		return false
	}
	return C.wails_cef_window_is_focused(w.handle) == 1
}

func (w *cefWebviewWindow) getScreen() (*Screen, error) {
	if screen := ScreenNearestDipRect(w.bounds()); screen != nil {
		return screen, nil
	}
	return globalApplication.impl.getPrimaryScreen()
}

func (w *cefWebviewWindow) nativeWindow() unsafe.Pointer {
	if w.handle == nil {
		return nil
	}
	// The X window id of the toplevel, which is what a native handle means on
	// this platform.
	return unsafe.Pointer(uintptr(C.wails_cef_window_xid(w.handle)))
}

// --- menus ----------------------------------------------------------------

// setMenu gives this window its own menu bar, in place of the application one.
func (w *cefWebviewWindow) setMenu(menu *Menu) {
	if w.handle == nil {
		return
	}
	w.menu = menu
	w.attachMenu()
}

// resolveMenu decides which menu this window shows, in the order the default
// Linux build decides it: a menu set on the window wins, then one named in the
// window's options, then the application menu.
//
// It is resolved when the window is built rather than when the application menu
// is set, because SetApplicationMenu only reaches the platform if the
// application is already running - an application that sets its menu before
// Run() would otherwise get no menu bar at all.
func (w *cefWebviewWindow) resolveMenu() *Menu {
	if w.menu != nil {
		return w.menu
	}
	if menu := w.parent.options.Linux.Menu; menu != nil {
		return menu
	}
	return globalApplication.applicationMenu
}

// attachMenu puts whichever menu this window should show on it.
//
// It deliberately does not call Menu.Update(): this is reached from
// impl.update(), and Update delegates to impl.update(), so calling it here
// would loop until the stack ran out - which showed up as an application that
// started, drew a black window and then did nothing at all.
func (w *cefWebviewWindow) attachMenu() {
	if w.handle == nil {
		return
	}
	menu := w.resolveMenu()
	if menu == nil {
		C.wails_cef_window_set_menubar(w.handle, nil)
		return
	}
	C.wails_cef_window_set_menubar(w.handle, cefMenuModel(menu))
}

func (w *cefWebviewWindow) showMenuBar() {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_set_menubar_visible(w.handle, 1)
}

func (w *cefWebviewWindow) hideMenuBar() {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_set_menubar_visible(w.handle, 0)
}

func (w *cefWebviewWindow) toggleMenuBar() {
	if w.handle == nil {
		return
	}
	if C.wails_cef_window_menubar_visible(w.handle) == 1 {
		w.hideMenuBar()
		return
	}
	w.showMenuBar()
}

// openContextMenu pops a menu up over the browser, at the point the runtime
// reports the right click at.
func (w *cefWebviewWindow) openContextMenu(menu *Menu, data *ContextMenuData) {
	if w.handle == nil || menu == nil {
		return
	}
	C.wails_cef_window_context_menu(w.handle, cefMenuModel(menu),
		C.int(data.X), C.int(data.Y))
}

// --- zoom -----------------------------------------------------------------

func (w *cefWebviewWindow) getZoom() float64 {
	if w.handle == nil {
		return 1.0
	}
	return zoomLevelToFactor(float64(C.wails_cef_get_zoom(w.handle)))
}

func (w *cefWebviewWindow) setZoom(zoom float64) {
	if w.handle == nil {
		return
	}
	C.wails_cef_set_zoom(w.handle, C.double(zoomFactorToLevel(zoom)))
}

func (w *cefWebviewWindow) zoomReset() { w.setZoom(1.0) }
func (w *cefWebviewWindow) zoomIn()    { w.setZoom(w.getZoom() * 1.1) }
func (w *cefWebviewWindow) zoomOut()   { w.setZoom(w.getZoom() / 1.1) }
func (w *cefWebviewWindow) zoom()      { w.zoomReset() }

func (w *cefWebviewWindow) openDevTools() {
	if w.handle == nil {
		return
	}
	C.wails_cef_open_devtools(w.handle)
}

// --- not implemented ------------------------------------------------------
//
// These are the gaps a CEF build on Linux has against the default build. They
// are listed rather than quietly approximated so that the shortfall is visible
// here and in the CEF guide.

// on registers interest in a window event. Nothing is needed here: the shim
// reports every event it knows about unconditionally, as the default Linux
// build does.
func (w *cefWebviewWindow) on(eventID uint) {}

func (w *cefWebviewWindow) handleKeyEvent(acceleratorString string) {
	w.parent.processKeyBinding(acceleratorString)
}

func (w *cefWebviewWindow) setFrameless(frameless bool) {
	if w.handle == nil {
		return
	}
	C.wails_cef_window_set_frameless(w.handle, cefBool(frameless))
}

// The clipboard verbs are no-ops in the default Linux build too: the page's own
// editing commands handle them inside the webview.
func (w *cefWebviewWindow) cut()       {}
func (w *cefWebviewWindow) copy()      {}
func (w *cefWebviewWindow) paste()     {}
func (w *cefWebviewWindow) undo()      {}
func (w *cefWebviewWindow) delete()    {}
func (w *cefWebviewWindow) selectAll() {}
func (w *cefWebviewWindow) redo()      {}

// These have no X11 or GTK4 equivalent, and are no-ops in the default Linux
// build as well.
func (w *cefWebviewWindow) setEnabled(enabled bool)                             {}
func (w *cefWebviewWindow) flash(enabled bool)                                  {}
func (w *cefWebviewWindow) getBorderSizes() *LRTB                               { return &LRTB{} }
func (w *cefWebviewWindow) setMinimiseButtonState(state ButtonState)            {}
func (w *cefWebviewWindow) setMaximiseButtonState(state ButtonState)            {}
func (w *cefWebviewWindow) setCloseButtonState(state ButtonState)               {}
func (w *cefWebviewWindow) setFullscreenButtonState(state ButtonState)          {}
func (w *cefWebviewWindow) isIgnoreMouseEvents() bool                           { return false }
func (w *cefWebviewWindow) setIgnoreMouseEvents(ignore bool)                    {}
func (w *cefWebviewWindow) snapAssist()                                         {}
func (w *cefWebviewWindow) setContentProtection(enabled bool)                   {}
func (w *cefWebviewWindow) attachModal(modalWindow *WebviewWindow)              {}
func (w *cefWebviewWindow) setNonClientHitTestRegions([]nonClientHitTestRegion) {}

// cefMoveResizeMove asks for a move rather than a resize.
const cefMoveResizeMove = -1

// The border names the Wails runtime sends - see drag.ts - mapped to the
// GdkSurfaceEdge values the toolkit resizes by. These are the same numbers the
// default Linux build uses, in gdkSurfaceEdgeForBorder.
var cefResizeDirections = map[string]int{
	"nw-resize": 0, // GDK_SURFACE_EDGE_NORTH_WEST
	"n-resize":  1, // GDK_SURFACE_EDGE_NORTH
	"ne-resize": 2, // GDK_SURFACE_EDGE_NORTH_EAST
	"w-resize":  3, // GDK_SURFACE_EDGE_WEST
	"e-resize":  4, // GDK_SURFACE_EDGE_EAST
	"sw-resize": 5, // GDK_SURFACE_EDGE_SOUTH_WEST
	"s-resize":  6, // GDK_SURFACE_EDGE_SOUTH
	"se-resize": 7, // GDK_SURFACE_EDGE_SOUTH_EAST
}

// startDrag hands a frameless window's drag to the window manager. The runtime
// asks for this when the pointer goes down on an element marked as a drag
// handle, which reaches Go over the JavaScript bridge in cef_bridge.go.
func (w *cefWebviewWindow) startDrag() error {
	if w.handle == nil {
		return nil
	}
	C.wails_cef_window_begin_moveresize(w.handle, C.int(cefMoveResizeMove))
	return nil
}

// startResize is asked for on frameless Linux windows, where the runtime draws
// its own resize borders - unlike macOS, where the system handles it and the
// runtime never sends the message.
func (w *cefWebviewWindow) startResize(border string) error {
	if w.handle == nil {
		return nil
	}
	direction, ok := cefResizeDirections[border]
	if !ok {
		return fmt.Errorf("unknown resize border: %q", border)
	}
	C.wails_cef_window_begin_moveresize(w.handle, C.int(direction))
	return nil
}

func (w *cefWebviewWindow) print() error {
	return errors.New("printing is not implemented in CEF mode on Linux")
}

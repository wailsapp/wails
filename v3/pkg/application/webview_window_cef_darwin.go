//go:build cef && !server && darwin

package application

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa

#include <stdlib.h>
#include "cef_shim_darwin.h"
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/wailsapp/wails/v3/internal/runtime"
)

var (
	cefWindowRegistryLock sync.RWMutex
	cefWindowRegistry     = map[uint]*cefWebviewWindow{}
)

func cefWindowByID(id uint) *cefWebviewWindow {
	cefWindowRegistryLock.RLock()
	defer cefWindowRegistryLock.RUnlock()
	return cefWindowRegistry[id]
}

// newWindowImpl creates a webview window implementation backed by a CEF
// browser hosted in a native NSWindow.
func newWindowImpl(parent *WebviewWindow) *cefWebviewWindow {
	w := &cefWebviewWindow{parent: parent}
	cefWindowRegistryLock.Lock()
	cefWindowRegistry[parent.id] = w
	cefWindowRegistryLock.Unlock()

	// A file dragged in from Finder arrives while another application is
	// frontmost, and Chromium treats the page as hidden then: the drop updates
	// the DOM and nothing is painted until an input event happens to arrive.
	// Tell the browser it is active once the drop is through - by then the drag
	// session has ended, and calling into CEF while one is in progress stops the
	// drag reaching the page at all.
	parent.RegisterHook(events.Common.WindowFilesDropped, func(*WindowEvent) {
		InvokeAsync(w.notifyBrowserActive)
	})
	return w
}

type cefWebviewWindow struct {
	parent *WebviewWindow
	cefPage

	// handle points at the C side wails_window_t. It is only touched on the
	// main thread.
	handle unsafe.Pointer

	browserReady bool
	// runtimeReady records whether the Wails JavaScript runtime has been
	// announced to the parent window.
	runtimeReady bool
	// pendingJS holds JavaScript submitted before the browser existed.
	pendingJS []string
}

func cstr(s string) *C.char { return C.CString(s) }

func freeStr(p *C.char) { C.free(unsafe.Pointer(p)) }

// run creates the native window and, once CEF is ready, its browser.
// It always runs on the main thread.
func (w *cefWebviewWindow) run() {
	options := w.parent.options

	title := cstr(options.Title)
	defer freeStr(title)

	frameless := C.int(0)
	if options.Frameless {
		frameless = 1
	}
	resizable := C.int(1)
	if options.DisableResize {
		resizable = 0
	}

	w.handle = C.wails_cef_window_create(
		C.uint(w.parent.id),
		C.int(options.Width), C.int(options.Height),
		title, frameless, resizable,
	)

	if options.MinWidth != 0 || options.MinHeight != 0 {
		C.wails_cef_window_set_min_size(w.handle, C.int(options.MinWidth), C.int(options.MinHeight))
	}
	if options.MaxWidth != 0 || options.MaxHeight != 0 {
		C.wails_cef_window_set_max_size(w.handle, C.int(options.MaxWidth), C.int(options.MaxHeight))
	}
	if options.BackgroundColour != (RGBA{}) {
		c := options.BackgroundColour
		C.wails_cef_window_set_background_colour(w.handle,
			C.int(c.Red), C.int(c.Green), C.int(c.Blue), C.int(c.Alpha))
	}
	if options.AlwaysOnTop {
		C.wails_cef_window_set_always_on_top(w.handle, 1)
	}
	switch options.Mac.Backdrop {
	case MacBackdropTransparent:
		C.wails_cef_window_set_transparent(w.handle)
	case MacBackdropTranslucent:
		C.wails_cef_window_set_translucent(w.handle, C.int(w.backdropMaterial(options.Mac.TranslucentMaterial)))
	}
	if options.InitialPosition == WindowCentered {
		C.wails_cef_window_center(w.handle)
	} else {
		C.wails_cef_window_set_position(w.handle, C.int(options.X), C.int(options.Y))
	}

	// The window must be on screen before the browser is attached: CEF only
	// starts loading once its host view belongs to an ordered-in window.
	if !options.Hidden {
		C.wails_cef_window_show(w.handle)
	}

	switch options.StartState {
	case WindowStateMaximised:
		if w.parent.Resizable() {
			w.maximise()
		}
	case WindowStateMinimised:
		w.minimise()
	case WindowStateFullscreen:
		w.fullscreen()
	case WindowStateNormal:
	}

	// CEF cannot create browsers until its context is initialised. Windows
	// created before that point are queued and created from the callback.
	if cefContextReady {
		w.createBrowser()
	} else {
		cefPending = append(cefPending, w)
	}
}

// backdropMaterial is the material for the translucent backdrop's effect view.
// A value that is not a material is reported and leaves AppKit's default, as
// in the system webview backend.
func (w *cefWebviewWindow) backdropMaterial(m NSVisualEffectMaterial) int {
	material, known := effectViewMaterial(m)
	if !known {
		globalApplication.warning("window %d: Mac.TranslucentMaterial %d is not a macOS backdrop material; using the default", w.parent.id, int(m))
	}
	return material
}

// createBrowser attaches a CEF browser to the window. Main thread only.
func (w *cefWebviewWindow) createBrowser() {
	if w.handle == nil {
		return // closed while it waited for CEF
	}
	startURL, err := w.startURL()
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
	if next := w.nextURL; next != "" {
		w.nextURL = ""
		w.setURL(next)
	}

	for _, js := range w.pendingJS {
		w.execJSNow(js)
	}
	w.pendingJS = nil

	if js := w.parent.options.JS; js != "" {
		w.execJSNow(js)
	}
	if !w.parent.options.Hidden && w.parent.options.StartState != WindowStateMinimised {
		C.wails_cef_window_show(w.handle)
	}
	w.parent.emit(events.Common.WindowDidMove)
}

// onLoadEnd runs when the main frame has finished loading.
//
// The Wails JavaScript runtime announces itself with "wails:runtime:ready"
// over the host webview's message bridge (WebView2's chrome.webview or
// WKWebView's messageHandlers). CEF exposes neither, so the page has no way to
// send it and the window would queue every outbound call forever. The main
// frame finishing its load is the equivalent signal here.
func (w *cefWebviewWindow) onLoadEnd() {
	w.injectRuntimeState()
	w.applyPageOptions(!w.runtimeReady)
	if w.runtimeReady {
		return
	}
	w.runtimeReady = true
	w.parent.HandleMessage("wails:runtime:ready")
}

// injectRuntimeState publishes the flags the shared runtime reads. The system
// webview builds inject them along with the runtime itself; a CEF build serves
// the runtime over wails:// instead, so without this window._wails.flags is
// empty and everything guarded by a flag - file drops among them - behaves as
// though it were unset. Runs on every load, since a navigation replaces them.
// notifyBrowserActive tells CEF the browser is on screen and active. A file
// dragged from Finder arrives while another application is frontmost, and the
// page is treated as hidden then, so the drop updates the DOM but nothing is
// painted until an input event arrives.
func (w *cefWebviewWindow) notifyBrowserActive() {
	if w.handle != nil {
		C.wails_cef_browser_set_focus(w.handle, 1)
	}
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
	// The environment matters as much as the flags: without it IsMac,
	// IsWindows and IsLinux all answer false in the JavaScript runtime, so
	// anything the page keys on the platform - including application code
	// calling them - is quietly wrong. The system webview builds get it from
	// runtime.Core; a CEF build serves the runtime over wails:// and has to
	// publish it here. ConfigReady then tells the parts of the runtime that
	// already gave up looking to try again.
	w.execJS(fmt.Sprintf(
		"window._wails=window._wails||{};window._wails.cefWindowID=%d;"+
			"window._wails.flags=Object.assign(window._wails.flags||{},%s);",
		w.parent.id, encoded) + runtime.Environment() + runtime.ConfigReady())

	if w.parent.options.EnableFileDrop {
		w.execJS(cefFileDropListener)
	}

	// A load resets the browser's idea of being on screen, and until it is told
	// otherwise the page sits at visibilityState "hidden": Chromium then stops
	// painting it, so anything the application draws while it is not the
	// frontmost window - a dropped file, an event from Go - does not appear
	// until an input event happens to arrive.
	if !w.parent.options.Hidden {
		w.notifyBrowserActive()
	}
}

func (w *cefWebviewWindow) execJSNow(js string) {
	code := cstr(js)
	defer freeStr(code)
	C.wails_cef_exec_js(w.handle, code)
}

// --- webviewWindowImpl ----------------------------------------------------

func (w *cefWebviewWindow) execJS(js string) {
	if !w.browserReady {
		// Queued until the browser exists; run() and onBrowserCreated both
		// execute on the main thread so this is not racy.
		w.pendingJS = append(w.pendingJS, js)
		return
	}
	w.execJSNow(js)
}

func (w *cefWebviewWindow) setURL(url string) {
	if !w.browserReady {
		w.nextURL = url
		return
	}
	s := cstr(url)
	defer freeStr(s)
	C.wails_cef_browser_load_url(w.handle, s)
}

func (w *cefWebviewWindow) setTitle(title string) {
	s := cstr(title)
	defer freeStr(s)
	C.wails_cef_window_set_title(w.handle, s)
}

func (w *cefWebviewWindow) setSize(width, height int) {
	C.wails_cef_window_set_size(w.handle, C.int(width), C.int(height))
}

func (w *cefWebviewWindow) size() (int, int) {
	var cw, ch C.int
	C.wails_cef_window_get_size(w.handle, &cw, &ch)
	return int(cw), int(ch)
}

func (w *cefWebviewWindow) width() int  { width, _ := w.size(); return width }
func (w *cefWebviewWindow) height() int { _, height := w.size(); return height }

func (w *cefWebviewWindow) setMinSize(width, height int) {
	C.wails_cef_window_set_min_size(w.handle, C.int(width), C.int(height))
}

func (w *cefWebviewWindow) setMaxSize(width, height int) {
	C.wails_cef_window_set_max_size(w.handle, C.int(width), C.int(height))
}

func (w *cefWebviewWindow) position() (int, int) {
	var x, y C.int
	C.wails_cef_window_get_position(w.handle, &x, &y)
	return int(x), int(y)
}

func (w *cefWebviewWindow) setPosition(x, y int) {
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

func (w *cefWebviewWindow) physicalBounds() Rect          { return w.bounds() }
func (w *cefWebviewWindow) setPhysicalBounds(bounds Rect) { w.setBounds(bounds) }

func (w *cefWebviewWindow) center()                  { C.wails_cef_window_center(w.handle) }
func (w *cefWebviewWindow) centerOnScreen(_ *Screen) { w.center() }

func (w *cefWebviewWindow) show()  { C.wails_cef_window_show(w.handle) }
func (w *cefWebviewWindow) hide()  { C.wails_cef_window_hide(w.handle) }
func (w *cefWebviewWindow) focus() { C.wails_cef_window_focus(w.handle) }

func (w *cefWebviewWindow) isVisible() bool { return C.wails_cef_window_is_visible(w.handle) == 1 }
func (w *cefWebviewWindow) isFocused() bool { return C.wails_cef_window_is_focused(w.handle) == 1 }

func (w *cefWebviewWindow) minimise()         { C.wails_cef_window_minimise(w.handle) }
func (w *cefWebviewWindow) unminimise()       { C.wails_cef_window_unminimise(w.handle) }
func (w *cefWebviewWindow) isMinimised() bool { return C.wails_cef_window_is_minimised(w.handle) == 1 }
func (w *cefWebviewWindow) maximise()         { C.wails_cef_window_maximise(w.handle) }
func (w *cefWebviewWindow) unmaximise()       { C.wails_cef_window_unmaximise(w.handle) }
func (w *cefWebviewWindow) isMaximised() bool { return C.wails_cef_window_is_maximised(w.handle) == 1 }
func (w *cefWebviewWindow) fullscreen()       { C.wails_cef_window_fullscreen(w.handle) }
func (w *cefWebviewWindow) unfullscreen()     { C.wails_cef_window_unfullscreen(w.handle) }
func (w *cefWebviewWindow) isFullscreen() bool {
	return C.wails_cef_window_is_fullscreen(w.handle) == 1
}

func (w *cefWebviewWindow) isNormal() bool {
	return !w.isMinimised() && !w.isMaximised() && !w.isFullscreen()
}

func (w *cefWebviewWindow) setAlwaysOnTop(alwaysOnTop bool) {
	on := C.int(0)
	if alwaysOnTop {
		on = 1
	}
	C.wails_cef_window_set_always_on_top(w.handle, on)
}

func (w *cefWebviewWindow) setBackgroundColour(colour RGBA) {
	C.wails_cef_window_set_background_colour(w.handle,
		C.int(colour.Red), C.int(colour.Green), C.int(colour.Blue), C.int(colour.Alpha))
}

func (w *cefWebviewWindow) destroy() {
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

func (w *cefWebviewWindow) close() { w.destroy() }

func (w *cefWebviewWindow) reload() {
	w.runtimeReady = false
	C.wails_cef_reload(w.handle, 0)
}

func (w *cefWebviewWindow) forceReload() {
	w.runtimeReady = false
	C.wails_cef_reload(w.handle, 1)
}

func (w *cefWebviewWindow) openDevTools() { C.wails_cef_open_devtools(w.handle) }

func (w *cefWebviewWindow) getZoom() float64 {
	// CEF zoom levels are logarithmic; Wails uses a linear factor.
	return zoomLevelToFactor(float64(C.wails_cef_get_zoom(w.handle)))
}

func (w *cefWebviewWindow) setZoom(zoom float64) {
	C.wails_cef_set_zoom(w.handle, C.double(zoomFactorToLevel(zoom)))
}

func (w *cefWebviewWindow) zoomReset() { w.setZoom(1.0) }
func (w *cefWebviewWindow) zoomIn()    { w.setZoom(w.getZoom() * 1.1) }
func (w *cefWebviewWindow) zoomOut()   { w.setZoom(w.getZoom() / 1.1) }
func (w *cefWebviewWindow) zoom()      { w.zoomReset() }

func (w *cefWebviewWindow) nativeWindow() unsafe.Pointer {
	return C.wails_cef_window_native_handle(w.handle)
}

func (w *cefWebviewWindow) getScreen() (*Screen, error) {
	return globalApplication.impl.getPrimaryScreen()
}

// openContextMenu builds the NSMenu with the shared darwin menu code and pops
// it up over the browser, mirroring the native backend.
func (w *cefWebviewWindow) openContextMenu(menu *Menu, data *ContextMenuData) {
	if menu.impl == nil {
		menu.impl = newMenuImpl(menu)
	}
	thisMenu := menu.impl.(*macosMenu)
	thisMenu.update()
	C.wails_cef_window_show_menu(w.handle, thisMenu.nsMenu, C.int(data.X), C.int(data.Y))
}

// Not yet implemented for CEF.

func (w *cefWebviewWindow) setResizable(resizable bool)                {}
func (w *cefWebviewWindow) on(eventID uint)                            {}
func (w *cefWebviewWindow) setEnabled(enabled bool)                    {}
func (w *cefWebviewWindow) flash(enabled bool)                         {}
func (w *cefWebviewWindow) getBorderSizes() *LRTB                      { return &LRTB{} }
func (w *cefWebviewWindow) setMinimiseButtonState(state ButtonState)   {}
func (w *cefWebviewWindow) setMaximiseButtonState(state ButtonState)   {}
func (w *cefWebviewWindow) setCloseButtonState(state ButtonState)      {}
func (w *cefWebviewWindow) setFullscreenButtonState(state ButtonState) {}
func (w *cefWebviewWindow) isIgnoreMouseEvents() bool                  { return false }
func (w *cefWebviewWindow) setIgnoreMouseEvents(ignore bool)           {}
func (w *cefWebviewWindow) cut()                                       {}
func (w *cefWebviewWindow) copy()                                      {}
func (w *cefWebviewWindow) paste()                                     {}
func (w *cefWebviewWindow) undo()                                      {}
func (w *cefWebviewWindow) delete()                                    {}
func (w *cefWebviewWindow) selectAll()                                 {}
func (w *cefWebviewWindow) redo()                                      {}
func (w *cefWebviewWindow) showMenuBar()                               {}
func (w *cefWebviewWindow) hideMenuBar()                               {}
func (w *cefWebviewWindow) toggleMenuBar()                             {}
func (w *cefWebviewWindow) setMenu(menu *Menu)                         {}
func (w *cefWebviewWindow) snapAssist()                                {}
func (w *cefWebviewWindow) setContentProtection(enabled bool)          {}
func (w *cefWebviewWindow) attachModal(modalWindow *WebviewWindow)     {}

// startDrag hands the window to AppKit to drag, in response to the runtime
// reporting the pointer moving with the primary button held over an element
// marked "--wails-draggable: drag".
func (w *cefWebviewWindow) startDrag() error {
	if w.handle == nil {
		return nil
	}
	C.wails_cef_window_start_drag(w.handle)
	return nil
}

func (w *cefWebviewWindow) startResize(_ string) error {
	// Never called. Handled natively by the OS, as in the system webview
	// backend: the runtime only sends "wails:resize" on Windows and on
	// frameless Linux windows.
	return nil
}

// handleKeyEvent matches a key the page did not consume against the window's
// key bindings, and then the application's.
func (w *cefWebviewWindow) handleKeyEvent(acceleratorString string) {
	accelerator, err := parseAccelerator(acceleratorString)
	if err != nil {
		globalApplication.error("unable to parse accelerator: %w", err)
		return
	}
	w.parent.processKeyBinding(accelerator.String())
}

// setNonClientHitTestRegions is a no-op, as it is in the system webview
// backend: macOS has no non-client hit testing to configure.
func (w *cefWebviewWindow) setNonClientHitTestRegions([]nonClientHitTestRegion) {}

// platformTitlebarDoubleClickPreference reports what the user has asked a
// double click on a title bar to do.
func platformTitlebarDoubleClickPreference() string {
	return C.GoString(C.wails_cef_titlebar_double_click_preference())
}

func (w *cefWebviewWindow) setFrameless(frameless bool) {
	if w.handle == nil {
		return
	}
	on := C.int(0)
	if frameless {
		on = 1
	}
	C.wails_cef_window_set_frameless(w.handle, on)
}

func (w *cefWebviewWindow) print() error {
	return errors.New("printing is not supported in CEF mode")
}

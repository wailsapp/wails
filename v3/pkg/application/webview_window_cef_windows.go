//go:build cef && windows

package application

/*
#include <stdlib.h>
#include "cef_shim_windows.h"
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/assetserver"
	"github.com/wailsapp/wails/v3/internal/debounce"
	"github.com/wailsapp/wails/v3/internal/runtime"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// A CEF window on Windows is an ordinary Win32 window created here in Go, with
// a CEF browser attached to its client area as a child window. That is the
// opposite division from macOS, where the whole window lives in the shim: the
// system webview backend on Windows is already Go talking to w32, so keeping
// the window here means the two backends share their idea of what a window is
// rather than growing two of them.

var (
	cefWindowRegistryLock sync.RWMutex
	cefWindowRegistry     = map[uint]*cefWebviewWindow{}
	cefWindowByHandle     = map[w32.HWND]*cefWebviewWindow{}
)

func cefWindowByID(id uint) *cefWebviewWindow {
	cefWindowRegistryLock.RLock()
	defer cefWindowRegistryLock.RUnlock()
	return cefWindowRegistry[id]
}

func cefWindowByHWND(hwnd w32.HWND) *cefWebviewWindow {
	cefWindowRegistryLock.RLock()
	defer cefWindowRegistryLock.RUnlock()
	return cefWindowByHandle[hwnd]
}

// newWindowImpl creates a webview window implementation backed by a CEF
// browser hosted in a native Win32 window.
func newWindowImpl(parent *WebviewWindow) *cefWebviewWindow {
	w := &cefWebviewWindow{parent: parent}
	cefWindowRegistryLock.Lock()
	cefWindowRegistry[parent.id] = w
	cefWindowRegistryLock.Unlock()
	return w
}

type cefWebviewWindow struct {
	parent *WebviewWindow

	// hwnd is the window this process created; handle points at the C side
	// wails_window_t that ties it to a browser. Both are only touched on the
	// main thread.
	hwnd   w32.HWND
	handle unsafe.Pointer

	browserReady bool
	// runtimeReady records whether the Wails JavaScript runtime has been
	// announced to the parent window.
	runtimeReady bool
	// pendingJS holds JavaScript submitted before the browser existed.
	pendingJS []string

	// isMinimising records that the window is in the minimised state. Coming
	// back arrives as an ordinary SIZE_RESTORED or SIZE_MAXIMIZED, so without
	// this the un-minimise cannot be told from any other resize.
	isMinimising bool
	// focusingBrowser is set while focus is being handed to the browser, whose
	// child window taking it costs the frame window its own focus.
	focusingBrowser bool
	// moveDebouncer reports a move once the window has stopped moving. Created
	// lazily so that it exists however the window was made.
	moveDebouncer func(func())

	// menu is the menu bar on this window, if it has one, and
	// currentlyOpenContextMenu the popup menu raised by the last right click.
	// Both are the same Win32 menus the system webview backend builds; see
	// cef_menu_windows.go.
	menu                     *Win32Menu
	currentlyOpenContextMenu *Win32Menu

	// Fullscreen state. isCurrentlyFullscreen is the flag isFullscreen answers
	// from, and the other three are what leaving fullscreen restores. See
	// cef_fullscreen_windows.go.
	isCurrentlyFullscreen   bool
	previousWindowStyle     uint32
	previousWindowExStyle   uint32
	previousWindowPlacement w32.WINDOWPLACEMENT
	// menuBarWasVisible records whether the window had a menu bar when it went
	// fullscreen, so that leaving only puts one back if there was one.
	menuBarWasVisible bool

	// framelessBottomPadding is the pixel the frameless WM_NCCALCSIZE handler
	// adds to the window to stop it flickering while it is resized, and which
	// the browser is kept clear of so that no page is lost behind it.
	framelessBottomPadding int
}

// debounceMove reports a move once the window has settled. Dragging a window
// delivers hundreds of WM_MOVEs, and the system webview backend debounces them
// for the same reason.
func (w *cefWebviewWindow) debounceMove(fn func()) {
	if w.moveDebouncer == nil {
		interval := w.parent.options.Windows.WindowDidMoveDebounceMS
		if interval == 0 {
			interval = 50
		}
		w.moveDebouncer = debounce.New(time.Duration(interval) * time.Millisecond)
	}
	w.moveDebouncer(fn)
}

func cstr(s string) *C.char { return C.CString(s) }

func freeStr(p *C.char) { C.free(unsafe.Pointer(p)) }

// w32CWUseDefault is CW_USEDEFAULT as an int, which is what CreateWindowEx
// takes. It is a sentinel meaning "you choose" rather than a coordinate, so it
// must survive the conversion to physical pixels untouched.
const w32CWUseDefault = w32.CW_USEDEFAULT

// cefInitialPhysicalBounds converts the window's requested size and position
// into the physical rectangle CreateWindowEx is given.
//
// Width and Height are the whole window, frame included, which is what the
// system webview backend makes of them too, and they are in device-independent
// pixels: on a display at 150% a window asked for at 1000x618 is 1500x927 real
// ones. Both were established by measuring a build of the same application on
// each backend.
func cefInitialPhysicalBounds(options WebviewWindowOptions) Rect {
	bounds := Rect{
		X:      options.X,
		Y:      options.Y,
		Width:  options.Width,
		Height: options.Height,
	}

	physical := bounds
	// The screen cache is filled before any window is created; if it somehow is
	// not, the requested size is used as-is rather than scaled to nothing.
	if screen := ScreenNearestDipRect(bounds); screen != nil {
		physical = screen.dipToPhysicalRect(bounds)
	}

	// No position asked for means Windows chooses, as it does in a default
	// build. CW_USEDEFAULT is not a coordinate, so it is applied after the
	// conversion rather than run through it.
	if options.X == 0 && options.Y == 0 {
		physical.X = w32CWUseDefault
		physical.Y = w32CWUseDefault
	}
	return physical
}

// run creates the native window and, once CEF is ready, its browser.
// It always runs on the main thread.
func (w *cefWebviewWindow) run() {
	options := w.parent.options

	var style uint = w32.WS_OVERLAPPEDWINDOW
	if options.DisableResize {
		style &^= w32.WS_THICKFRAME | w32.WS_MAXIMIZEBOX
	}
	// The window is created hidden either way and shown below, so that nothing
	// is painted before the browser is in place.
	style &^= w32.WS_VISIBLE

	exStyle := uint(w32.WS_EX_APPWINDOW)
	if options.AlwaysOnTop {
		exStyle |= w32.WS_EX_TOPMOST
	}

	physical := cefInitialPhysicalBounds(options)

	// The menu bar is built before the window, because CreateWindowEx takes it:
	// hanging it on afterwards would resize the client area under a browser
	// that has already been sized to it. The system webview backend builds its
	// menu at the same point and for the same reason.
	appMenu := w.buildMenu()

	w.hwnd = w32.CreateWindowEx(
		exStyle,
		w32.MustStringToUTF16Ptr(cefWindowClassName()),
		w32.MustStringToUTF16Ptr(options.Title),
		style,
		physical.X, physical.Y,
		physical.Width,
		physical.Height,
		0,
		appMenu,
		w32.GetModuleHandle(""),
		nil)
	if w.hwnd == 0 {
		globalApplication.fatal("cef: unable to create window")
		return
	}

	cefWindowRegistryLock.Lock()
	cefWindowByHandle[w.hwnd] = w
	cefWindowRegistryLock.Unlock()

	w.handle = C.wails_cef_window_register(C.uint(w.parent.id), unsafe.Pointer(w.hwnd))

	// Before the frameless frame is applied below, which the system webview
	// backend is explicit about: the resize border is part of the frame this is
	// about to change.
	w.setResizable(!options.DisableResize)

	// A window created frameless has to be told its frame changed before the
	// frame is actually taken off: WM_CREATE arrives inside CreateWindowEx,
	// before the window is in the registry above and so before its messages
	// reach this backend at all, so the WM_NCCALCSIZE that removes the frame
	// has to be provoked here instead. The system webview backend does the same
	// at the same point and for the same reason.
	if options.Frameless {
		if w.framelessWithDecorations() {
			if err := w32.ExtendFrameIntoClientArea(w.hwnd, true); err != nil {
				w.parent.Error("cef: could not extend the frame into the client area: %s", err)
			}
		}
		w.applyFramelessFrame()
	}

	// Placement, in the same order the system webview backend decides it: a
	// screen named in the options wins, then centring, then the position asked
	// for - which CreateWindowEx has already been given, so there is nothing
	// left to do for it.
	switch {
	case options.Screen != nil && options.InitialPosition == WindowCentered:
		w.centerOnScreen(options.Screen)
	case options.Screen != nil:
		area := options.Screen.WorkArea
		w.setPosition(area.X+options.X, area.Y+options.Y)
	case options.InitialPosition == WindowCentered:
		w.center()
	}

	// The window must be on screen before the browser is attached: CEF starts
	// painting into a child of it, and a child of a hidden window is not shown
	// when the parent later is.
	if !options.Hidden {
		w32.ShowWindow(w.hwnd, w32.SW_SHOW)
	}

	// The state the window was asked to start in, decided the way the system
	// webview backend decides it. It is applied after the window is on screen
	// but before the browser exists: the browser is sized to the client area
	// when it is created, so it arrives already the right size rather than
	// being resized once for the window and again for the state.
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

// createBrowser attaches a CEF browser to the window. Main thread only.
func (w *cefWebviewWindow) createBrowser() {
	startURL, err := assetserver.GetStartURL(w.parent.options.URL)
	if err != nil {
		w.parent.Error("cef: cannot resolve start URL: %s", err)
		return
	}
	url := cstr(startURL)
	defer freeStr(url)

	width, height := w.browserSize()

	globalApplication.debug("cef: creating browser", "id", w.parent.id, "url", startURL)
	if C.wails_cef_browser_create(w.handle, C.int(width), C.int(height), url) != 1 {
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
	// The browser's child window is created at the size the request carried;
	// resize it once now in case the window has changed size since.
	w.resizeBrowserToClient()
	if !w.parent.options.Hidden {
		w32.ShowWindow(w.hwnd, w32.SW_SHOW)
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
	w.injectRuntimeState()
	// A navigation replaces the page's copy of the runtime, which starts out
	// assuming the window cannot be resized. Without this a frameless window
	// stops being resizable from its edges after any reload.
	w.setResizable(!w.parent.options.DisableResize)
	if w.runtimeReady {
		return
	}
	w.runtimeReady = true
	w.parent.HandleMessage("wails:runtime:ready")
}

// injectRuntimeState publishes the flags the shared runtime reads. The system
// webview builds inject them along with the runtime itself; a CEF build serves
// the runtime over wails:// instead, so without this window._wails.flags is
// empty and everything guarded by a flag behaves as though it were unset. Runs
// on every load, since a navigation replaces them.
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
	//
	// The environment goes out with it. The system webview builds get it from
	// runtime.Core, which a CEF build does not inject, and without it the
	// runtime's IsWindows, IsMac and IsLinux all answer false - which quietly
	// turns off everything keyed on the platform, edge resizing of a frameless
	// window included.
	//
	// ConfigReady goes with it. Modules that read the environment when they are
	// evaluated find nothing - this runs at load end, after they have - and wait
	// for wails:runtime-config-ready before trying again. runtime.Core emits it;
	// nothing here did, so anything that had already given up waited forever.
	// Non-client region tracking is the one that matters, and it is Windows-only.
	// The Linux CEF backend still publishes neither.
	w.execJS(fmt.Sprintf(
		"window._wails=window._wails||{};window._wails.cefWindowID=%d;"+
			"window._wails.flags=Object.assign(window._wails.flags||{},%s);",
		w.parent.id, encoded) + runtime.Environment() + runtime.ConfigReady())

	if w.parent.options.EnableFileDrop {
		// Installed on every load, because a navigation throws the previous one
		// away with the document it was on.
		w.execJS(cefFileDropListener)
	}
}

func (w *cefWebviewWindow) execJSNow(js string) {
	code := cstr(js)
	defer freeStr(code)
	C.wails_cef_exec_js(w.handle, code)
}

// clientSize reports the window's client area, which is the area the browser
// fills.
func (w *cefWebviewWindow) clientSize() (int, int) {
	if w.hwnd == 0 {
		return w.parent.options.Width, w.parent.options.Height
	}
	rect := w32.GetClientRect(w.hwnd)
	return int(rect.Right - rect.Left), int(rect.Bottom - rect.Top)
}

// browserSize is the size the browser's child window should have: the client
// area, less whatever the frameless handler padded the window by.
func (w *cefWebviewWindow) browserSize() (int, int) {
	width, height := w.clientSize()
	if height -= w.framelessBottomPadding; height < 0 {
		height = 0
	}
	return width, height
}

// resizeBrowserToClient makes the browser fill the window's client area again.
// Windows sends WM_SIZE when the window changes size, but not when the client
// area changes underneath a window whose size has not - which is what putting a
// menu bar on a window, or taking one off, does.
func (w *cefWebviewWindow) resizeBrowserToClient() {
	if w.handle == nil {
		return
	}
	width, height := w.browserSize()
	C.wails_cef_browser_resize(w.handle, C.int(width), C.int(height))
}

// wndProc handles the messages this window's own behaviour depends on, reports
// them to the application, and leaves the rest to Windows.
//
// The identifiers are the ones the system webview backend uses, which is what
// makes an application's events.Common listeners fire too:
// events.DefaultWindowEventMapping is keyed on runtime.GOOS rather than on a
// build tag, so the mapping from events.Windows.* to events.Common.* applies
// to a CEF build unchanged.
func (w *cefWebviewWindow) wndProc(msg uint32, wParam, lParam uintptr) uintptr {
	if w.parent.options.Frameless {
		if result, handled := w.framelessWndProc(msg, wParam, lParam); handled {
			return result
		}
	}

	switch msg {
	case w32.WM_COMMAND:
		// A menu item was chosen. The low word is the command id the menu was
		// built with; see cef_menu_windows.go.
		w.processMenuCommand(int(wParam & 0xffff))

	case w32.WM_ACTIVATE:
		switch {
		case int(wParam&0xffff) == w32.WA_INACTIVE:
			w.parent.emit(events.Windows.WindowInactive)
		case wParam == w32.WA_ACTIVE:
			cefCurrentWindowID = w.parent.id
			w.parent.emit(events.Windows.WindowActive)
		case wParam == w32.WA_CLICKACTIVE:
			cefCurrentWindowID = w.parent.id
			w.parent.emit(events.Windows.WindowClickActive)
		}

	case w32.WM_CLOSE:
		// The first pass is the user asking, which the application is allowed
		// to refuse: report it and leave the window alone. Wails' own listener
		// for the mapped Common.WindowClosing sets the flag and calls close(),
		// which sends this message again to do the work. The system webview
		// backend closes the same way.
		if !w.parent.shouldUnconditionallyClose() {
			w.parent.emit(events.Windows.WindowClosing)
			return 0
		}
		w.releaseBrowser()
		w.unregister()
		return w32.DefWindowProc(w.hwnd, w32.WM_CLOSE, 0, 0)

	case w32.WM_DESTROY:
		w.releaseBrowser()
		w.destroyMenus()
		w.unregister()

	case w32.WM_SETFOCUS:
		// Focus arrives at the frame window; hand it to the browser, which is
		// also what tells Chromium the page is on screen and worth painting.
		w.focusBrowser()
		w.parent.emit(events.Windows.WindowSetFocus)
		return 0

	case w32.WM_KILLFOCUS:
		// The browser's child window taking focus costs the frame window its
		// own, so Windows sends this in the middle of the handoff. Reporting it
		// would tell the window it had lost focus every time it gained it. The
		// system webview backend suppresses the same message the same way.
		if w.focusingBrowser {
			return 0
		}
		w.parent.emit(events.Windows.WindowKillFocus)

	case w32.WM_ENTERSIZEMOVE:
		// Windows uses one message for both, and only the mouse button says
		// which is happening - the same test the system webview backend makes.
		if int(w32.GetKeyState(w32.VK_LBUTTON))&0x8000 != 0 {
			w.parent.emit(events.Windows.WindowStartMove)
		} else {
			w.parent.emit(events.Windows.WindowStartResize)
		}

	case w32.WM_EXITSIZEMOVE:
		if int(w32.GetKeyState(w32.VK_LBUTTON))&0x8000 != 0 {
			w.parent.emit(events.Windows.WindowEndMove)
		} else {
			w.parent.emit(events.Windows.WindowEndResize)
		}

	case w32.WM_MOVE, w32.WM_MOVING:
		w.debounceMove(func() {
			w.parent.emit(events.Windows.WindowDidMove)
		})

	case w32.WM_SHOWWINDOW:
		if wParam == 1 {
			w.parent.emit(events.Windows.WindowShow)
		} else {
			w.parent.emit(events.Windows.WindowHide)
		}

	case w32.WM_WINDOWPOSCHANGED:
		if lParam != 0 {
			windowPos := (*w32.WINDOWPOS)(unsafe.Pointer(lParam))
			if windowPos.Flags&w32.SWP_NOZORDER == 0 {
				w.parent.emit(events.Windows.WindowZOrderChanged)
			}
		}

	case w32.WM_PAINT:
		w.parent.emit(events.Windows.WindowPaint)

	case w32.WM_ERASEBKGND:
		w.parent.emit(events.Windows.WindowBackgroundErase)

	case w32.WM_SIZE:
		switch wParam {
		case w32.SIZE_MINIMIZED:
			w.isMinimising = true
			w.parent.emit(events.Windows.WindowMinimise)
		case w32.SIZE_MAXIMIZED, w32.SIZE_RESTORED:
			// Leaving the minimised state arrives as an ordinary restore or
			// maximise, so the un-minimise is only reportable because the
			// minimise was remembered.
			if w.isMinimising {
				w.isMinimising = false
				w.parent.emit(events.Windows.WindowUnMinimise)
			}
			if wParam == w32.SIZE_MAXIMIZED {
				w.parent.emit(events.Windows.WindowMaximise)
			} else {
				w.parent.emit(events.Windows.WindowRestore)
			}
		}
		// The browser is a child window, so it has to be resized with its
		// parent. was_resized is off-screen rendering only and does nothing
		// here - unlike on macOS, there is something concrete to do instead.
		// A minimised window has no client area worth following, but the
		// resize is still reported: the system webview backend reports one
		// too, and an application listening for resizes should not be able to
		// tell the two backends apart.
		if wParam != w32.SIZE_MINIMIZED {
			w.resizeBrowserToClient()
		}
		w.parent.emit(events.Windows.WindowDidResize)
		return 0

	case w32.WM_GETMINMAXINFO:
		// The only way to constrain how far a window can be dragged. The
		// limits are in device-independent pixels, and scaled with the
		// window's own DPI rather than the nearest screen's - dragging across
		// a mixed-DPI boundary moves the changeover point past the halfway
		// mark, and using the screen's would resize the window on the way.
		if lParam == 0 {
			break
		}
		options := w.parent.options
		if options.MinWidth <= 0 && options.MinHeight <= 0 &&
			options.MaxWidth <= 0 && options.MaxHeight <= 0 {
			break
		}
		mmi := (*w32.MINMAXINFO)(unsafe.Pointer(lParam))
		dpi := w.dpi()
		if width := ScaleWithDPI(options.MinWidth, dpi); width > 0 {
			mmi.PtMinTrackSize.X = int32(width)
		}
		if height := ScaleWithDPI(options.MinHeight, dpi); height > 0 {
			mmi.PtMinTrackSize.Y = int32(height)
		}
		if width := ScaleWithDPI(options.MaxWidth, dpi); width > 0 {
			mmi.PtMaxTrackSize.X = int32(width)
		}
		if height := ScaleWithDPI(options.MaxHeight, dpi); height > 0 {
			mmi.PtMaxTrackSize.Y = int32(height)
		}
		return 0

	case w32.WM_DPICHANGED:
		// Windows suggests where the window should go on the new monitor.
		if lParam != 0 {
			suggested := (*w32.RECT)(unsafe.Pointer(lParam))
			w32.SetWindowPos(w.hwnd, 0,
				int(suggested.Left), int(suggested.Top),
				int(suggested.Right-suggested.Left),
				int(suggested.Bottom-suggested.Top),
				w32.SWP_NOZORDER|w32.SWP_NOACTIVATE)
		}
		w.parent.emit(events.Windows.WindowDPIChanged)
	}
	return w32.DefWindowProc(w.hwnd, msg, wParam, lParam)
}

// releaseBrowser closes the browser attached to this window, if there is one.
// Safe to call more than once: the shim ignores a window with no browser.
func (w *cefWebviewWindow) releaseBrowser() {
	if w.handle != nil {
		C.wails_cef_browser_destroy(w.handle)
	}
	w.browserReady = false
}

// unregister forgets the window, so a message arriving after it has gone does
// not find it, and ends the application if that was the last one.
func (w *cefWebviewWindow) unregister() {
	cefWindowRegistryLock.Lock()
	_, known := cefWindowRegistry[w.parent.id]
	delete(cefWindowRegistry, w.parent.id)
	delete(cefWindowByHandle, w.hwnd)
	cefWindowRegistryLock.Unlock()

	if known && cefShouldQuitOnClose() {
		globalApplication.Quit()
	}
}

// cefShouldQuitOnClose reports whether the window that has just gone was the
// last one, and the application has not asked to keep running without windows.
// The system webview backend ends the application at the same point; without
// this a CEF build stays running with no window, and its subprocesses with it -
// which is worse than untidy, because one of them holds CEF's SingletonLock and
// the next launch aborts.
func cefShouldQuitOnClose() bool {
	if globalApplication == nil || globalApplication.options.Windows.DisableQuitOnLastWindowClosed {
		return false
	}
	cefWindowRegistryLock.RLock()
	defer cefWindowRegistryLock.RUnlock()
	return len(cefWindowRegistry) == 0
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
	s := cstr(url)
	defer freeStr(s)
	C.wails_cef_browser_load_url(w.handle, s)
}

func (w *cefWebviewWindow) setTitle(title string) {
	w32.SetWindowText(w.hwnd, title)
}

// Everything an application asks for or is told is in device-independent
// pixels; Windows works in physical ones. physicalBounds and setPhysicalBounds
// are the only two that touch the window, and the rest go through them, which
// is how the system webview backend arranges the same thing.

// physicalBounds reports the whole window, frame included, in real pixels.
func (w *cefWebviewWindow) physicalBounds() Rect {
	rect := w32.GetWindowRect(w.hwnd)
	if rect == nil {
		return Rect{}
	}
	return Rect{
		X:      int(rect.Left),
		Y:      int(rect.Top),
		Width:  int(rect.Right - rect.Left),
		Height: int(rect.Bottom - rect.Top),
	}
}

func (w *cefWebviewWindow) setPhysicalBounds(bounds Rect) {
	w32.SetWindowPos(w.hwnd, 0, bounds.X, bounds.Y, bounds.Width, bounds.Height,
		w32.SWP_NOZORDER|w32.SWP_NOACTIVATE)
}

func (w *cefWebviewWindow) bounds() Rect {
	return PhysicalToDipRect(w.physicalBounds())
}

func (w *cefWebviewWindow) setBounds(bounds Rect) {
	w.setPhysicalBounds(DipToPhysicalRect(bounds))
}

func (w *cefWebviewWindow) setSize(width, height int) {
	bounds := w.bounds()
	bounds.Width = width
	bounds.Height = height
	w.setBounds(bounds)
}

func (w *cefWebviewWindow) size() (int, int) {
	bounds := w.bounds()
	return bounds.Width, bounds.Height
}

func (w *cefWebviewWindow) width() int  { return w.bounds().Width }
func (w *cefWebviewWindow) height() int { return w.bounds().Height }

func (w *cefWebviewWindow) position() (int, int) {
	bounds := w.bounds()
	return bounds.X, bounds.Y
}

func (w *cefWebviewWindow) setPosition(x, y int) {
	bounds := w.bounds()
	bounds.X = x
	bounds.Y = y
	w.setBounds(bounds)
}

func (w *cefWebviewWindow) relativePosition() (int, int) { return w.position() }
func (w *cefWebviewWindow) setRelativePosition(x, y int) { w.setPosition(x, y) }

func (w *cefWebviewWindow) center() {
	screen, err := w.getScreen()
	if err != nil || screen == nil {
		return
	}
	w.centerOnScreen(screen)
}

// centerOnScreen centres the window in the given screen's work area, so it
// clears the taskbar rather than sitting behind it.
func (w *cefWebviewWindow) centerOnScreen(screen *Screen) {
	if screen == nil {
		return
	}
	physical := w.physicalBounds()
	area := screen.PhysicalWorkArea
	w.setPhysicalBounds(Rect{
		X:      area.X + (area.Width-physical.Width)/2,
		Y:      area.Y + (area.Height-physical.Height)/2,
		Width:  physical.Width,
		Height: physical.Height,
	})
}

func (w *cefWebviewWindow) show() {
	w32.ShowWindow(w.hwnd, w32.SW_SHOW)
	w.focusBrowser()
}

func (w *cefWebviewWindow) hide() { w32.ShowWindow(w.hwnd, w32.SW_HIDE) }

func (w *cefWebviewWindow) focus() {
	w32.SetForegroundWindow(w.hwnd)
	w.focusBrowser()
}

// focusBrowser hands focus to the browser, which is also what tells Chromium
// the page is on screen and worth painting. The flag marks the WM_KILLFOCUS
// this provokes on the frame window as the handoff rather than a real loss of
// focus; see the window procedure.
func (w *cefWebviewWindow) focusBrowser() {
	previous := w.focusingBrowser
	w.focusingBrowser = true
	C.wails_cef_browser_set_focus(w.handle, 1)
	w.focusingBrowser = previous
}

func (w *cefWebviewWindow) isVisible() bool {
	return uint32(w32.GetWindowLong(w.hwnd, w32.GWL_STYLE))&w32.WS_VISIBLE != 0
}

func (w *cefWebviewWindow) isFocused() bool { return w32.GetForegroundWindow() == w.hwnd }

func (w *cefWebviewWindow) minimise()   { w32.ShowWindow(w.hwnd, w32.SW_MINIMIZE) }
func (w *cefWebviewWindow) unminimise() { w32.ShowWindow(w.hwnd, w32.SW_RESTORE) }
func (w *cefWebviewWindow) isMinimised() bool {
	return uint32(w32.GetWindowLong(w.hwnd, w32.GWL_STYLE))&w32.WS_MINIMIZE != 0
}

func (w *cefWebviewWindow) maximise() { w32.ShowWindow(w.hwnd, w32.SW_MAXIMIZE) }

// unmaximise reports the un-maximise itself. Windows only says the window was
// restored, which is the same message a restore from minimised sends, so
// nothing in the window procedure can tell the two apart - the system webview
// backend emits it from here for the same reason.
func (w *cefWebviewWindow) unmaximise() {
	w32.ShowWindow(w.hwnd, w32.SW_RESTORE)
	w.parent.emit(events.Windows.WindowUnMaximise)
}

func (w *cefWebviewWindow) isMaximised() bool {
	return uint32(w32.GetWindowLong(w.hwnd, w32.GWL_STYLE))&w32.WS_MAXIMIZE != 0
}

func (w *cefWebviewWindow) isNormal() bool {
	return !w.isMinimised() && !w.isMaximised() && !w.isFullscreen()
}

func (w *cefWebviewWindow) destroy() {
	w.releaseBrowser()
	w.unregister()

	if w.hwnd != 0 {
		w32.DestroyWindow(w.hwnd)
		w.hwnd = 0
	}
	if w.handle != nil {
		C.wails_cef_window_release(w.handle)
		w.handle = nil
	}
}

// close asks the window to close by the same route the close button takes, so
// that a close from code and a close from the user run the same code. By the
// time Wails calls this the window has already been marked as unconditionally
// closing, so WM_CLOSE does the work rather than reporting it again.
func (w *cefWebviewWindow) close() {
	if w.hwnd == 0 {
		return
	}
	w32.SendMessage(w.hwnd, w32.WM_CLOSE, 0, 0)
}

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
	return unsafe.Pointer(w.hwnd)
}

func (w *cefWebviewWindow) setAlwaysOnTop(alwaysOnTop bool) {
	after := w32.HWND(w32.HWND_NOTOPMOST)
	if alwaysOnTop {
		after = w32.HWND(w32.HWND_TOPMOST)
	}
	w32.SetWindowPos(w.hwnd, after, 0, 0, 0, 0,
		w32.SWP_NOMOVE|w32.SWP_NOSIZE|w32.SWP_NOACTIVATE)
}

func (w *cefWebviewWindow) getScreen() (*Screen, error) {
	return getScreenForCefWindow(w)
}

// Not yet implemented for CEF on Windows. Frameless windows and their
// dragging, the system tray and file drops all still have to be brought over
// from the system webview backend; see the CEF build guide.

// The size limits are read from the window's options when Windows asks for
// them, in WM_GETMINMAXINFO, so setting them takes nothing more than making
// Windows ask again.
func (w *cefWebviewWindow) setMinSize(width, height int) { w.refreshSizeConstraints() }
func (w *cefWebviewWindow) setMaxSize(width, height int) { w.refreshSizeConstraints() }

// refreshSizeConstraints nudges the window so that WM_GETMINMAXINFO is sent
// again, and brings the current size inside the new limits if it is outside
// them.
func (w *cefWebviewWindow) refreshSizeConstraints() {
	if w.hwnd == 0 {
		return
	}
	w32.SetWindowPos(w.hwnd, 0, 0, 0, 0, 0,
		w32.SWP_NOMOVE|w32.SWP_NOSIZE|w32.SWP_NOZORDER|w32.SWP_NOACTIVATE|w32.SWP_FRAMECHANGED)

	bounds := w.bounds()
	options := w.parent.options
	constrained := bounds
	if options.MinWidth > 0 && constrained.Width < options.MinWidth {
		constrained.Width = options.MinWidth
	}
	if options.MinHeight > 0 && constrained.Height < options.MinHeight {
		constrained.Height = options.MinHeight
	}
	if options.MaxWidth > 0 && constrained.Width > options.MaxWidth {
		constrained.Width = options.MaxWidth
	}
	if options.MaxHeight > 0 && constrained.Height > options.MaxHeight {
		constrained.Height = options.MaxHeight
	}
	if constrained != bounds {
		w.setBounds(constrained)
	}
}

// dpi reports the window's own DPI, falling back to the unscaled 96 when
// Windows cannot say.
func (w *cefWebviewWindow) dpi() uint {
	if w.hwnd != 0 && w32.HasGetDpiForWindowFunc() {
		if dpi := uint(w32.GetDpiForWindow(w.hwnd)); dpi != 0 {
			return dpi
		}
	}
	return 96
}
func (w *cefWebviewWindow) setBackgroundColour(colour RGBA)                     {}
func (w *cefWebviewWindow) setHTML(html string)                                 {}
func (w *cefWebviewWindow) on(eventID uint)                                     {}
func (w *cefWebviewWindow) setEnabled(enabled bool)                             {}
func (w *cefWebviewWindow) flash(enabled bool)                                  {}
func (w *cefWebviewWindow) getBorderSizes() *LRTB                               { return &LRTB{} }
func (w *cefWebviewWindow) setMinimiseButtonState(state ButtonState)            {}
func (w *cefWebviewWindow) setMaximiseButtonState(state ButtonState)            {}
func (w *cefWebviewWindow) setCloseButtonState(state ButtonState)               {}
func (w *cefWebviewWindow) setFullscreenButtonState(state ButtonState)          {}
func (w *cefWebviewWindow) isIgnoreMouseEvents() bool                           { return false }
func (w *cefWebviewWindow) setIgnoreMouseEvents(ignore bool)                    {}
func (w *cefWebviewWindow) cut()                                                {}
func (w *cefWebviewWindow) copy()                                               {}
func (w *cefWebviewWindow) paste()                                              {}
func (w *cefWebviewWindow) undo()                                               {}
func (w *cefWebviewWindow) delete()                                             {}
func (w *cefWebviewWindow) selectAll()                                          {}
func (w *cefWebviewWindow) redo()                                               {}
func (w *cefWebviewWindow) snapAssist()                                         {}
func (w *cefWebviewWindow) setContentProtection(enabled bool)                   {}
func (w *cefWebviewWindow) attachModal(modalWindow *WebviewWindow)              {}
func (w *cefWebviewWindow) setNonClientHitTestRegions([]nonClientHitTestRegion) {}

// handleKeyEvent matches a key the page did not consume against the window's
// key bindings, and then the application's. The name arrives already in the
// form bindings are stored under, from windowsAccelerator, so there is nothing
// to convert here.
func (w *cefWebviewWindow) handleKeyEvent(acceleratorString string) {
	w.parent.processKeyBinding(acceleratorString)
}

func (w *cefWebviewWindow) print() error {
	return errors.New("printing is not supported in CEF mode")
}

//go:build cef && !server && windows

package application

import (
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// Fullscreen is the same Win32 as the system webview backend's, and for the
// same reason as the menus: there is nothing WebView2 about taking the frame
// off a window and sizing it to its monitor. It could not simply share the
// code, because that lives on the other backend's own window type rather than
// in a file of its own, so it is brought over here instead.
//
// One thing is deliberately not brought over. The system webview backend
// suspends the window's size limits around fullscreen, by zeroing the very
// options it then restores them from - so a window there loses its limits for
// good the first time it goes fullscreen. Nothing was put in its place here,
// because the suspension does no work: this was built both ways and measured,
// and a window with a maximum size of 1000x700 fills a 1680x1050 screen either
// way. Windows does not clamp SetWindowPos to the tracking sizes reported from
// WM_GETMINMAXINFO, which is the only thing those limits reach.

// fullscreen fills the window's monitor with it. The frame is taken off through
// the window style rather than by asking Windows for a fullscreen mode, and the
// style, the extended style and the window placement are all kept so that
// leaving again restores exactly what was there.
func (w *cefWebviewWindow) fullscreen() {
	if w.hwnd == 0 || w.isFullscreen() {
		return
	}
	monitor := w32.MonitorFromWindow(w.hwnd, w32.MONITOR_DEFAULTTOPRIMARY)
	var monitorInfo w32.MONITORINFO
	monitorInfo.CbSize = uint32(unsafe.Sizeof(monitorInfo))
	if !w32.GetMonitorInfo(monitor, &monitorInfo) {
		return
	}
	if !w32.GetWindowPlacement(w.hwnd, &w.previousWindowPlacement) {
		return
	}

	w.previousWindowStyle = uint32(w32.GetWindowLongPtr(w.hwnd, w32.GWL_STYLE))
	w.previousWindowExStyle = uint32(w32.GetWindowLong(w.hwnd, w32.GWL_EXSTYLE))

	// WS_POPUP | WS_VISIBLE rather than merely clearing WS_OVERLAPPEDWINDOW:
	// https://devblogs.microsoft.com/oldnewthing/20050505-04/?p=35703
	w32.SetWindowLong(w.hwnd, w32.GWL_STYLE,
		w.previousWindowStyle&^uint32(w32.WS_OVERLAPPEDWINDOW)|(w32.WS_POPUP|w32.WS_VISIBLE))
	w32.SetWindowLong(w.hwnd, w32.GWL_EXSTYLE,
		w.previousWindowExStyle&^uint32(w32.WS_EX_DLGMODALFRAME|w32.WS_EX_TRANSPARENT))

	// Set before the window is moved, so that a message arriving in the middle
	// of the change already sees the window as fullscreen. The system webview
	// backend is careful about the same ordering.
	w.isCurrentlyFullscreen = true
	w32.SetWindowPos(w.hwnd, w32.HWND_TOP,
		int(monitorInfo.RcMonitor.Left),
		int(monitorInfo.RcMonitor.Top),
		int(monitorInfo.RcMonitor.Right-monitorInfo.RcMonitor.Left),
		int(monitorInfo.RcMonitor.Bottom-monitorInfo.RcMonitor.Top),
		w32.SWP_NOOWNERZORDER|w32.SWP_FRAMECHANGED)

	// A menu bar has no place on a fullscreen window. Whether there was one is
	// remembered rather than assumed, so a window whose menu bar the
	// application had already hidden does not come back showing it.
	w.menuBarWasVisible = w32.GetMenu(w.hwnd) != 0
	if w.menuBarWasVisible {
		w32.SetMenu(w.hwnd, 0)
		// Taking the menu bar off changes the client area without changing the
		// window's size, which Windows sends no WM_SIZE for.
		w.resizeBrowserToClient()
	}

	// Telling the browser it is focused is also what tells Chromium the page is
	// on screen and worth painting; see focusBrowser.
	w.focusBrowser()
	w.parent.emit(events.Windows.WindowFullscreen)
}

// unfullscreen puts back the style, the extended style and the placement that
// fullscreen kept.
func (w *cefWebviewWindow) unfullscreen() {
	if w.hwnd == 0 || !w.isFullscreen() {
		return
	}
	w32.SetWindowLong(w.hwnd, w32.GWL_STYLE, w.previousWindowStyle)
	w32.SetWindowLong(w.hwnd, w32.GWL_EXSTYLE, w.previousWindowExStyle)
	w32.SetWindowPlacement(w.hwnd, &w.previousWindowPlacement)
	w.isCurrentlyFullscreen = false

	if w.menuBarWasVisible && w.menu != nil {
		w32.SetMenu(w.hwnd, w.menu.menu)
	}
	w.menuBarWasVisible = false

	w32.SetWindowPos(w.hwnd, 0, 0, 0, 0, 0,
		w32.SWP_NOMOVE|w32.SWP_NOSIZE|w32.SWP_NOZORDER|w32.SWP_NOOWNERZORDER|w32.SWP_FRAMECHANGED)

	w.refreshSizeConstraints()
	w.resizeBrowserToClient()
	w.parent.emit(events.Windows.WindowUnFullscreen)
}

// isFullscreen reports the flag rather than measuring the window. The flag is
// set before the window is actually moved, which is what makes it answerable
// from inside a window procedure message sent during the change - the system
// webview backend keeps it for the same reason.
func (w *cefWebviewWindow) isFullscreen() bool { return w.isCurrentlyFullscreen }

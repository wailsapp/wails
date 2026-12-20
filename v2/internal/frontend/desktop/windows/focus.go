//go:build windows
// +build windows

package windows

import (
	"log"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/wails/v2/internal/frontend/desktop/windows/winc/w32"
)

// webViewFocusController is the part of the WebView2 controller that moves
// keyboard focus into the WebView. *edge.ICoreWebView2Controller implements it.
type webViewFocusController interface {
	MoveFocus(reason edge.COREWEBVIEW2_MOVE_FOCUS_REASON) error
}

var _ webViewFocusController = (*edge.ICoreWebView2Controller)(nil)

// moveWebViewFocus moves keyboard focus into the WebView.
//
// A failed focus request must never terminate the application. WebView2
// rejects MoveFocus for a disabled window, which is what a modal dialog (for
// example the native file picker) does to the window that owns it. The
// go-webview2 Chromium.Focus method sends that error to errorCallback, which
// exits the process, so call MoveFocus through the controller directly and
// log a failure instead.
func moveWebViewFocus(controller webViewFocusController, logf func(format string, args ...interface{})) {
	if err := controller.MoveFocus(edge.COREWEBVIEW2_MOVE_FOCUS_REASON_PROGRAMMATIC); err != nil {
		logf("Unable to move focus to the WebView: %v", err)
	}
}

// focusDeferral remembers a focus request that arrived while the host window
// was disabled, so it can be honoured once the window can take focus again.
type focusDeferral struct {
	pending bool
}

// request records a WM_SETFOCUS and reports whether the WebView should be
// focused immediately. While the window is disabled the request is kept.
func (d *focusDeferral) request(enabled bool) bool {
	if !enabled {
		// A modal dialog disables the window it owns, but Windows can still
		// deliver WM_SETFOCUS to that window before re-enabling it.
		d.pending = true
		return false
	}
	d.pending = false
	return true
}

// retry reports whether a deferred request can be honoured now. enabled,
// focused and foreground describe the host window at the time of the call.
//
// A request is dropped once focus has moved to another window so that it
// cannot pull focus back later. It is kept while the window is focused but
// not yet the foreground window, because the foreground window can still be
// the dialog that is closing.
func (d *focusDeferral) retry(enabled, focused, foreground bool) bool {
	if !d.pending || !enabled {
		return false
	}
	if !focused {
		d.pending = false
		return false
	}
	if !foreground {
		return false
	}
	d.pending = false
	return true
}

// recheckAfterRetry reports whether the deferred request should be checked
// again after the current message has been dispatched. A window that is
// focused but not yet foreground may still have the closing dialog as the
// foreground window; the posted WM_NULL re-check must not post another one.
func (d *focusDeferral) recheckAfterRetry(enabled, focused, foreground bool, msg uint32) bool {
	return d.pending && enabled && focused && !foreground && msg != w32.WM_NULL
}

// cancel drops a deferred request.
func (d *focusDeferral) cancel() {
	d.pending = false
}

// isInactiveActivation reports whether a WM_ACTIVATE wParam describes the
// window becoming inactive. The activation state is in the low word; the high
// word is the minimized flag.
func isInactiveActivation(wparam uintptr) bool {
	return w32.LOWORD(uint32(wparam)) == w32.WA_INACTIVE
}

// handleSetFocus forwards a WM_SETFOCUS to the WebView. A request that
// arrives while the window is disabled is deferred until the window is
// enabled and focused again.
func (w *Window) handleSetFocus() {
	if w.deferredFocus.request(w32.IsWindowEnabled(w.Handle())) {
		w.focusWebView()
	}
}

// restoreDeferredFocus hands focus to the WebView when a request that was
// deferred while the window was disabled can be honoured. It runs after the
// window has processed a message that may make it focusable again: WM_ENABLE,
// an activation, or the follow-up WM_NULL posted when the foreground window
// was still catching up.
func (w *Window) restoreDeferredFocus(msg uint32) {
	enabled := w32.IsWindowEnabled(w.Handle())
	focused := w32.GetFocus() == w.Handle()
	foreground := w32.GetForegroundWindow() == w.Handle()
	if w.deferredFocus.retry(enabled, focused, foreground) {
		w.focusWebView()
		return
	}
	if w.deferredFocus.recheckAfterRetry(enabled, focused, foreground, msg) {
		// The foreground window can lag behind the activation messages. Check
		// once more after the current message has been dispatched.
		if !w32.PostMessage(w.Handle(), w32.WM_NULL, 0, 0) {
			log.Printf("Unable to post WM_NULL to retry deferred WebView focus")
		}
	}
}

// focusWebView moves keyboard focus into the WebView when a controller is
// available. A missing controller (still starting up or already torn down) is
// simply skipped.
func (w *Window) focusWebView() {
	if w.chromium == nil {
		return
	}
	controller := w.chromium.GetController()
	if controller == nil {
		return
	}
	moveWebViewFocus(controller, log.Printf)
}

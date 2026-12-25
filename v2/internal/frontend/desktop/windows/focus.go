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
// It is only accessed from the window thread (WndProc and the WM_SETFOCUS
// handler it dispatches).
type focusDeferral struct {
	pending    bool
	rechecks   int
	generation uint32
}

// maxFocusRechecks bounds how many times a deferred request may ask for a
// re-check message. The window's foreground state can lag behind the
// activation messages, but a window that never becomes foreground must not
// keep the request alive forever.
const maxFocusRechecks = 2

// wmRetryDeferredFocus is a private message posted to the window to re-check a
// deferred focus request after the current message has been dispatched. A
// dedicated message is used instead of WM_NULL so unrelated WM_NULL messages
// cannot consume the re-check budget.
const wmRetryDeferredFocus = w32.WM_APP + 0x51

// request records a WM_SETFOCUS and reports whether the WebView should be
// focused immediately. While the window is disabled the request is kept.
func (d *focusDeferral) request(enabled bool) bool {
	// Re-check messages posted for an earlier request belong to a past
	// generation and must not count against this one.
	d.generation++
	if !enabled {
		// A modal dialog disables the window it owns, but Windows can still
		// deliver WM_SETFOCUS to that window before re-enabling it.
		d.pending = true
		d.rechecks = 0
		return false
	}
	d.pending = false
	d.rechecks = 0
	return true
}

// retry reports whether a deferred request can be honoured now. enabled,
// focused and foreground describe the host window at the time of the call.
//
// A request is dropped once focus has moved to another top-level window so
// that it cannot pull focus back later. It is kept while the host window (or
// one of its child windows, such as the WebView2 controller) holds focus but
// the host is not yet the foreground window, because the foreground window
// can still be the dialog that is closing.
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
// foreground window, so each re-check may post another message. After
// maxFocusRechecks re-checks the request is dropped so it cannot stay pending
// forever.
func (d *focusDeferral) recheckAfterRetry(enabled, focused, foreground bool) bool {
	if !d.pending || !enabled || !focused || foreground {
		return false
	}
	if d.rechecks >= maxFocusRechecks {
		d.pending = false
		log.Printf("Dropping deferred WebView focus after %d re-checks", maxFocusRechecks)
		return false
	}
	d.rechecks++
	return true
}

// cancel drops a deferred request.
func (d *focusDeferral) cancel() {
	d.pending = false
	d.rechecks = 0
	d.generation++
}

// isCurrent reports whether a posted re-check message belongs to the current
// request. A message posted before request or cancel carries an older
// generation and is ignored, so it cannot consume the re-check budget of a
// request that started after it was posted.
func (d *focusDeferral) isCurrent(generation uint32) bool {
	return d.generation == generation
}

// isInactiveActivation reports whether a WM_ACTIVATE wParam describes the
// window becoming inactive. The activation state is in the low word; the high
// word is the minimized flag.
func isInactiveActivation(wparam uintptr) bool {
	return w32.LOWORD(uint32(wparam)) == w32.WA_INACTIVE
}

// gaRoot is GA_ROOT: the root window of the given window's tree.
const gaRoot = 2

// focusIsInWindow reports whether keyboard focus belongs to the host window:
// either the window itself holds focus or one of its child windows does (for
// example the WebView2 controller after a modal dialog closes). Focus on
// another top-level window means focus moved away and must not be pulled
// back.
func focusIsInWindow(window, focus w32.HWND) bool {
	if window == 0 || focus == 0 {
		return false
	}
	return focus == window || w32.GetAncestor(focus, gaRoot) == window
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
// an activation, or the follow-up message posted when the foreground window
// was still catching up.
func (w *Window) restoreDeferredFocus() {
	enabled := w32.IsWindowEnabled(w.Handle())
	focused := focusIsInWindow(w.Handle(), w32.GetFocus())
	foreground := w32.GetForegroundWindow() == w.Handle()
	if w.deferredFocus.retry(enabled, focused, foreground) {
		w.focusWebView()
		return
	}
	if w.deferredFocus.recheckAfterRetry(enabled, focused, foreground) {
		// The foreground window can lag behind the activation messages. Check
		// again after the current message has been dispatched.
		if !w32.PostMessage(w.Handle(), wmRetryDeferredFocus, uintptr(w.deferredFocus.generation), 0) {
			log.Printf("Unable to post deferred WebView focus re-check")
			w.deferredFocus.cancel()
		}
	}
}

// handleRetryDeferredFocus handles a posted re-check message. A message that
// belongs to an earlier request is ignored.
func (w *Window) handleRetryDeferredFocus(generation uintptr) {
	if w.deferredFocus.isCurrent(uint32(generation)) {
		w.restoreDeferredFocus()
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
		log.Printf("Unable to focus the WebView: controller is not available")
		return
	}
	moveWebViewFocus(controller, log.Printf)
}

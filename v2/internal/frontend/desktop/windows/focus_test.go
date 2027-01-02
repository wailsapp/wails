//go:build windows
// +build windows

package windows

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/wails/v2/internal/frontend/desktop/windows/winc/w32"
)

type fakeFocusController struct {
	reasons []edge.COREWEBVIEW2_MOVE_FOCUS_REASON
	err     error
}

func (f *fakeFocusController) MoveFocus(reason edge.COREWEBVIEW2_MOVE_FOCUS_REASON) error {
	f.reasons = append(f.reasons, reason)
	return f.err
}

func TestMoveWebViewFocus(t *testing.T) {
	t.Run("moves focus programmatically", func(t *testing.T) {
		controller := &fakeFocusController{}
		var logged []string
		moveWebViewFocus(controller, func(format string, args ...interface{}) {
			logged = append(logged, fmt.Sprintf(format, args...))
		})
		if len(controller.reasons) != 1 || controller.reasons[0] != edge.COREWEBVIEW2_MOVE_FOCUS_REASON_PROGRAMMATIC {
			t.Fatalf("MoveFocus reasons = %v, want one PROGRAMMATIC", controller.reasons)
		}
		if len(logged) != 0 {
			t.Fatalf("unexpected log output: %v", logged)
		}
	})

	t.Run("a refused focus is logged, not fatal", func(t *testing.T) {
		// This is the error WebView2 returns when the window that owns the
		// WebView is disabled by a modal file dialog.
		controller := &fakeFocusController{err: errors.New("The parameter is incorrect.")}
		var logged []string
		moveWebViewFocus(controller, func(format string, args ...interface{}) {
			logged = append(logged, fmt.Sprintf(format, args...))
		})
		if len(controller.reasons) != 1 {
			t.Fatalf("MoveFocus calls = %d, want 1", len(controller.reasons))
		}
		if len(logged) != 1 || !strings.Contains(logged[0], "The parameter is incorrect.") {
			t.Fatalf("error was not logged: %v", logged)
		}
	})
}

func TestFocusDeferral(t *testing.T) {
	t.Run("enabled window is focused immediately", func(t *testing.T) {
		var d focusDeferral
		if !d.request(true) {
			t.Fatal("focus request for an enabled window was deferred")
		}
		if d.pending {
			t.Fatal("focus request for an enabled window stayed pending")
		}
	})

	t.Run("disabled window defers the request until it can be honoured", func(t *testing.T) {
		var d focusDeferral
		if d.request(false) {
			t.Fatal("focus request for a disabled window was forwarded")
		}
		if !d.pending {
			t.Fatal("focus request for a disabled window was not remembered")
		}
		if d.retry(false, true, true) {
			t.Fatal("deferred focus was honoured while the window was still disabled")
		}
		if !d.retry(true, true, true) {
			t.Fatal("deferred focus was not honoured after the window was enabled")
		}
		if d.pending {
			t.Fatal("deferred focus stayed pending after it was honoured")
		}
	})

	t.Run("request is dropped when focus moved elsewhere", func(t *testing.T) {
		var d focusDeferral
		d.request(false)
		if d.retry(true, false, true) {
			t.Fatal("deferred focus was honoured after focus moved elsewhere")
		}
		if d.pending {
			t.Fatal("deferred focus stayed pending after focus moved elsewhere")
		}
		if d.retry(true, true, true) {
			t.Fatal("stale focus request was honoured")
		}
	})

	t.Run("request waits until the window is the foreground window", func(t *testing.T) {
		var d focusDeferral
		d.request(false)
		if d.retry(true, true, false) {
			t.Fatal("deferred focus was honoured before the window reached the foreground")
		}
		if !d.pending {
			t.Fatal("deferred focus was dropped while the foreground window was catching up")
		}
		if !d.retry(true, true, true) {
			t.Fatal("deferred focus was not honoured after the window reached the foreground")
		}
	})

	t.Run("cancel drops a deferred request", func(t *testing.T) {
		var d focusDeferral
		d.request(false)
		d.cancel()
		if d.retry(true, true, true) {
			t.Fatal("cancelled focus request was honoured")
		}
	})

	t.Run("enabled focus supersedes a deferred request", func(t *testing.T) {
		var d focusDeferral
		d.request(false)
		if !d.request(true) {
			t.Fatal("enabled focus was not forwarded")
		}
		if d.pending {
			t.Fatal("deferred request survived an enabled focus")
		}
	})
}

func TestIsInactiveActivation(t *testing.T) {
	tests := []struct {
		name   string
		wparam uintptr
		want   bool
	}{
		{name: "inactive", wparam: w32.WA_INACTIVE, want: true},
		{name: "active", wparam: w32.WA_ACTIVE, want: false},
		{name: "click active", wparam: w32.WA_CLICKACTIVE, want: false},
		{name: "inactive and minimized", wparam: (1 << 16) | w32.WA_INACTIVE, want: true},
		{name: "active and minimized", wparam: (1 << 16) | w32.WA_ACTIVE, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isInactiveActivation(tt.wparam); got != tt.want {
				t.Errorf("isInactiveActivation(%#x) = %v, want %v", tt.wparam, got, tt.want)
			}
		})
	}
}

func TestFocusDeferralRecheckAfterRetry(t *testing.T) {
	tests := []struct {
		name                         string
		pending                      bool
		enabled, focused, foreground bool
		want                         bool
	}{
		{
			name:    "focused but not foreground waits for the next message",
			pending: true, enabled: true, focused: true, foreground: false, want: true,
		},
		{
			name:    "already foreground needs no recheck",
			pending: true, enabled: true, focused: true, foreground: true, want: false,
		},
		{
			name:    "not focused needs no recheck",
			pending: true, enabled: true, focused: false, foreground: false, want: false,
		},
		{
			name:    "disabled needs no recheck",
			pending: true, enabled: false, focused: true, foreground: false, want: false,
		},
		{
			name:    "no pending request needs no recheck",
			pending: false, enabled: true, focused: true, foreground: false, want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := focusDeferral{pending: tt.pending}
			if got := d.recheckAfterRetry(tt.enabled, tt.focused, tt.foreground); got != tt.want {
				t.Errorf("recheckAfterRetry() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFocusDeferralRechecksAreBounded(t *testing.T) {
	var d focusDeferral
	d.request(false)

	for i := 0; i < maxFocusRechecks; i++ {
		if !d.recheckAfterRetry(true, true, false) {
			t.Fatalf("re-check %d was not requested", i+1)
		}
	}
	if d.recheckAfterRetry(true, true, false) {
		t.Fatal("re-check was requested past the bound")
	}
	if d.pending {
		t.Fatal("request stayed pending after its re-check budget was exhausted")
	}

	// A new focus request starts a fresh budget.
	d.request(false)
	if !d.recheckAfterRetry(true, true, false) {
		t.Fatal("a new request did not get a fresh re-check budget")
	}
}

func TestFocusDeferralStaleRechecksAreIgnored(t *testing.T) {
	var d focusDeferral
	if d.request(false) {
		t.Fatal("focus request for a disabled window was forwarded")
	}
	posted := d.generation
	if !d.recheckAfterRetry(true, true, false) {
		t.Fatal("re-check was not requested")
	}
	if !d.isCurrent(posted) {
		t.Fatal("re-check message posted for the current request does not match")
	}

	// A message posted before cancel belongs to a past generation.
	d.cancel()
	if d.isCurrent(posted) {
		t.Fatal("re-check message from before cancel still matches")
	}

	// A new request starts a new generation; the older message must not
	// consume its re-check budget.
	d.request(false)
	if d.isCurrent(posted) {
		t.Fatal("re-check message from a previous request still matches a new request")
	}
	if !d.isCurrent(d.generation) {
		t.Fatal("re-check message posted for the new request does not match")
	}

	// An enabled focus request also supersedes messages from the past.
	current := d.generation
	if !d.request(true) {
		t.Fatal("focus request for an enabled window was deferred")
	}
	if d.isCurrent(current) {
		t.Fatal("re-check message from before an enabled focus request still matches")
	}
}

func TestHandleRetryDeferredFocusIgnoresStaleGeneration(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	className, err := syscall.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}
	// Hidden so the test never takes keyboard focus from the user.
	hwnd := w32.CreateWindowEx(0, className, nil, w32.WS_POPUP, 0, 0, 10, 10, 0, 0, 0, nil)
	if hwnd == 0 {
		t.Fatal("failed to create test window")
	}
	defer w32.DestroyWindow(hwnd)

	w := &Window{}
	w.SetHandle(hwnd)

	if w.deferredFocus.request(false) {
		t.Fatal("focus request for a disabled window was forwarded")
	}
	stale := w.deferredFocus.generation
	w.deferredFocus.cancel()

	// Start a newer pending request. The enabled hidden window does not hold
	// focus, so a stale message that reached restoreDeferredFocus would clear
	// this newer request.
	if w.deferredFocus.request(false) {
		t.Fatal("focus request for a disabled window was forwarded")
	}
	want := focusDeferral{pending: true, rechecks: 0, generation: w.deferredFocus.generation}

	w.handleRetryDeferredFocus(uintptr(stale))
	if w.deferredFocus != want {
		t.Fatalf("stale re-check message changed the deferred request: got %+v, want %+v", w.deferredFocus, want)
	}

	// A message for the current generation is processed: the hidden window is
	// not focused, so the request is dropped.
	w.handleRetryDeferredFocus(uintptr(want.generation))
	if w.deferredFocus.pending {
		t.Fatal("current re-check message did not process the deferred request")
	}
}

func TestFocusWebViewWithoutControllerIsNoOp(t *testing.T) {
	w := &Window{}
	w.focusWebView()

	w.chromium = edge.NewChromium()
	w.focusWebView()
}

func TestHandleSetFocusDefersWhileWindowIsDisabled(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	className, err := syscall.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}
	// A hidden window so the test never takes keyboard focus from the user.
	hwnd := w32.CreateWindowEx(0, className, nil, 0x80000000 /* WS_POPUP */, 0, 0, 10, 10, 0, 0, 0, nil)
	if hwnd == 0 {
		t.Fatal("failed to create test window")
	}
	defer w32.DestroyWindow(hwnd)

	w := &Window{}
	w.SetHandle(hwnd)
	w.chromium = edge.NewChromium()

	w.handleSetFocus()
	if w.deferredFocus.pending {
		t.Fatal("focus for an enabled window was deferred")
	}

	w32.EnableWindow(hwnd, false)
	w.handleSetFocus()
	if !w.deferredFocus.pending {
		t.Fatal("focus for a disabled window was not deferred")
	}
}

func TestFocusIsInWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	className, err := syscall.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}
	// Hidden windows so the test never takes keyboard focus from the user.
	parent := w32.CreateWindowEx(0, className, nil, w32.WS_POPUP, 0, 0, 10, 10, 0, 0, 0, nil)
	if parent == 0 {
		t.Fatal("failed to create parent test window")
	}
	defer w32.DestroyWindow(parent)
	child := w32.CreateWindowEx(0, className, nil, w32.WS_CHILD, 0, 0, 10, 10, parent, 0, 0, nil)
	if child == 0 {
		t.Fatal("failed to create child test window")
	}
	defer w32.DestroyWindow(child)
	other := w32.CreateWindowEx(0, className, nil, w32.WS_POPUP, 0, 0, 10, 10, 0, 0, 0, nil)
	if other == 0 {
		t.Fatal("failed to create unrelated test window")
	}
	defer w32.DestroyWindow(other)

	tests := []struct {
		name          string
		window, focus w32.HWND
		want          bool
	}{
		{name: "host window itself holds focus", window: parent, focus: parent, want: true},
		{name: "a child window holds focus", window: parent, focus: child, want: true},
		{name: "another top-level window holds focus", window: parent, focus: other, want: false},
		{name: "no focus", window: parent, focus: 0, want: false},
		{name: "no window", window: 0, focus: parent, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := focusIsInWindow(tt.window, tt.focus); got != tt.want {
				t.Errorf("focusIsInWindow(%v, %v) = %v, want %v", tt.window, tt.focus, got, tt.want)
			}
		})
	}
}

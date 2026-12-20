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
		msg                          uint32
		want                         bool
	}{
		{
			name:    "focused but not foreground waits for the next message",
			pending: true, enabled: true, focused: true, foreground: false, msg: w32.WM_ENABLE, want: true,
		},
		{
			name:    "the posted recheck does not post another message",
			pending: true, enabled: true, focused: true, foreground: false, msg: w32.WM_NULL, want: false,
		},
		{
			name:    "already foreground needs no recheck",
			pending: true, enabled: true, focused: true, foreground: true, msg: w32.WM_ENABLE, want: false,
		},
		{
			name:    "not focused needs no recheck",
			pending: true, enabled: true, focused: false, foreground: false, msg: w32.WM_ENABLE, want: false,
		},
		{
			name:    "disabled needs no recheck",
			pending: true, enabled: false, focused: true, foreground: false, msg: w32.WM_ENABLE, want: false,
		},
		{
			name:    "no pending request needs no recheck",
			pending: false, enabled: true, focused: true, foreground: false, msg: w32.WM_ENABLE, want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := focusDeferral{pending: tt.pending}
			if got := d.recheckAfterRetry(tt.enabled, tt.focused, tt.foreground, tt.msg); got != tt.want {
				t.Errorf("recheckAfterRetry() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFocusDeferralRechecksAreBounded(t *testing.T) {
	var d focusDeferral
	d.request(false)

	// The posted WM_NULL is the re-check itself; it must not consume the budget
	// or ask for another message.
	if d.recheckAfterRetry(true, true, false, w32.WM_NULL) {
		t.Fatal("WM_NULL requested another re-check")
	}
	if d.rechecks != 0 {
		t.Fatal("WM_NULL consumed a re-check")
	}

	for i := 0; i < maxFocusRechecks; i++ {
		if !d.recheckAfterRetry(true, true, false, w32.WM_ACTIVATE) {
			t.Fatalf("re-check %d was not requested", i+1)
		}
	}
	if d.recheckAfterRetry(true, true, false, w32.WM_ACTIVATE) {
		t.Fatal("re-check was requested past the bound")
	}
	if d.pending {
		t.Fatal("request stayed pending after its re-check budget was exhausted")
	}

	// A new focus request starts a fresh budget.
	d.request(false)
	if !d.recheckAfterRetry(true, true, false, w32.WM_ENABLE) {
		t.Fatal("a new request did not get a fresh re-check budget")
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

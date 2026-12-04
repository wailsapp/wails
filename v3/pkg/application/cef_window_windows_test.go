//go:build cef && windows

package application

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// A CEF window is an ordinary Win32 window whose messages arrive at a Go
// window procedure, so what an application is told about its window is decided
// here rather than by the webview. These tests state, message by message, what
// the window procedure reports - because the failure they guard against is
// silent: a window that works perfectly while every listener on it goes unfired.
//
// The identifiers are the same ones the system webview backend uses, which is
// what makes the cross-platform events work too: events.DefaultWindowEventMapping
// is keyed on runtime.GOOS rather than on a build tag, so an events.Windows.*
// event emitted from a CEF build maps to its events.Common.* counterpart
// exactly as it does in a default build.

// newCefWindowForTest builds a window with no HWND and no browser. Every call
// the window procedure makes into either is guarded, so the message handling
// can be exercised without a desktop.
func newCefWindowForTest() *cefWebviewWindow {
	return &cefWebviewWindow{parent: &WebviewWindow{id: 1}}
}

// collectEvents runs one message through the window procedure and returns the
// window events it emitted. emit is asynchronous - it hands the event to the
// windowEvents channel, which nothing drains in a test - so this drains it.
func collectEvents(t *testing.T, w *cefWebviewWindow, msg uint32, wParam, lParam uintptr) []events.WindowEventType {
	t.Helper()
	drainWindowEvents()

	done := make(chan struct{})
	go func() {
		w.wndProc(msg, wParam, lParam)
		close(done)
	}()

	var got []events.WindowEventType
	deadline := time.After(2 * time.Second)
	for {
		select {
		case event := <-windowEvents:
			got = append(got, events.WindowEventType(event.EventID))
		case <-done:
			// The procedure has returned; take whatever is still queued.
			for {
				select {
				case event := <-windowEvents:
					got = append(got, events.WindowEventType(event.EventID))
				case <-time.After(150 * time.Millisecond):
					return got
				}
			}
		case <-deadline:
			t.Fatalf("the window procedure did not return for message %#x", msg)
		}
	}
}

func drainWindowEvents() {
	for {
		select {
		case <-windowEvents:
		default:
			return
		}
	}
}

func contains(haystack []events.WindowEventType, needle events.WindowEventType) bool {
	for _, candidate := range haystack {
		if candidate == needle {
			return true
		}
	}
	return false
}

func TestWindowProcReportsWindowEvents(t *testing.T) {
	tests := []struct {
		name   string
		msg    uint32
		wParam uintptr
		lParam uintptr
		want   events.WindowEventType
	}{
		{"activated", w32.WM_ACTIVATE, w32.WA_ACTIVE, 0, events.Windows.WindowActive},
		{"activated by click", w32.WM_ACTIVATE, w32.WA_CLICKACTIVE, 0, events.Windows.WindowClickActive},
		{"deactivated", w32.WM_ACTIVATE, w32.WA_INACTIVE, 0, events.Windows.WindowInactive},
		{"focused", w32.WM_SETFOCUS, 0, 0, events.Windows.WindowSetFocus},
		{"unfocused", w32.WM_KILLFOCUS, 0, 0, events.Windows.WindowKillFocus},
		{"shown", w32.WM_SHOWWINDOW, 1, 0, events.Windows.WindowShow},
		{"hidden", w32.WM_SHOWWINDOW, 0, 0, events.Windows.WindowHide},
		{"minimised", w32.WM_SIZE, w32.SIZE_MINIMIZED, 0, events.Windows.WindowMinimise},
		{"maximised", w32.WM_SIZE, w32.SIZE_MAXIMIZED, 0, events.Windows.WindowMaximise},
		{"restored", w32.WM_SIZE, w32.SIZE_RESTORED, 0, events.Windows.WindowRestore},
		{"resized", w32.WM_SIZE, w32.SIZE_RESTORED, 0, events.Windows.WindowDidResize},
		{"closing", w32.WM_CLOSE, 0, 0, events.Windows.WindowClosing},
		{"painted", w32.WM_PAINT, 0, 0, events.Windows.WindowPaint},
		{"background erased", w32.WM_ERASEBKGND, 0, 0, events.Windows.WindowBackgroundErase},
		{"dpi changed", w32.WM_DPICHANGED, 0, 0, events.Windows.WindowDPIChanged},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			w := newCefWindowForTest()
			got := collectEvents(t, w, test.msg, test.wParam, test.lParam)
			if !contains(got, test.want) {
				t.Errorf("message %#x reported %v, which does not include %v",
					test.msg, got, test.want)
			}
		})
	}
}

// Minimising is a resize as far as an application is concerned, and the system
// webview backend reports one. Found by running the same application on both
// backends and comparing what each reported: CEF was one resize short.
func TestWindowProcReportsResizeOnMinimise(t *testing.T) {
	w := newCefWindowForTest()
	got := collectEvents(t, w, w32.WM_SIZE, w32.SIZE_MINIMIZED, 0)
	if !contains(got, events.Windows.WindowDidResize) {
		t.Errorf("minimising reported %v, which does not include %v",
			got, events.Windows.WindowDidResize)
	}
}

// Handing focus to the browser costs the frame window its own focus, so
// Windows sends a WM_KILLFOCUS that has nothing to do with the application
// losing focus. Reporting it tells a window it went out of focus every time it
// came into focus; the system webview backend suppresses the same message for
// the same reason.
func TestWindowProcIgnoresFocusHandoff(t *testing.T) {
	w := newCefWindowForTest()

	// The genuine article is still reported.
	if got := collectEvents(t, w, w32.WM_KILLFOCUS, 0, 0); !contains(got, events.Windows.WindowKillFocus) {
		t.Fatalf("a plain kill focus reported %v, which does not include %v",
			got, events.Windows.WindowKillFocus)
	}

	w.focusingBrowser = true
	defer func() { w.focusingBrowser = false }()
	if got := collectEvents(t, w, w32.WM_KILLFOCUS, 0, 0); contains(got, events.Windows.WindowKillFocus) {
		t.Errorf("the focus handoff to the browser reported %v", events.Windows.WindowKillFocus)
	}
}

// Coming back from minimised arrives as an ordinary SIZE_RESTORED or
// SIZE_MAXIMIZED, so a window can only report the un-minimise if it remembers
// that it was minimised. Without that an application is told the window was
// minimised and never told it came back.
func TestWindowProcReportsUnMinimise(t *testing.T) {
	for _, restore := range []struct {
		name   string
		wParam uintptr
	}{
		{"restored", w32.SIZE_RESTORED},
		{"maximised", w32.SIZE_MAXIMIZED},
	} {
		t.Run(restore.name, func(t *testing.T) {
			w := newCefWindowForTest()

			if got := collectEvents(t, w, w32.WM_SIZE, w32.SIZE_MINIMIZED, 0); !contains(got, events.Windows.WindowMinimise) {
				t.Fatalf("minimising reported %v, which does not include %v", got, events.Windows.WindowMinimise)
			}
			got := collectEvents(t, w, w32.WM_SIZE, restore.wParam, 0)
			if !contains(got, events.Windows.WindowUnMinimise) {
				t.Errorf("leaving the minimised state reported %v, which does not include %v",
					got, events.Windows.WindowUnMinimise)
			}
		})
	}

	// The same message on a window that was never minimised must not claim one.
	t.Run("without a preceding minimise", func(t *testing.T) {
		w := newCefWindowForTest()
		got := collectEvents(t, w, w32.WM_SIZE, w32.SIZE_RESTORED, 0)
		if contains(got, events.Windows.WindowUnMinimise) {
			t.Errorf("a restore with no minimise before it reported %v", events.Windows.WindowUnMinimise)
		}
	})
}

// A move is reported once the window has stopped moving rather than on every
// WM_MOVE, as the system webview backend does: dragging a window otherwise
// floods every listener with hundreds of events.
func TestWindowProcDebouncesMoves(t *testing.T) {
	w := newCefWindowForTest()
	drainWindowEvents()

	for i := 0; i < 20; i++ {
		w.wndProc(w32.WM_MOVE, 0, 0)
	}

	var moves int
	deadline := time.After(2 * time.Second)
	quiet := time.NewTimer(500 * time.Millisecond)
	defer quiet.Stop()
	for done := false; !done; {
		select {
		case event := <-windowEvents:
			if events.WindowEventType(event.EventID) == events.Windows.WindowDidMove {
				moves++
			}
			quiet.Reset(500 * time.Millisecond)
		case <-quiet.C:
			done = true
		case <-deadline:
			done = true
		}
	}

	if moves == 0 {
		t.Fatal("twenty moves reported nothing, so an application is never told the window moved")
	}
	if moves > 2 {
		t.Errorf("twenty moves reported %d events; they are not being debounced", moves)
	}
}

// Closing the last window ends the application, unless the option to keep it
// running says otherwise. Found by closing the window of the same application
// on both backends: the default build's process went away and the CEF build's
// did not, leaving its subprocesses behind - which is worse than untidy,
// because a leftover process holds CEF's SingletonLock and the next launch
// aborts.
func TestQuitsWhenTheLastWindowCloses(t *testing.T) {
	previousApp := globalApplication
	previousRegistry := cefWindowRegistry
	t.Cleanup(func() {
		globalApplication = previousApp
		cefWindowRegistry = previousRegistry
	})
	globalApplication = &App{}

	tests := []struct {
		name      string
		remaining int
		disabled  bool
		want      bool
	}{
		{"last window", 0, false, true},
		{"another window is still open", 1, false, false},
		{"last window, quitting disabled", 0, true, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cefWindowRegistry = map[uint]*cefWebviewWindow{}
			for i := 0; i < test.remaining; i++ {
				cefWindowRegistry[uint(i+1)] = &cefWebviewWindow{}
			}
			globalApplication.options.Windows.DisableQuitOnLastWindowClosed = test.disabled

			if got := cefShouldQuitOnClose(); got != test.want {
				t.Errorf("with %d windows left and quitting disabled=%v, quitting was %v, want %v",
					test.remaining, test.disabled, got, test.want)
			}
		})
	}
}

// Every window event the CEF backend emits has to be one the shared mapping
// knows how to turn into a cross-platform event, or an application written
// against events.Common sees nothing. This checks the direction that actually
// breaks: an identifier emitted here that the mapping has never heard of.
func TestEmittedEventsAreMapped(t *testing.T) {
	mapping := events.DefaultWindowEventMapping()
	emitted := []events.WindowEventType{
		events.Windows.WindowActive,
		events.Windows.WindowClickActive,
		events.Windows.WindowInactive,
		events.Windows.WindowSetFocus,
		events.Windows.WindowKillFocus,
		events.Windows.WindowShow,
		events.Windows.WindowHide,
		events.Windows.WindowMinimise,
		events.Windows.WindowUnMinimise,
		events.Windows.WindowMaximise,
		events.Windows.WindowUnMaximise,
		events.Windows.WindowRestore,
		events.Windows.WindowDidResize,
		events.Windows.WindowDidMove,
		events.Windows.WindowClosing,
		events.Windows.WindowDPIChanged,
	}
	for _, event := range emitted {
		if _, ok := mapping[event]; !ok {
			t.Errorf("%v is emitted but has no cross-platform mapping, so events.Common listeners never see it", event)
		}
	}
}

//go:build !ios && !android

package application

// Helpers shared by the headless window characterisation tests. They wrap the
// shared harness without changing it.

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/devruntime"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// winLog collects what the application reports through its handlers and logger.
type winLog struct {
	mu       sync.Mutex
	errors   []string
	warnings []string
	panics   []string
	infos    []string
}

func (l *winLog) add(list *[]string, s string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	*list = append(*list, s)
}

func (l *winLog) take(list *[]string) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := *list
	*list = nil
	return out
}

func (l *winLog) Errors() []string   { return l.take(&l.errors) }
func (l *winLog) Warnings() []string { return l.take(&l.warnings) }
func (l *winLog) Panics() []string   { return l.take(&l.panics) }
func (l *winLog) Infos() []string    { return l.take(&l.infos) }

type winLogHandler struct{ log *winLog }

func (winLogHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level == slog.LevelInfo
}
func (h winLogHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h winLogHandler) WithGroup(string) slog.Handler      { return h }
func (h winLogHandler) Handle(_ context.Context, r slog.Record) error {
	parts := []string{r.Message}
	r.Attrs(func(a slog.Attr) bool {
		parts = append(parts, a.String())
		return true
	})
	h.log.add(&h.log.infos, strings.Join(parts, " "))
	return nil
}

// winHarness is the shared harness plus captured errors and a reader for the
// process-global windowEvents channel, which nothing else drains here.
type winHarness struct {
	*harness
	log *winLog

	mu      sync.Mutex
	emitted []windowEvent
	notify  chan struct{}
}

func newWinHarness(t *testing.T, opts ...func(*Options)) *winHarness {
	t.Helper()
	// Keep GetStartURL and the dev-ready notification independent of the
	// environment the tests are run from.
	t.Setenv("FRONTEND_DEVSERVER_URL", "")
	t.Setenv(devruntime.AddressEnv, "")

	log := &winLog{}
	all := append([]func(*Options){func(o *Options) {
		o.Logger = slog.New(winLogHandler{log})
		o.ErrorHandler = func(err error) { log.add(&log.errors, err.Error()) }
		o.WarningHandler = func(msg string) { log.add(&log.warnings, msg) }
		// Without this a recovered panic ends the test binary.
		o.PanicHandler = func(d *PanicDetails) { log.add(&log.panics, d.Error.Error()) }
	}}, opts...)

	h := &winHarness{harness: newHarness(t, all...), log: log, notify: make(chan struct{}, 1)}

	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case e := <-windowEvents:
				h.collect(e)
			case <-stop:
				for {
					select {
					case <-windowEvents:
					default:
						return
					}
				}
			}
		}
	}()
	// Custom events reach windows on a mailbox goroutine that reads the global
	// application. This listener is added last, so once it has seen a marker
	// event, every earlier delivery has finished.
	flushed := &flushListener{seen: make(chan struct{}, 1)}
	h.app.wailsEventListenerLock.Lock()
	h.app.wailsEventListeners = append(h.app.wailsEventListeners, flushed)
	h.app.wailsEventListenerLock.Unlock()

	// Registered after the harness cleanup, so it runs before it.
	t.Cleanup(func() {
		h.app.Event.Emit(flushEventName)
		select {
		case <-flushed.seen:
		case <-time.After(5 * time.Second):
			t.Error("custom events were not flushed")
		}
		close(stop)
		<-done
	})
	return h
}

const flushEventName = "headless-window:flush"

type flushListener struct{ seen chan struct{} }

func (l *flushListener) DispatchWailsEvent(e *CustomEvent) {
	if e.Name == flushEventName {
		l.seen <- struct{}{}
	}
}

func (h *winHarness) collect(e *windowEvent) {
	h.mu.Lock()
	h.emitted = append(h.emitted, *e)
	h.mu.Unlock()
	select {
	case h.notify <- struct{}{}:
	default:
	}
}

func (h *winHarness) sawEvent(want windowEvent) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Contains(h.emitted, want)
}

// expectEmit runs trigger and waits for the window event it should emit. Other
// tests that call App.Run leave windowEvents consumers parked for the life of
// the process (server mode does), and those can take an event first, so the
// trigger is repeated until this test's reader receives one. It must therefore
// be safe to repeat.
func (h *winHarness) expectEmit(windowID uint, event events.WindowEventType, trigger func()) {
	h.t.Helper()
	want := windowEvent{WindowID: windowID, EventID: uint(event)}
	h.mu.Lock()
	h.emitted = nil
	h.mu.Unlock()
	for range 100 {
		trigger()
		deadline := time.After(50 * time.Millisecond)
	wait:
		for {
			if h.sawEvent(want) {
				return
			}
			select {
			case <-h.notify:
			case <-deadline:
				break wait
			}
		}
	}
	h.t.Fatalf("window %d never emitted %s", windowID, events.JSEvent(uint(event)))
}

func eventually(t *testing.T, what string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}

func receive[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
		panic("unreachable")
	}
}

// canonicalKey is the form under which window key bindings are stored.
func canonicalKey(t *testing.T, shortcut string) string {
	t.Helper()
	acc, err := parseAccelerator(shortcut)
	if err != nil {
		t.Fatal(err)
	}
	return acc.String()
}

func setRuntimeLoaded(w *WebviewWindow, loaded bool) {
	w.pendingJSMutex.Lock()
	defer w.pendingJSMutex.Unlock()
	w.runtimeLoaded = loaded
}

func pendingJSOf(w *WebviewWindow) []string {
	w.pendingJSMutex.Lock()
	defer w.pendingJSMutex.Unlock()
	return slices.Clone(w.pendingJS)
}

func assertCalls(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("calls = %q, want %q", got, want)
	}
}

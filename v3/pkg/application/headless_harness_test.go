//go:build !ios && !android

package application

// Headless test harness: an App whose platform layer is made entirely of
// recording mocks (see headless_mocks_test.go), so that window, menu, tray,
// dialog and message-processing behaviour can be tested with no display.
//
// Usage:
//
//	h := newHarness(t)
//	w := h.window(WebviewWindowOptions{Name: "main"})
//	w.SetTitle("hello")
//	h.snapshot("window/set_title", h.rec.Calls())
//
// Snapshots live in testdata/snapshots and are rewritten with
//
//	go test ./pkg/application -update

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

var updateSnapshots = flag.Bool("update", false, "rewrite the golden snapshots in testdata/snapshots")

// recorder collects, in order, every call that reaches a mock platform object.
type recorder struct {
	mu    sync.Mutex
	calls []string
}

func (r *recorder) record(target, method string, args ...any) {
	parts := make([]string, len(args))
	for i, arg := range args {
		data, err := json.Marshal(arg)
		if err != nil {
			parts[i] = fmt.Sprintf("<%T>", arg)
			continue
		}
		parts[i] = string(data)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, target+"."+method+"("+strings.Join(parts, ", ")+")")
}

// Calls returns a copy of everything recorded so far.
func (r *recorder) Calls() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string{}, r.calls...)
}

// Take returns everything recorded so far and starts afresh.
func (r *recorder) Take() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	calls := append([]string{}, r.calls...)
	r.calls = nil
	return calls
}

type harness struct {
	t    *testing.T
	app  *App
	rec  *recorder
	plat *mockPlatformApp

	// keepInstalled leaves the application global after the test. It is for
	// tests that call App.Run in a subprocess: Run's channel readers cannot be
	// stopped, so restoring the globals underneath them is a data race.
	keepInstalled bool
}

// nullTransport stands in for the HTTP transport so that constructing an App
// opens nothing.
type nullTransport struct{}

func (nullTransport) Start(context.Context, *MessageProcessor) error { return nil }
func (nullTransport) JSClient() []byte                               { return nil }
func (nullTransport) Stop() error                                    { return nil }

// newHarness builds a running App backed by mocks and installs it as the global
// application for the duration of the test. Tests using it must not call
// t.Parallel: the application is process-global.
//
// Window and menu IDs are restarted at zero so that snapshots do not depend on
// which tests ran earlier.
func newHarness(t *testing.T, opts ...func(*Options)) *harness {
	t.Helper()

	options := Options{
		Name:      "Harness",
		Logger:    slog.New(slog.NewTextHandler(io.Discard, nil)),
		Transport: nullTransport{},
		Assets: AssetOptions{
			Handler:        http.NotFoundHandler(),
			DisableLogging: true,
		},
	}
	for _, opt := range opts {
		opt(&options)
	}

	previousApp := globalApplication
	previousOverrides := platformOverrides
	globalApplication = nil
	app := New(options)

	rec := &recorder{}
	plat := newMockPlatformApp(rec)
	installMockOverrides(rec, plat)

	app.impl = plat
	app.running = true
	app.Clipboard.clipboard = &Clipboard{impl: &mockClipboard{rec: rec}}
	app.Autostart.impl = &mockAutostart{rec: rec}
	app.GlobalShortcut.impl = &mockGlobalShortcut{rec: rec}

	resetIDs()

	h := &harness{t: t, app: app, rec: rec, plat: plat}
	t.Cleanup(func() {
		for _, window := range app.Window.GetAll() {
			if w, ok := window.(*WebviewWindow); ok {
				w.markAsDestroyed()
			}
		}
		app.cancel()
		app.eventPayloads.close()
		app.streams.close()
		drainWindowEvents()
		if !h.keepInstalled {
			platformOverrides = previousOverrides
			globalApplication = previousApp
		}
	})

	return h
}

// drainWindowEvents empties the global window event queue. Outside App.Run it
// has no reader, so events left by one test would eventually block another.
func drainWindowEvents() {
	for {
		select {
		case <-windowEvents:
		default:
			return
		}
	}
}

func resetIDs() {
	windowIDLock.Lock()
	windowID = 0
	windowIDLock.Unlock()
	atomic.StoreUintptr(&menuItemID, 0)
}

// window creates a window and runs it, so that it has a MockWindow behind it.
// The calls made while creating it are discarded from the recording.
func (h *harness) window(options WebviewWindowOptions) *WebviewWindow {
	h.t.Helper()
	w := h.app.Window.NewWithOptions(options)
	if w.impl == nil {
		h.t.Fatal("harness window has no platform implementation")
	}
	h.rec.Take()
	return w
}

// mock returns the MockWindow behind w.
func (h *harness) mock(w *WebviewWindow) *MockWindow {
	h.t.Helper()
	m, ok := w.impl.(*MockWindow)
	if !ok {
		h.t.Fatalf("window %q is not backed by a MockWindow: %T", w.Name(), w.impl)
	}
	return m
}

// snapshot compares value, rendered as indented JSON, with the golden file
// testdata/snapshots/<name>.json.
func (h *harness) snapshot(name string, value any) {
	h.t.Helper()
	assertSnapshot(h.t, name, value)
}

func assertSnapshot(t *testing.T, name string, value any) {
	t.Helper()

	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		t.Fatalf("snapshot %s: %v", name, err)
	}

	path := filepath.Join("testdata", "snapshots", filepath.FromSlash(name)+".json")
	if *updateSnapshots {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, buffer.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("snapshot %s is missing (create it with -update): %v", name, err)
	}
	// Git may check the fixtures out with CRLF line endings on Windows.
	want = bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
	if !bytes.Equal(want, buffer.Bytes()) {
		t.Errorf("snapshot %s differs (accept with -update)\n--- want\n%s\n--- got\n%s", name, want, buffer.Bytes())
	}
}

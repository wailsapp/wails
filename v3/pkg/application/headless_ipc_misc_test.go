//go:build !ios && !android

package application

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/events"
)

func TestHeadlessIPCURLValidator(t *testing.T) {
	inputs := []string{
		"https://wails.io", "HTTP://Example.com/a?b=c&d=e#f", "https://a.com/p;x?y;z#w;v",
		"https://user:pw@host/", "mailto:someone@example.com", "custom://thing", "tel:+123", "http://[::1]:80/",
		"", "/relative", "example.com", "javascript:alert(1)", "JavaScript:x", "data:text/html,x", "file:///etc/passwd",
		"ftp://x", "http://", "https:opaque", "http://a;b.com", "http://us;er@host/", "http://user:p;w@host/",
		"mailto:a;b", "mailto:a b", "https://a.com/|", "https://a.com/`", "https://a.com/$x", "https://a.com/\\",
		"https://a.com/<", "https://a.com/>", "https://a.com/ b", "https://a.com/\tb", "https://a.com/\nb",
		"https://a.com/\x00", "https://a.com/\x01", "https://a.com/\u007f", "https://a.com/\u0085", "https://a.com/\u00a0",
		"https://a.com/\u200b", "https://a.com/\u2028", "https://a.com/\ufeff", "https://a.com/\u00e9", "https://a.com/%zz", "://x",
	}
	results := []map[string]string{}
	for _, input := range inputs {
		output, err := ValidateAndSanitizeURL(input)
		result := map[string]string{"in": input}
		if err != nil {
			result["error"] = err.Error()
			// net/url's wording is not ours to pin.
			if strings.HasPrefix(result["error"], "invalid URL format") {
				result["error"] = "invalid URL format"
			}
		} else {
			result["out"] = output
		}
		results = append(results, result)
	}
	assertSnapshot(t, "ipc/urlvalidator", results)
}

type ipcFatal struct{ err error }

// ipcFatalError runs fn with an error handler that unwinds instead of letting
// the process exit, and returns what the handler received.
func ipcFatalError(t *testing.T, app *App, fn func()) (received error) {
	t.Helper()
	previous := app.options.ErrorHandler
	app.options.ErrorHandler = func(err error) { panic(ipcFatal{err}) }
	defer func() {
		app.options.ErrorHandler = previous
		fatal, ok := recover().(ipcFatal)
		if !ok {
			t.Fatal("expected a fatal error")
		}
		received = fatal.err
	}()
	fn()
	return nil
}

func TestHeadlessIPCErrors(t *testing.T) {
	h := newHarness(t)
	cause := errors.New("cause\n")
	describe := func(err error) map[string]any {
		var fatal *FatalError
		if !errors.As(err, &fatal) {
			t.Fatalf("not a FatalError: %v", err)
		}
		return map[string]any{"text": fatal.Error(), "internal": fatal.Internal(), "unwrapped": fatal.Unwrap().Error()}
	}
	h.snapshot("ipc/fatal_errors", map[string]any{
		"Fatal":     describe(ipcFatalError(t, h.app, func() { Fatal("bad %d: %w", 1, cause) })),
		"app.fatal": describe(ipcFatalError(t, h.app, func() { h.app.fatal("bad %d\n", 2) })),
	})

	err := ipcFatalError(t, h.app, func() {
		defer handlePanic()
		panic("unhandled")
	})
	if !strings.Contains(err.Error(), "panic error: unhandled\n") {
		t.Errorf("default panic handler: %v", err)
	}
}

func TestHeadlessIPCPanicHandling(t *testing.T) {
	var seen []*PanicDetails
	h := newHarness(t, func(o *Options) { o.PanicHandler = func(d *PanicDetails) { seen = append(seen, d) } })

	wrapped := errors.New("an error value")
	for _, value := range []any{wrapped, 42} {
		func() {
			defer handlePanic(handlePanicOptions{skipEnd: 1})
			panic(value)
		}()
	}
	func() { defer handlePanic() }()

	if len(seen) != 2 || seen[0].Error != wrapped || seen[1].Error.Error() != "42" {
		t.Fatalf("details: %+v", seen)
	}
	d := seen[0]
	if d.Time.IsZero() || !strings.Contains(d.StackTrace, "TestHeadlessIPCPanicHandling") || !strings.Contains(d.FullStackTrace, "goroutine ") {
		t.Errorf("incomplete details: %+v", d)
	}
	if got := getStackTrace(1000, 0); got != "" {
		t.Errorf("stack past the end = %q", got)
	}
	_ = h
}

func TestHeadlessIPCImage(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	source.Set(0, 0, color.NRGBA{10, 20, 30, 255})
	source.Set(1, 0, color.NRGBA{200, 100, 50, 128})
	source.Set(0, 1, color.NRGBA{1, 2, 3, 0})
	source.Set(1, 1, color.NRGBA{255, 255, 255, 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}
	rgba, err := pngToImage(encoded.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	w, h, argb := ToARGB(rgba)
	_, badErr := pngToImage([]byte("not a png"))
	assertSnapshot(t, "ipc/image", map[string]any{
		"width": w, "height": h, "rgba": hex.EncodeToString(rgba.Pix), "argb": hex.EncodeToString(argb),
		"bad input fails": badErr != nil,
	})
}

func TestHeadlessIPCInlineEventShim(t *testing.T) {
	script := strings.ReplaceAll(inlineEventShimJS, "\r\n", "\n")
	results := map[string]string{}
	for name, input := range map[string]struct {
		html  string
		allow bool
	}{
		"not allowed":      {"<p>", false},
		"empty":            {"", true},
		"fragment":         {"<p>hi</p>", true},
		"doctype":          {"<!DOCTYPE html><html></html>", true},
		"comment first":    {"<!-- c --><!doctype html><p>", true},
		"unclosed doctype": {"<!doctype", true},
		"already marked":   {"<script data-wails-inline-event-shim></script>", true},
	} {
		out := maybeInjectInlineEventShim(input.html, input.allow)
		results[name] = strings.ReplaceAll(strings.ReplaceAll(out, "\r\n", "\n"), script, "<shim>")
	}
	sum := sha256.Sum256([]byte(script))
	assertSnapshot(t, "ipc/inline_event_shim", map[string]any{"results": results, "shim sha256": hex.EncodeToString(sum[:])})
}

type ipcRunnable func()

func (r ipcRunnable) Run() { r() }

// The application's dispatch of messages arriving from the platform layer.
func TestHeadlessIPCApplicationDispatch(t *testing.T) {
	log := []string{}
	var h *harness
	h = newHarness(t, func(o *Options) {
		o.WarningHandler = func(s string) { log = append(log, "warning: "+s) }
		o.ErrorHandler = func(err error) { log = append(log, "error: "+err.Error()) }
		o.RawMessageHandler = func(w Window, message string, origin *OriginInfo) {
			log = append(log, fmt.Sprintf("raw from %s: %s %+v", w.Name(), message, *origin))
		}
	})
	h.app.wailsEventListeners = nil
	w := h.window(WebviewWindowOptions{Name: "main"})
	app := h.app
	step := func(name string, fn func()) {
		log = append(log, "# "+name)
		fn()
		for _, call := range h.rec.Take() {
			log = append(log, call)
		}
	}
	origin := &OriginInfo{Origin: "o", IsMainFrame: true}
	dropped := make(chan []string, 1)
	w.OnWindowEvent(events.Common.WindowFilesDropped, func(e *WindowEvent) { dropped <- e.Context().DroppedFiles() })
	focused := make(chan struct{}, 1)
	w.OnWindowEvent(events.Common.WindowFocus, func(*WindowEvent) { focused <- struct{}{} })
	h.rec.Take()

	step("raw message", func() {
		app.handleWindowMessage(&windowMessage{windowId: w.ID(), message: "hello", originInfo: origin})
	})
	step("wails message", func() { app.handleWindowMessage(&windowMessage{windowId: w.ID(), message: "wails:drag"}) })
	step("wails message from child frame", func() {
		app.handleWindowMessage(&windowMessage{windowId: w.ID(), message: "wails:drag", childFrame: true})
	})
	step("message for unknown window", func() { app.handleWindowMessage(&windowMessage{windowId: 99, message: "x"}) })
	step("drag and drop", func() {
		// Built directly: an App run by another test may still be reading the
		// global drag-and-drop channel.
		app.handleDragAndDropMessage(&dragAndDropMessage{
			windowId: w.ID(), filenames: []string{"/a"}, DropTarget: &DropTargetDetails{ElementID: "drop", X: 1},
		})
		log = append(log, fmt.Sprint("dropped: ", ipcWait(t, dropped)))
	})
	step("drag and drop unknown window", func() { app.handleDragAndDropMessage(&dragAndDropMessage{windowId: 99}) })
	step("key event", func() { app.handleWindowKeyEvent(&windowKeyEvent{windowId: w.ID(), acceleratorString: "ctrl+a"}) })
	step("key event unknown window", func() { app.handleWindowKeyEvent(&windowKeyEvent{windowId: 99}) })
	step("window event", func() {
		app.handleWindowEvent(&windowEvent{WindowID: w.ID(), EventID: uint(events.Common.WindowFocus)})
		app.handleWindowEvent(&windowEvent{WindowID: 99})
		ipcWait(t, focused)
	})
	step("quit, hide, show, icon", func() {
		app.Hide()
		app.Show()
		app.SetIcon([]byte{1, 2})
		app.Quit()
	})
	step("register service while running", func() { app.RegisterService(NewService(&ipcPlainService{})) })
	step("run again", func() { log = append(log, app.Run().Error()) })
	step("run when running", func() { app.runOrDeferToAppRun(ipcRunnable(func() { log = append(log, "ran now") })) })
	step("defer until run", func() {
		app.running = false
		app.runOrDeferToAppRun(ipcRunnable(func() { log = append(log, "ran early") }))
		log = append(log, fmt.Sprint("pending: ", len(app.pendingRun)))
		app.RegisterService(NewService(&ipcPlainService{}))
		log = append(log, fmt.Sprint("services: ", len(app.options.Services)))
		app.pendingRun, app.options.Services, app.running = nil, nil, true
	})
	step("should quit", func() {
		log = append(log, fmt.Sprint(app.shouldQuit()))
		app.options.ShouldQuit = func() bool { return false }
		log = append(log, fmt.Sprint(app.shouldQuit()))
	})
	h.snapshot("ipc/application_dispatch", log)

	if Get() != app || app.Config().Name != "Harness" || app.Context().Err() != nil || app.GetPID() == 0 {
		t.Error("accessors")
	}
	if app.Capabilities() != app.capabilities {
		t.Error("capabilities")
	}
	if New(Options{Name: "second"}) != app {
		t.Error("New should return the running application")
	}

	// Without a platform application these do nothing.
	bare := &App{}
	bare.Quit()
	bare.Hide()
	bare.Show()
	bare.SetIcon(nil)
}

// A quit check must not need the window manager, which a bare App lacks.
func TestShouldQuitWithoutWindowManager(t *testing.T) {
	app := &App{}
	if !app.shouldQuit() {
		t.Fatal("an application with no windows should quit")
	}
}

package application

import "testing"

// On Windows, runRequested decides whether a window keeps the application open.
func TestNewWindowCountsWhileItsCreatedCallbacksRun(t *testing.T) {
	newApp := func(callback func(*WebviewWindow)) (*App, *WebviewWindow) {
		app := &App{windows: make(map[uint]Window)}
		window := &WebviewWindow{id: 1}
		app.windowCreatedCallbacks = append(app.windowCreatedCallbacks, func(Window) { callback(window) })
		return app, window
	}

	during := false
	app, window := newApp(func(w *WebviewWindow) { during = w.runRequested.Load() })
	(&WindowManager{app: app}).addAndRun(window)
	if !during || !window.runRequested.Load() {
		t.Errorf("counted during the callback: %v, after it: %v, want both", during, window.runRequested.Load())
	}

	app, window = newApp(func(*WebviewWindow) { panic("callback failed") })
	func() {
		defer func() { _ = recover() }()
		(&WindowManager{app: app}).addAndRun(window)
	}()
	if len(app.pendingRun) != 0 || window.runRequested.Load() {
		t.Error("a window whose callback panicked still counts as open")
	}
}

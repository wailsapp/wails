package application

import (
	"testing"
	"time"
)

// A platform looks a key up by its canonical spelling, so a binding must be stored
// under it, however it was written.
func TestAddFindsAnySpelling(t *testing.T) {
	for _, spelling := range []string{"ctrl+k", "Ctrl+K", "CTRL+k"} {
		app := &App{keyBindings: make(map[string]func(Window))}
		manager := newKeyBindingManager(app)
		called := false
		manager.Add(spelling, func(Window) { called = true })
		if !manager.Process("Ctrl+K", &WebviewWindow{}) || !called {
			t.Fatalf("%q was not found", spelling)
		}
		manager.Remove(spelling)
		if manager.Process("Ctrl+K", &WebviewWindow{}) {
			t.Fatalf("%q was not removed", spelling)
		}
	}
}

func TestProcessKeyBindingRunsOffTheCallersThread(t *testing.T) {
	app := &App{keyBindings: make(map[string]func(Window))}
	app.KeyBinding = newKeyBindingManager(app)
	previous := globalApplication
	globalApplication = app
	t.Cleanup(func() { globalApplication = previous })
	window := &WebviewWindow{}
	called := make(chan Window, 1)
	block := make(chan struct{})
	app.KeyBinding.Add("F2", func(w Window) {
		<-block
		called <- w
	})
	if window.ProcessKeyBinding("ctrl+k") {
		t.Fatal("nothing is bound to that")
	}
	if window.ProcessKeyBinding("not a key") {
		t.Fatal("that is not an accelerator")
	}
	if !window.ProcessKeyBinding("f2") {
		t.Fatal("the binding was not found")
	}
	close(block) // reached only because the call above did not wait for the callback
	select {
	case got := <-called:
		if got != Window(window) {
			t.Fatal("the callback heard of another window")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the binding did not run")
	}
}

package fluidui

import (
	"sync"
	"testing"
	"time"
)

// A handler that takes a lock its caller holds must not stop the caller: a value
// that fails as a view is built reaches OnActionError from inside the build.
func TestOnActionErrorDoesNotRunInsideTheCallThatFailed(t *testing.T) {
	cases := map[string]func(*testing.T, *UI){
		"a value that cannot be applied": func(t *testing.T, ui *UI) {
			notes := NewProperty([]listNote{{ID: "a", Title: "1"}, {ID: "a", Title: "2"}})
			list := idList("l", notes, noteRow).Key(noteKey).Element
			ui.Viewport = Rect{W: 800, H: 600}
			if err := ui.AddTree(idFlexColumn("page", list).Size(800, 600)); err != nil {
				t.Error(err)
			}
			layoutTwice(t, ui)
		},
		"a refused action": func(t *testing.T, ui *UI) {
			release := make(chan struct{})
			t.Cleanup(func() { close(release) })
			for range actionLimit + 2 {
				ui.Enqueue(Action{Name: "wait", Run: func() error { <-release; return nil }})
			}
		},
	}
	for name, fail := range cases {
		t.Run(name, func(t *testing.T) {
			ui := NewUI()
			t.Cleanup(ui.Close)
			var held sync.Mutex
			heard := make(chan struct{}, actionLimit)
			ui.OnActionError = func(*ActionError) bool {
				held.Lock()
				defer held.Unlock()
				heard <- struct{}{}
				return true
			}
			returned := make(chan struct{})
			go func() {
				defer close(returned)
				held.Lock()
				defer held.Unlock()
				fail(t, ui)
			}()
			for _, done := range []<-chan struct{}{returned, heard} {
				select {
				case <-done:
				case <-time.After(5 * time.Second):
					t.Fatal("the handler ran inside the call that failed")
				}
			}
		})
	}
}

package view

import (
	"errors"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const queuedLoadView = `{
  "version": 1, "requires": ["wails.native-views/1"], "name": "Notes",
  "theme": {"family": "borealis", "mode": "light"},
  "windows": [{"id": "main", "name": "Notes", "title": "Notes", "width": 320, "height": 240,
    "root": {"id": "page", "type": "page", "events": {"load": "notes.load"}, "children": [
      {"id": "save", "type": "button", "props": {"label": "Save"}, "events": {"click": "notes.save"}}
    ]}}]}`

func openQueuedLoad(t *testing.T, b *Bindings) *View {
	t.Helper()
	view, err := LoadView(fstest.MapFS{"notes.view.json": {Data: []byte(queuedLoadView)}}, "notes.view.json", b)
	if err != nil {
		t.Fatal(err)
	}
	return view
}

func next[T any](t *testing.T, channel <-chan T) T {
	t.Helper()
	select {
	case value := <-channel:
		return value
	case <-time.After(5 * time.Second):
		t.Fatal("timed out")
		panic("unreachable")
	}
}

// load is on the window's queue, so what the user does while it reads from disk
// waits for it, and cannot act on a screen that has not finished loading.
func TestAnActionWaitsBehindLoad(t *testing.T) {
	order, release := make(chan string, 2), make(chan struct{})
	b := NewBindings()
	b.Action("notes.load", func() error {
		<-release
		order <- "load"
		return nil
	})
	b.Action("notes.save", func() error {
		order <- "save"
		return nil
	})
	view := openQueuedLoad(t, b)
	native := mountedView(t, view)
	native.UI.Dispatch(fluidui.Event{Type: fluidui.Click, ID: view.control("save").ID})
	close(release)
	if first, second := next(t, order), next(t, order); first != "load" || second != "save" {
		t.Fatalf("%s ran before %s", first, second)
	}
}

func TestLoadCanTakeItsValueWhenTheViewOpens(t *testing.T) {
	name := fluidui.NewProperty("at open")
	seen := make(chan string, 1)
	release := make(chan struct{})
	b := NewBindings()
	b.Action("notes.save", func() error { return nil })
	b.ActionWith("notes.load", fluidui.With(name, func(value string) error {
		<-release
		seen <- value
		return nil
	}))
	mountedView(t, openQueuedLoad(t, b))
	name.Set("later")
	close(release)
	if got := next(t, seen); got != "at open" {
		t.Fatalf("load saw %q", got)
	}
}

func TestALoadThatFailsIsReported(t *testing.T) {
	failure := errors.New("the disk is full")
	b := NewBindings()
	b.Action("notes.save", func() error { return nil })
	b.Action("notes.load", func() error { return failure })
	view := openQueuedLoad(t, b)
	reported := make(chan error, 1)
	view.onError = func(err error) { reported <- err }
	mountedView(t, view)
	if err := next(t, reported); !errors.Is(err, failure) {
		t.Fatalf("heard %v", err)
	}
}

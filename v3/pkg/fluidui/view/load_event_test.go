package view

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

const loadingView = `{
  "version": 1, "requires": ["wails.native-views/1"], "name": "Notes",
  "theme": {"family": "borealis", "mode": "light"},
  "windows": [{"id": "main", "name": "Notes", "title": "Notes", "width": 320, "height": 240,
    "root": {"id": "page", "type": "page", "events": {"load": "notes.load"}, "children": [
      {"id": "title", "type": "heading", "props": {"text": "TITLE"}},
      {"id": "saved", "type": "text", "props": {"text": ""}, "bindings": {"text": {"source": "notes.saved", "mode": "oneWay"}}}
    ]}}]}`

type loading struct {
	runs     atomic.Int32
	saved    *fluidui.Property[string]
	bindings *Bindings
}

func loadingBindings() *loading {
	l := &loading{saved: fluidui.NewProperty("")}
	l.bindings = NewBindings()
	Bind(l.bindings, "notes.saved", l.saved)
	l.bindings.Action("notes.load", func() error {
		l.saved.Set(fmt.Sprint("read from disk ", l.runs.Add(1)))
		return nil
	})
	return l
}

func (l *loading) waitForRuns(t *testing.T, want int32) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for l.runs.Load() < want && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := l.runs.Load(); got != want {
		t.Fatalf("load ran %d times, want %d", got, want)
	}
}

func TestLoadRunsOnceWhenTheViewOpens(t *testing.T) {
	l := loadingBindings()
	files := fstest.MapFS{"notes.view.json": {Data: []byte(loadingView)}}
	view, err := LoadView(files, "notes.view.json", l.bindings)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	if l.runs.Load() != 0 {
		t.Fatal("load ran before anything opened")
	}
	native := mountedView(t, view)
	l.waitForRuns(t, 1)
	waitFor(t, native, func() bool { return view.control("saved").Text == "read from disk 1" })
}

// Every way a running view is rebuilt: a save, a component and a family.
func TestLoadDoesNotRunAgainOnALiveReload(t *testing.T) {
	dir, _, _ := liveProject(t)
	l := loadingBindings()
	write(t, dir+"/main.view.json", strings.ReplaceAll(loadingView, "TITLE", "First"))
	view, err := LoadView(fstest.MapFS{}, "main.view.json", l.bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	l.waitForRuns(t, 1)
	waitFor(t, native, func() bool { return view.control("saved").Text == "read from disk 1" })

	write(t, dir+"/main.view.json", strings.ReplaceAll(loadingView, "TITLE", "Second"))
	waitFor(t, native, func() bool { return controlText(t, view, native, "title") == "Second" })
	if err := l.bindings.RegisterComponent("note-card", []byte(tile)); err != nil {
		t.Fatal(err)
	}
	write(t, dir+"/main.view.json", strings.ReplaceAll(loadingView, "TITLE", "Third"))
	waitFor(t, native, func() bool { return controlText(t, view, native, "title") == "Third" })
	if err := view.SetFamily(skins.Australis); err != nil {
		t.Fatal(err)
	}
	australis, _ := skins.Lookup(skins.Australis)
	waitFor(t, native, func() bool { return native.Theme.Background == australis.Light.Background })

	time.Sleep(50 * time.Millisecond) // a stray run would have started by now
	if got := l.runs.Load(); got != 1 {
		t.Fatalf("load ran %d times", got)
	}
	if got := view.control("saved").Text; got != "read from disk 1" {
		t.Fatalf("the bound value did not survive the reloads: %q", got)
	}
}

func TestLoadFailureGoesWhereActionFailuresGo(t *testing.T) {
	bindings := NewBindings()
	Bind(bindings, "notes.saved", fluidui.NewProperty(""))
	bindings.Action("notes.load", func() error { return errors.New("no such file") })
	files := fstest.MapFS{"notes.view.json": {Data: []byte(loadingView)}}
	view, err := LoadView(files, "notes.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	reported := make(chan error, 1)
	view.onError = func(err error) { reported <- err }
	mountedView(t, view)
	select {
	case err := <-reported:
		if err.Error() != "no such file" {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("nobody heard")
	}
}

func TestLoadRunsOnlyOnThePage(t *testing.T) {
	files := fstest.MapFS{"notes.view.json": {Data: []byte(strings.Replace(loadingView, `"props": {"text": "TITLE"}`, `"props": {"text": "TITLE"}, "events": {"load": "notes.load"}`, 1))}}
	if _, err := LoadView(files, "notes.view.json", loadingBindings().bindings); err == nil || !strings.Contains(err.Error(), "no such event") {
		t.Fatalf("err = %v", err)
	}
}

// Its state is in the bindings, so a window closed and opened again still has it.
func TestLoadRunsOncePerApplicationNotPerWindow(t *testing.T) {
	l := loadingBindings()
	files := fstest.MapFS{"notes.view.json": {Data: []byte(loadingView)}}
	for range 2 {
		view, err := LoadView(files, "notes.view.json", l.bindings)
		if err != nil {
			t.Fatal(err)
		}
		mountedView(t, view)
	}
	time.Sleep(50 * time.Millisecond)
	if got := l.runs.Load(); got != 1 {
		t.Fatalf("load ran %d times", got)
	}
}

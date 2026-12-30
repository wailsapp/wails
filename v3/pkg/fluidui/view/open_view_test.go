package view

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/uitest"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const openingView = `{
  "version": 1, "requires": ["wails.native-views/1"], "name": "Home",
  "theme": {"family": "borealis", "mode": "light"},
  "windows": [{"id": "main", "name": "Home", "title": "Home", "width": 320, "height": 240,
    "root": {"id": "page", "type": "page", "children": [
      {"id": "prefs", "type": "button", "props": {"label": "Settings"}, "events": {"click": "open:TARGET"}}
    ]}}]}`

func openingFiles(target string) fstest.MapFS {
	return fstest.MapFS{
		"home.view.json":     {Data: []byte(strings.ReplaceAll(openingView, "TARGET", target))},
		"settings.view.json": {Data: []byte(strings.ReplaceAll(openingView, "open:TARGET", "open:home"))},
	}
}

func TestAMisspeltViewIsAMistakeWhenTheViewLoads(t *testing.T) {
	_, err := LoadView(openingFiles("setings"), "home.view.json", NewBindings())
	if err == nil || !strings.Contains(err.Error(), `no view called "setings"`) {
		t.Fatalf("err = %v", err)
	}
}

func TestAViewOutsideAWindowExplainsThatItCannotOpenAnother(t *testing.T) {
	view, err := LoadView(openingFiles("settings"), "home.view.json", NewBindings())
	if err != nil {
		t.Fatal(err)
	}
	if err := view.OpenView("settings"); err == nil || !strings.Contains(err.Error(), "not in a window") {
		t.Fatalf("err = %v", err)
	}
}

func TestPressingAButtonOpensTheView(t *testing.T) {
	view, err := LoadView(openingFiles("settings"), "home.view.json", NewBindings())
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	var opened atomic.Value
	view.openWindow = func(name string) error {
		opened.Store(name)
		return nil
	}
	bounds := layOut(t, native)
	app := uitest.App{Driver: uitest.Headless{UI: native.UI, Settle: func() error {
		native.Update()
		return native.UI.Layout(bounds)
	}}}
	if err := app.Press(context.Background(), view.control("prefs").ID); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for opened.Load() == nil && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := opened.Load(); got != "settings" {
		t.Fatalf("opened %v", got)
	}
}

// A reload replaces the view's events with ones read into a view that never
// reaches a window, and the button still has to work.
func TestAButtonStillOpensTheViewAfterALiveReload(t *testing.T) {
	dir, _, _ := liveProject(t)
	source := strings.ReplaceAll(strings.ReplaceAll(openingView, "TARGET", "settings"), `"label": "Settings"`, `"label": "First"`)
	write(t, dir+"/home.view.json", source)
	write(t, dir+"/settings.view.json", string(openingFiles("x")["settings.view.json"].Data))
	view, err := LoadView(fstest.MapFS{}, "home.view.json", NewBindings())
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	var opened atomic.Value
	view.openWindow = func(name string) error {
		opened.Store(name)
		return nil
	}
	write(t, dir+"/home.view.json", strings.ReplaceAll(source, `"label": "First"`, `"label": "Second"`))
	waitFor(t, native, func() bool { return controlText(t, view, native, "prefs") == "Second" })
	bounds := layOut(t, native)
	app := uitest.App{Driver: uitest.Headless{UI: native.UI, Settle: func() error {
		native.Update()
		return native.UI.Layout(bounds)
	}}}
	if err := app.Press(context.Background(), view.control("prefs").ID); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for opened.Load() == nil && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := opened.Load(); got != "settings" {
		t.Fatalf("opened %v", got)
	}
}

func TestAClosedWindowIsForgotten(t *testing.T) {
	bindings := NewBindings()
	if bindings.tracked("a.view.json") != nil {
		t.Fatal("nothing has opened")
	}
	window, closed := &application.WebviewWindow{}, make(chan struct{})
	bindings.track("a.view.json", window, closed)
	if bindings.tracked("a.view.json") != window {
		t.Fatal("not tracked")
	}
	close(closed)
	deadline := time.Now().Add(5 * time.Second)
	for bindings.tracked("a.view.json") != nil && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if bindings.tracked("a.view.json") != nil {
		t.Fatal("a closed window stayed tracked")
	}
}

func TestAViewAsksForItsContentNotItsFilesSize(t *testing.T) {
	view, err := LoadView(openingFiles("settings"), "home.view.json", NewBindings())
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	layOut(t, native)
	if err := native.Layout(320, 240); err != nil { // the window opens at the file's size
		t.Fatal(err)
	}
	root, _ := native.UI.Lookup(view.rootID)
	width, height := root.Flex.Width, root.Flex.Height
	var x, y float64
	native.Host(uihost.Key{}).AroundContentSize(func() { x, y = native.UI.NaturalSize(uihost.Key{}, 0, 0) })
	if x <= 0 || y <= 0 || x >= 320 || y >= 240 {
		t.Fatalf("a page with one button asked for %v by %v", x, y)
	}
	if root.Flex.Width != width || root.Flex.Height != height {
		t.Fatal("measuring must leave the root as it found it")
	}
	if !view.fitsContent {
		t.Fatal("a page that fits has no spare room to centre in")
	}
}

func TestContentRefusesWhatCannotStart(t *testing.T) {
	if _, err := Content(nil).NewWindow(&application.App{}, application.WebviewWindowOptions{}); err == nil {
		t.Fatal("no view")
	}
	t.Setenv(features.FluidUIEnv, "0")
	if _, err := Content(&View{}).NewWindow(&application.App{}, application.WebviewWindowOptions{}); !errors.Is(err, ErrDisabled) {
		t.Fatal("switched off:", err)
	}
}

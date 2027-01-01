//go:build !production

package view

import (
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const mixedView = `{"id": "name", "type": "input", "bindings": {"value": {"source": "mix.name", "mode": "twoWay"}}},
  {"id": "shown", "type": "text", "bindings": {"text": {"source": "mix.name", "mode": "oneWay"}}},
  {"id": "save", "type": "button", "props": {"label": "Save"}, "events": {"click": "mix.save"}}`

func mixedBindings() (*Bindings, *fluidui.Property[string], chan string) {
	b := NewBindings()
	name, saved := fluidui.NewProperty("Ada"), make(chan string, 4)
	Bind(b, "mix.name", name)
	b.ActionWith("mix.save", fluidui.With[string](name, func(value string) error {
		saved <- value
		return nil
	}))
	return b, name, saved
}

// A view can sit in a tree built in Go, and its state and actions work as they do
// in a window of its own, on the same queue as the Go around it.
func TestAViewSitsInsideGo(t *testing.T) {
	b, name, saved := mixedBindings()
	page, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(mixedView))}}, "a.view.json", b)
	if err != nil {
		t.Fatal(err)
	}
	host := fluidui.NewUI()
	t.Cleanup(host.Close)
	heard := 0
	host.OnEvent = func(fluidui.Event) { heard++ }
	label := fluidui.NewProperty("around")
	if err := host.AddTree(fluidui.FlexColumn(fluidui.Text("").ID("go").BindText(label), page.Element("embedded")).ID("root")); err != nil {
		t.Fatal(err)
	}
	input, ok := host.Lookup(viewdoc.WidgetID("name"))
	if !ok || input.Text != "Ada" {
		t.Fatalf("the view is not in the tree: %+v", input)
	}
	host.Dispatch(fluidui.Event{Type: fluidui.Change, ID: input.ID, Value: "Lin"})
	host.Flush()
	if name.Get() != "Lin" {
		t.Fatalf("holds %q", name.Get())
	}
	if shown, _ := host.Lookup(viewdoc.WidgetID("shown")); shown.Text != "Lin" {
		t.Fatalf("shows %q", shown.Text)
	}
	host.Dispatch(fluidui.Event{Type: fluidui.Click, ID: viewdoc.WidgetID("save")})
	select {
	case got := <-saved:
		if got != "Lin" {
			t.Fatalf("saved %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the action did not run")
	}
	if heard == 0 {
		t.Fatal("the Go around the view stopped hearing events")
	}
	if err := page.embed(host, "again"); err == nil {
		t.Fatal("a view showed twice")
	}
	// The UI is the Go's, and outlives the view.
	if err := host.RemoveTree("embedded"); err != nil {
		t.Fatal(err)
	}
	if _, ok := host.Lookup(viewdoc.WidgetID("name")); ok {
		t.Fatal("the view is still in the tree")
	}
	host.Flush()
	label.Set("still here")
	host.Flush()
	if around, _ := host.Lookup("go"); around.Text != "still here" {
		t.Fatalf("removing the view took the UI with it: %q", around.Text)
	}
}

// A view can hold Go: a go-element is the place, and its Element is a real one, with
// bindings of its own.
func TestGoSitsInsideAView(t *testing.T) {
	b, name, _ := mixedBindings()
	b.Slot("mix.chart", func() fluidui.Element {
		return fluidui.FlexColumn(fluidui.Text("").ID("line").BindText(name)).ID("chart")
	})
	files := fstest.MapFS{"a.view.json": {Data: []byte(wrap(mixedView, `{"id": "chart", "type": "go-element", "props": {"slot": "mix.chart"}}`))}}
	view, err := LoadView(files, "a.view.json", b)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	line, ok := native.UI.Lookup("line")
	if !ok || line.Text != "Ada" {
		t.Fatalf("no Go in the view: %+v", line)
	}
	name.Set("Lin")
	native.Update()
	if line, _ := native.UI.Lookup("line"); line.Text != "Lin" {
		t.Fatalf("shows %q", line.Text)
	}
	chart, _ := native.UI.Lookup("chart")
	if holder, _ := native.UI.Lookup(viewdoc.WidgetID("chart")); chart.Parent != holder.ID {
		t.Fatalf("the Element is in %q", chart.Parent)
	}
}

func TestPostReachesTheUIThread(t *testing.T) {
	b, _, _ := mixedBindings()
	view, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(mixedView, `{"id": "plain", "type": "text"}`))}}, "a.view.json", b)
	if err != nil {
		t.Fatal(err)
	}
	if view.Post(func() {}) {
		t.Fatal("a view that has not opened says it will run work")
	}
	native := mountedView(t, view)
	ran := false
	if !view.Post(func() { ran = true }) {
		t.Fatal("an open view refused work")
	}
	native.Update()
	if !ran {
		t.Fatal("the work did not run")
	}
}

func TestAnUnknownSlotIsReported(t *testing.T) {
	b, _, _ := mixedBindings()
	b.Slot("mix.chart", func() fluidui.Element { return fluidui.Text("").ID("x") })
	_, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(`{"id": "c", "type": "go-element", "props": {"slot": "mix.chrat"}}`))}}, "a.view.json", b)
	if err == nil || !strings.Contains(err.Error(), "mix.chart") {
		t.Fatalf("err = %v", err)
	}
}

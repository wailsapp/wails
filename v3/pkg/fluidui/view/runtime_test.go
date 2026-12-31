package view

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/uitest"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// libraryView saves a view the way Constructor does: each type goes through
// Document.Add, so it arrives with the default children the Library gives it.
func libraryView(t *testing.T, family string, types ...string) (fsys fstest.MapFS, added []string) {
	t.Helper()
	root, err := viewdoc.NewNode("page", "root")
	if err != nil {
		t.Fatal(err)
	}
	root.Children = nil
	project := &viewdoc.Project{Version: viewdoc.SchemaVersion, Name: "Fixture", Windows: []*viewdoc.Window{{ID: "main", Name: "Main", Title: "Main", Width: 900, Height: 700, Root: root}}}
	project.Extra = map[string]json.RawMessage{"theme": json.RawMessage(`{"family": "` + family + `", "mode": "light"}`)}
	doc, err := constructor.NewDocument(project)
	if err != nil {
		t.Fatal(err)
	}
	for _, typeName := range types {
		parent := "root"
		if typeName == "tab" {
			if parent, err = doc.Add("root", -1, "tabs"); err != nil {
				t.Fatal(err)
			}
		}
		id, err := doc.Add(parent, -1, typeName)
		if err != nil {
			t.Fatalf("%s: %v", typeName, err)
		}
		added = append(added, id)
	}
	path := filepath.Join(t.TempDir(), "a.view.json")
	if err := doc.Save(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return fstest.MapFS{"a.view.json": {Data: data}}, added
}

func layOut(t *testing.T, native *window.View) fluidui.Rect {
	t.Helper()
	renderer, err := testrender.New(900, 700, 1, native.Theme)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { renderer.Close() })
	native.UI.MeasureWidget = renderer.MeasureWidget
	native.UI.Viewport = fluidui.Rect{W: 900, H: 700}
	if err := native.Layout(900, 700); err != nil {
		t.Fatal(err)
	}
	bounds := fluidui.Rect{W: 900, H: 700}
	if err := native.UI.Layout(bounds); err != nil {
		t.Fatal(err)
	}
	return bounds
}

func runtimeTypes(t *testing.T) (types []string, refused []string) {
	t.Helper()
	for _, spec := range viewdoc.Components() {
		switch {
		case spec.RootOnly:
		case spec.Runtime:
			types = append(types, spec.Type)
		default:
			refused = append(refused, spec.Type)
		}
	}
	if len(types) == 0 || len(refused) == 0 {
		t.Fatalf("catalogue gives %d runtime and %d refused types", len(types), len(refused))
	}
	return types, refused
}

// The rule the Library relies on: whatever it offers for a view, the application
// loads, whichever skin is in use. The loop follows the catalogue, so a component
// added later is covered, and default children cannot smuggle in a refused type.
func TestEveryLibraryComponentLoadsAndMounts(t *testing.T) {
	types, _ := runtimeTypes(t)
	for _, family := range []string{skins.Borealis, skins.Australis} {
		for _, typeName := range types {
			t.Run(family+"/"+typeName, func(t *testing.T) {
				files, _ := libraryView(t, family, typeName)
				view, err := LoadView(files, "a.view.json", nil)
				if err != nil {
					t.Fatal(err)
				}
				native, err := view.mount()
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(view.dispose)
				layOut(t, native)
				native.Update()
				if err := native.UI.Layout(fluidui.Rect{W: 900, H: 700}); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestComponentsRunTogether(t *testing.T) {
	types, _ := runtimeTypes(t)
	files, _ := libraryView(t, skins.Borealis, types...)
	view, err := LoadView(files, "a.view.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	native, err := view.mount()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.dispose)
	layOut(t, native)
}

func TestRefusedComponentsAreDiagnosed(t *testing.T) {
	_, refused := runtimeTypes(t)
	for _, typeName := range refused {
		t.Run(typeName, func(t *testing.T) {
			source := wrap(fmt.Sprintf(`{"id": "n", "type": %q}`, typeName))
			var failure *ViewError
			if _, err := load(t, source, nil); !errors.As(err, &failure) || !strings.Contains(err.Error(), "not supported at runtime") {
				t.Fatalf("err = %v", err)
			}
		})
	}
	var failure *ViewError
	if _, err := load(t, wrap(`{"id": "n", "type": "not-a-component"}`), nil); !errors.As(err, &failure) || !strings.Contains(err.Error(), "unknown component") {
		t.Fatalf("err = %v", err)
	}
}

func wrap(nodes ...string) string {
	return `{"version": 1, "requires": ["wails.native-views/1"], "name": "T", "theme": {"family": "borealis", "mode": "light"},
	  "windows": [{"id": "main", "name": "Main", "title": "T", "width": 900, "height": 700,
	    "root": {"id": "root", "type": "page", "props": {"scroll": false}, "children": [` + strings.Join(nodes, ",") + `]}}]}`
}

type harness struct {
	t      *testing.T
	view   *View
	native *window.View
	input  uitest.App
	fired  chan string
}

func (h *harness) settle() {
	h.t.Helper()
	h.native.Update()
	if err := h.native.UI.Layout(fluidui.Rect{W: 900, H: 700}); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) press(id string) {
	h.t.Helper()
	if err := h.input.Press(context.Background(), id); err != nil {
		h.t.Fatalf("press %s: %v", id, err)
	}
}

func (h *harness) expectFired(want string) {
	h.t.Helper()
	select {
	case got := <-h.fired:
		if got != want {
			h.t.Fatalf("fired %q, want %q", got, want)
		}
	case <-time.After(5 * time.Second):
		h.t.Fatalf("%s did not fire", want)
	}
}

func (h *harness) expectQuiet() {
	h.t.Helper()
	select {
	case got := <-h.fired:
		h.t.Fatalf("%s fired without a user action", got)
	case <-time.After(30 * time.Millisecond):
	}
}

func (h *harness) widget(id string) *fluidui.Widget {
	h.t.Helper()
	widget, ok := h.native.UI.Lookup(id)
	if !ok {
		h.t.Fatalf("no widget %s", id)
	}
	return widget
}

// mountNodes mounts nodes, where "t.fire" is an action that reports its name.
func mountNodes(t *testing.T, bindings *Bindings, nodes ...string) *harness {
	t.Helper()
	return mountSource(t, bindings, wrap(nodes...))
}

func mountSource(t *testing.T, bindings *Bindings, source string) *harness {
	t.Helper()
	h := &harness{t: t, fired: make(chan string, 16)}
	bindings.Action("t.fire", func() error { h.fired <- "t.fire"; return nil })
	view, err := load(t, source, bindings)
	if err != nil {
		t.Fatal(err)
	}
	native, err := view.mount()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.dispose)
	h.view, h.native = view, native
	bounds := layOut(t, native)
	h.input = uitest.App{Driver: uitest.Headless{UI: native.UI, Settle: func() error {
		native.Update()
		return native.UI.Layout(bounds)
	}}}
	h.settle()
	return h
}

func TestSliderRoundTrip(t *testing.T) {
	level := fluidui.NewProperty(30.)
	b := NewBindings()
	Bind(b, "t.level", level)
	h := mountNodes(t, b, `{"id": "s", "type": "slider", "props": {"min": 0, "max": 100, "step": 1, "label": "Level"},
	  "bindings": {"value": {"source": "t.level", "mode": "twoWay"}}, "events": {"change": "t.fire"}}`)
	control := h.view.control("s")
	if control.Value != 30 {
		t.Fatalf("initial = %v", control.Value)
	}
	level.Set(70)
	h.settle()
	if control.Value != 70 {
		t.Fatalf("model = %v", control.Value)
	}
	h.expectQuiet()
	level.Set(900)
	h.settle()
	if control.Value != 100 {
		t.Fatalf("out of range = %v", control.Value)
	}
	level.Set(70)
	h.settle()
	if err := h.native.UI.Focus(control.ID); err != nil {
		t.Fatal(err)
	}
	h.native.UI.KeyDown(fluidui.KeyRight, false)
	if level.Get() != 71 {
		t.Fatalf("keyboard wrote %v", level.Get())
	}
	h.expectFired("t.fire")
}

func TestProgressFollowsItsScale(t *testing.T) {
	done := fluidui.NewProperty(50.)
	b := NewBindings()
	BindReadOnly(b, "t.done", done)
	h := mountNodes(t, b, `{"id": "p", "type": "progress", "props": {"max": 200},
	  "bindings": {"value": {"source": "t.done", "mode": "oneWay"}}}`)
	control := h.view.control("p")
	if control.Value != .25 {
		t.Fatalf("initial = %v", control.Value)
	}
	done.Set(500)
	h.settle()
	if control.Value != 1 {
		t.Fatalf("overfull = %v", control.Value)
	}
	if _, err := load(t, wrap(`{"id": "p", "type": "progress", "bindings": {"value": {"source": "t.done", "mode": "twoWay"}}}`), b); err == nil || !strings.Contains(err.Error(), "one-way") {
		t.Fatalf("two-way progress: %v", err)
	}
}

func TestValueKindDependsOnTheComponent(t *testing.T) {
	b := NewBindings()
	Bind(b, "t.number", fluidui.NewProperty(1.))
	Bind(b, "t.text", fluidui.NewProperty(""))
	for _, test := range []struct{ node, want string }{
		{`{"id": "n", "type": "select", "bindings": {"value": {"source": "t.number", "mode": "twoWay"}}}`, "needs a string"},
		{`{"id": "n", "type": "slider", "bindings": {"value": {"source": "t.text", "mode": "twoWay"}}}`, "needs a float64"},
		{`{"id": "n", "type": "list", "bindings": {"items": {"source": "t.text", "mode": "oneWay"}}}`, "needs a []string"},
		{`{"id": "n", "type": "card", "bindings": {"enabled": {"source": "t.text", "mode": "oneWay"}}}`, "cannot bind"},
		{`{"id": "n", "type": "text", "events": {"click": "t.none"}}`, "no such event"},
	} {
		if _, err := load(t, wrap(test.node), b); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Fatalf("%s: err = %v", test.node, err)
		}
	}
}

func TestSelectRoundTrip(t *testing.T) {
	choice := fluidui.NewProperty("b")
	b := NewBindings()
	Bind(b, "t.choice", choice)
	h := mountNodes(t, b, `{"id": "s", "type": "select", "props": {"label": "Pick", "options": ["a", "b", "c"]},
	  "bindings": {"value": {"source": "t.choice", "mode": "twoWay"}}, "events": {"change": "t.fire"}}`)
	control := h.view.control("s")
	if control.Choice != "b" {
		t.Fatalf("initial = %q", control.Choice)
	}
	choice.Set("a")
	h.settle()
	if control.Choice != "a" {
		t.Fatalf("model = %q", control.Choice)
	}
	h.expectQuiet()
	h.press(control.ID)
	if !h.native.UI.SelectOpen(control.ID) {
		t.Fatal("press did not open the menu")
	}
	h.expectQuiet() // opening chooses nothing
	h.native.UI.KeyDown(fluidui.KeyDown, false)
	h.native.UI.KeyDown(fluidui.KeyEnter, false)
	if choice.Get() != "b" {
		t.Fatalf("picked %q", choice.Get())
	}
	h.expectFired("t.fire")
}

func TestRadioGroupRoundTrip(t *testing.T) {
	choice := fluidui.NewProperty("two")
	b := NewBindings()
	Bind(b, "t.choice", choice)
	h := mountNodes(t, b, `{"id": "r", "type": "radio-group", "props": {"options": ["one", "two", "three"]},
	  "bindings": {"value": {"source": "t.choice", "mode": "twoWay"}}, "events": {"change": "t.fire"}}`)
	option := func(i int) *fluidui.Widget {
		return h.widget(fmt.Sprintf("%s::row%d::option%d", viewdoc.WidgetID("r"), i, i))
	}
	if option(0).Checked || !option(1).Checked {
		t.Fatal("initial value did not select two")
	}
	choice.Set("three")
	h.settle()
	if option(1).Checked || !option(2).Checked {
		t.Fatal("model did not select three")
	}
	h.expectQuiet()
	h.press(option(0).ID)
	if choice.Get() != "one" {
		t.Fatalf("picked %q", choice.Get())
	}
	h.expectFired("t.fire")
	// The caption is part of the control.
	h.press(fmt.Sprintf("%s::row%d::label", viewdoc.WidgetID("r"), 1))
	if choice.Get() != "two" {
		t.Fatalf("label picked %q", choice.Get())
	}
}

func TestToggleGroupRoundTrip(t *testing.T) {
	single, several := fluidui.NewProperty("Left"), fluidui.NewProperty("a,c")
	b := NewBindings()
	Bind(b, "t.single", single)
	Bind(b, "t.several", several)
	h := mountNodes(t, b,
		`{"id": "one", "type": "toggle-group", "props": {"options": ["Left", "Right"]}, "bindings": {"value": {"source": "t.single", "mode": "twoWay"}}}`,
		`{"id": "many", "type": "toggle-group", "props": {"multiple": true, "options": ["a", "b", "c"]}, "bindings": {"value": {"source": "t.several", "mode": "twoWay"}}}`)
	option := func(node string, i int) *fluidui.Widget {
		return h.widget(fmt.Sprintf("%s::option%d", viewdoc.WidgetID(node), i))
	}
	if !option("many", 0).Checked || option("many", 1).Checked || !option("many", 2).Checked {
		t.Fatal("comma-separated value did not apply")
	}
	h.press(option("one", 1).ID)
	if single.Get() != "Right" {
		t.Fatalf("single = %q", single.Get())
	}
	h.press(option("many", 1).ID)
	if several.Get() != "a,b,c" {
		t.Fatalf("multiple = %q", several.Get())
	}
	several.Set("b")
	h.settle()
	if option("many", 0).Checked || !option("many", 1).Checked {
		t.Fatal("model did not replace the selection")
	}
}

func TestTabsRoundTrip(t *testing.T) {
	active := fluidui.NewProperty("second")
	enabled := fluidui.NewProperty(true)
	b := NewBindings()
	Bind(b, "t.active", active)
	Bind(b, "t.enabled", enabled)
	h := mountNodes(t, b, `{"id": "tabs", "type": "tabs",
	  "bindings": {"value": {"source": "t.active", "mode": "twoWay"}, "enabled": {"source": "t.enabled", "mode": "oneWay"}}, "events": {"change": "t.fire"},
	  "children": [
	    {"id": "first", "type": "tab", "props": {"label": "First"}, "children": [{"id": "a", "type": "text", "props": {"text": "A"}}]},
	    {"id": "second", "type": "tab", "props": {"label": "Second"}, "children": [{"id": "b", "type": "text", "props": {"text": "B"}}]}
	  ]}`)
	panel := func(id string) *fluidui.Widget { return h.widget(viewdoc.WidgetID(id)) }
	button := func(id string) string { return viewdoc.WidgetID(id) + "::tab" }
	if panel("first").Open || !panel("second").Open || !h.widget(button("second")).Checked {
		t.Fatal("initial value did not open the second tab")
	}
	active.Set("first")
	h.settle()
	if !panel("first").Open || panel("second").Open {
		t.Fatal("model did not switch tabs")
	}
	active.Set("no-such-tab")
	h.settle()
	if !panel("first").Open {
		t.Fatal("an unknown tab closed every panel")
	}
	h.expectQuiet()
	active.Set("first")
	h.settle()
	h.press(button("second"))
	if active.Get() != "second" || !panel("second").Open {
		t.Fatalf("clicked tab reported %q", active.Get())
	}
	h.expectFired("t.fire")
	enabled.Set(false)
	h.settle()
	if h.input.Press(context.Background(), button("first")) == nil {
		t.Fatal("a disabled tab accepted a press")
	}
	if panel("second").Disabled {
		t.Fatal("disabling the tabs disabled their contents")
	}
}

func TestPaginationReachesEveryPage(t *testing.T) {
	page := fluidui.NewProperty("1")
	b := NewBindings()
	Bind(b, "t.page", page)
	h := mountNodes(t, b, `{"id": "p", "type": "pagination", "props": {"pages": 12},
	  "bindings": {"value": {"source": "t.page", "mode": "twoWay"}}, "events": {"change": "t.fire"}}`)
	slot := func(i int) *fluidui.Widget { return h.widget(fmt.Sprintf("%s::page%d", viewdoc.WidgetID("p"), i)) }
	h.press(slot(4).ID)
	if page.Get() != "5" {
		t.Fatalf("page = %q", page.Get())
	}
	h.expectFired("t.fire")
	h.settle()
	if slot(4).Text != "7" || !slot(2).Checked {
		t.Fatalf("window did not move: last %q", slot(4).Text)
	}
	page.Set("12")
	h.settle()
	if slot(0).Text != "8" || slot(4).Text != "12" || !slot(4).Checked {
		t.Fatalf("model: first %q last %q", slot(0).Text, slot(4).Text)
	}
}

func TestDropdownReportsPicksNotOpening(t *testing.T) {
	picked, items := fluidui.NewProperty(""), fluidui.NewProperty([]string{"Copy", "Paste"})
	b := NewBindings()
	Bind(b, "t.picked", picked)
	BindReadOnly(b, "t.items", items)
	h := mountNodes(t, b, `{"id": "d", "type": "dropdown",
	  "bindings": {"value": {"source": "t.picked", "mode": "twoWay"}, "items": {"source": "t.items", "mode": "oneWay"}},
	  "events": {"click": "t.fire"}}`)
	control := h.view.control("d")
	h.press(control.ID)
	h.expectQuiet()
	h.native.UI.KeyDown(fluidui.KeyDown, false)
	h.native.UI.KeyDown(fluidui.KeyEnter, false)
	if picked.Get() == "" || !slices.Contains(items.Get(), picked.Get()) {
		t.Fatalf("picked %q", picked.Get())
	}
	h.expectFired("t.fire")
	h.expectQuiet()
}

func TestBreadcrumbAndListReportTheirItem(t *testing.T) {
	crumb, row := fluidui.NewProperty(""), fluidui.NewProperty("")
	b := NewBindings()
	Bind(b, "t.crumb", crumb)
	Bind(b, "t.row", row)
	h := mountNodes(t, b,
		`{"id": "c", "type": "breadcrumb", "props": {"items": ["Home", "Docs", "Page"]}, "bindings": {"value": {"source": "t.crumb", "mode": "twoWay"}}, "events": {"click": "t.fire"}}`,
		`{"id": "l", "type": "list", "props": {"selectable": true, "ordered": true, "items": ["Ann", "Bob"]}, "bindings": {"value": {"source": "t.row", "mode": "twoWay"}}, "events": {"click": "t.fire", "change": "t.fire"}}`)
	h.press(viewdoc.WidgetID("c") + "::item1")
	if crumb.Get() != "Docs" {
		t.Fatalf("crumb = %q", crumb.Get())
	}
	h.expectFired("t.fire")
	h.press(viewdoc.WidgetID("l") + "::item1")
	if row.Get() != "Bob" {
		t.Fatalf("row = %q", row.Get()) // the item, not its "2. " display
	}
	h.expectFired("t.fire")
	h.expectFired("t.fire")
}

func TestAChosenRowStaysShown(t *testing.T) {
	entries := fluidui.NewProperty([]string{"Ann", "Bob", "Cy"})
	row := fluidui.NewProperty("")
	b := NewBindings()
	BindReadOnly(b, "t.entries", entries)
	Bind(b, "t.row", row)
	h := mountNodes(t, b,
		`{"id": "l", "type": "list", "props": {"selectable": true}, "bindings": {"items": {"source": "t.entries", "mode": "oneWay"}, "value": {"source": "t.row", "mode": "twoWay"}}}`)
	list := viewdoc.WidgetID("l")
	chosen := func() []string {
		t.Helper()
		var rows []string
		for i := range len(entries.Get()) {
			if item := h.widget(fmt.Sprintf("%s::item%d", list, i)); item.Checked {
				rows = append(rows, item.Text)
			}
		}
		return rows
	}
	expect := func(what string, want ...string) {
		t.Helper()
		h.settle()
		if got := chosen(); !slices.Equal(got, want) {
			t.Fatalf("%s: chosen %v, want %v", what, got, want)
		}
	}
	expect("to begin with")
	h.press(list + "::item1")
	expect("pressing a row", "Bob")
	row.Set("Cy")
	expect("Go choosing a row", "Cy")
	entries.Set([]string{"Ann", "Cy", "Dee"})
	expect("the rows changing under it", "Cy")
	// A new record: its value arrives before the row that shows it.
	row.Set("Eve")
	expect("a value with no row yet")
	entries.Set([]string{"Ann", "Cy", "Dee", "Eve"})
	expect("its row arriving", "Eve")
	row.Set("")
	expect("clearing it")
}

func TestAListWithNothingBoundStillShowsTheChosenRow(t *testing.T) {
	h := mountNodes(t, NewBindings(), `{"id": "l", "type": "list", "props": {"selectable": true, "items": ["Ann", "Bob"]}}`)
	list := viewdoc.WidgetID("l")
	h.press(list + "::item0")
	h.press(list + "::item1")
	if h.widget(list+"::item0").Checked || !h.widget(list+"::item1").Checked {
		t.Fatal("the chosen row is not the one pressed")
	}
}

// A row of text is known by its text, so the value cannot say which of two rows was
// pressed. Marking one would claim the application can tell them apart: that is how a
// tester saw row 2 marked and row 1 load. Both are marked, which is what the value says.
func TestRowsThatSayTheSameAreOneChoice(t *testing.T) {
	row := fluidui.NewProperty("")
	b := NewBindings()
	Bind(b, "t.row", row)
	h := mountNodes(t, b, `{"id": "l", "type": "list", "props": {"selectable": true, "items": ["Ann", "Ann", "Bob"]}, "bindings": {"value": {"source": "t.row", "mode": "twoWay"}}}`)
	list := viewdoc.WidgetID("l")
	h.press(list + "::item1")
	h.settle()
	if row.Get() != "Ann" || !h.widget(list+"::item0").Checked || !h.widget(list+"::item1").Checked || h.widget(list+"::item2").Checked {
		t.Fatalf("value %q marks %v %v %v", row.Get(), h.widget(list+"::item0").Checked, h.widget(list+"::item1").Checked, h.widget(list+"::item2").Checked)
	}
}

func TestAFileWithTwinRowsInAChoosableListIsWarnedAbout(t *testing.T) {
	row := fluidui.NewProperty("")
	bindings := NewBindings()
	Bind(bindings, "t.row", row)
	chosen := `{"id": "l", "type": "list", "props": {"selectable": true, "items": ["Ann", "Ann"]}, "bindings": {"value": {"source": "t.row", "mode": "twoWay"}}}`
	view, err := load(t, wrap(chosen), bindings)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, diagnostic := range view.Warnings() {
		found = found || diagnostic.Warning && diagnostic.Node == "l" && strings.Contains(diagnostic.Message, "rowKey")
	}
	if !found {
		t.Fatalf("diagnostics = %v", view.Warnings())
	}
	plain, err := load(t, wrap(`{"id": "l", "type": "list", "props": {"items": ["Ann", "Ann"]}}`), NewBindings())
	if err != nil {
		t.Fatal(err)
	}
	if len(plain.Warnings()) != 0 {
		t.Fatalf("a list nobody chooses from may repeat itself: %v", plain.Warnings())
	}
}

func TestItemsReplaceEntries(t *testing.T) {
	entries := fluidui.NewProperty([]string{"x", "y"})
	visible := fluidui.NewProperty(true)
	row := fluidui.NewProperty("")
	b := NewBindings()
	BindReadOnly(b, "t.entries", entries)
	Bind(b, "t.visible", visible)
	Bind(b, "t.row", row)
	h := mountNodes(t, b,
		`{"id": "s", "type": "select", "props": {"value": "y", "options": ["y"]}, "bindings": {"items": {"source": "t.entries", "mode": "oneWay"}}}`,
		`{"id": "l", "type": "list", "props": {"selectable": true}, "bindings": {"items": {"source": "t.entries", "mode": "oneWay"}, "visible": {"source": "t.visible", "mode": "oneWay"}, "value": {"source": "t.row", "mode": "twoWay"}}}`)
	control := h.view.control("s")
	if len(control.Options) != 2 || control.Choice != "y" {
		t.Fatalf("options %v choice %q", control.Options, control.Choice)
	}
	list := viewdoc.WidgetID("l")
	if h.widget(list+"::item1").Text != "y" {
		t.Fatal("list did not take its initial items")
	}
	entries.Set([]string{"p", "q", "r"})
	h.settle()
	if len(control.Options) != 3 || control.Choice != "p" {
		t.Fatalf("options %v choice %q", control.Options, control.Choice)
	}
	if h.widget(list+"::item2").Text != "r" {
		t.Fatal("list did not grow")
	}
	h.press(list + "::item2")
	if row.Get() != "r" {
		t.Fatalf("a new row reported %q", row.Get())
	}
	visible.Set(false)
	h.settle()
	entries.Set([]string{"only"})
	h.settle()
	if !h.widget(list).Hidden {
		t.Fatal("rebuilding the list lost its bound visibility")
	}
	if _, ok := h.native.UI.Lookup(list + "::item1"); ok {
		t.Fatal("list kept a removed row")
	}
}

func TestDateAndColorRoundTrip(t *testing.T) {
	day, paint := fluidui.NewProperty("2026-03-04"), fluidui.NewProperty("#ff0000")
	b := NewBindings()
	Bind(b, "t.day", day)
	Bind(b, "t.paint", paint)
	h := mountNodes(t, b,
		`{"id": "d", "type": "date", "bindings": {"value": {"source": "t.day", "mode": "twoWay"}}, "events": {"change": "t.fire"}}`,
		`{"id": "c", "type": "color-picker", "props": {"alpha": false}, "bindings": {"value": {"source": "t.paint", "mode": "twoWay"}}, "events": {"change": "t.fire"}}`)
	selection, err := h.native.UI.DatePickerSelection(h.view.control("d").ID)
	if err != nil || viewdoc.DateValue(selection) != "2026-03-04" {
		t.Fatalf("date %v, %v", selection, err)
	}
	if got := fluidui.FormatHexColor(h.view.colors["c"].Color(), false); got != "#ff0000" {
		t.Fatalf("color = %s", got)
	}
	h.expectQuiet() // applying a model value is not a change
	picked := time.Date(2026, 5, 6, 0, 0, 0, 0, time.UTC)
	if err := h.native.UI.SetDatePickerSelection(h.view.control("d").ID, picked); err != nil {
		t.Fatal(err)
	}
	if day.Get() != "2026-05-06" {
		t.Fatalf("day = %q", day.Get())
	}
	h.expectFired("t.fire")
	h.view.colorChanged("c", h.view.colors["c"].Color())
	if !strings.HasPrefix(paint.Get(), "#ff0000") {
		t.Fatalf("paint = %q", paint.Get())
	}
	h.expectFired("t.fire")
}

func TestOverlaysOpenFromTheModelAndReportClosing(t *testing.T) {
	open, fold := fluidui.NewProperty(true), fluidui.NewProperty(false)
	b := NewBindings()
	Bind(b, "t.open", open)
	Bind(b, "t.fold", fold)
	h := mountNodes(t, b,
		`{"id": "dlg", "type": "dialog", "bindings": {"open": {"source": "t.open", "mode": "twoWay"}}, "children": [{"id": "body", "type": "text"}]}`,
		`{"id": "acc", "type": "accordion", "bindings": {"open": {"source": "t.fold", "mode": "twoWay"}}, "children": [{"id": "inner", "type": "text"}]}`)
	dialog := h.widget(viewdoc.WidgetID("dlg"))
	if !dialog.Open {
		t.Fatal("a true property did not open the dialog")
	}
	if bounds, _ := h.native.UI.Bounds(dialog.ID); bounds.X+bounds.W > 900 || bounds.X <= 0 {
		t.Fatalf("dialog is not within the window: %+v", bounds)
	}
	h.native.UI.KeyDown(fluidui.KeyEscape, false)
	if dialog.Open || open.Get() {
		t.Fatalf("escape left open=%v, model %v", dialog.Open, open.Get())
	}
	// A one-way binding could never reopen it: the property would still be true.
	open.Set(true)
	h.settle()
	if !dialog.Open {
		t.Fatal("dialog did not reopen")
	}
	open.Set(false)
	h.settle()
	fold.Set(true)
	h.settle()
	if !h.widget(viewdoc.WidgetID("acc")).Open {
		t.Fatal("model did not open the accordion")
	}
	h.press(viewdoc.WidgetID("acc") + "::trigger")
	if fold.Get() {
		t.Fatal("closing the accordion did not reach the model")
	}
}

func oneWayNode(typeName, property, source string) string {
	return fmt.Sprintf(`{"id": "subject", "type": %q, "bindings": {%q: {"source": %q, "mode": "oneWay"}}}`, typeName, property, source)
}

func TestVisibleBindsOnAnyNode(t *testing.T) {
	types, _ := runtimeTypes(t)
	for _, typeName := range types {
		if typeName == "tab" || typeName == "dialog" || typeName == "sheet" {
			continue // their parents and overlays are covered by their own tests
		}
		t.Run(typeName, func(t *testing.T) {
			shown := fluidui.NewProperty(true)
			b := NewBindings()
			BindReadOnly(b, "t.shown", shown)
			h := mountNodes(t, b, oneWayNode(typeName, "visible", "t.shown"))
			root := h.widget(viewdoc.WidgetID("subject"))
			shown.Set(false)
			h.settle()
			if !root.Hidden {
				t.Fatal("property did not hide the node")
			}
			shown.Set(true)
			h.settle()
			if root.Hidden {
				t.Fatal("property did not show the node")
			}
		})
	}
}

func TestVisibleOpensDialogsAndHidesTabs(t *testing.T) {
	shown := fluidui.NewProperty(false)
	b := NewBindings()
	BindReadOnly(b, "t.shown", shown)
	h := mountNodes(t, b, oneWayNode("sheet", "visible", "t.shown"),
		`{"id": "tabs", "type": "tabs", "children": [
		  {"id": "a", "type": "tab", "props": {"label": "A"}},
		  {"id": "b", "type": "tab", "props": {"label": "B"}, "bindings": {"visible": {"source": "t.shown", "mode": "oneWay"}}}]}`)
	sheet := h.widget(viewdoc.WidgetID("subject"))
	if sheet.Open || !h.widget(viewdoc.WidgetID("b")+"::tab").Hidden {
		t.Fatal("false did not close the sheet and hide the tab")
	}
	shown.Set(true)
	h.settle()
	if !sheet.Open || h.widget(viewdoc.WidgetID("b")+"::tab").Hidden {
		t.Fatal("true did not open the sheet and show the tab")
	}
}

func TestEnabledBindsEveryInteractiveControl(t *testing.T) {
	for typeName := range interactive {
		t.Run(typeName, func(t *testing.T) {
			enabled := fluidui.NewProperty(true)
			b := NewBindings()
			BindReadOnly(b, "t.enabled", enabled)
			h := mountNodes(t, b, oneWayNode(typeName, "enabled", "t.enabled"))
			enabled.Set(false)
			h.settle()
			disabled := map[string]bool{}
			for _, info := range h.native.UI.Inspect() {
				disabled[info.ID] = info.Disabled
			}
			id := viewdoc.WidgetID("subject")
			switch typeName {
			case "tabs":
				return // TestTabsRoundTrip presses one
			case "accordion", "collapsible":
				id += "::trigger"
			default:
				id = h.view.control("subject").ID
			}
			if !disabled[id] {
				t.Fatalf("%s is still enabled", id)
			}
			enabled.Set(true)
			h.settle()
			for _, info := range h.native.UI.Inspect() {
				if info.ID == id && info.Disabled {
					t.Fatal("the control stayed disabled")
				}
			}
		})
	}
}

func TestEveryDeclaredEventLoads(t *testing.T) {
	b := NewBindings()
	b.Action("t.fire", func() error { return nil })
	for _, target := range viewdoc.EventTargets() {
		event := target.Name
		for _, typeName := range target.Types {
			source := wrap(fmt.Sprintf(`{"id": "n", "type": %q, "events": {%q: "t.fire"}}`, typeName, event))
			if typeName == "page" { // a window has one, at its root
				source = strings.Replace(wrap(), `"type": "page",`, fmt.Sprintf(`"type": "page", "events": {%q: "t.fire"},`, event), 1)
			}
			if _, err := load(t, source, b); err != nil {
				t.Fatalf("%s on %s: %v", event, typeName, err)
			}
		}
	}
}

type recordingHost struct {
	mu    sync.Mutex
	calls []string
	moved chan struct{}
}

func (h *recordingHost) record(call string) {
	h.mu.Lock()
	h.calls = append(h.calls, call)
	h.mu.Unlock()
	h.moved <- struct{}{}
}
func (h *recordingHost) Close()             { h.record("close") }
func (h *recordingHost) Minimise()          { h.record("minimise") }
func (h *recordingHost) ToggleMaximise()    { h.record("maximise") }
func (h *recordingHost) OpenURL(url string) { h.record("open " + url) }
func (h *recordingHost) SetTitle(string)    {}
func (h *recordingHost) SetSize(int, int)   {}

func TestLinkActivatesFromPointerAndOpensItsAddress(t *testing.T) {
	b := NewBindings()
	h := mountNodes(t, b,
		`{"id": "good", "type": "link", "props": {"text": "Site", "href": "https://wails.io"}, "events": {"click": "t.fire"}}`,
		`{"id": "bad", "type": "link", "props": {"text": "Local", "href": "file:///etc/passwd"}, "events": {"click": "t.fire"}}`)
	host := &recordingHost{moved: make(chan struct{}, 4)}
	h.view.host = host
	h.press(viewdoc.WidgetID("good"))
	h.expectFired("t.fire")
	<-host.moved
	h.press(viewdoc.WidgetID("bad"))
	h.expectFired("t.fire")
	if len(host.calls) != 1 || host.calls[0] != "open https://wails.io" {
		t.Fatalf("host calls = %v", host.calls)
	}
}

func TestWindowControlsReachTheWindow(t *testing.T) {
	h := mountNodes(t, NewBindings(), `{"id": "w", "type": "window-controls"}`)
	host := &recordingHost{moved: make(chan struct{}, 4)}
	h.view.host = host
	for _, part := range []string{"showClose", "showMinimise", "showMaximise"} {
		h.press(viewdoc.WidgetID("w") + "::" + part)
		<-host.moved
	}
	slices.Sort(host.calls)
	if !slices.Equal(host.calls, []string{"close", "maximise", "minimise"}) {
		t.Fatalf("host calls = %v", host.calls)
	}
}

func TestTitlebarMovesAFramelessWindow(t *testing.T) {
	h := mountNodes(t, NewBindings(), `{"id": "bar", "type": "titlebar", "props": {"draggable": true}, "children": [
	  {"id": "title", "type": "text", "props": {"text": "App"}},
	  {"id": "gap", "type": "spacer", "props": {"grow": true}},
	  {"id": "ctl", "type": "window-controls"}]}`)
	if !h.view.frameless() {
		t.Fatal("a titlebar did not make the window frameless")
	}
	bar, _ := h.native.UI.Bounds(viewdoc.WidgetID("bar"))
	close, _ := h.native.UI.Bounds(viewdoc.WidgetID("ctl") + "::showClose")
	drag := func(x, y float64) bool { return h.native.UI.WindowDragAt(uihost.Key{}, x, y) }
	if !drag(bar.X+bar.W/2, bar.Y+bar.H/2) {
		t.Fatal("the bar does not move the window")
	}
	if drag(close.X+close.W/2, close.Y+close.H/2) {
		t.Fatal("the window controls would move the window")
	}
	if drag(bar.X+bar.W/2, bar.Y+bar.H+40) {
		t.Fatal("the page would move the window")
	}
	plain := mountNodes(t, NewBindings(), `{"id": "t", "type": "text"}`)
	if plain.view.frameless() || plain.native.UI.WindowDragAt(uihost.Key{}, 5, 5) {
		t.Fatal("a view without a titlebar lost its frame")
	}
}

func TestThemeToggleSwitchesAndShowsAppearance(t *testing.T) {
	h := mountNodes(t, NewBindings(), `{"id": "toggle", "type": "theme-toggle"}`)
	control := h.view.control("toggle")
	if control.Kind != fluidui.DropdownKind || len(control.Options) != 3 {
		t.Fatalf("the icon is a %v with %d choices", control.Kind, len(control.Options))
	}
	h.settle()
	if marked(control) != "light" || control.Icons.Leading != lucide.Sun {
		t.Fatalf("a view whose file says light marks %q", marked(control))
	}
	h.native.UI.Dispatch(fluidui.Event{ID: control.ID, Type: fluidui.Click}) // the menu opening
	h.settle()
	if marked(control) != "light" {
		t.Fatal("opening the menu chose something")
	}
	h.native.UI.Dispatch(fluidui.Event{ID: control.ID, Type: fluidui.Click, Value: "dark"})
	h.settle()
	h.settle()
	if !h.native.Theme.Dark || marked(control) != "dark" || control.Icons.Leading != lucide.Moon {
		t.Fatalf("dark %v, marked %q", h.native.Theme.Dark, marked(control))
	}
	h.view.SetAppearance(AppearanceLight)
	h.settle()
	if h.native.Theme.Dark || marked(control) != "light" || control.Icons.Leading != lucide.Sun {
		t.Fatal("toggle did not follow an appearance set from Go")
	}
	h.native.UI.Dispatch(fluidui.Event{ID: control.ID, Type: fluidui.Click, Value: "system"})
	h.settle()
	if marked(control) != "system" || control.Icons.Leading != lucide.Monitor {
		t.Fatalf("System marks %q", marked(control))
	}
}

// marked is the choice a theme-toggle's menu has marked.
func marked(toggle *fluidui.Widget) string {
	for _, option := range toggle.Options {
		if option.Checked {
			return option.Value
		}
	}
	return ""
}

func TestClockKeepsTheHostAwake(t *testing.T) {
	quiet := mountNodes(t, NewBindings(), `{"id": "t", "type": "text"}`)
	if quiet.native.NextUpdate() != waitForInput {
		t.Fatal("a view without a clock polls")
	}
	h := mountNodes(t, NewBindings(), `{"id": "c", "type": "clock"}`)
	if delay := h.native.NextUpdate(); delay <= 0 || delay > time.Second {
		t.Fatalf("delay = %v", delay)
	}
	h.view.lastSecond = 0
	if !h.native.Update() {
		t.Fatal("a new second did not repaint")
	}
	if h.native.Update() {
		t.Fatal("repainted within one second")
	}
}

func TestTextBindsOnEveryComponentThatShowsText(t *testing.T) {
	for _, typeName := range []string{"heading", "text", "label", "link", "code", "badge", "output"} {
		t.Run(typeName, func(t *testing.T) {
			text := fluidui.NewProperty("first")
			b := NewBindings()
			BindReadOnly(b, "t.text", text)
			h := mountNodes(t, b, oneWayNode(typeName, "text", "t.text"))
			text.Set("second")
			h.settle()
			if got := h.view.control("subject").Text; got != "second" {
				t.Fatalf("widget text = %q", got)
			}
			if got := h.view.control("subject").Text; got != "second" {
				t.Fatalf("painted text = %q", got)
			}
		})
	}
}

func TestOutputIsSetFromGoButNotEdited(t *testing.T) {
	text := fluidui.NewProperty("result")
	b := NewBindings()
	BindReadOnly(b, "t.text", text)
	h := mountNodes(t, b, oneWayNode("output", "text", "t.text"))
	control := h.view.control("subject")
	if control.Text != "result" {
		t.Fatalf("output = %q", control.Text)
	}
	if err := h.input.Type(context.Background(), control.ID, "typed"); err != nil {
		t.Fatal(err)
	}
	if control.Text != "result" {
		t.Fatalf("typing changed output: %q", control.Text)
	}
	text.Set("next")
	h.settle()
	if control.Text != "next" {
		t.Fatalf("output = %q", control.Text)
	}
}

func TestEventLogShowsWindowEvents(t *testing.T) {
	h := mountNodes(t, NewBindings(), `{"id": "log", "type": "event-log", "props": {"event": "saved", "maxItems": 2, "showData": true, "timestamps": false}}`)
	h.view.logEvent("saved", 1)
	h.view.logEvent("ignored", 2)
	h.view.logEvent("saved", 3)
	h.view.logEvent("saved", 4)
	h.settle()
	if got := h.view.control("log").Text; got != "saved 3\nsaved 4" {
		t.Fatalf("log = %q", got)
	}
}

func TestSystemInfoStatesRealValues(t *testing.T) {
	files, ids := libraryView(t, skins.Borealis, "system-info")
	view, err := LoadView(files, "a.view.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	view.systemInfo = map[string]string{"debug": "false"}
	node := view.window.Root.Children[0]
	node.Props["fields"] = []string{"debug", "theme"}
	native, err := view.mount()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.dispose)
	id := viewdoc.WidgetID(ids[0])
	debug, _ := native.UI.Lookup(id + "::field0")
	if debug.Text != "debug · false" {
		t.Fatalf("debug row = %q", debug.Text)
	}
	theme, _ := native.UI.Lookup(id + "::field1")
	if theme.Paint == nil {
		t.Fatal("the theme row is fixed text, so it cannot follow the appearance")
	}
}

func testPNG(t *testing.T) []byte {
	t.Helper()
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func TestImagesLoadFromTheViewFiles(t *testing.T) {
	files := fstest.MapFS{"views/logo.png": {Data: testPNG(t)}}
	files["views/a.view.json"] = &fstest.MapFile{Data: []byte(wrap(`{"id": "good", "type": "image", "props": {"src": "logo.png"}}`, `{"id": "plain", "type": "image"}`))}
	view, err := LoadView(files, "views/a.view.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	native, err := view.mount()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.dispose)
	for node, kind := range map[string]fluidui.Kind{"good": fluidui.ImageKind, "plain": fluidui.CustomKind} {
		widget, ok := native.UI.Lookup(viewdoc.WidgetID(node))
		if !ok || widget.Kind != kind {
			t.Fatalf("%s kind = %v", node, widget.Kind)
		}
	}
}

func TestMissingImagesAreReported(t *testing.T) {
	files := fstest.MapFS{"views/a.view.json": {Data: []byte(wrap(
		`{"id": "gone", "type": "image", "props": {"src": "gone.png"}}`,
		`{"id": "far", "type": "image", "props": {"src": "https://example.com/a.png"}}`,
		`{"id": "face", "type": "avatar", "props": {"src": "face.png"}}`))}}
	_, err := LoadView(files, "views/a.view.json", nil)
	var failure *ViewError
	if !errors.As(err, &failure) {
		t.Fatalf("err = %v", err)
	}
	for _, node := range []string{"gone", "far", "face"} {
		if !slices.ContainsFunc(failure.Diagnostics, func(d Diagnostic) bool { return d.Node == node && d.Property == "src" }) {
			t.Errorf("nothing reported %s in %v", node, failure.Diagnostics)
		}
	}
}

// A repeated option stops the widgets being added. That must fail in LoadView,
// which the application handles, rather than in the window.
func TestUnbuildableViewFailsWhileLoading(t *testing.T) {
	source := wrap(`{"id": "r", "type": "radio-group", "props": {"options": ["same", "same"]}}`)
	if _, err := load(t, source, nil); err == nil || !strings.Contains(err.Error(), "duplicate choice") {
		t.Fatalf("err = %v", err)
	}
}

func TestManifestAcceptsEveryValueKind(t *testing.T) {
	b := NewBindings()
	Bind(b, "t.level", fluidui.NewProperty(1.))
	Bind(b, "t.rows", fluidui.NewProperty([]string{}))
	manifest := `{"version":1,"properties":[{"name":"t.level","type":"float64"},{"name":"t.rows","type":"[]string"}],"actions":[]}`
	files := fstest.MapFS{"a.view.json": {Data: []byte(wrap(`{"id": "t", "type": "text"}`))}, ManifestFile: {Data: []byte(manifest)}}
	if _, err := LoadView(files, "a.view.json", b); err != nil {
		t.Fatal(err)
	}
}

// A type that is no component is answered with the types near it: what another
// toolkit calls it, a typo, or a type in its name, so that a view writer need not read
// the catalogue to find date.
func TestAnUnknownComponentSaysWhichTypesAreNear(t *testing.T) {
	for typeName, want := range map[string]string{
		"date-picker": `unknown component "date-picker"; did you mean date?`,
		"textbox":     "did you mean input or text?",
		"buton":       "did you mean button?",
		"modal":       "did you mean dialog?",
		"radio":       "did you mean radio-group?",
	} {
		if _, err := load(t, wrap(fmt.Sprintf(`{"id": "n", "type": %q}`, typeName)), nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", typeName, err, want)
		}
	}
}

// A date field that holds a day keeps it when that day is picked again, by Enter or a
// click: a form's date that starts on today, as a record's default gives it, saved no
// date when Enter confirmed today. Backspace still empties a field that is not
// required, and a required one keeps its day.
func TestADateFieldKeepsTheDayPickedAgain(t *testing.T) {
	for _, required := range []bool{false, true} {
		day := fluidui.NewProperty("2026-03-04")
		b := NewBindings()
		Bind(b, "t.day", day)
		h := mountNodes(t, b, fmt.Sprintf(`{"id": "d", "type": "date", "props": {"required": %v}, "bindings": {"value": {"source": "t.day", "mode": "twoWay"}}}`, required))
		picker := h.view.control("d").ID
		open := func() {
			t.Helper()
			if err := h.native.UI.OpenDatePicker(picker); err != nil {
				t.Fatal(err)
			}
		}
		open()
		h.native.UI.KeyDown(fluidui.KeyEnter, false)
		h.settle()
		if got := day.Get(); got != "2026-03-04" {
			t.Fatalf("required %v: Enter on the day it holds left %q", required, got)
		}
		if h.widget(picker).Open {
			t.Fatalf("required %v: Enter on the day it holds left the calendar open", required)
		}
		open()
		h.native.UI.KeyDown(fluidui.KeyBackspace, false)
		h.settle()
		if got := day.Get(); got != "" {
			t.Fatalf("required %v: Backspace left %q, want it empty for its form to say so", required, got)
		}
	}
}

// A toggle-group whose items are bound picks many of what they give, as a form picks
// the courses a student takes: what it holds is their values, comma-separated, kept
// while the items change under it, and Go setting it turns those options on.
func TestAToggleGroupPicksManyOfItsBoundItems(t *testing.T) {
	courses := fluidui.NewProperty([]string{"1|Maths", "2|Art"})
	picked := fluidui.NewProperty("")
	b := NewBindings()
	BindReadOnly(b, "t.courses", courses)
	Bind(b, "t.picked", picked)
	h := mountNodes(t, b,
		`{"id": "g", "type": "toggle-group", "props": {"multiple": true, "label": "Courses"}, "bindings": {"items": {"source": "t.courses", "mode": "oneWay"}, "value": {"source": "t.picked", "mode": "twoWay"}}}`)
	group := viewdoc.WidgetID("g")
	on := func() []string {
		t.Helper()
		h.settle()
		var labels []string
		for i := range len(courses.Get()) {
			if option := h.widget(fmt.Sprintf("%s::option%d", group, i)); option.Checked {
				labels = append(labels, option.Text)
			}
		}
		return labels
	}
	if got := on(); len(got) != 0 {
		t.Fatalf("to begin with %v are on", got)
	}
	h.press(group + "::option1")
	h.press(group + "::option0")
	h.settle()
	if got := picked.Get(); got != "1,2" && got != "2,1" {
		t.Fatalf("picking Art and Maths holds %q", got)
	}
	courses.Set([]string{"1|Maths", "2|Art", "3|Music"})
	if got := on(); !slices.Equal(got, []string{"Maths", "Art"}) {
		t.Fatalf("after Music arrives %v are on, want Maths and Art", got)
	}
	picked.Set("3")
	if got := on(); !slices.Equal(got, []string{"Music"}) {
		t.Fatalf("Go picking Music shows %v on", got)
	}
	// A value set before its option arrives shows once it does.
	picked.Set("3,4")
	courses.Set([]string{"3|Music", "4|Drama"})
	if got := on(); !slices.Equal(got, []string{"Music", "Drama"}) {
		t.Fatalf("a pick that arrived before its option shows %v on", got)
	}
	courses.Set(nil)
	picked.Set("5")
	courses.Set([]string{"5|Dance"})
	if got := on(); !slices.Equal(got, []string{"Dance"}) {
		t.Fatalf("a pick made while there were no options shows %v on", got)
	}
}

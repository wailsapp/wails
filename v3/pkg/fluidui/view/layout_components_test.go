package view

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestCollapsibleRoundTrip(t *testing.T) {
	open := fluidui.NewProperty(false)
	b := NewBindings()
	Bind(b, "t.open", open)
	h := mountNodes(t, b, `{"id": "c", "type": "collapsible", "props": {"title": "More"},
	  "bindings": {"open": {"source": "t.open", "mode": "twoWay"}}, "events": {"change": "t.fire"},
	  "children": [{"id": "inside", "type": "text", "props": {"text": "Inside"}}]}`)
	root := viewdoc.WidgetID("c")
	h.press(root + "::trigger")
	if !open.Get() || !h.widget(root).Open {
		t.Fatalf("the trigger did not open it: %v", open.Get())
	}
	h.expectFired("t.fire")
	open.Set(false)
	h.settle()
	if h.widget(root).Open {
		t.Fatal("the binding did not close it")
	}
}

func TestCarouselRoundTrip(t *testing.T) {
	index := fluidui.NewProperty(0.)
	b := NewBindings()
	Bind(b, "t.index", index)
	h := mountNodes(t, b, `{"id": "c", "type": "carousel",
	  "bindings": {"value": {"source": "t.index", "mode": "twoWay"}}, "events": {"change": "t.fire"},
	  "children": [{"id": "a", "type": "card"}, {"id": "b", "type": "card"}, {"id": "d", "type": "card"}]}`)
	control := viewdoc.WidgetID("c") + "::control"
	h.native.UI.ReducedMotion = true
	if width := h.bounds(control).W; width < 700 {
		t.Fatalf("the carousel is %g wide; it should fill its row", width)
	}
	h.press(control + "::next")
	if index.Get() != 1 {
		t.Fatalf("index = %g", index.Get())
	}
	h.expectFired("t.fire")
	index.Set(2)
	h.settle()
	if state, err := h.native.UI.CarouselState(control); err != nil || state.Index != 2 {
		t.Fatalf("state = %+v, %v", state, err)
	}
}

func TestResizableReportsAndTakesSizes(t *testing.T) {
	sizes := fluidui.NewProperty("")
	b := NewBindings()
	Bind(b, "t.sizes", sizes)
	h := mountNodes(t, b, `{"id": "r", "type": "resizable", "props": {"sizes": ["30", "90"]},
	  "bindings": {"value": {"source": "t.sizes", "mode": "twoWay"}}, "events": {"change": "t.fire"},
	  "children": [{"id": "a", "type": "column"}, {"id": "b", "type": "column"}]}`)
	root := viewdoc.WidgetID("r")
	layout, err := h.native.UI.ResizableLayout(root)
	if err != nil || len(layout) != 2 || layout[0].Size != 25 {
		t.Fatalf("shares are not proportions of the sizes: %+v, %v", layout, err)
	}
	sizes.Set("40,60")
	h.settle()
	if layout, _ = h.native.UI.ResizableLayout(root); layout[0].Size != 40 {
		t.Fatalf("the binding did not move the panels: %+v", layout)
	}
	handle := h.native.UI.Inspect()
	for _, info := range handle {
		if strings.HasPrefix(info.ID, root+"::handle:") {
			h.native.UI.PointerDown(info.Bounds.X, info.Bounds.Y+20)
			h.native.UI.PointerMove(info.Bounds.X+90, info.Bounds.Y+20)
			h.native.UI.PointerUp(info.Bounds.X+90, info.Bounds.Y+20)
			break
		}
	}
	h.settle()
	if sizes.Get() == "40,60" || !strings.Contains(sizes.Get(), ",") {
		t.Fatalf("a drag reported %q", sizes.Get())
	}
	h.expectFired("t.fire")
}

func TestChartFollowsItemsAndReportsSelection(t *testing.T) {
	picked, items := fluidui.NewProperty(""), fluidui.NewProperty([]string{"Jan: 1", "Feb: 2"})
	b := NewBindings()
	Bind(b, "t.picked", picked)
	BindReadOnly(b, "t.items", items)
	h := mountNodes(t, b, `{"id": "c", "type": "chart",
	  "bindings": {"value": {"source": "t.picked", "mode": "twoWay"}, "items": {"source": "t.items", "mode": "oneWay"}},
	  "events": {"change": "t.fire"}}`)
	root := viewdoc.WidgetID("c")
	if labels := h.widget(root).Chart.Labels; len(labels) != 2 {
		t.Fatalf("labels = %v", labels)
	}
	items.Set([]string{"Jan: 1", "Feb: 2", "Mar: 3"})
	h.settle()
	chart := h.widget(root).Chart
	if len(chart.Labels) != 3 || chart.Series[0].Values[2] != 3 {
		t.Fatalf("the binding did not reach the chart: %+v", chart)
	}
	bounds := h.bounds(root)
	h.native.UI.PointerDown(bounds.X+bounds.W*.8, bounds.Y+bounds.H*.7)
	h.native.UI.PointerUp(bounds.X+bounds.W*.8, bounds.Y+bounds.H*.7)
	h.settle()
	if picked.Get() != "Mar" {
		t.Fatalf("picked %q", picked.Get())
	}
	h.expectFired("t.fire")
}

func TestMenubarReportsPicks(t *testing.T) {
	picked, items := fluidui.NewProperty(""), fluidui.NewProperty([]string{"File: New, -, Quit", "Edit: Undo"})
	b := NewBindings()
	Bind(b, "t.picked", picked)
	BindReadOnly(b, "t.items", items)
	h := mountNodes(t, b, `{"id": "m", "type": "menubar",
	  "bindings": {"value": {"source": "t.picked", "mode": "twoWay"}, "items": {"source": "t.items", "mode": "oneWay"}},
	  "events": {"change": "t.fire"}}`)
	view, file := h.native.UI, viewdoc.WidgetID("m")+"::menu0"
	h.press(file)
	h.expectQuiet()
	if !view.SelectOpen(file) {
		t.Fatal("the menu did not open")
	}
	// The arrow keys move along the bar, which the engine's Menubar provides.
	view.KeyDown(fluidui.KeyRight, false)
	if !view.SelectOpen(viewdoc.WidgetID("m") + "::menu1") {
		t.Fatal("right did not move to the next menu")
	}
	view.KeyDown(fluidui.KeyDown, false)
	view.KeyDown(fluidui.KeyEnter, false)
	if picked.Get() != "Edit/Undo" {
		t.Fatalf("picked %q", picked.Get())
	}
	h.expectFired("t.fire")
	items.Set([]string{"Help: About"})
	h.settle()
	if menu := h.widget(file); menu.Text != "Help" {
		t.Fatalf("the binding did not rebuild the bar: %q", menu.Text)
	}
	h.press(file)
	view.KeyDown(fluidui.KeyDown, false)
	view.KeyDown(fluidui.KeyEnter, false)
	if picked.Get() != "Help/About" {
		t.Fatalf("picked %q after rebuilding", picked.Get())
	}
}

func TestNavigationMenuReportsLinks(t *testing.T) {
	picked := fluidui.NewProperty("")
	b := NewBindings()
	Bind(b, "t.picked", picked)
	h := mountNodes(t, b, `{"id": "n", "type": "navigation-menu",
	  "bindings": {"value": {"source": "t.picked", "mode": "twoWay"}}, "events": {"change": "t.fire"}}`)
	root := viewdoc.WidgetID("n")
	h.press(root + "::item0")
	if picked.Get() != "Home" {
		t.Fatalf("picked %q", picked.Get())
	}
	h.expectFired("t.fire")
	h.press(root + "::item1")
	h.expectQuiet()
	popup := h.widget(root + "::item1::popup")
	if !popup.Open {
		t.Fatal("the panel did not open")
	}
	h.press(root + "::item1::link1")
	if picked.Get() != "Products/Automation" || popup.Open {
		t.Fatalf("picked %q, panel open %v", picked.Get(), popup.Open)
	}
	h.expectFired("t.fire")
}

// TestAChartWithItsTableReportsSelection: a chart that lists its values in a table
// below it is drawn by a part of its own, and still follows its items and reports the
// bar picked.
func TestAChartWithItsTableReportsSelection(t *testing.T) {
	picked, items := fluidui.NewProperty(""), fluidui.NewProperty([]string{"Jan: 1", "Feb: 2"})
	b := NewBindings()
	Bind(b, "t.picked", picked)
	BindReadOnly(b, "t.items", items)
	h := mountNodes(t, b, `{"id": "c", "type": "chart", "props": {"showTable": true},
	  "bindings": {"value": {"source": "t.picked", "mode": "twoWay"}, "items": {"source": "t.items", "mode": "oneWay"}},
	  "events": {"change": "t.fire"}}`)
	drawn := viewdoc.WidgetID("c") + "::chart"
	if labels := h.widget(drawn).Chart.Labels; len(labels) != 2 {
		t.Fatalf("labels = %v", labels)
	}
	items.Set([]string{"Jan: 1", "Feb: 2", "Mar: 3"})
	h.settle()
	chart := h.widget(drawn).Chart
	if len(chart.Labels) != 3 || chart.Series[0].Values[2] != 3 {
		t.Fatalf("the binding did not reach the chart: %+v", chart)
	}
	bounds := h.bounds(drawn)
	h.native.UI.PointerDown(bounds.X+bounds.W*.8, bounds.Y+bounds.H*.7)
	h.native.UI.PointerUp(bounds.X+bounds.W*.8, bounds.Y+bounds.H*.7)
	h.settle()
	if picked.Get() != "Mar" {
		t.Fatalf("picked %q", picked.Get())
	}
	h.expectFired("t.fire")
}

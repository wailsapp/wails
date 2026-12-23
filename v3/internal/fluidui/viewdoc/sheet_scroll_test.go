package viewdoc

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// openSheet is openDialog for a sheet on the given side.
func openSheet(t *testing.T, side string, children ...*Node) *fluidui.UI {
	t.Helper()
	sheet := &Node{ID: "d", Type: "sheet", Props: map[string]any{"title": "Filters", "description": "Narrow the list.", "open": true, "side": side}, Children: children}
	view := fluidui.NewUI()
	theme := fluidui.NeutralLight()
	r, err := testrender.New(800, 600, 1, theme)
	if err != nil {
		t.Fatal(err)
	}
	view.MeasureWidget = r.MeasureWidget
	widgets, issues, err := BuildWidgetsWithOptions(&Window{Width: 800, Height: 600, Root: &Node{ID: "page", Type: "page", Children: []*Node{sheet}}}, "", RenderOptions{Theme: &theme, UI: view})
	if err != nil {
		t.Fatal(err)
	}
	for _, issue := range issues {
		t.Fatalf("issue: %+v", issue)
	}
	if err := view.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	return view
}

func TestATallViewSheetScrolls(t *testing.T) {
	for _, side := range []string{"right", "left", "bottom", "top"} {
		view := openSheet(t, side, inputs(14)...)
		panel := bounds(t, view, "d")
		if upright := side == "right" || side == "left"; upright && panel.H != 600 || !upright && (panel.W != 800 || panel.H >= 600) {
			t.Fatalf("%s: panel=%+v, want the window's edge", side, panel)
		}
		scroll := bounds(t, view, "d::scroll")
		if scroll.Y+scroll.H > panel.Y+panel.H {
			t.Fatalf("%s: the scroll area %+v leaves the sheet %+v", side, scroll, panel)
		}
		if overflow(view) <= 0 {
			t.Fatalf("%s: content taller than the window does not scroll", side)
		}
		first := bounds(t, view, "in0")
		if err := view.ScrollTo(WidgetID("d")+"::scroll", 0, 1e6); err != nil {
			t.Fatal(err)
		}
		last := bounds(t, view, "in13")
		if last.Y+last.H > panel.Y+panel.H || bounds(t, view, "in0").Y >= first.Y {
			t.Fatalf("%s: the last field %+v cannot be reached in %+v", side, last, panel)
		}
	}
}

func TestAShortViewSheetDoesNotScroll(t *testing.T) {
	view := openSheet(t, "right", inputs(2)...)
	if overflow(view) > 0 {
		t.Fatal("content that fits scrolls")
	}
	title, first := bounds(t, view, "d"), bounds(t, view, "in0")
	if first.Y < title.Y+48 || first.X < title.X+16 {
		t.Fatalf("the first field %+v is not under the title, in from the edge of %+v", first, title)
	}
}

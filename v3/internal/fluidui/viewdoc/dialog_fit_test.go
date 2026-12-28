package viewdoc

import (
	"fmt"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// openDialog compiles a window holding an open dialog of the given children and lays
// it out with a real text measurer.
func openDialog(t *testing.T, style map[string]string, children ...*Node) *fluidui.UI {
	t.Helper()
	dialog := &Node{ID: "d", Type: "dialog", Props: map[string]any{"title": "New task", "description": "It starts in To do.", "open": true}, Style: style, Children: children}
	view := fluidui.NewUI()
	theme := fluidui.NeutralLight()
	r, err := testrender.New(800, 600, 1, theme)
	if err != nil {
		t.Fatal(err)
	}
	view.MeasureWidget = r.MeasureWidget
	widgets, issues, err := BuildWidgetsWithOptions(&Window{Width: 800, Height: 600, Root: &Node{ID: "page", Type: "page", Children: []*Node{dialog}}}, "", RenderOptions{Theme: &theme, UI: view})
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

func inputs(n int) []*Node {
	var nodes []*Node
	for i := range n {
		nodes = append(nodes, field(fmt.Sprint("in", i), "input", map[string]any{"label": "Title"}))
	}
	return nodes
}

func bounds(t *testing.T, view *fluidui.UI, id string) fluidui.Rect {
	t.Helper()
	b, ok := view.Bounds(WidgetID(id))
	if !ok {
		t.Fatalf("no %s", id)
	}
	return b
}

// overflow is how far the body reaches past the scroll area that holds it, whose
// coordinates its Bounds are in.
func overflow(view *fluidui.UI) float64 {
	scroll, _ := view.Lookup(WidgetID("d") + "::scroll")
	body, _ := view.Lookup(WidgetID("d") + "::body")
	if body.Parent != scroll.ID {
		return 0
	}
	return body.Bounds.Y + body.Bounds.H - scroll.Bounds.H
}

func TestAViewDialogIsAsTallAsItsContent(t *testing.T) {
	short, tall := openDialog(t, nil, inputs(1)...), openDialog(t, nil, inputs(3)...)
	for name, view := range map[string]*fluidui.UI{"one": short, "three": tall} {
		panel, body := bounds(t, view, "d"), bounds(t, view, "d::body")
		last := body.Y + body.H
		// 24px padding and the border below the content.
		if panel.Y+panel.H != last+25 || panel.Y+panel.H/2 != 300 {
			t.Fatalf("%s: panel=%+v body=%+v", name, panel, body)
		}
		if overflow(view) > 0 {
			t.Fatalf("%s: content that fits scrolls", name)
		}
	}
	if bounds(t, short, "d").H >= 320 || bounds(t, tall, "d").H <= bounds(t, short, "d").H {
		t.Fatalf("heights %v and %v do not follow the content", bounds(t, short, "d").H, bounds(t, tall, "d").H)
	}
}

func TestATallViewDialogScrolls(t *testing.T) {
	view := openDialog(t, nil, inputs(12)...)
	panel := bounds(t, view, "d")
	if panel.Y != 16 || panel.H != 568 {
		t.Fatalf("panel=%+v, want the window less 16px margins", panel)
	}
	if overflow(view) <= 0 {
		t.Fatal("content taller than the window does not scroll")
	}
	before := bounds(t, view, "in0")
	if err := view.ScrollTo(WidgetID("d")+"::scroll", 0, 200); err != nil {
		t.Fatal(err)
	}
	if bounds(t, view, "d") != panel || bounds(t, view, "in0").Y != before.Y-200 {
		t.Fatal("the content did not scroll inside a dialog that stays put")
	}
}

func TestAViewDialogsStyleHeightWins(t *testing.T) {
	for _, tc := range []struct {
		style map[string]string
		n     int
		want  float64
	}{{map[string]string{"height": "412px"}, 1, 412}, {map[string]string{"height": "300px"}, 12, 300}} {
		view := openDialog(t, tc.style, inputs(tc.n)...)
		if panel := bounds(t, view, "d"); panel.H != tc.want {
			t.Fatalf("style %v: panel=%+v", tc.style, panel)
		}
	}
}

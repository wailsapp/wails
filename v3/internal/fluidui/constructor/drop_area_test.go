package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func emptyFormWindow() *viewdoc.Window {
	return &viewdoc.Window{ID: "w", Title: "w", Width: 600, Height: 400, Root: &viewdoc.Node{ID: "root", Type: "page", Children: []*viewdoc.Node{
		{ID: "row", Type: "row", Props: map[string]any{"align": "start"}, Children: []*viewdoc.Node{
			{ID: "list", Type: "list"},
			{ID: "form", Type: "form"},
		}},
		{ID: "full", Type: "form", Children: []*viewdoc.Node{{ID: "name", Type: "input"}}},
	}}}
}

func TestAnEmptyContainerShowsWhereToDrop(t *testing.T) {
	view := fluidui.NewUI()
	defs, _, err := viewdoc.BuildWidgets(emptyFormWindow(), "", true)
	if err != nil {
		t.Fatal(err)
	}
	if err := view.AddWidgets(defs...); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	area, ok := view.Bounds(viewdoc.WidgetID("form") + "::drop-area")
	if !ok || area.W < viewdoc.DropAreaWidth || area.H < viewdoc.DropAreaHeight {
		t.Fatalf("the empty form's drop area is %+v, %v", area, ok)
	}
	form, _ := view.Bounds(viewdoc.WidgetID("form"))
	if form.W < viewdoc.DropAreaWidth || form.H < viewdoc.DropAreaHeight {
		t.Fatalf("the form is still too small to hit: %+v", form)
	}
	if _, ok := view.Bounds(viewdoc.WidgetID("full") + "::drop-area"); ok {
		t.Fatal("a form with something in it offered a drop area")
	}
}

func TestDropAreasAreForTheDesignOnly(t *testing.T) {
	defs, _, err := viewdoc.BuildWidgets(emptyFormWindow(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range defs {
		if w.Paint != nil && w.Kind == fluidui.CustomKind {
			t.Fatalf("%s reached a running view", w.ID)
		}
	}
}

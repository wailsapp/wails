package viewdoc

import (
	"math"
	"testing"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// rowLaidOut lays out a page holding one row of nodes.
func rowLaidOut(t *testing.T, row *Node) *fluidui.UI {
	t.Helper()
	window := &Window{ID: "w", Title: "w", Width: 720, Height: 400, Root: &Node{ID: "root", Type: "page", Children: []*Node{row}}}
	view := fluidui.NewUI()
	view.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return 7 * float64(utf8.RuneCountInString(w.Text)), 18 }
	defs, _, err := BuildWidgets(window, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := view.AddWidgets(defs...); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 720, H: 400}); err != nil {
		t.Fatal(err)
	}
	return view
}

func middle(t *testing.T, view *fluidui.UI, id string) float64 {
	t.Helper()
	bounds, ok := view.Bounds(id)
	if !ok {
		t.Fatalf("no %s", id)
	}
	return bounds.Y + bounds.H/2
}

// A button beside labelled fields in a row lines up with their boxes, not with label
// and box together, and so does a tick box and a field with no label; the labels line
// up along the top. A row told to align its children another way keeps that.
func TestARowOfLabelledFieldsLinesItsButtonUpWithTheirBoxes(t *testing.T) {
	row := &Node{ID: "row", Type: "row", Props: map[string]any{"align": "center"}, Children: []*Node{
		{ID: "name", Type: "input", Props: map[string]any{"label": "Name"}},
		{ID: "due", Type: "date", Props: map[string]any{"label": "Due", "mode": "date"}},
		{ID: "code", Type: "input", Props: map[string]any{"placeholder": "Code"}},
		{ID: "urgent", Type: "checkbox", Props: map[string]any{"label": "Urgent"}},
		{ID: "add", Type: "button", Props: map[string]any{"label": "Add"}},
	}}
	view := rowLaidOut(t, row)
	box := middle(t, view, WidgetID("name")+"::control")
	for _, id := range []string{WidgetID("due") + "::control", WidgetID("code"), WidgetID("urgent"), WidgetID("add")} {
		if got := middle(t, view, id); math.Abs(got-box) > 1 {
			t.Errorf("%s is centred at %.1f, the fields' boxes at %.1f", id, got, box)
		}
	}
	name, _ := view.Bounds(WidgetID("name") + "::label")
	due, _ := view.Bounds(WidgetID("due") + "::label")
	if math.Abs(name.Y-due.Y) > .5 {
		t.Errorf("the labels start at %.1f and %.1f", name.Y, due.Y)
	}

	row.Props["align"] = "end"
	view = rowLaidOut(t, row)
	add, _ := view.Bounds(WidgetID("add"))
	field, _ := view.Bounds(WidgetID("name"))
	if math.Abs(add.Y+add.H-(field.Y+field.H)) > .5 {
		t.Errorf("a row aligned to the end put the button's foot at %.1f, the field's at %.1f", add.Y+add.H, field.Y+field.H)
	}
}

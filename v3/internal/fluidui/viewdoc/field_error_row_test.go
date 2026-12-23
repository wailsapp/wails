package viewdoc

import (
	"testing"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A long message under a field must wrap inside the form, not take the form past
// the edge of the row it shares with a list.
func TestALongFieldErrorStaysInTheRow(t *testing.T) {
	window := &Window{ID: "w", Title: "w", Width: 720, Height: 520, Root: &Node{ID: "root", Type: "page", Props: map[string]any{"padding": "32px"}, Children: []*Node{
		{ID: "row", Type: "row", Children: []*Node{
			{ID: "list", Type: "list", Props: map[string]any{"emptyText": "Nothing here yet"}},
			{ID: "form", Type: "form", Children: []*Node{{ID: "title", Type: "input", Props: map[string]any{"required": true, "label": "Title"}}}},
		}},
	}}}
	view := fluidui.NewUI()
	view.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return 7 * float64(utf8.RuneCountInString(w.Text)), 18 }
	defs, _, err := BuildWidgets(window, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := view.AddWidgets(defs...); err != nil {
		t.Fatal(err)
	}
	message, ok := view.Lookup(WidgetID("title") + "::error")
	if !ok {
		t.Fatal("no error")
	}
	message.Hidden = false
	message.Text = "This message is a good deal longer than the space there is for it, and it goes on for long enough to need more than a line, which it can have"
	if err := view.Layout(fluidui.Rect{W: 720, H: 520}); err != nil {
		t.Fatal(err)
	}
	form, _ := view.Bounds(WidgetID("form"))
	row, _ := view.Bounds(WidgetID("row"))
	if form.X+form.W > row.X+row.W+.5 {
		t.Fatalf("the form %+v runs out of the row %+v", form, row)
	}
}

func TestAnErrorInAShortWindowLeavesTheButtonsWhereTheyAre(t *testing.T) {
	window := &Window{ID: "w", Title: "w", Width: 560, Height: 360, Root: &Node{ID: "root", Type: "page", Children: []*Node{
		{ID: "form", Type: "form", Children: []*Node{
			{ID: "title", Type: "input", Props: map[string]any{"required": true, "label": "Title"}},
			{ID: "save", Type: "button", Props: map[string]any{"label": "Save"}},
		}},
	}}}
	view := fluidui.NewUI()
	view.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return 7 * float64(utf8.RuneCountInString(w.Text)), 18 }
	defs, _, err := BuildWidgets(window, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := view.AddWidgets(defs...); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 560, H: 360}); err != nil {
		t.Fatal(err)
	}
	before, _ := view.Bounds(WidgetID("save"))
	message, ok := view.Lookup(WidgetID("title") + "::error")
	if !ok {
		t.Fatal("no error")
	}
	message.Hidden, message.Text = false, "Give the note a title"
	if err := view.Layout(fluidui.Rect{W: 560, H: 360}); err != nil {
		t.Fatal(err)
	}
	after, _ := view.Bounds(WidgetID("save"))
	if after.Y != before.Y {
		t.Fatalf("the button moved from %v to %v", before.Y, after.Y)
	}
	shown, _ := view.Bounds(message.ID)
	field, _ := view.Bounds(WidgetID("title"))
	if shown.Y < field.Y+field.H-1 || shown.Y > after.Y {
		t.Fatalf("the message is at %+v, field %+v, button %+v", shown, field, after)
	}
}

// With the height to spare, the message has a line of its own from the start: not over
// the next field, and not moving it.
func TestAnErrorHasItsLineFromTheStart(t *testing.T) {
	window := &Window{ID: "w", Title: "w", Width: 720, Height: 480, Root: &Node{ID: "root", Type: "page", Children: []*Node{
		{ID: "form", Type: "form", Children: []*Node{
			{ID: "title", Type: "input", Props: map[string]any{"required": true, "label": "Title"}},
			{ID: "body", Type: "textarea", Props: map[string]any{"label": "Body"}},
			{ID: "save", Type: "button", Props: map[string]any{"label": "Save"}},
		}},
	}}}
	view := fluidui.NewUI()
	view.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return 7 * float64(utf8.RuneCountInString(w.Text)), 18 }
	defs, _, err := BuildWidgets(window, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := view.AddWidgets(defs...); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 720, H: 480}); err != nil {
		t.Fatal(err)
	}
	before, _ := view.Bounds(WidgetID("body"))
	message, ok := view.Lookup(WidgetID("title") + "::error")
	if !ok {
		t.Fatal("no error")
	}
	message.Hidden, message.Text = false, "Give the note a title"
	if err := view.Layout(fluidui.Rect{W: 720, H: 480}); err != nil {
		t.Fatal(err)
	}
	after, _ := view.Bounds(WidgetID("body"))
	if after.Y != before.Y {
		t.Fatalf("the next field moved from %v to %v", before.Y, after.Y)
	}
	shown, _ := view.Bounds(message.ID)
	if shown.Y+shown.H > after.Y {
		t.Fatalf("the message %+v is on the next field %+v", shown, after)
	}
}

package fluidui

import (
	"reflect"
	"testing"
)

func listEditorFixture(t *testing.T, disabled bool) (*UI, *[]ListEdit) {
	t.Helper()
	app := NewUI()
	var edits []ListEdit
	widgets := ListEditorWidgets("list", "", ListEditorOptions{Columns: []string{"Label", "Value"}, Rows: [][]string{{"Alpha", "a"}, {"Beta", "b"}}, Disabled: disabled, OnChange: func(edit ListEdit) { edits = append(edits, edit) }})
	widgets[0].Flex.Width = Px(280)
	if err := app.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 400, H: 500}); err != nil {
		t.Fatal(err)
	}
	return app, &edits
}

func TestListEditorKeyboardEditAndActions(t *testing.T) {
	app, edits := listEditorFixture(t, false)
	if !app.FocusWidget("list:row:0:cell:0") {
		t.Fatal("cell did not accept focus")
	}
	_ = app.KeyDownWithModifiers(KeyA, Modifiers{Control: true})
	app.TextInput("Updated")
	for _, id := range []string{"list:row:0:down", "list:row:1:remove", "list:add"} {
		if !app.FocusWidget(id) {
			t.Fatal("action did not accept focus", id)
		}
		app.KeyDown(KeyEnter, false)
	}
	want := []ListEdit{{Action: ListCellChange, Row: 0, Column: 0, Value: "Updated"}, {Action: ListRowMove, Row: 0, To: 1}, {Action: ListRowRemove, Row: 1}, {Action: ListRowAdd, Row: 2}}
	if !reflect.DeepEqual(*edits, want) {
		t.Fatalf("edits = %#v", *edits)
	}
	for _, id := range []string{"list:row:0:up", "list:row:1:down", "missing"} {
		if app.FocusWidget(id) || app.focused != "list:add" {
			t.Fatal("unavailable focus changed focus", id)
		}
	}
}

func TestListEditorDragAndDisabled(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		app, edits := listEditorFixture(t, disabled)
		handle, _ := app.Bounds("list:row:0:handle")
		target, _ := app.Bounds("list:row:1")
		app.PointerDown(handle.X+12, handle.Y+12)
		app.PointerMove(target.X+4, target.Y+target.H/2)
		app.PointerUp(target.X+4, target.Y+target.H/2)
		if disabled {
			if len(*edits) != 0 || app.FocusWidget("list:add") {
				t.Fatal("disabled list remained interactive")
			}
		} else if !reflect.DeepEqual(*edits, []ListEdit{{Action: ListRowMove, Row: 0, To: 1}}) {
			t.Fatalf("drag edits = %#v", *edits)
		}
	}
}

func TestFocusWidgetRevealsAndRejectsUnavailable(t *testing.T) {
	app := NewUI()
	addWidget(t, app, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{W: 200, H: 100}})
	addWidget(t, app, &Widget{ID: "field", Parent: "scroll", Kind: InputKind, Bounds: Rect{Y: 300, W: 180, H: 32}})
	if !app.FocusWidget("field") || app.byID["scroll"].ScrollY <= 0 {
		t.Fatal("focus did not reveal offscreen field")
	}
	for _, w := range []*Widget{{ID: "hidden", Kind: ButtonKind, Hidden: true}, {ID: "inert", Kind: ButtonKind, Inert: true}, {ID: "text", Kind: TextKind}} {
		addWidget(t, app, w)
		if app.FocusWidget(w.ID) || app.focused != "field" {
			t.Fatal("unavailable target took focus", w.ID)
		}
	}
	if !app.FocusWidget("") || app.focused != "" {
		t.Fatal("clear focus failed")
	}
}

// A cell's words are its value, so without a name of its own a screen reader read
// "Alpha" and no more, and every row's Label cell was alike to an agent.
func TestListEditorCellsAreNamedForTheirRow(t *testing.T) {
	app, _ := listEditorFixture(t, false)
	names := map[string]string{}
	for _, n := range app.AccessibilityTree() {
		names[n.WidgetID] = n.Name
	}
	for id, want := range map[string]string{
		"list:row:0:cell:0": "Item 1 Label",
		"list:row:0:cell:1": "Item 1 Value",
		"list:row:1:cell:0": "Item 2 Label",
	} {
		if names[id] != want {
			t.Errorf("%s is named %q, want %q", id, names[id], want)
		}
	}
}

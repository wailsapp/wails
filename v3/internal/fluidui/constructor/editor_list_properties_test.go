package constructor

import (
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func selectListFixture(t *testing.T) (*Editor, string) {
	t.Helper()
	e := editorFixture(t)
	id, err := e.Document.Add("page", -1, "select")
	if err != nil {
		t.Fatal(err)
	}
	if err = e.Document.Update(id, "Options", func(n *viewdoc.Node) { n.Props["options"] = []any{"a|Alpha", "b|Beta"} }); err != nil {
		t.Fatal(err)
	}
	e.refresh()
	e.Tick()
	return e, id
}

func activateInspectorAction(t *testing.T, e *Editor, id string) {
	t.Helper()
	if !e.UI.FocusWidget(id) {
		t.Fatal("cannot focus", id, e.Status)
	}
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
}

func TestListPropertiesPreserveOptionValuesAndTypingFocus(t *testing.T) {
	e, id := selectListFixture(t)
	field := "property:options:row:0:cell:0"
	if !e.UI.FocusWidget(field) {
		t.Fatal("option label input missing", e.Status)
	}
	_ = e.UI.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Control: true})
	e.UI.TextInput("First")
	e.Tick()
	e.UI.TextInput(" label")
	e.Tick()
	if !editorInfo(e, field).Focused || editorInfo(e, field).Text != "First label" {
		t.Fatal("typing rebuilt the field or lost its caret")
	}
	if got := propertyList(e.Document.Node(id).Props["options"]); !reflect.DeepEqual(got, []any{"a|First label", "b|Beta"}) {
		t.Fatalf("option label editing changed stored values: %#v", got)
	}
	if editorInfo(e, "property:options").Kind == fluidui.TextareaKind {
		t.Fatal("options still use JSON editing")
	}
}

func TestListPropertyStructuralEditsAreAtomicAndKeepFocus(t *testing.T) {
	e, id := selectListFixture(t)
	before := len(e.Document.undo)
	activateInspectorAction(t, e, "property:options:row:0:down")
	if len(e.Document.undo) != before+1 || !reflect.DeepEqual(propertyList(e.Document.Node(id).Props["options"]), []any{"b|Beta", "a|Alpha"}) {
		t.Fatal("move was not one atomic edit")
	}
	if !editorInfo(e, "property:options:row:1:cell:0").Focused {
		t.Fatal("move did not follow the moved row")
	}
	if !e.Document.Undo() {
		t.Fatal("move could not be undone")
	}
	e.refresh()
	e.Tick()
	if !reflect.DeepEqual(propertyList(e.Document.Node(id).Props["options"]), []any{"a|Alpha", "b|Beta"}) {
		t.Fatal("undo did not restore complete list")
	}
	activateInspectorAction(t, e, "property:options:add")
	if len(propertyList(e.Document.Node(id).Props["options"])) != 3 || !editorInfo(e, "property:options:row:2:cell:0").Focused {
		t.Fatal("add did not focus new row")
	}
	for index := 2; index >= 0; index-- {
		activateInspectorAction(t, e, "property:options:row:0:remove")
	}
	if len(propertyList(e.Document.Node(id).Props["options"])) != 0 || !editorInfo(e, "property:options:add").Focused {
		t.Fatal("empty list lost add button focus")
	}
}

func TestListCellEditsPreserveObjectMetadataAndSeparators(t *testing.T) {
	object := map[string]any{"label": "Alpha", "value": "a", "disabled": true}
	items, _, err := editPropertyList([]any{object}, true, fluidui.ListEdit{Action: fluidui.ListCellChange, Row: 0, Column: 0, Value: "New"})
	if err != nil || !reflect.DeepEqual(items[0], map[string]any{"label": "New", "value": "a", "disabled": true}) || object["label"] != "Alpha" {
		t.Fatal("object edit lost metadata or mutated source", items, err)
	}
	items, _, err = editPropertyList([]any{"Profile", "-", "Sign out"}, false, fluidui.ListEdit{Action: fluidui.ListRowMove, Row: 1, To: 0})
	if err != nil || !reflect.DeepEqual(items, []any{"-", "Profile", "Sign out"}) {
		t.Fatal("menu separator changed during move", items, err)
	}
}

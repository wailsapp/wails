package constructor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// notesView shows a note's computed value in a table's columns and sorting, and its
// field in a stat's expression.
const notesView = `{"version": 1, "windows": [{"id": "main", "width": 400, "height": 300, "root": {"id": "root", "type": "page", "children": [
	{"id": "data", "type": "data-source", "props": {"object": "note", "name": "notes"}},
	{"id": "table", "type": "table", "props": {"columns": ["Title", "Double"], "sortBy": "double"},
	 "bindings": {"rows": {"source": "notes.rows", "mode": "oneWay"}}},
	{"id": "stat", "type": "stat", "props": {"aggregate": "sum", "expression": "qty * 3"},
	 "bindings": {"rows": {"source": "notes.rows", "mode": "oneWay"}}}
]}}]}`

// The Data tab renames a computed value, and the views that name it follow in the
// same step of history. A field or a computed value that a view names cannot be
// removed, and the tab says where it is used.
func TestTheDataTabRenamesAComputedValueEverywhere(t *testing.T) {
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "note", []viewgen.FieldSpec{{Name: "Title", Type: "string"}, {Name: "Qty", Type: "int"}}))
	mustChange(t)(viewgen.UpdateObject(views, "note", func(object *dataobject.Object) error {
		return viewgen.ApplyComputed(object, "Double", "qty * 2", nil)
	}))
	other := filepath.Join(views, "notes"+viewdoc.ViewFileSuffix)
	if err := os.WriteFile(other, []byte(notesView), 0o644); err != nil {
		t.Fatal(err)
	}
	before := folderState(t, views)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))

	remove, ok := e.UI.Lookup("data:object:note:computed:double:remove")
	if !ok || !remove.Disabled || !strings.Contains(remove.Tooltip, "notes.view.json (table, columns)") {
		t.Fatalf("a computed value a view shows can be removed: %+v", remove)
	}
	if used, ok := e.UI.Lookup("data:object:note:computed:double:used"); !ok || !strings.Contains(used.Text, "notes.view.json (table, sortBy)") {
		t.Fatal("the tab does not say where the computed value is used")
	}
	pressWidget(t, e, "data:object:note:field:qty")
	if used, ok := e.UI.Lookup("data:object:note:field:qty:used"); !ok || !strings.Contains(used.Text, "notes.view.json (stat, expression)") || !strings.Contains(used.Text, "computed Double") {
		t.Fatalf("the tab does not say where the field is used: %+v", used)
	}

	commitText(t, e, "data:object:note:computed:double:name", "twice")
	view := readFile(t, other)
	if !strings.Contains(view, `"columns": ["Title", "Twice"], "sortBy": "twice"`) {
		t.Fatalf("the view did not follow the rename; status %q\n%s", e.Status, view)
	}
	if value := readObject(t, views, "note").Computed[0]; value.Name != "Twice" || value.ID != "double" {
		t.Fatalf("the computed value is %+v", value)
	}
	if _, ok := e.UI.Lookup("data:object:note:computed:double:name"); !ok {
		t.Fatal("the renamed value's row went: it is known by its ID")
	}
	undoStep(t, e)
	if got := folderState(t, views); !mapsEqual(got, before) {
		t.Fatalf("undo did not put the data file and the view back; status %q", e.Status)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

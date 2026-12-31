package constructor

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// dataPerfObjects are the objects of the Data and Rules tabs' benchmark project.
var dataPerfObjects = []string{"line", "order", "task", "invoice", "contact", "product"}

// dataPerfView names an object's fields and computed value in a table's columns,
// sorting and filter, a stat's expression and a form's input.
const dataPerfView = `{"version": 1, "windows": [{"id": "main", "width": 400, "height": 300, "root": {"id": "root", "type": "page", "children": [
	{"id": "data", "type": "data-source", "props": {"object": "OBJECT", "name": "OBJECTs", "order": "-qty, name", "where": "qty > 0"}},
	{"id": "table", "type": "table", "props": {"columns": ["Name", "Qty", "Total"], "sortBy": "qty", "filterBy": "Qty", "where": "row.qty >= 1"},
	 "bindings": {"rows": {"source": "OBJECTs.rows", "mode": "oneWay"}}},
	{"id": "stat", "type": "stat", "props": {"aggregate": "sum", "column": "qty", "expression": "qty * price"},
	 "bindings": {"rows": {"source": "OBJECTs.rows", "mode": "oneWay"}}},
	{"id": "qty", "type": "input", "bindings": {"value": {"source": "OBJECTs.current.qty", "mode": "twoWay"}}}
]}}]}`

// dataPerfEditor opens a views project of six data objects, each with five fields, a
// computed value and two rules, and twenty views that name them, with every object
// and field open on the Data tab.
func dataPerfEditor(tb testing.TB) *Editor {
	tb.Helper()
	root := tb.TempDir()
	views := filepath.Join(root, "views")
	if err := os.MkdirAll(views, 0o755); err != nil {
		tb.Fatal(err)
	}
	write := func(name, text string) {
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			tb.Fatal(err)
		}
	}
	write(filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.26\n")
	write(filepath.Join(views, "home.go"), "package views\n\n// Home is the home view's model.\ntype Home struct{}\n")
	write(filepath.Join(views, "home"+viewdoc.ViewFileSuffix), `{"version": 1, "windows": [{"id": "main", "width": 400, "height": 300, "root": {"id": "root", "type": "page"}}]}`)
	for _, name := range dataPerfObjects {
		if _, err := viewgen.NewObject(views, name, []viewgen.FieldSpec{{Name: "Name", Type: "string"}, {Name: "Qty", Type: "int"}, {Name: "Price", Type: "float64"}, {Name: "Done", Type: "bool"}, {Name: "Notes", Type: "text"}}); err != nil {
			tb.Fatal(err)
		}
		if _, err := viewgen.UpdateObject(views, name, func(object *dataobject.Object) error {
			object.Rules = []dataobject.Rule{
				{ID: "start", On: []string{"create"}, Conditions: []json.RawMessage{json.RawMessage(`{"type": "equals", "left": "${event.qty}", "right": "0"}`)},
					Actions: []json.RawMessage{json.RawMessage(`{"type": "record.set", "params": {"field": "Qty", "value": "1"}}`)}},
				{ID: "named", On: []string{"update"}, Actions: []json.RawMessage{json.RawMessage(`{"type": "record.refuse", "params": {"field": "name", "message": "No name"}}`)}},
			}
			return viewgen.ApplyComputed(object, "Total", "qty * price", nil)
		}); err != nil {
			tb.Fatal(err)
		}
	}
	for i := range 20 {
		name := "home"
		if i > 0 {
			name = fmt.Sprintf("page%02d", i)
		}
		write(filepath.Join(views, name+viewdoc.ViewFileSuffix), strings.ReplaceAll(dataPerfView, "OBJECT", dataPerfObjects[i%len(dataPerfObjects)]))
	}
	if _, err := viewgen.Sync(views); err != nil {
		tb.Fatal(err)
	}
	view := filepath.Join(views, "home"+viewdoc.ViewFileSuffix)
	doc, err := Load(view)
	if err != nil {
		tb.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		tb.Fatal(err)
	}
	if err := e.SetRecentProjectsFile(filepath.Join(tb.TempDir(), "recent.json")); err != nil {
		tb.Fatal(err)
	}
	e.SetPath(view)
	e.LoadViewManifest(views)
	if err := e.Layout(fluidui.Rect{W: 1440, H: 900}); err != nil {
		tb.Fatal(err)
	}
	objects, err := viewgen.Objects(views)
	if err != nil || len(objects) != len(dataPerfObjects) {
		tb.Fatalf("%d objects (%v)", len(objects), err)
	}
	e.dataObjects = dataObjectsState{folder: e.dataFolder(), open: map[string]bool{}, fields: map[string]bool{}}
	for _, object := range objects {
		e.dataObjects.open[object.File] = true
		for _, field := range object.Fields {
			e.dataObjects.fields[object.File+"/"+field.ID] = true
		}
	}
	return e
}

// BenchmarkDataTabBuild is a build of the Data tab's page, every object and field open.
func BenchmarkDataTabBuild(b *testing.B) {
	e := dataPerfEditor(b)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		y := 0.
		if _, err := e.dataObjectFields("inspector:page", 320, &y); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkRulesTabBuild is a build of the Rules tab's page, for the first object.
func BenchmarkRulesTabBuild(b *testing.B) {
	e := dataPerfEditor(b)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		y := 0.
		if _, err := e.dataRuleFields("inspector:page", 320, &y); err != nil {
			b.Fatal(err)
		}
	}
}

// The benchmark project's Data tab shows where each open field is used: the views name
// them, so the page asks.
func TestTheDataBenchmarkPageShowsWhereFieldsAreUsed(t *testing.T) {
	e := dataPerfEditor(t)
	y := 0.
	defs, err := e.dataObjectFields("inspector:page", 320, &y)
	if err != nil {
		t.Fatal(err)
	}
	used := 0
	for _, w := range defs {
		if strings.HasSuffix(w.ID, ":used") {
			used++
		}
	}
	if used < 3*len(dataPerfObjects) {
		t.Fatalf("the page says where %d names are used", used)
	}
}

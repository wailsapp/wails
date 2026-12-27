package datasource_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource/internal/before"
)

// The form parity suite: a form on a data-source, as wails3 edit import makes of a
// Constructor Database form, on the struct a build generates and on the type a
// development run, Preview and the canvas make from the file. It extends the window
// parity suite's helpers, in parity_test.go.

// formView is a list of notes and a form that adds one, then starts the next.
const formView = `{"version": 1, "requires": ["wails.native-views/1"], "windows": [{"id": "main", "width": 600, "height": 560, "root": {"id": "root", "type": "page", "children": [
	{"id": "data", "type": "data-source", "props": {"object": "note", "name": "notes", "order": "title"}},
	{"id": "list", "type": "list", "props": {"rowKey": "id"}, "style": {"height": "180px"},
	 "bindings": {"rows": {"source": "notes.rows", "mode": "oneWay"}},
	 "children": [{"id": "row", "type": "text", "props": {"text": "{row.title}"}}]},
	{"id": "form", "type": "form", "props": {"reset": true, "summary": true}, "events": {"submit": "notes.save"}, "children": [
		{"id": "form-heading", "type": "heading", "props": {"text": "New note", "level": 3}},
		{"id": "title", "type": "input", "props": {"label": "Title", "required": true}, "bindings": {"value": {"source": "notes.current.title", "mode": "twoWay"}}},
		{"id": "done", "type": "checkbox", "props": {"label": "Done"}, "bindings": {"checked": {"source": "notes.current.done", "mode": "twoWay"}}},
		{"id": "add", "type": "button", "props": {"label": "Add note", "buttonType": "submit"}}
	]}
]}}]}`

// formWays open formView on a database each way a view reaches its data, and give
// what the table holds.
func formWays() map[string]func(*testing.T, *data.DB) (*window, func() []string) {
	return map[string]func(*testing.T, *data.DB) (*window, func() []string){
		"generated struct": func(t *testing.T, db *data.DB) (*window, func() []string) {
			b := view.NewBindings()
			project := datasource.Open(b, "forms", db)
			datasource.Define[before.Note](project, "note", "note")
			project.Connect("notes", "note", datasource.Options{Order: []string{"title"}})
			v, err := view.LoadView(filesWith(formView, beforeObject(t)), "notes.view.json", b)
			must(t, err)
			notes, err := data.OpenTable[before.Note](db, "note")
			must(t, err)
			return show(t, v), titlesOf(t, notes)
		},
		"dev-time type": func(t *testing.T, db *data.DB) (*window, func() []string) {
			b := view.NewBindings()
			datasource.Open(b, "forms", db)
			v, err := view.LoadView(filesWith(formView, beforeObject(t)), "notes.view.json", b)
			must(t, err)
			shape, err := beforeObject(t).StructType()
			must(t, err)
			notes, err := data.OpenType(db, "note", shape)
			must(t, err)
			return show(t, v), titlesOf(t, notes)
		},
	}
}

// A form on a data-source adds a record each time it is submitted: Save stores it,
// and the form then starts a new one through New, so the second submit does not
// change the first record. The list shows each as it is stored, and the form is
// empty for the next. It is the same on the generated struct and the made type.
func TestAFormOnADataSourceAddsRecordsTheSameEveryWay(t *testing.T) {
	for name, open := range formWays() {
		t.Run(name, func(t *testing.T) {
			w, stored := open(t, database(t, filepath.Join(t.TempDir(), "test.db")))
			for _, title := range []string{"Beta", "Alpha"} {
				w.typeInto("title", title)
				w.press("add")
				w.until("the note "+title+" in the list", func() bool { return slices.Contains(w.rows(), title) })
				w.until("an empty form", func() bool { return w.value("title") == "" })
			}
			w.until("both notes", w.showing("Alpha", "Beta"))
			if got := stored(); !slices.Equal(got, []string{"Alpha", "Beta"}) {
				t.Fatalf("the table holds %v", got)
			}
			summary, found := w.host.Lookup(viewdoc.FormSummaryID(viewdoc.WidgetID("form")))
			if !found || !summary.Hidden {
				t.Fatal("the form's summary shows with nothing to say")
			}
		})
	}
}

// A required field the person left empty stops the submit before anything is saved,
// as a Database form's required column did.
func TestAFormOnADataSourceSavesNothingWithARequiredFieldEmpty(t *testing.T) {
	for name, open := range formWays() {
		t.Run(name, func(t *testing.T) {
			w, stored := open(t, database(t, filepath.Join(t.TempDir(), "test.db")))
			w.press("add")
			w.settle()
			if got := stored(); len(got) != 0 {
				t.Fatalf("the table holds %v", got)
			}
			if control, _ := w.host.Lookup(control("title")); control == nil || !control.Invalid {
				t.Fatal("the empty required field is not marked")
			}
		})
	}
}

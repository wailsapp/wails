package constructor

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// formPageView has a form on the notes data-source: it asks for the title, leaves out
// the required owner, and has a control for a field the object does not have.
const formPageView = `{"version": 1, "requires": ["wails.native-views/1"], "windows": [{"id": "main", "width": 900, "height": 700, "root": {"id": "root", "type": "page", "children": [
	{"id": "data", "type": "data-source", "props": {"object": "note", "name": "notes"}},
	{"id": "form", "type": "form", "props": {"reset": true}, "events": {"submit": "notes.save"}, "children": [
		{"id": "title", "type": "input", "props": {"label": "Title"}, "bindings": {"value": {"source": "notes.current.title", "mode": "twoWay"}}},
		{"id": "mood", "type": "input", "props": {"label": "Mood"}, "bindings": {"value": {"source": "notes.current.mood", "mode": "twoWay"}}},
		{"id": "add", "type": "button", "props": {"label": "Add", "buttonType": "submit"}}]},
	{"id": "plain", "type": "form", "events": {"submit": "t.fire"}, "children": [{"id": "plain-name", "type": "input"}]}
]}}]}`

func formPageEditor(t *testing.T, selected string) *Editor {
	t.Helper()
	path := writeBindingsProject(t, formPageView, "")
	object := dataobject.New("note")
	for _, field := range [][2]string{{"Title", "string"}, {"Owner", "string"}, {"Body", "text"}} {
		if _, _, err := object.AddField(field[0], field[1]); err != nil {
			t.Fatal(err)
		}
	}
	object.Fields[2].Required = true
	content, err := dataobject.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(filepath.Dir(path), dataobject.Folder)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "note"+dataobject.Extension), content, 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.Path = path
	e.RecentProjectsFile = filepath.Join(filepath.Dir(path), "recent.json")
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.selectNode(selected)
	e.inspectorDirty = true
	e.Tick()
	return e
}

// A field of a form on a data-source offers the Form page, which says what the form
// saves, the control for each field it asks for, the required field it leaves out,
// the control for a field the record does not have, and what happens after a save.
func TestTheFormPageChecksAFormOnADataSource(t *testing.T) {
	e := formPageEditor(t, "title")
	tabs, _ := inspectorStrip(e)
	if !slices.Contains(tabs, "Form") {
		t.Fatalf("the tabs are %v", tabs)
	}
	editorClick(t, e, "inspector:tab:Form")
	if got := editorInfo(e, "inspector:form:saves").Text; got != "Saves a Note to notes" {
		t.Fatalf("the page says %q", got)
	}
	var rows []string
	for index := 0; ; index++ {
		row, found := e.UI.Lookup("inspector:form:row:" + string(rune('0'+index)))
		if !found {
			break
		}
		rows = append(rows, row.Text)
	}
	want := []string{
		"Title · title",
		"Problem: Owner · required, and the form does not ask for it",
		"Body · not in the form",
		"Problem: mood · edits mood, which Note does not have",
		"After a save it starts a new record.",
	}
	if strings.Join(rows, "\n") != strings.Join(want, "\n") {
		t.Fatalf("the rows are\n%s\nwant\n%s", strings.Join(rows, "\n"), strings.Join(want, "\n"))
	}
}

// A form that saves nothing of a data-source has no Form page.
func TestAFormThatIsNotOnADataSourceHasNoFormPage(t *testing.T) {
	e := formPageEditor(t, "plain-name")
	if tabs, _ := inspectorStrip(e); slices.Contains(tabs, "Form") {
		t.Fatalf("the tabs are %v", tabs)
	}
}

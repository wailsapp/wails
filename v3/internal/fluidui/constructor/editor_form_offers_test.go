package constructor

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The Form page offers what a form does not ask for: a field added since the form was
// made, with the control a scaffold gives it, a reference as a choice of the records
// it can point at, and for a link made since, "Pick many: Courses", a toggle-group of
// the courses a student takes. Each goes before the form's buttons as one step.
func TestTheFormPageAddsAFieldAReferenceAndAChoiceOfMany(t *testing.T) {
	skipSlow(t)
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "student", []viewgen.FieldSpec{{Name: "Name", Type: "string", Required: true}}))
	mustChange(t)(viewgen.NewObject(views, "course", []viewgen.FieldSpec{{Name: "Title", Type: "string", Required: true}}))
	mustChange(t)(viewgen.NewObject(views, "tutor", []viewgen.FieldSpec{{Name: "Name", Type: "string", Required: true}}))
	mustChange(t)(viewgen.Scaffold(views, "student", "", false))
	mustChange(t)(viewgen.NewLink(views, "enrolment", "student", "course"))
	mustChange(t)(viewgen.AddField(views, "student", viewgen.FieldSpec{Name: "Email", Type: "string"}))
	tutor := "tutor"
	mustChange(t)(viewgen.AddField(views, "student", viewgen.FieldSpec{Name: "Tutor", Type: "string"}))
	mustChange(t)(viewgen.UpdateObject(views, "student", func(object *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(object, "tutor", viewgen.FieldSettings{References: &tutor})
	}))

	path := filepath.Join(views, "students"+viewdoc.ViewFileSuffix)
	doc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetRecentProjectsFile(filepath.Join(t.TempDir(), "recent.json")); err != nil {
		t.Fatal(err)
	}
	e.SetPath(path)
	e.LoadViewManifest(views)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.selectNode("field-name")
	e.inspectorDirty = true
	e.Tick()
	editorClick(t, e, "inspector:tab:Form")
	offered := func(id string) string {
		t.Helper()
		w, ok := e.UI.Lookup(id)
		if !ok {
			return ""
		}
		return w.Text
	}
	if got := offered("inspector:form:add:email"); got != "Add Email" {
		t.Fatalf("the Form page offers %q for the email", got)
	}
	if got := offered("inspector:form:picks:enrolment"); got != "Pick many: Courses" {
		t.Fatalf("the Form page offers %q for the courses", got)
	}
	if got := offered("inspector:form:add:name"); got != "" {
		t.Fatalf("the Form page offers the name the form asks for already: %q", got)
	}

	bound := func(id string) (*viewdoc.Node, map[string]struct{ Source string }) {
		t.Helper()
		node := e.Document.Node(id)
		if node == nil {
			t.Fatalf("there is no %s", id)
		}
		var bindings map[string]struct{ Source string }
		_ = json.Unmarshal(node.Extra["bindings"], &bindings)
		return node, bindings
	}
	place := func(id string) int {
		t.Helper()
		form := e.Document.Node("record")
		return slices.IndexFunc(form.Children, func(n *viewdoc.Node) bool { return n.ID == id })
	}
	editorClick(t, e, "inspector:form:picks:enrolment")
	node, bindings := bound("picks-enrolment")
	if node.Type != "toggle-group" || viewdoc.NodeProps(node)["multiple"] != true || bindings["items"].Source != "students.picks.enrolment.options" || bindings["value"].Source != "students.picks.enrolment" {
		t.Fatalf("Pick many added %s binding %+v", node.Type, bindings)
	}
	if place("picks-enrolment") != place("record-actions")-1 || e.Document.Selected != "picks-enrolment" {
		t.Fatalf("the choice of many went to %d, beside the buttons at %d, selected %q", place("picks-enrolment"), place("record-actions"), e.Document.Selected)
	}
	e.selectNode("field-name")
	e.inspectorDirty = true
	e.Tick()
	if got := offered("inspector:form:picks:enrolment"); got != "" {
		t.Fatalf("the Form page still offers the courses it picks: %q", got)
	}
	for index := 0; ; index++ {
		row, found := e.UI.Lookup("inspector:form:row:" + string(rune('0'+index)))
		if !found {
			break
		}
		if strings.Contains(row.Text, "enrolment") {
			t.Fatalf("the Form page says of the choice of many %q", row.Text)
		}
	}

	editorClick(t, e, "inspector:form:add:tutor")
	node, bindings = bound("field-tutor")
	if node.Type != "select" || bindings["items"].Source != "students.options.tutor" || bindings["value"].Source != "students.current.tutor" {
		t.Fatalf("the tutor is chosen with a %s binding %+v", node.Type, bindings)
	}
	e.selectNode("field-name")
	e.inspectorDirty = true
	e.Tick()
	editorClick(t, e, "inspector:form:add:email")
	if node, bindings = bound("field-email"); node.Type != "input" || bindings["value"].Source != "students.current.email" {
		t.Fatalf("the email is typed in a %s binding %+v", node.Type, bindings)
	}
	for _, issue := range viewdoc.ValidateProject(e.Document.Project) {
		t.Errorf("the form does not validate: %v", issue)
	}
	undoStep(t, e)
	if e.Document.Node("field-email") == nil {
		return
	}
	t.Fatal("one undo did not take the email away")
}

// A form's choice of many is known by its link, also when the link is named by its
// object and the field it picks with, as one of two links between the same objects is.
func TestAFormKnowsItsChoicesOfManyByTheirLinks(t *testing.T) {
	view := `{"id": "content", "type": "page", "children": [
	  {"id": "people", "type": "data-source", "props": {"object": "person", "name": "people"}},
	  {"id": "edit", "type": "form", "events": {"submit": "people.save"}, "children": [
	    {"id": "name", "type": "input", "bindings": {"value": {"source": "people.current.name", "mode": "twoWay"}}},
	    {"id": "friends", "type": "toggle-group", "props": {"multiple": true}, "bindings": {
	      "items": {"source": "people.picks.friendship.friend.options", "mode": "oneWay"},
	      "value": {"source": "people.picks.friendship.friend", "mode": "twoWay"}}}
	  ]}
	]}`
	var root viewdoc.Node
	if err := json.Unmarshal([]byte(view), &root); err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{"data/person.data.json": {Data: []byte(`{"version": 1, "name": "Person", "table": "people", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "name", "name": "Name", "type": "string"}]}`)}}
	info := dataFormOf(files, &root, root.Children[1])
	if info == nil || info.picks["friendship.friend"] != "friends" {
		t.Fatalf("the form's choices of many are %+v", info)
	}
	if _, edits := info.controls["friend"]; edits {
		t.Fatal("the choice of many is taken for a control of a field")
	}
}

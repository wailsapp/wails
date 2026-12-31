package viewgen

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A ticket whose fields a form edits each their own way: a count, a rating between
// two bounds, an amount, a date it is due, a stage to choose, and stamps and dates
// the rules fill in.
const scaffoldTicket = `{
  "version": 1, "name": "Ticket", "table": "tickets",
  "fields": [
    {"id": "id", "name": "ID", "type": "int", "key": true},
    {"id": "title", "name": "Title", "type": "string", "required": true, "maxLength": 80},
    {"id": "notes", "name": "Notes", "type": "text", "required": true, "maxLength": 500},
    {"id": "seats", "name": "Seats", "type": "int", "min": 1},
    {"id": "rating", "name": "Rating", "type": "int", "min": 1, "max": 5},
    {"id": "hours", "name": "Hours", "type": "float64"},
    {"id": "due", "name": "Due", "type": "time", "default": "today", "required": true},
    {"id": "stage", "name": "Stage", "type": "string", "choices": ["Open", "Closed"], "default": "Open"},
    {"id": "opened", "name": "Opened", "type": "time", "default": "now"},
    {"id": "changed", "name": "Changed", "type": "time", "onUpdate": "now"},
    {"id": "closed_on", "name": "ClosedOn", "label": "Closed on", "type": "time"},
    {"id": "reopened", "name": "Reopened", "type": "int"}
  ],
  "rules": [
    {"id": "close", "on": ["update"], "conditions": [{"type": "equals", "left": "${event.stage}", "right": "Closed"}],
      "actions": [{"type": "record.set", "params": {"field": "closed_on", "value": "${now}"}}]},
    {"id": "reopen", "on": ["update"], "conditions": [{"type": "equals", "left": "${event.before.stage}", "right": "Closed"}],
      "actions": [{"type": "record.set", "params": {"field": "reopened", "expr": "reopened + 1"}}]}
  ]
}`

// A scaffold's form edits each field with the control made for its type, and leaves
// out the fields that fill themselves: a count is typed as a whole number, a rating
// between two bounds slides along them, a date is picked, a stage is chosen from its
// choices, and the stamps of a record made and changed, the day a rule says it
// closed and the count a rule bumps are not there for a person to type over.
func TestAScaffoldsFormEditsEachFieldAsItsTypeIsEdited(t *testing.T) {
	dir := dataProject(t)
	put(t, filepath.Join(dir, dataobject.Folder, "ticket"+dataobject.Extension), scaffoldTicket)
	if _, err := Scaffold(dir, "ticket", "", false); err != nil {
		t.Fatal(err)
	}
	var project viewdoc.Project
	if err := json.Unmarshal([]byte(readText(t, filepath.Join(dir, "tickets.view.json"))), &project); err != nil {
		t.Fatal(err)
	}
	controls := map[string]*viewdoc.Node{}
	var visit func(*viewdoc.Node)
	visit = func(node *viewdoc.Node) {
		controls[node.ID] = node
		for _, child := range node.Children {
			visit(child)
		}
	}
	visit(project.Windows[0].Root)
	for id, want := range map[string]string{"field-notes": "textarea", "field-title": "input", "field-seats": "input", "field-rating": "slider", "field-hours": "input", "field-due": "date", "field-stage": "select"} {
		node := controls[id]
		if node == nil || node.Type != want {
			t.Errorf("%s is %v, want a %s", id, node, want)
		}
	}
	for _, id := range []string{"field-id", "field-opened", "field-changed", "field-closed_on", "field-reopened"} {
		if controls[id] != nil {
			t.Errorf("the form edits %s, which fills itself", id)
		}
	}
	props := func(id string) viewdoc.Props { return viewdoc.NodeProps(controls[id]) }
	if p := props("field-seats"); p["inputType"] != "number" || p["step"] != "1" || p["min"] != "1" {
		t.Errorf("seats are typed with %v", p)
	}
	if p := props("field-rating"); p["min"] != 1. || p["max"] != 5. || p["step"] != 1. {
		t.Errorf("a rating slides with %v", p)
	}
	if p := props("field-due"); p["mode"] != "date" || p["required"] != true {
		t.Errorf("the due date is picked with %v", p)
	}
	if p := props("field-title"); p["maxlength"] != 80. {
		t.Errorf("the title is typed with %v", p)
	}
	if p := props("field-notes"); p["maxlength"] != 500. || p["required"] != true {
		t.Errorf("the notes are typed with %v", p)
	}
	stage := controls["field-stage"]
	var bindings map[string]struct{ Source string }
	if err := json.Unmarshal(stage.Extra["bindings"], &bindings); err != nil {
		t.Fatal(err)
	}
	if bindings["items"].Source != "tickets.choices.stage" || bindings["value"].Source != "tickets.current.stage" {
		t.Errorf("the stage is chosen with %+v", bindings)
	}
	for _, issue := range viewdoc.ValidateProject(&project) {
		t.Errorf("the scaffold does not validate: %v", issue)
	}
}

// A scaffold's form chooses a reference from the records it can point at, and picks
// many records through each link of its object: an enrolment chooses its student and
// its course, and a student ticks the courses it takes. Every name they bind is one
// the views manifest lists.
func TestAScaffoldsFormChoosesReferencesAndPicksManyThroughLinks(t *testing.T) {
	dir := dataProject(t)
	for _, object := range []struct{ file, field string }{{"student", "Name"}, {"course", "Title"}} {
		if _, err := NewObject(dir, object.file, []FieldSpec{{Name: object.field, Type: "string", Required: true}}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := NewLink(dir, "enrolment", "student", "course"); err != nil {
		t.Fatal(err)
	}
	controls := func(file string) map[string]*viewdoc.Node {
		t.Helper()
		if _, err := Scaffold(dir, file, "", false); err != nil {
			t.Fatal(err)
		}
		var project viewdoc.Project
		if err := json.Unmarshal([]byte(readText(t, filepath.Join(dir, file+"s.view.json"))), &project); err != nil {
			t.Fatal(err)
		}
		for _, issue := range viewdoc.ValidateProject(&project) {
			t.Errorf("the %s scaffold does not validate: %v", file, issue)
		}
		nodes := map[string]*viewdoc.Node{}
		var visit func(*viewdoc.Node)
		visit = func(node *viewdoc.Node) {
			nodes[node.ID] = node
			for _, child := range node.Children {
				visit(child)
			}
		}
		visit(project.Windows[0].Root)
		return nodes
	}
	bound := func(node *viewdoc.Node) map[string]bind {
		t.Helper()
		var bindings map[string]bind
		if node == nil || json.Unmarshal(node.Extra["bindings"], &bindings) != nil {
			t.Fatalf("%v binds nothing", node)
		}
		return bindings
	}
	manifest := readText(t, filepath.Join(dir, "views.manifest.json"))
	listed := func(name string) {
		t.Helper()
		if !strings.Contains(manifest, `"`+name+`"`) {
			t.Errorf("the manifest does not list %s", name)
		}
	}

	enrolment := controls("enrolment")
	for _, side := range []string{"student", "course"} {
		node := enrolment["field-"+side]
		if node == nil || node.Type != "select" {
			t.Fatalf("an enrolment's %s is %v, not a select", side, node)
		}
		bindings := bound(node)
		if bindings["items"] != oneWay("enrolments.options."+side) || bindings["value"] != twoWay("enrolments.current."+side) {
			t.Errorf("an enrolment's %s is chosen with %+v", side, bindings)
		}
		manifest = readText(t, filepath.Join(dir, "views.manifest.json"))
		listed("enrolments.options." + side)
	}

	student := controls("student")
	picks := student["picks-enrolment"]
	if picks == nil || picks.Type != "toggle-group" || viewdoc.NodeProps(picks)["multiple"] != true || viewdoc.NodeProps(picks)["label"] != "Courses" {
		t.Fatalf("a student picks courses with %v", picks)
	}
	if bindings := bound(picks); bindings["items"] != oneWay("students.picks.enrolment.options") || bindings["value"] != twoWay("students.picks.enrolment") {
		t.Errorf("a student picks courses with %+v", bindings)
	}
	manifest = readText(t, filepath.Join(dir, "views.manifest.json"))
	listed("students.picks.enrolment")
	listed("students.picks.enrolment.options")
	if _, found := controls("course")["picks-enrolment"]; !found {
		t.Error("a course does not pick its students through the same link")
	}
}

// A choice of many is labelled with the plural of what it picks, as English writes it:
// Classes, Categories, Courses and Boxes, and Days after a vowel and y.
func TestAChoiceOfManyIsLabelledByThePluralOfWhatItPicks(t *testing.T) {
	for name, want := range map[string]string{"Class": "Classes", "Category": "Categories", "Course": "Courses", "Box": "Boxes", "Day": "Days", "Church": "Churches", "Wish": "Wishes"} {
		var control struct {
			Props struct{ Label string }
		}
		if err := json.Unmarshal(PickManyControl("students", dataobject.Link{Name: "enrolment", Picked: "x"}, &dataobject.Object{Name: name}), &control); err != nil {
			t.Fatal(err)
		}
		if control.Props.Label != want {
			t.Errorf("a choice of many %s is labelled %q, not %q", name, control.Props.Label, want)
		}
	}
}

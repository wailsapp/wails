package constructor

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// openPreviewSchool opens a school in Preview: students who take many courses
// through enrolments, where Music, being full, refuses one.
func openPreviewSchool(t *testing.T) *Editor {
	t.Helper()
	views := t.TempDir()
	files := map[string]string{
		"data/student.data.json": `{"version": 1, "name": "Student", "table": "students", "fields": [
		  {"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "name", "name": "Name", "type": "string"}]}`,
		"data/course.data.json": `{"version": 1, "name": "Course", "table": "courses", "fields": [
		  {"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "title", "name": "Title", "type": "string"}],
		  "seed": true, "samples": [{"id": 1, "title": "Maths"}, {"id": 2, "title": "Art"}, {"id": 3, "title": "Music"}]}`,
		"data/enrolment.data.json": `{"version": 1, "name": "Enrolment", "table": "enrolments", "fields": [
		  {"id": "id", "name": "ID", "type": "int", "key": true},
		  {"id": "student", "name": "Student", "type": "int", "references": "student"},
		  {"id": "course", "name": "Course", "type": "int", "references": "course"}],
		  "rules": [{"id": "full", "on": ["create"], "conditions": [{"type": "equals", "left": "${event.course}", "right": "3"}],
		   "actions": [{"type": "record.refuse", "params": {"message": "Music is full."}}]}]}`,
		"school.view.json": `{"version": 1, "name": "School", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "School", "width": 600, "height": 500,
		  "root": {"id": "content", "type": "page", "props": {"gap": "8px"}, "children": [
		    {"id": "students", "type": "data-source", "props": {"object": "student"}},
		    {"id": "enrol", "type": "form", "events": {"submit": "students.save"}, "children": [
		      {"id": "name", "type": "input", "props": {"label": "Name"}, "bindings": {"value": {"source": "students.current.name", "mode": "twoWay"}}},
		      {"id": "courses", "type": "toggle-group", "props": {"label": "Courses", "multiple": true},
		       "bindings": {"items": {"source": "students.picks.enrolment.options", "mode": "oneWay"}, "value": {"source": "students.picks.enrolment", "mode": "twoWay"}}},
		      {"id": "save", "type": "button", "props": {"label": "Save", "buttonType": "submit"}},
		      {"id": "another", "type": "button", "props": {"label": "New student"}, "events": {"click": "students.new"}}
		    ]}]}}]}`,
		"school.go": "package views\n\ntype School struct{}\n",
	}
	for name, content := range files {
		writeStartFile(t, filepath.Join(views, name), content)
	}
	if _, err := viewgen.Sync(views); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(views, "school"+viewdoc.ViewFileSuffix)
	doc, err := Load(view)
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
	e.SetPath(view)
	e.LoadViewManifest(views)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	pressWidget(t, e, "editor:preview")
	if !e.Preview || !e.previewRun.running() {
		t.Fatalf("Preview does not run the view's data; status %q", e.Status)
	}
	return e
}

// courseOption is the option of the school form's choice of many that shows title.
func courseOption(t *testing.T, e *Editor, title string) *fluidui.Widget {
	t.Helper()
	for i := 0; ; i++ {
		option, ok := e.UI.Lookup(viewdoc.WidgetID("courses") + "::option" + string(rune('0'+i)))
		if !ok {
			t.Fatalf("Preview offers no course %s", title)
		}
		if option.Text == title {
			return option
		}
	}
}

// enrolledIn are the titles of the courses Preview's memory enrols a student in.
func enrolledIn(e *Editor, student any) []string {
	memory := e.previewRun.memory
	var titles []string
	for _, row := range memory.Rows("enrolment") {
		if datalogic.Text(row["student"]) == datalogic.Text(student) {
			titles = append(titles, datalogic.Text(memory.Find("course", row["course"])["title"]))
		}
	}
	slices.Sort(titles)
	return titles
}

// Preview's form picks many through a link as the built app's does: the canvas
// offers the courses, saving keeps an enrolment for each course ticked, the form
// shows what the student it edits picks, and a course that refuses its enrolment
// keeps the student out too.
func TestPreviewPicksManyThroughALink(t *testing.T) {
	e := openPreviewSchool(t)
	previewType(t, e, "name", "Lin")
	courseOption(t, e, "Art").Checked = true
	courseOption(t, e, "Maths").Checked = true
	previewClick(t, e, viewdoc.WidgetID("save"))
	students := e.previewRun.memory.Rows("student")
	if len(students) != 1 {
		t.Fatalf("Preview holds %v; status %q", students, e.Status)
	}
	lin := students[0]["id"]
	if got := enrolledIn(e, lin); !slices.Equal(got, []string{"Art", "Maths"}) {
		t.Fatalf("Lin is enrolled in %v", got)
	}
	// The form edits Lin now, with what Lin picks.
	courseOption(t, e, "Art").Checked = false
	previewClick(t, e, viewdoc.WidgetID("save"))
	if got := enrolledIn(e, lin); !slices.Equal(got, []string{"Maths"}) {
		t.Fatalf("after unticking Art Lin is enrolled in %v", got)
	}
	if !courseOption(t, e, "Maths").Checked || courseOption(t, e, "Art").Checked {
		t.Fatal("the form does not show what Lin picks")
	}
	previewClick(t, e, viewdoc.WidgetID("another"))
	e.Tick()
	if courseOption(t, e, "Maths").Checked {
		t.Fatal("a new student shows Lin's courses")
	}
	previewType(t, e, "name", "Sam")
	courseOption(t, e, "Music").Checked = true
	previewClick(t, e, viewdoc.WidgetID("save"))
	if got := len(e.previewRun.memory.Rows("student")); got != 1 {
		t.Fatalf("a student picking a full course was kept: %d students", got)
	}
	log := e.PreviewLog().Log
	if last := log[len(log)-1]; !strings.Contains(last.Refused, "Music could not be linked: Music is full.") {
		t.Fatalf("log = %+v", log)
	}
}

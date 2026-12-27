package datasource_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// A school whose students take many courses through enrolments. A full course
// refuses a new enrolment, and an enrolment's grade starts as Pass.
const (
	schoolStudent = `{"version": 1, "name": "Student", "table": "students", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "name", "name": "Name", "type": "string"}
	]}`
	schoolCourse = `{"version": 1, "name": "Course", "table": "courses", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "title", "name": "Title", "type": "string"}
	], "seed": true, "samples": [{"id": 1, "title": "Maths"}, {"id": 2, "title": "Art"}, {"id": 3, "title": "Music"}]}`
	schoolEnrolment = `{"version": 1, "name": "Enrolment", "table": "enrolments", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "student", "name": "Student", "type": "int", "references": "student"},
	  {"id": "course", "name": "Course", "type": "int", "references": "course"},
	  {"id": "grade", "name": "Grade", "type": "string", "default": "Pass"}
	], "rules": [
	  {"id": "full", "on": ["create"], "conditions": [{"type": "equals", "left": "${event.course}", "right": "3"}],
	   "actions": [{"type": "record.refuse", "params": {"message": "Music is full."}}]}
	]}`
	schoolView = `{"version": 1, "name": "School", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "School", "width": 600, "height": 560,
	  "root": {"id": "content", "type": "page", "props": {"gap": "8px"}, "children": [
	    {"id": "students", "type": "data-source", "props": {"object": "student"}},
	    {"id": "enrol", "type": "form", "events": {"submit": "students.save"}, "children": [
	      {"id": "name", "type": "input", "props": {"label": "Name"}, "bindings": {"value": {"source": "students.current.name", "mode": "twoWay"}}},
	      {"id": "courses", "type": "toggle-group", "props": {"label": "Courses", "multiple": true},
	       "bindings": {"items": {"source": "students.picks.enrolment.options", "mode": "oneWay"}, "value": {"source": "students.picks.enrolment", "mode": "twoWay"}}},
	      {"id": "save", "type": "button", "props": {"label": "Save", "buttonType": "submit"}},
	      {"id": "another", "type": "button", "props": {"label": "New student"}, "events": {"click": "students.new"}}
	    ]}
	  ]}}]}`
)

// enrolments are the database's enrolments, each student's name, course and grade.
func enrolments(t *testing.T, path string) []string {
	t.Helper()
	pool, err := sql.Open("sqlite", "file:"+path)
	must(t, err)
	defer pool.Close()
	rows, err := pool.Query(`SELECT s.name, c.title, e.grade FROM enrolments e JOIN students s ON s.id = e.student JOIN courses c ON c.id = e.course ORDER BY s.name, c.title`)
	must(t, err)
	defer rows.Close()
	var found []string
	for rows.Next() {
		var name, title, grade string
		must(t, rows.Scan(&name, &title, &grade))
		found = append(found, name+" "+title+" "+grade)
	}
	return found
}

// A form picks many courses for a student through enrolment: saving keeps one
// enrolment for each course picked, made with its defaults, and deletes the
// enrolment of a course no longer picked. A course that refuses the enrolment keeps
// the whole save out, the student included, and says which course it was.
func TestAFormPicksManyThroughALinkInTheApp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "school.db")
	b := view.NewBindings()
	datasource.Open(b, "school", database(t, path))
	files := viewFiles(schoolView, map[string]string{"student": schoolStudent, "course": schoolCourse, "enrolment": schoolEnrolment})
	v, err := view.LoadView(files, "app.view.json", b)
	must(t, err)
	w := show(t, v)
	option := func(i int) string { return viewdoc.WidgetID("courses") + "::option" + string(rune('0'+i)) }
	tick := func(i int) {
		t.Helper()
		w.reveal(option(i))
		must(t, w.app.Press(context.Background(), option(i)))
		w.settle()
	}
	w.until("the courses to pick from", func() bool { _, found := w.host.Lookup(option(2)); return found })
	if second, _ := w.host.Lookup(option(1)); second == nil || second.Text != "Maths" {
		t.Fatalf("the second course to pick is %+v, want Maths, in title order", second)
	}
	w.typeInto("name", "Lin")
	tick(0) // Art
	tick(1) // Maths
	w.press("save")
	w.until("Lin's enrolments", func() bool { return len(enrolments(t, path)) == 2 })
	if got := enrolments(t, path); !slices.Equal(got, []string{"Lin Art Pass", "Lin Maths Pass"}) {
		t.Fatalf("saving Lin enrolled %v", got)
	}
	// The form goes on editing Lin, with Art and Maths picked.
	tick(0)
	w.press("save")
	w.until("Art unpicked", func() bool { return len(enrolments(t, path)) == 1 })
	if got := enrolments(t, path); !slices.Equal(got, []string{"Lin Maths Pass"}) {
		t.Fatalf("unpicking Art left %v", got)
	}
	// A new student who picks the full course is not saved at all.
	w.press("another")
	w.settle()
	w.typeInto("name", "Sam")
	tick(2) // Music
	w.press("save")
	w.until("the refusal", func() bool { return len(w.actionErrors()) > 0 })
	if said := strings.Join(w.actionErrors(), "; "); !strings.Contains(said, "Music could not be linked: Music is full.") {
		t.Fatalf("the refused save says %q", said)
	}
	pool, err := sql.Open("sqlite", "file:"+path)
	must(t, err)
	defer pool.Close()
	var students int
	must(t, pool.QueryRow(`SELECT count(*) FROM students`).Scan(&students))
	if students != 1 || len(enrolments(t, path)) != 1 {
		t.Fatalf("a refused save left %d students and %v", students, enrolments(t, path))
	}
}

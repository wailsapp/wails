package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// schoolViews is a synced views folder of students, courses and the enrolments that
// link them, with a view whose form picks a student's courses by binding a choice of
// many to students.picks.<binding>.
func schoolViews(t *testing.T, binding, enrolment string) string {
	t.Helper()
	root := t.TempDir()
	views := filepath.Join(root, "views")
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(views, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/school\n\ngo 1.25\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	write("data/student.data.json", `{"version": 1, "name": "Student", "table": "students", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "name", "name": "Name", "type": "string"}]}`)
	write("data/course.data.json", `{"version": 1, "name": "Course", "table": "courses", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "title", "name": "Title", "type": "string"}]}`)
	write("data/enrolment.data.json", enrolment)
	write("school.go", "package views\n\ntype School struct{}\n")
	write("school.view.json", `{"version": 1, "name": "School", "windows": [{"id": "main", "name": "School", "width": 400, "height": 300,
	  "root": {"id": "page", "type": "page", "children": [
	    {"id": "students", "type": "data-source", "props": {"object": "student"}},
	    {"id": "courses", "type": "toggle-group", "props": {"label": "Courses", "multiple": true},
	     "bindings": {"items": {"source": "students.picks.`+binding+`.options", "mode": "oneWay"}, "value": {"source": "students.picks.`+binding+`", "mode": "twoWay"}}}]}}]}`)
	if _, err := viewgen.Sync(views); err != nil && !strings.Contains(err.Error(), "references") {
		t.Fatal(err)
	}
	return views
}

const enrolmentFile = `{"version": 1, "name": "Enrolment", "table": "enrolments", "fields": [
  {"id": "id", "name": "ID", "type": "int", "key": true},
  {"id": "student", "name": "Student", "type": "int", "references": "student"},
  {"id": "course", "name": "Course", "type": "int", "references": %q}]}`

// Check passes a choice of many bound to a link's picks, and refuses one bound to an
// object that is not a link, or a link object that references an object not there.
func TestCheckKnowsALinksPicks(t *testing.T) {
	linked := strings.Replace(enrolmentFile, "%q", `"course"`, 1)
	if err := runCheck(os.DirFS(schoolViews(t, "enrolment", linked)), false); err != nil {
		t.Fatalf("a link's picks failed the check: %v", err)
	}
	err := runCheck(os.DirFS(schoolViews(t, "course", linked)), false)
	if err == nil || !strings.Contains(err.Error(), `"students.picks.course.options"`) {
		t.Fatalf("picks through a reference, which is not a link, gave %v", err)
	}
	err = runCheck(os.DirFS(schoolViews(t, "enrolment", strings.Replace(enrolmentFile, "%q", `"class"`, 1))), false)
	if err == nil || !strings.Contains(err.Error(), "field Course references class, and there is no class.data.json") {
		t.Fatalf("a link to an object not there gave %v", err)
	}
}

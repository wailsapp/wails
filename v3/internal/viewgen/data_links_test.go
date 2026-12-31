package viewgen

import (
	"path/filepath"
	"testing"
)

// A data-source of an object that a link object links registers what its record
// picks through the link, and the records it can pick, so that a view binding a
// choice of many to them checks clean and the editor offers them.
func TestSyncWritesTheNamesOfALinksPicks(t *testing.T) {
	dir := dataProject(t)
	put(t, filepath.Join(dir, "data", "student.data.json"), `{"version": 1, "name": "Student", "table": "students", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "name", "name": "Name", "type": "string"}]}`)
	put(t, filepath.Join(dir, "data", "course.data.json"), `{"version": 1, "name": "Course", "table": "courses", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "title", "name": "Title", "type": "string"}]}`)
	put(t, filepath.Join(dir, "data", "enrolment.data.json"), `{"version": 1, "name": "Enrolment", "table": "enrolments", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "student", "name": "Student", "type": "int", "references": "student"},
	  {"id": "course", "name": "Course", "type": "int", "references": "course"}]}`)
	put(t, filepath.Join(dir, "school.view.json"), `{"version": 1, "windows": [{"id": "main", "width": 400, "height": 300, "root": {"id": "root", "type": "page", "children": [
	  {"id": "students", "type": "data-source", "props": {"object": "student"}}]}}]}`)
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
	kinds := map[string]string{}
	for _, property := range manifestOf(t, dir).Properties {
		kinds[property.Name] = property.Type
	}
	if kinds["students.picks.enrolment"] != "string" || kinds["students.picks.enrolment.options"] != "[]string" {
		t.Fatalf("the students' picks are %q and %q", kinds["students.picks.enrolment"], kinds["students.picks.enrolment.options"])
	}
	if _, linked := kinds["students.picks.course"]; linked {
		t.Fatal("a reference is not a link")
	}
}

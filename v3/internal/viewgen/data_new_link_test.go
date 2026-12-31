package viewgen

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A link is made between two objects that are there: a data file with a reference to
// each, keyed as each one's key is, which links them both ways. Neither a missing
// object nor an object and itself makes one.
func TestALinkIsMadeBetweenTwoObjects(t *testing.T) {
	dir := dataProject(t)
	put(t, filepath.Join(dir, "data", "student.data.json"), `{"version": 1, "name": "Student", "table": "students", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "name", "name": "Name", "type": "string"}]}`)
	put(t, filepath.Join(dir, "data", "course.data.json"), `{"version": 1, "name": "Course", "table": "courses", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "title", "name": "Title", "type": "string"}]}`)
	if _, err := NewLink(dir, "", "student", "course"); err != nil {
		t.Fatal(err)
	}
	objects, err := readObjects(dir)
	if err != nil {
		t.Fatal(err)
	}
	link, found := dataobject.LinkNamed(objects, "student", "student-course")
	if !found || link.Via.Type != "int" || link.Pick.Type != "string" || !link.Via.Required || link.Picked != "course" {
		t.Fatalf("student links %+v", dataobject.Links(objects, "student"))
	}
	if back := dataobject.Links(objects, "course"); len(back) != 1 || back[0].Picked != "student" {
		t.Fatalf("course links %+v", back)
	}
	for _, c := range []struct{ file, from, to, want string }{
		{"enrolment", "student", "class", "there is no data/class.data.json to link: the objects are course, student, student-course"},
		{"friendship", "student", "student", "a link joins two objects"},
		{"", "student", "course", "already exists"},
	} {
		if _, err := NewLink(dir, c.file, c.from, c.to); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("linking %s to %s says %v, want %q", c.from, c.to, err, c.want)
		}
	}
}

package datasource_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// New starts a record that picks nothing, even when the record it replaces is a draft
// that was never saved: a student's key is a number, so every draft has the same one
// until it is stored, and what one draft picked must not pass to the next.
func TestANewRecordPicksNothingThatTheDraftBeforeItPicked(t *testing.T) {
	path := filepath.Join(t.TempDir(), "school.db")
	b := view.NewBindings()
	datasource.Open(b, "school", database(t, path))
	files := viewFiles(schoolView, map[string]string{"student": schoolStudent, "course": schoolCourse, "enrolment": schoolEnrolment})
	v, err := view.LoadView(files, "app.view.json", b)
	must(t, err)
	w := show(t, v)
	option := func(i int) string { return viewdoc.WidgetID("courses") + "::option" + string(rune('0'+i)) }
	w.until("the courses to pick from", func() bool { _, found := w.host.Lookup(option(2)); return found })
	// A draft picks Art, and is dropped for a new one.
	w.typeInto("name", "Lin")
	w.reveal(option(0))
	must(t, w.app.Press(context.Background(), option(0)))
	w.settle()
	w.press("another")
	w.settle()
	w.typeInto("name", "Sam")
	w.press("save")
	w.until("Sam saved", func() bool { return studentsNamed(t, path, "Sam") == 1 })
	if got := enrolments(t, path); !slices.Equal(got, nil) {
		t.Fatalf("Sam, who picked nothing, is enrolled as %v", got)
	}
}

// studentsNamed counts the students called name in the database.
func studentsNamed(t *testing.T, path, name string) int {
	t.Helper()
	pool, err := sql.Open("sqlite", "file:"+path)
	must(t, err)
	defer pool.Close()
	var count int
	must(t, pool.QueryRow(`SELECT count(*) FROM students WHERE name = ?`, name).Scan(&count))
	return count
}

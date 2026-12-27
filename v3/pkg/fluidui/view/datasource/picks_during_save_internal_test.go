package datasource

import (
	"slices"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// A school whose students pick courses through enrolments, as links_test.go has it.
var pickingFiles = map[string]string{
	"student": `{"version": 1, "name": "Student", "table": "students", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "name", "name": "Name", "type": "string"}
	]}`,
	"course": `{"version": 1, "name": "Course", "table": "courses", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "title", "name": "Title", "type": "string"}
	], "seed": true, "samples": [{"id": 1, "title": "Maths"}, {"id": 2, "title": "Art"}]}`,
	"enrolment": `{"version": 1, "name": "Enrolment", "table": "enrolments", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "student", "name": "Student", "type": "int", "references": "student"},
	  {"id": "course", "name": "Course", "type": "int", "references": "course"}
	]}`,
}

// pausedStudent is the student struct the build would generate, whose BeforeSave
// waits while a test holds the save in the middle of its transaction.
type pausedStudent struct {
	ID   int    `data:"id,key"`
	Name string `data:"name"`
}

var studentPause *pause

type pause struct{ entered, release chan struct{} }

func (s *pausedStudent) BeforeSave() error {
	if held := studentPause; held != nil {
		close(held.entered)
		<-held.release
	}
	return nil
}

// pickingSource is a students data-source as connecting one makes it, on the
// generated struct, with what it picks through enrolment.
func pickingSource(t *testing.T) (*Project, *Source[pausedStudent]) {
	t.Helper()
	project := Open(view.NewBindings(), "test", scheduleDatabase(t))
	Define[pausedStudent](project, "student", "students")
	files := fstest.MapFS{}
	for file, content := range pickingFiles {
		files["data/"+file+dataobject.Extension] = &fstest.MapFile{Data: []byte(content)}
	}
	if problems := project.Prepare(files, ".", nil, false); len(problems) > 0 {
		t.Fatal(problems)
	}
	project.mu.Lock()
	known := project.objects["student"]
	picking, err := project.linking("student")
	project.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if known.shape != known.compiled {
		t.Fatalf("the student runs on a type made from its file: %v", known.definition.Diff(known.compiled))
	}
	store, err := data.OpenTable[pausedStudent](project.db, "students")
	if err != nil {
		t.Fatal(err)
	}
	source, err := New(store)
	if err != nil {
		t.Fatal(err)
	}
	source.logic, source.records, source.definition, source.name, source.picking = known.logic, &records{p: project}, known.definition, "students", picking
	source.Current.Set(source.draft())
	source.showPicks(source.Current.Get())
	t.Cleanup(source.Current.Watch(source.showPicks))
	return project, source
}

// enrolled are the courses of the stored enrolments, by course key, sorted.
func enrolled(t *testing.T, project *Project) []string {
	t.Helper()
	found, err := (&records{p: project}).All("enrolment")
	if err != nil {
		t.Fatal(err)
	}
	var courses []string
	for _, record := range found {
		courses = append(courses, "course="+datalogic.Text(record["course"]))
	}
	slices.Sort(courses)
	return courses
}

// The form stays open while a save runs, so a person can pick again before it lands.
// The save writes what was picked when it began, and what was picked since stays to
// be saved: the next save writes it, rather than taking it as saved already.
func TestPicksMadeDuringASaveAreSavedByTheNext(t *testing.T) {
	project, source := pickingSource(t)
	picks := source.picking.picks["enrolment"]
	record := source.Current.Get()
	record.Name = "Lin"
	source.Current.Set(record)
	picks.Set("2") // Art

	studentPause = &pause{entered: make(chan struct{}), release: make(chan struct{})}
	t.Cleanup(func() { studentPause = nil })
	saving := make(chan error, 1)
	go func() { saving <- source.Save(record) }()
	select {
	case <-studentPause.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("the save did not reach its write")
	}
	picks.Set("1") // Maths, while the save holds Art
	close(studentPause.release)
	if err := <-saving; err != nil {
		t.Fatal(err)
	}
	studentPause = nil
	if got := enrolled(t, project); !slices.Equal(got, []string{"course=2"}) {
		t.Fatalf("the save that began with Art enrolled %v", got)
	}
	if changed := source.picking.changed(source.picking.held()); !slices.Equal(changed["enrolment"], []string{"1"}) {
		t.Fatalf("after the save, Maths, picked during it, is to be saved as %v", changed)
	}
	if err := source.Save(source.Current.Get()); err != nil {
		t.Fatal(err)
	}
	if got := enrolled(t, project); !slices.Equal(got, []string{"course=1"}) {
		t.Fatalf("the next save enrolled %v, want Maths alone", got)
	}
}

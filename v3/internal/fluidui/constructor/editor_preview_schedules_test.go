package constructor

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Preview runs a data file's schedule on its own clock, as the built app runs it: a
// morning digest of the tasks still to do, at 08:00. Before its time nothing runs; at
// its time it says what it found once, which editor_preview_log reports and Undo
// steps back over; and the next check that day runs nothing again.
func TestPreviewRunsSchedulesOnItsClock(t *testing.T) {
	views := copyFolder(t, filepath.Join("testdata", "preview_tasks", "views"))
	mustChange(t)(viewgen.UpdateObject(views, "task", func(object *dataobject.Object) error {
		return viewgen.ApplySchedule(object, dataobject.Schedule{Name: "Morning digest", At: json.RawMessage(`"08:00"`), Where: "stage = 'To do'", Order: []string{"title"}, Show: "title",
			Actions: []json.RawMessage{json.RawMessage(`{"type": "notification.send", "params": {"title": "To do", "body": "${event.counted}: ${event.list}"}}`)}})
	}))
	if _, err := viewgen.Sync(views); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(views, "tasks"+viewdoc.ViewFileSuffix)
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
	clock := time.Date(2026, time.March, 16, 7, 59, 0, 0, time.Local)
	pressWidget(t, e, "editor:preview")
	if !e.previewRun.running() {
		t.Fatalf("Preview does not run the view's data; status %q", e.Status)
	}
	e.previewRun.schedules.now = func() time.Time { return clock }
	e.previewRun.schedules.checked = time.Time{}
	e.Tick()
	digests := func() []string {
		var said []string
		for _, entry := range e.PreviewLog().Log {
			if strings.HasPrefix(entry.Said, "Ran schedule") {
				said = append(said, entry.Said+" | "+strings.Join(entry.Notices, "; "))
			}
		}
		return said
	}
	if got := digests(); len(got) != 0 {
		t.Fatalf("before 08:00 Preview ran %q", got)
	}
	clock = clock.Add(time.Minute)
	e.previewRun.schedules.checked = time.Time{}
	e.Tick()
	want := []string{"Ran schedule Morning digest for 2026-03-16 08:00 | To do: 2 tasks: Book the venue, Send invites"}
	if got := digests(); !slices.Equal(got, want) {
		t.Fatalf("at 08:00 Preview ran %q, want %q", got, want)
	}
	if !e.previewCanUndo() {
		t.Error("the schedule's run is not a step of Undo")
	}
	clock = clock.Add(time.Hour)
	e.previewRun.schedules.checked = time.Time{}
	e.Tick()
	if got := digests(); len(got) != 1 {
		t.Errorf("a check later that day ran %q", got)
	}
}

// TestEachScheduleRunIsItsOwnStepOfUndo: two schedules that run at one check are two
// steps of Undo, each taking back only its own records; and while Preview has
// schedules, the editor wakes within a second to check them, idle or not.
func TestEachScheduleRunIsItsOwnStepOfUndo(t *testing.T) {
	views := copyFolder(t, filepath.Join("testdata", "preview_tasks", "views"))
	for _, note := range []string{"morning", "standup"} {
		mustChange(t)(viewgen.UpdateObject(views, "task", func(object *dataobject.Object) error {
			return viewgen.ApplySchedule(object, dataobject.Schedule{Name: note, At: json.RawMessage(`"08:00"`),
				Actions: []json.RawMessage{json.RawMessage(`{"type": "record.create", "params": {"object": "history", "values": {"note": "` + note + `"}}}`)}})
		}))
	}
	if _, err := viewgen.Sync(views); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(views, "tasks"+viewdoc.ViewFileSuffix)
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
	if !e.previewRun.running() {
		t.Fatalf("Preview does not run the view's data; status %q", e.Status)
	}
	e.previewRun.schedules.now = func() time.Time { return time.Date(2026, time.March, 16, 8, 0, 0, 0, time.Local) }
	e.previewRun.schedules.checked = time.Time{}
	e.Tick()
	notes := func() []string {
		var said []string
		for _, row := range e.previewRun.memory.Rows("history") {
			said = append(said, datalogic.Text(row["note"]))
		}
		return said
	}
	if got := notes(); !slices.Equal(got, []string{"morning", "standup"}) {
		t.Fatalf("at 08:00 the schedules made %q", got)
	}
	if wait := e.NextTick(); wait < 0 || wait > time.Second {
		t.Errorf("with schedules in Preview the editor waits %v to check them", wait)
	}
	if !e.previewUndo() {
		t.Fatal("the schedules' runs are not steps of Undo")
	}
	if got := notes(); !slices.Equal(got, []string{"morning"}) {
		t.Errorf("one Undo left %q, not the first schedule's record", got)
	}
	if !e.previewUndo() {
		t.Fatal("the first schedule's run is not its own step of Undo")
	}
	if got := notes(); len(got) != 0 {
		t.Errorf("two Undos left %q", got)
	}
}

// Preview's schedules run on Preview's clock, so standing it at another day with
// editor_preview_clock runs that day's: a stand-up at 08:00 runs for the 15th of
// January once the clock stands at 09:30 that day.
func TestPreviewsSchedulesFollowTheClockAnAgentSets(t *testing.T) {
	e, _ := openPreviewTasks(t, func(views string) {
		mustChange(t)(viewgen.UpdateObject(views, "task", func(object *dataobject.Object) error {
			return viewgen.ApplySchedule(object, dataobject.Schedule{Name: "Stand-up", At: json.RawMessage(`"08:00"`),
				Actions: []json.RawMessage{json.RawMessage(`{"type": "notification.send", "params": {"title": "Stand-up", "body": "Time for the stand-up"}}`)}})
		}))
	})
	if _, err := invokeCommand(t, e, toolPreviewClock, `{"now": "2027-01-15 09:30"}`); err != nil {
		t.Fatal(err)
	}
	e.previewRun.schedules.checked = time.Time{}
	e.Tick()
	var ran []string
	for _, entry := range e.PreviewLog().Log {
		if strings.HasPrefix(entry.Said, "Ran schedule") {
			ran = append(ran, entry.Said)
		}
	}
	if !slices.Contains(ran, "Ran schedule Stand-up for 2027-01-15 08:00") {
		t.Fatalf("with Preview's clock at 2027-01-15 09:30 the schedules ran %q", ran)
	}
}

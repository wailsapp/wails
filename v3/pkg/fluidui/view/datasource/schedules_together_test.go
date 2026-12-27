package datasource

import (
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// uniqueReminder is a reminder that there is one of a day.
const uniqueReminder = `{"version": 1, "name": "Reminder", "table": "reminder", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "task", "name": "Task", "type": "string"},
	{"id": "on", "name": "On", "type": "string", "unique": true}
]}`

// TestAScheduleThatCannotCreateEveryRecordCreatesNone: a run of a schedule lands in
// the database whole or not at all. One that creates two records, the second of which
// takes a value the first has, stores neither; so does one that runs for each of two
// records and is refused for the second.
func TestAScheduleThatCannotCreateEveryRecordCreatesNone(t *testing.T) {
	twice := `{"version": 1, "name": "Task", "table": "task", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "title", "name": "Title", "type": "string"}
], "schedules": [{"id": "remind", "at": "08:00", "actions": [
	{"type": "record.create", "params": {"object": "reminder", "values": {"task": "first", "on": "${event.date}"}}},
	{"type": "record.create", "params": {"object": "reminder", "values": {"task": "second", "on": "${event.date}"}}}
]}]}`
	for name, task := range map[string]string{"two creates": twice, "each record": scheduledTask} {
		t.Run(name, func(t *testing.T) {
			db := scheduleDatabase(t)
			clock := &testClock{now: time.Date(2026, time.March, 16, 9, 0, 0, 0, time.Local)}
			project := Open(view.NewBindings(), "test", db, ScheduleClock{Now: clock.Now, Every: time.Hour})
			project.schedules.store = &ranFile{path: filepath.Join(t.TempDir(), ScheduleFile)}
			t.Cleanup(project.StopSchedules)
			files := fstest.MapFS{
				"data/task.data.json":     {Data: []byte(task)},
				"data/reminder.data.json": {Data: []byte(uniqueReminder)},
			}
			sources := []view.DataSource{{Node: "list", Name: "tasks", Object: "task"}}
			if problems := project.Prepare(files, ".", sources, false); len(problems) > 0 {
				t.Fatal(problems)
			}
			if got := reminders(t, project); len(got) != 0 {
				t.Fatalf("a run whose second record was refused stored %q", got)
			}
			// The slot is kept as run, so the refused run is not tried again.
			if ran, err := project.schedules.store.Ran(); err != nil || len(ran) != 1 {
				t.Errorf("what ran is %v (%v)", ran, err)
			}
		})
	}
}

package datasource

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

const scheduledTask = `{"version": 1, "name": "Task", "table": "task", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "title", "name": "Title", "type": "string"},
	{"id": "due", "name": "Due", "type": "string"}
], "schedules": [{"id": "chase", "name": "Chase what is due", "at": "08:00",
	"where": "due = now.date", "order": ["title"], "each": true,
	"actions": [{"type": "record.create", "params": {"object": "reminder", "values": {"task": "${event.title}", "on": "${event.date}"}}}]}],
"samples": [
	{"id": 1, "title": "Water the plants", "due": "2026-03-16"},
	{"id": 2, "title": "Pay the rent", "due": "2026-03-16"},
	{"id": 3, "title": "Book the venue", "due": "2026-03-17"}
], "seed": true}`

const scheduledReminder = `{"version": 1, "name": "Reminder", "table": "reminder", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "task", "name": "Task", "type": "string"},
	{"id": "on", "name": "On", "type": "string"}
]}`

func scheduleDatabase(t *testing.T) *data.DB {
	t.Helper()
	db, err := data.OpenFile(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// testClock is a clock a test moves.
type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *testClock) set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
}

func reminders(t *testing.T, project *Project) []string {
	t.Helper()
	found, err := (&records{p: project}).All("reminder")
	if err != nil {
		t.Fatal(err)
	}
	var said []string
	for _, row := range found {
		said = append(said, fmt.Sprint(row["task"], " ", row["on"]))
	}
	return said
}

// scheduledProject is a project on db whose schedules run on clock, keeping what
// ran in ran.
func scheduledProject(t *testing.T, db *data.DB, clock *testClock, ran string) *Project {
	t.Helper()
	project := Open(view.NewBindings(), "test", db, ScheduleClock{Now: clock.Now, Every: time.Hour})
	project.schedules.store = &ranFile{path: ran}
	t.Cleanup(project.StopSchedules)
	files := fstest.MapFS{
		"data/task.data.json":     {Data: []byte(scheduledTask)},
		"data/reminder.data.json": {Data: []byte(scheduledReminder)},
	}
	// The data-source seeds the tasks' table with its samples.
	sources := []view.DataSource{{Node: "list", Name: "tasks", Object: "task"}}
	if problems := project.Prepare(files, ".", sources, false); len(problems) > 0 {
		t.Fatal(problems)
	}
	return project
}

// TestAProjectRunsItsSchedules: as the view loads, the project checks its schedules
// at once, before it starts checking them every second, so a launch after a
// schedule's time runs it; it creates a record for each task due that day in the
// database; a check later that day, or a restart, runs nothing again; and the next
// day's check runs the next day's.
func TestAProjectRunsItsSchedules(t *testing.T) {
	db := scheduleDatabase(t)
	ran := filepath.Join(t.TempDir(), "app", ScheduleFile)
	clock := &testClock{now: time.Date(2026, time.March, 16, 9, 0, 0, 0, time.Local)}
	project := scheduledProject(t, db, clock, ran)
	if got := reminders(t, project); !slices.Equal(got, []string{"Pay the rent 2026-03-16", "Water the plants 2026-03-16"}) {
		t.Fatalf("the first check made %q", got)
	}
	project.CheckSchedules()
	project.StopSchedules()
	restarted := scheduledProject(t, db, clock, ran)
	if got := reminders(t, restarted); len(got) != 2 {
		t.Fatalf("a check later that day, and a restart, made %q", got)
	}
	if content, err := os.ReadFile(ran); err != nil || !strings.Contains(string(content), `"task/chase/08:00": "2026-03-16"`) {
		t.Errorf("what ran is kept as %s (%v)", content, err)
	}
	again := scheduledProject(t, db, clock, ran)
	clock.set(time.Date(2026, time.March, 17, 7, 59, 0, 0, time.Local))
	again.CheckSchedules()
	if got := len(reminders(t, again)); got != 2 {
		t.Errorf("before its time the next day it made %d", got-2)
	}
	if next := again.NextSchedule(); !next.Equal(time.Date(2026, time.March, 17, 8, 0, 0, 0, time.Local)) {
		t.Errorf("it runs next at %s", next)
	}
	clock.set(time.Date(2026, time.March, 17, 8, 0, 0, 0, time.Local))
	again.CheckSchedules()
	if got := reminders(t, again); !slices.Equal(got[2:], []string{"Book the venue 2026-03-17"}) {
		t.Errorf("the next day it made %q", got)
	}
}

// TestAProjectWithNoSchedulesStartsNothing: a project with no schedule has nothing
// to check.
func TestAProjectWithNoSchedulesStartsNothing(t *testing.T) {
	db := scheduleDatabase(t)
	project := Open(view.NewBindings(), "test", db)
	files := fstest.MapFS{"data/reminder.data.json": {Data: []byte(scheduledReminder)}}
	if problems := project.Prepare(files, ".", nil, false); len(problems) > 0 {
		t.Fatal(problems)
	}
	if project.schedules.runner != nil || project.schedules.stop != nil {
		t.Errorf("a project with no schedules runs %v, checking each second: %v", project.schedules.runner, project.schedules.stop != nil)
	}
	if fmt.Sprint(project.NextSchedule()) != fmt.Sprint(time.Time{}) {
		t.Errorf("it runs next at %s", project.NextSchedule())
	}
}

// TestABadScheduleIsReported: a schedule that cannot run is said as the view loads,
// by its key.
func TestABadScheduleIsReported(t *testing.T) {
	db := scheduleDatabase(t)
	project := Open(view.NewBindings(), "test", db)
	files := fstest.MapFS{
		"data/task.data.json":     {Data: []byte(strings.Replace(scheduledTask, `"at": "08:00"`, `"at": "8am"`, 1))},
		"data/reminder.data.json": {Data: []byte(scheduledReminder)},
	}
	problems := fmt.Sprint(project.Prepare(files, ".", nil, false))
	if !strings.Contains(problems, `schedule chase, at: "8am" is not a 24-hour time of day; use "08:00"`) {
		t.Errorf("the view was told %s", problems)
	}
}

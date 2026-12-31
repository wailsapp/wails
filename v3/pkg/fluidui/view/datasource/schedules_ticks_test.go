package datasource

import (
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// tick hands the project's check loop one tick, and fails the test if the loop does
// not take it.
func tick(t *testing.T, ticks chan time.Time, at time.Time) {
	t.Helper()
	select {
	case ticks <- at:
	case <-time.After(10 * time.Second):
		t.Fatal("the project's schedules took no tick")
	}
}

// TestTheProjectChecksItsSchedulesOnEachTick: after the check as the view loads, the
// project checks its schedules on each tick of its clock, so a slot that falls due
// while the application is open runs on the next tick, and once.
func TestTheProjectChecksItsSchedulesOnEachTick(t *testing.T) {
	db := scheduleDatabase(t)
	clock := &testClock{now: time.Date(2026, time.March, 16, 7, 0, 0, 0, time.Local)}
	ticks := make(chan time.Time)
	project := Open(view.NewBindings(), "test", db, ScheduleClock{Now: clock.Now, Ticks: ticks})
	project.schedules.store = &ranFile{path: filepath.Join(t.TempDir(), ScheduleFile)}
	t.Cleanup(project.StopSchedules)
	files := fstest.MapFS{
		"data/task.data.json":     {Data: []byte(scheduledTask)},
		"data/reminder.data.json": {Data: []byte(scheduledReminder)},
	}
	sources := []view.DataSource{{Node: "list", Name: "tasks", Object: "task"}}
	if problems := project.Prepare(files, ".", sources, false); len(problems) > 0 {
		t.Fatal(problems)
	}
	if got := reminders(t, project); len(got) != 0 {
		t.Fatalf("before 08:00 the view's load made %q", got)
	}
	clock.set(time.Date(2026, time.March, 16, 8, 0, 0, 0, time.Local))
	tick(t, ticks, clock.Now())
	// The loop takes a tick only once it has finished the check before it.
	tick(t, ticks, clock.Now())
	tick(t, ticks, clock.Now())
	if got := reminders(t, project); !slices.Equal(got, []string{"Pay the rent 2026-03-16", "Water the plants 2026-03-16"}) {
		t.Fatalf("the ticks after 08:00 made %q", got)
	}
}

// racingRan keeps what ran in memory. Once armed, the first check to read what ran
// holds on, with what it read, until a second check reads it too or two seconds
// pass: the moment two checks could both find a slot due.
type racingRan struct {
	datalogic.MemoryRan
	mu      sync.Mutex
	armed   bool
	reads   int
	entered chan struct{}
	second  chan struct{}
}

func (r *racingRan) Ran() (map[string]string, error) {
	ran, err := r.MemoryRan.Ran()
	r.mu.Lock()
	if !r.armed {
		r.mu.Unlock()
		return ran, err
	}
	r.reads++
	reads := r.reads
	r.mu.Unlock()
	switch reads {
	case 1:
		close(r.entered)
		select {
		case <-r.second:
		case <-time.After(2 * time.Second):
		}
	case 2:
		close(r.second)
	}
	return ran, err
}

// TestChecksAcrossAReloadRunASlotOnce: a reload of the views makes a new runner of
// the schedules, and checks it, while a check of the last may still be running. The
// two never both find a slot due: the reload's check waits for the other, and finds
// the slot ran.
func TestChecksAcrossAReloadRunASlotOnce(t *testing.T) {
	db := scheduleDatabase(t)
	clock := &testClock{now: time.Date(2026, time.March, 16, 7, 0, 0, 0, time.Local)}
	ran := &racingRan{entered: make(chan struct{}), second: make(chan struct{})}
	project := Open(view.NewBindings(), "test", db, ScheduleClock{Now: clock.Now, Ticks: make(chan time.Time)})
	project.schedules.store = ran
	t.Cleanup(project.StopSchedules)
	task := `{"version": 1, "name": "Task", "table": "task", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "title", "name": "Title", "type": "string"}
], "schedules": [{"id": "remind", "at": "08:00", "actions": [
	{"type": "record.create", "params": {"object": "reminder", "values": {"task": "daily", "on": "${event.date}"}}}
]}]}`
	files := fstest.MapFS{
		"data/task.data.json":     {Data: []byte(task)},
		"data/reminder.data.json": {Data: []byte(scheduledReminder)},
	}
	if problems := project.Prepare(files, ".", nil, false); len(problems) > 0 {
		t.Fatal(problems)
	}
	clock.set(time.Date(2026, time.March, 16, 8, 0, 0, 0, time.Local))
	ran.mu.Lock()
	ran.armed = true
	ran.mu.Unlock()
	var first sync.WaitGroup
	first.Go(project.CheckSchedules)
	<-ran.entered
	// The reload, while the first check holds what it read.
	if problems := project.Prepare(files, ".", nil, false); len(problems) > 0 {
		t.Fatal(problems)
	}
	first.Wait()
	if got := reminders(t, project); len(got) != 1 {
		t.Fatalf("a check and a reload's check made %q, not one reminder", got)
	}
}

// TestADataFileAReloadTakesAwayRunsNoMoreSchedules: a data file taken away while the
// application runs, as in development, takes its schedules with it at the reload.
func TestADataFileAReloadTakesAwayRunsNoMoreSchedules(t *testing.T) {
	db := scheduleDatabase(t)
	clock := &testClock{now: time.Date(2026, time.March, 16, 7, 0, 0, 0, time.Local)}
	project := Open(view.NewBindings(), "test", db, ScheduleClock{Now: clock.Now, Ticks: make(chan time.Time)})
	project.schedules.store = &datalogic.MemoryRan{}
	t.Cleanup(project.StopSchedules)
	files := fstest.MapFS{
		"data/task.data.json":     {Data: []byte(scheduledTask)},
		"data/reminder.data.json": {Data: []byte(scheduledReminder)},
	}
	sources := []view.DataSource{{Node: "list", Name: "tasks", Object: "task"}}
	if problems := project.Prepare(files, ".", sources, false); len(problems) > 0 {
		t.Fatal(problems)
	}
	delete(files, "data/task.data.json")
	project.Prepare(files, ".", nil, false)
	clock.set(time.Date(2026, time.March, 16, 8, 0, 0, 0, time.Local))
	project.CheckSchedules()
	if got := reminders(t, project); len(got) != 0 {
		t.Errorf("after task.data.json was taken away its schedule made %q", got)
	}
}

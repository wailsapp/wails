package datasource

import (
	"errors"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// unkept is what ran kept in a file, which cannot keep anything while broken is set, as
// when the file it renames into place cannot be renamed.
type unkept struct {
	mu     sync.Mutex
	file   *ranFile
	broken bool
}

func (u *unkept) Ran() (map[string]string, error) { return u.file.Ran() }

func (u *unkept) Record(key, day string) error {
	u.mu.Lock()
	broken := u.broken
	u.mu.Unlock()
	if broken {
		return errors.New("rename: the file could not be put in place")
	}
	return u.file.Record(key, day)
}

func (u *unkept) mend() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.broken = false
}

// keptProject is a project on db whose schedules run on clock and keep what ran in
// store.
func keptProject(t *testing.T, db *data.DB, clock *testClock, store datalogic.ScheduleStore) *Project {
	t.Helper()
	project := Open(view.NewBindings(), "test", db, ScheduleClock{Now: clock.Now, Every: time.Hour})
	project.schedules.store = store
	t.Cleanup(project.StopSchedules)
	files := fstest.MapFS{
		"data/task.data.json":     {Data: []byte(scheduledTask)},
		"data/reminder.data.json": {Data: []byte(scheduledReminder)},
	}
	if problems := project.Prepare(files, ".", []view.DataSource{{Node: "list", Name: "tasks", Object: "task"}}, false); len(problems) > 0 {
		t.Fatal(problems)
	}
	return project
}

// A schedule's slot is kept as run before its records are written, so it never runs
// twice: while what ran cannot be kept, the slot does not run at all, and once it can
// be, the slot runs once, and neither another check nor a restart runs it again.
func TestAScheduleThatCannotKeepThatItRanDoesNotRun(t *testing.T) {
	db := scheduleDatabase(t)
	clock := &testClock{now: time.Date(2026, time.March, 16, 9, 0, 0, 0, time.Local)}
	ran := filepath.Join(t.TempDir(), "app", ScheduleFile)
	store := &unkept{file: &ranFile{path: ran}, broken: true}
	project := keptProject(t, db, clock, store)
	project.CheckSchedules()
	if got := reminders(t, project); len(got) != 0 {
		t.Fatalf("a slot that could not be kept as run made %q", got)
	}
	store.mend()
	project.CheckSchedules()
	project.CheckSchedules()
	want := []string{"Pay the rent 2026-03-16", "Water the plants 2026-03-16"}
	if got := reminders(t, project); !slices.Equal(got, want) {
		t.Fatalf("once it could be kept the slot made %q", got)
	}
	project.StopSchedules()
	restarted := keptProject(t, db, clock, &ranFile{path: ran})
	if got := reminders(t, restarted); !slices.Equal(got, want) {
		t.Fatalf("a restart made %q", got)
	}
}

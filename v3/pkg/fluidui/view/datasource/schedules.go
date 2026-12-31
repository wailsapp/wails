package datasource

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// A data file's schedules run while the application is open, in internal/datalogic,
// as they do in Constructor's Preview: once the view has loaded they are checked at
// once, so a launch after a schedule's time runs it, and then every second. What
// they tell shows as a toast, what they log goes to the log, and the records they
// create go to the project's database, where every data-source of the object sees
// them. What ran is kept in schedules.json beside the database, so a restart does not
// run a slot again.

// ScheduleClock, among the models given to Register, is the clock a project's
// schedules run on: Now is the time, and Every how often they are checked, a second
// when it is zero. Ticks, when set, are when they are checked instead of Every, each
// value one check. An application leaves it out, for the time of day; a test gives
// one that is fixed, and moves it on.
type ScheduleClock struct {
	Now   func() time.Time
	Every time.Duration
	Ticks <-chan time.Time
}

// ScheduleFile is what a project keeps what its schedules ran in, beside the
// database data.OpenApp opens.
const ScheduleFile = "schedules.json"

type scheduling struct {
	clock ScheduleClock
	// ownDatabase is that the project opens data.OpenApp, beside which what ran is
	// kept. A database given to Register keeps it in memory, unless store is set.
	ownDatabase bool
	store       datalogic.ScheduleStore
	runner      *datalogic.Schedules
	// read are the data files the last Prepare read, whose schedules run.
	read map[string]bool
	stop chan struct{}
	// checking lets one check run at a time, across the runners each Prepare makes,
	// so that two cannot both find a slot due before either keeps that it ran.
	checking sync.Mutex
}

// startSchedules runs the data files' schedules as Prepare left them: it checks them
// at once, and the first time starts checking them every second.
func (p *Project) startSchedules() {
	p.mu.Lock()
	var logics []*datalogic.Logic
	for _, file := range sortedKeys(p.objects) {
		// An object whose file the last Prepare did not read, one a reload took away,
		// has no schedules to run, whatever it ran before.
		if logic := p.objects[file].logic; logic != nil && p.schedules.read[file] {
			logics = append(logics, logic)
		}
	}
	runner := datalogic.NewSchedules(logics, &records{p: p}, p.scheduleStore())
	s := &p.schedules
	if !runner.Any() && s.runner == nil {
		p.mu.Unlock()
		return
	}
	s.runner = runner
	first := s.stop == nil
	if first {
		s.stop = make(chan struct{})
	}
	stop, every, ticks := s.stop, s.clock.Every, s.clock.Ticks
	p.mu.Unlock()
	p.CheckSchedules()
	if !first {
		return
	}
	if every <= 0 {
		every = time.Second
	}
	go func() {
		if ticks == nil {
			ticker := time.NewTicker(every)
			defer ticker.Stop()
			ticks = ticker.C
		}
		for {
			select {
			case <-stop:
				return
			case _, open := <-ticks:
				if !open {
					return // the clock has stopped
				}
				p.CheckSchedules()
			}
		}
	}()
}

// scheduleStore is where what ran is kept. It holds p.mu.
func (p *Project) scheduleStore() datalogic.ScheduleStore {
	s := &p.schedules
	if s.store != nil {
		return s.store
	}
	s.store = &datalogic.MemoryRan{}
	if s.ownDatabase {
		if folder, err := os.UserConfigDir(); err == nil {
			s.store = &ranFile{path: filepath.Join(folder, p.app, ScheduleFile)}
		}
	}
	return s.store
}

// CheckSchedules runs each of the data files' schedules that is due now, once, and
// shows and logs what they say. A project checks them every second itself; a test
// calls it to check them on its own clock.
func (p *Project) CheckSchedules() {
	p.schedules.checking.Lock()
	defer p.schedules.checking.Unlock()
	p.mu.Lock()
	runner, now := p.schedules.runner, p.schedules.clock.Now
	p.mu.Unlock()
	if runner == nil {
		return
	}
	if now == nil {
		now = datalogic.Now
	}
	for _, run := range runner.Run(now()) {
		for _, notice := range run.Effects.Notices {
			p.bindings.Toast(view.Toast{Title: notice.Title, Description: notice.Body})
		}
		for _, line := range run.Effects.Logs {
			log.Printf("%s: %s", line.Rule, line.Message)
		}
		for _, problem := range run.Effects.Problems {
			log.Printf("data: %v", problem)
		}
	}
}

// NextSchedule is when the next of the data files' schedules runs, or the zero time
// when there are none.
func (p *Project) NextSchedule() time.Time {
	p.mu.Lock()
	runner, now := p.schedules.runner, p.schedules.clock.Now
	p.mu.Unlock()
	if runner == nil {
		return time.Time{}
	}
	if now == nil {
		now = datalogic.Now
	}
	return runner.Next(now())
}

// StopSchedules stops checking the schedules.
func (p *Project) StopSchedules() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.schedules.stop != nil {
		close(p.schedules.stop)
	}
	p.schedules.runner, p.schedules.stop = nil, nil
}

// All are an object's records, by field ID, for a schedule to look through, on the
// store rules create them in.
func (r *records) All(file string) ([]map[string]any, error) {
	store, err := r.open(file)
	if err != nil {
		return nil, err
	}
	return store.list(nil)
}

// listIn reads every record of a store, by field ID.
func listIn[T any](store *data.Store[T]) ([]map[string]any, error) {
	found, err := store.List()
	if err != nil {
		return nil, err
	}
	all := make([]map[string]any, len(found))
	for i, record := range found {
		all[i] = datalogic.Values(record)
	}
	return all, nil
}

// ranFile keeps what ran in a JSON file: each slot's key, and the day it last ran
// for.
type ranFile struct {
	mu   sync.Mutex
	path string
}

func (f *ranFile) Ran() (map[string]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.read()
}

func (f *ranFile) read() (map[string]string, error) {
	ran := map[string]string{}
	content, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return ran, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(content, &ran); err != nil {
		return nil, fmt.Errorf("%s: %w", f.path, err)
	}
	return ran, nil
}

func (f *ranFile) Record(key, day string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	ran, err := f.read()
	if err != nil {
		return err
	}
	ran = maps.Clone(ran)
	ran[key] = day
	content, err := json.MarshalIndent(ran, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return err
	}
	temporary := f.path + ".new"
	if err := os.WriteFile(temporary, append(content, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, f.path)
}

package constructor

import (
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
)

// Preview runs the data files' schedules as the built app does, on the records it
// holds and on Preview's clock, which an agent stands at another time with
// editor_preview_clock (a test may give the schedules a clock of their own). It checks
// them as Preview starts, so a schedule whose time has come today runs, and then each
// second while it is idle. What a schedule does is one step of Undo, and
// editor_preview_log says it, as a write's rules are.

// previewScheduleEvery is how often Preview checks the schedules.
const previewScheduleEvery = time.Second

type previewSchedules struct {
	runner *datalogic.Schedules
	// now is a test's clock for the schedules, Preview's when nil, and checked when
	// the schedules were last checked.
	now     func() time.Time
	checked time.Time
}

// tickPreviewSchedules runs the schedules that are due, once a second.
func (e *Editor) tickPreviewSchedules(now time.Time) bool {
	s := e.previewRun
	if !e.Preview || !s.running() {
		return false
	}
	scheduled := &s.schedules
	if scheduled.runner == nil {
		var logics []*datalogic.Logic
		for _, name := range s.memory.Objects() {
			if logic, err := s.memory.Logic(name); err == nil {
				logics = append(logics, logic)
			}
		}
		scheduled.runner = datalogic.NewSchedules(logics, s.memory, &datalogic.MemoryRan{})
	}
	if !scheduled.runner.Any() || !scheduled.checked.IsZero() && now.Sub(scheduled.checked) < previewScheduleEvery {
		return false
	}
	scheduled.checked = now
	clock := scheduled.now
	if clock == nil {
		clock = s.now
	}
	// Each run is its own step of Undo: what memory held before it, and after.
	before, any := s.memory.Snapshot(), false
	scheduled.runner.RunEach(clock(), func(run datalogic.ScheduleRun) {
		said := "Ran schedule " + run.Schedule + " for " + run.Date + " " + run.Slot.At
		if run.Found == 0 && len(run.Effects.Ran) == 0 && len(run.Effects.Problems) == 0 {
			said += ", which found nothing to do"
		}
		e.previewLanded(said, before, datalogic.Outcome{Effects: run.Effects})
		before, any = s.memory.Snapshot(), true
	})
	return any
}

// previewScheduleWait is how long the editor may wait before Preview checks its
// schedules again, or -1 when it has none to check.
func (e *Editor) previewScheduleWait(now time.Time) time.Duration {
	s := e.previewRun
	if !e.Preview || !s.running() || s.schedules.runner == nil || !s.schedules.runner.Any() {
		return -1
	}
	return max(previewScheduleEvery-now.Sub(s.schedules.checked), time.Millisecond)
}

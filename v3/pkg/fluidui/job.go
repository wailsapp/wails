package fluidui

import (
	"context"
	"errors"
	"sync"
)

// Job is long work that a Cancel button can stop and a progress bar can follow. Its
// Run makes the action a control queues with Do; Progress and Running are there to
// bind:
//
//	job := fluidui.NewJob()
//	fluidui.Button("Import").Do(job.Run(importAll))
//	fluidui.NewProgress(0).BindNumber(job.Progress)
//	fluidui.Button("Cancel").OnClick(job.Cancel).BindEnabled(job.Running)
//
// Cancel is an OnClick handler, not an action: an action would wait in the queue
// behind the work it means to stop. Like any action, the work holds up the window's
// later actions while it runs, and after ten seconds the user is told it is still
// working. A second press in the same window waits in that queue and runs the work
// again afterwards, so disable the button while Running. A run that starts while
// another is going, from another window, returns ErrJobRunning. Closing the window
// does not cancel the work; quitting waits a little for it, as for any action.
type Job struct {
	// Progress is how far the work is, from 0 to 1. Run sets it to 0 as the work
	// starts, and to 1 when it ends without an error.
	Progress *Property[float64]
	// Running is true while the work runs.
	Running *Property[bool]

	mu     sync.Mutex
	cancel context.CancelFunc
}

// ErrJobRunning is what Run's action returns when the Job's work is already running,
// as it can be when two windows share a Job.
var ErrJobRunning = errors.New("it is already running")

// NewJob returns a Job that is not running.
func NewJob() *Job {
	return &Job{Progress: NewProperty(0.0), Running: NewProperty(false)}
}

// Run returns an action, for Element.Do, that runs work with a context Cancel ends
// and a function that sets Progress, clamped to 0 to 1. Work that stops because it
// was cancelled, returning the context's error, is not a failure, so no error is
// shown for it.
func (j *Job) Run(work func(ctx context.Context, progress func(float64)) error) func() error {
	return func() error {
		ctx, cancel := context.WithCancel(context.Background())
		j.mu.Lock()
		if j.cancel != nil {
			j.mu.Unlock()
			cancel()
			return ErrJobRunning
		}
		j.cancel = cancel
		j.mu.Unlock()
		defer func() {
			j.mu.Lock()
			j.cancel = nil
			j.mu.Unlock()
			cancel()
			j.Running.Set(false)
		}()
		j.Progress.Set(0)
		j.Running.Set(true)
		err := work(ctx, func(share float64) { j.Progress.Set(min(max(share, 0), 1)) })
		if err == nil {
			j.Progress.Set(1)
			return nil
		}
		if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
			return nil
		}
		return err
	}
}

// Cancel ends the context of the work that is running, if any. The work stops when
// it next looks at its context. It is safe from any goroutine.
func (j *Job) Cancel() {
	j.mu.Lock()
	cancel := j.cancel
	j.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

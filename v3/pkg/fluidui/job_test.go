package fluidui

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestJobReportsProgressAndFinishes(t *testing.T) {
	job := NewJob()
	run := job.Run(func(ctx context.Context, progress func(float64)) error {
		progress(-1)
		if job.Progress.Get() != 0 {
			t.Error("progress below 0 was not clamped")
		}
		progress(.5)
		if !job.Running.Get() || job.Progress.Get() != .5 {
			t.Error("a running job does not say so")
		}
		return nil
	})
	if err := run(); err != nil {
		t.Fatal(err)
	}
	if job.Running.Get() || job.Progress.Get() != 1 {
		t.Fatalf("finished job: running %v, progress %v", job.Running.Get(), job.Progress.Get())
	}
}

func TestJobCancelStopsTheWorkWithoutAnError(t *testing.T) {
	job := NewJob()
	started := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		result <- job.Run(func(ctx context.Context, _ func(float64)) error {
			close(started)
			<-ctx.Done()
			return ctx.Err()
		})()
	}()
	<-started
	job.Cancel()
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("a cancelled job failed: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Cancel did not stop the work")
	}
	if job.Running.Get() {
		t.Fatal("a cancelled job still says it is running")
	}
	job.Cancel() // nothing running: does nothing
}

func TestJobPassesOnARealError(t *testing.T) {
	job := NewJob()
	failure := errors.New("disk full")
	if err := job.Run(func(context.Context, func(float64)) error { return failure })(); !errors.Is(err, failure) {
		t.Fatalf("err = %v, want disk full", err)
	}
	if job.Progress.Get() == 1 {
		t.Fatal("a failed job reports it finished")
	}
}

// A second run while one is going is refused, and leaves the first alone.
func TestJobRefusesASecondRun(t *testing.T) {
	job := NewJob()
	started, release := make(chan struct{}), make(chan struct{})
	first := make(chan error, 1)
	go func() {
		first <- job.Run(func(context.Context, func(float64)) error {
			close(started)
			<-release
			return nil
		})()
	}()
	<-started
	if err := job.Run(func(context.Context, func(float64)) error { return nil })(); !errors.Is(err, ErrJobRunning) {
		t.Fatalf("second run: %v, want ErrJobRunning", err)
	}
	if !job.Running.Get() {
		t.Fatal("the refused run cleared Running")
	}
	close(release)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
}

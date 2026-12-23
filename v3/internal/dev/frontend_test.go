package dev

import (
	"context"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

func TestADisabledFrontendStartsNothing(t *testing.T) {
	called := false
	ops := withoutDisabledFrontend(Operations{
		StartFrontend: func(string, manifest.Config, string, int, string) (Process, error) {
			called = true
			return nil, nil
		},
		WaitFrontendReady: func(context.Context, Process, string, time.Duration) error {
			called = true
			return nil
		},
		RestoreFrontend: func(context.Context, string, manifest.Config, int, string, string) (Process, error) {
			called = true
			return nil, nil
		},
	})
	config := manifest.Config{Frontend: manifest.Frontend{Disabled: true}}
	process, err := ops.StartFrontend("", config, "", 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := ops.WaitFrontendReady(t.Context(), process, "", time.Second); err != nil {
		t.Fatal(err)
	}
	restored, err := ops.RestoreFrontend(t.Context(), "", config, 0, "", "")
	if err != nil || restored == nil {
		t.Fatalf("restored %v, %v", restored, err)
	}
	if called {
		t.Fatal("a frontend was started for a project without one")
	}
	select {
	case <-process.Done():
		t.Fatal("no frontend means no frontend to end the session")
	default:
	}
	process.Stop(0)
	process.Stop(0)
	<-process.Done()
}

func TestAnEnabledFrontendStartsAsBefore(t *testing.T) {
	called := 0
	ops := withoutDisabledFrontend(Operations{
		StartFrontend: func(string, manifest.Config, string, int, string) (Process, error) {
			called++
			return nil, nil
		},
		WaitFrontendReady: func(context.Context, Process, string, time.Duration) error {
			called++
			return nil
		},
	})
	process, err := ops.StartFrontend("", manifest.Config{}, "", 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := ops.WaitFrontendReady(t.Context(), process, "", time.Second); err != nil {
		t.Fatal(err)
	}
	if called != 2 {
		t.Fatalf("called %d times", called)
	}
}

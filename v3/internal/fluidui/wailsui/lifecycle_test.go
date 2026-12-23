//go:build (windows && !server) || (darwin && !ios)

package wailsui

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestCompletionUnblocksAllCloseWaitersOnce(t *testing.T) {
	w := &Window{done: make(chan struct{})}
	failure := errors.New("attach failed")
	var reports atomic.Int32
	var workers sync.WaitGroup
	for i := 0; i < 16; i++ {
		workers.Add(1)
		go func() { defer workers.Done(); w.complete(failure, func(error) { reports.Add(1) }) }()
	}
	workers.Wait()
	select {
	case <-w.Done():
	default:
		t.Fatal("failure did not release close waiters")
	}
	if !errors.Is(w.Err(), failure) || reports.Load() != 1 {
		t.Fatalf("err=%v reports=%d", w.Err(), reports.Load())
	}
}
func TestInvalidWindowOptions(t *testing.T) {
	if _, err := NewWindow(nil, Options{}); err == nil {
		t.Fatal("nil app/session accepted")
	}
}

func TestDesktopFrameDefersCrossWindowTeardown(t *testing.T) {
	desktopRendering = &surface{}
	t.Cleanup(func() { desktopRendering = nil; desktopDeferred = nil })
	ran := false
	afterDesktopFrame(func() {
		if desktopRendering != nil {
			t.Error("teardown during active frame")
		}
		ran = true
	})
	if ran {
		t.Fatal("teardown was not deferred")
	}
	endDesktopFrame()
	if !ran {
		t.Fatal("deferred teardown was lost")
	}
}

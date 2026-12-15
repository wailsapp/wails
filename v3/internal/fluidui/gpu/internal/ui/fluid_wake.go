package ui

import (
	"sync"
	"sync/atomic"
	"time"
)

// frameWake holds a wake-up for the frame loop's pacing wait: a token WakeFrame left, taken by the
// next sleepUnlessWoken (or the one under way). One token is enough: what it says (something is
// ready for the next frame) does not add up.
var frameWake = make(chan struct{}, 1)

// WakeFrame lets the frame loop skip, or end early, the wait that paces an immediately presented
// frame (an interactive resize) to the refresh rate: a layout that was made meanwhile is ready.
// It may be called from any goroutine. This is fluidui's local extension, not an upstream
// Ebitengine API.
func WakeFrame() {
	select {
	case frameWake <- struct{}{}:
	default:
	}
}

// sleepUnlessWoken sleeps for d, or until WakeFrame is called (it may have been called since the
// last sleep), and reports whether it was woken.
func sleepUnlessWoken(d time.Duration) bool {
	if d <= 0 {
		return false
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return false
	case <-frameWake:
		return true
	}
}

// Event waits are separate from FPS mode: active frames retain their presentation policy.
var eventWait struct {
	sync.Mutex
	until      time.Time
	indefinite bool
}

// SetFrameEventWait requests an event wait before the next native update. The host
// calls it after drawing; ScheduleFrame and native input interrupt the wait.
func SetFrameEventWait(delay time.Duration) {
	eventWait.Lock()
	defer eventWait.Unlock()
	eventWait.until = time.Time{}
	eventWait.indefinite = delay < 0
	if delay > 0 {
		eventWait.until = time.Now().Add(delay)
	}
}

func frameEventWait() time.Duration {
	eventWait.Lock()
	defer eventWait.Unlock()
	if eventWait.indefinite {
		return -1
	}
	return max(0, time.Until(eventWait.until))
}

var frameEventWaiting atomic.Bool

// FrameEventWaiting reports an intentional native event wait, excluding update,
// rendering and presentation. Hosts use this to avoid false stall reports.
func FrameEventWaiting() bool { return frameEventWaiting.Load() }

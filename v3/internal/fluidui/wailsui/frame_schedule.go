//go:build (windows && !server) || darwin || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server)

package wailsui

import (
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Scheduled games declare when their next update is needed. Zero means something is
// animating, so the next frame belongs to the display. A positive duration is a
// deadline, and negative waits for native input or the wake callback. Ordinary games
// remain continuous at 60 updates a second, which is what they were written for.
type frameScheduler interface {
	NextFrameDelay() time.Duration
	SetFrameWake(func())
}

// The native main thread owns timer, request, ticking and period. Wake may be called by
// a worker; queued callbacks only inspect native state after returning to the main
// thread, which is why a wake never asks whether the clock is running.
type frameSchedule struct {
	timer      *time.Timer
	started    time.Time
	queued     atomic.Bool
	closed     atomic.Bool
	request    func()
	next       func() time.Duration
	continuous func(bool) // starts and stops the native clock
	// displayPaced has the clock pace only what the game says is animating. A counted
	// run has to finish on a window nobody can see, where a display clock stops, and an
	// ordinary game counts its updates as sixtieths of a second. Both stay on the timer.
	displayPaced bool
	// stall is how late a tick may be before frames stop waiting for it. A display
	// clock can stop without saying so; this keeps the application running, and is what
	// frames are while it has stopped. Zero leaves all of it to the clock.
	stall   time.Duration
	ticking bool
	// drawnAhead is set while the frame for the coming tick has already been drawn, by
	// a resize that could not wait for it. Two frames in one refresh show one.
	drawnAhead bool
	// period is the display's refresh, where no clock supplies it. Nil is 60 Hz.
	period func() time.Duration
	due    time.Time // when the refresh after the last one is, with period
	// refreshing is set while the timer is waiting for due, as a clock would tick.
	refreshing  bool
	flushPosted func() bool
	postBatches int
	flushed     time.Time // when flushPosted last ran something
}

const (
	// maxPostBatches bounds chains of callbacks that post themselves, until the next frame.
	maxPostBatches = 8
	// hiddenPosts is how long posted work waits past that budget when no frame comes, as in
	// a window that is hidden or minimised.
	hiddenPosts = 100 * time.Millisecond
)

func (p *frameSchedule) init(game any, request func()) {
	p.request = request
	if scheduled, ok := game.(frameScheduler); ok {
		p.next = scheduled.NextFrameDelay
		scheduled.SetFrameWake(p.wake)
	}
}
func (p *frameSchedule) wake() {
	if p.closed.Load() || p.queued.Swap(true) {
		return
	}
	// Windows InvokeAsync executes inline on its main thread. Dispatch from a
	// worker so a burst of native events coalesces without reentering rendering.
	go application.InvokeAsync(p.woken)
}

// woken draws a frame for a wake, unless a tick or a refresh is coming to draw it. What
// woke the frame is there for that frame to find, and two frames in one refresh show one.
func (p *frameSchedule) woken() {
	p.queued.Store(false)
	if p.closed.Load() || p.request == nil {
		return
	}
	// A worker should not have to wait a refresh for each round trip.
	// Run one batch on the owning thread, keeping drawing display-paced.
	// After the budget is spent the next frame still drains the queue as
	// usual. A window that shows none goes on with a batch now and then.
	waits := time.Duration(0)
	if p.flushPosted != nil {
		if p.postBatches >= maxPostBatches {
			waits = hiddenPosts - time.Since(p.flushed)
		}
		if waits <= 0 {
			if p.flushPosted() {
				p.postBatches++
				p.flushed = time.Now()
			}
			if p.closed.Load() {
				return
			}
		}
	}
	if p.ticking && time.Since(p.started) < p.stall || p.refreshing && time.Now().Before(p.due) {
		return
	}
	p.cancel()
	p.request()
	if waits > 0 && p.postBatches >= maxPostBatches && p.timer == nil && !p.closed.Load() {
		p.timer = time.AfterFunc(waits, p.wake) // no frame was drawn
	}
}

// tick is the native clock's frame, on the main thread. It comes straight from the
// display, with no trip through wake to make it late.
func (p *frameSchedule) tick() {
	if p.closed.Load() || p.request == nil || !p.ticking {
		return
	}
	if p.drawnAhead {
		p.drawnAhead = false
		return
	}
	p.cancel()
	p.request()
}

// aheadOfTick says that the frame just drawn is the one the next tick would have drawn.
func (p *frameSchedule) aheadOfTick() { p.drawnAhead = p.ticking }
func (p *frameSchedule) cancel() {
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
}
func (p *frameSchedule) setClock(active bool) {
	p.ticking = active
	if p.continuous != nil {
		p.continuous(active)
	}
}

// suspend stops every frame source, for a window that cannot show a frame. The native
// notification of its return wakes it.
func (p *frameSchedule) suspend() {
	p.cancel()
	p.refreshing = false
	p.setClock(false)
}
func (p *frameSchedule) afterFrame(forceContinuous bool) {
	p.cancel()
	p.refreshing = false
	if p.closed.Load() {
		return
	}
	delay := time.Duration(0)
	scheduled := !forceContinuous && p.next != nil
	if scheduled {
		delay = p.next()
	}
	if p.continuous != nil {
		clock := delay == 0 && (scheduled || !p.displayPaced)
		p.setClock(clock)
		if clock {
			if p.stall > 0 {
				p.timer = time.AfterFunc(p.stall, p.wake)
			}
			return
		}
	}
	if delay < 0 {
		return
	}
	if delay == 0 {
		if scheduled && p.period != nil {
			delay, p.refreshing = p.nextRefresh(p.period()), true
		} else {
			delay = max(0, time.Second/60-time.Since(p.started))
		}
	}
	p.timer = time.AfterFunc(delay, p.wake)
}

// nextRefresh is the wait for the next of a steady run of refreshes. Timers fire late,
// and a wait counted from each frame keeps that lateness, which falls behind the display
// by a whole refresh every few frames. A run that has fallen behind for some other
// reason, such as a slow frame or having been idle, starts again from this frame.
func (p *frameSchedule) nextRefresh(period time.Duration) time.Duration {
	p.due = p.due.Add(period)
	if p.due.Before(p.started) {
		p.due = p.started.Add(period)
	}
	return max(0, time.Until(p.due))
}
func (p *frameSchedule) close() {
	if p.closed.Swap(true) {
		return
	}
	p.cancel()
	p.setClock(false)
}

func (p *frameSchedule) begin() {
	p.postBatches = 0
	p.started = time.Now()
	p.drawnAhead = false
}

// refreshPeriod is one refresh at hz, for a system that may not know its display's rate:
// Windows reports 0 or 1 for the hardware's default, and 60 is what those are.
func refreshPeriod(hz float64) time.Duration {
	if hz <= 1 || hz > 1000 {
		hz = 60
	}
	return time.Duration(float64(time.Second) / hz)
}

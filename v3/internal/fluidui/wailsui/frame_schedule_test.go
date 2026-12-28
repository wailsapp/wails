//go:build (windows && !server) || (darwin && !ios) || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server)

package wailsui

import (
	"testing"
	"time"
)

func TestFrameScheduleNativeClockAndDeadlineAreExclusive(t *testing.T) {
	delay := time.Duration(0)
	active := false
	p := frameSchedule{next: func() time.Duration { return delay }, continuous: func(v bool) { active = v }}
	defer p.close()
	p.begin()
	p.afterFrame(false)
	if !active || p.timer != nil {
		t.Fatal("continuous native clock also scheduled a timer")
	}
	delay = time.Hour
	p.afterFrame(false)
	if active || p.timer == nil {
		t.Fatal("deadline did not replace the continuous clock")
	}
	delay = -1
	p.afterFrame(false)
	if active || p.timer != nil {
		t.Fatal("event-only wait left a frame source alive")
	}
	p.afterFrame(true)
	if !active {
		t.Fatal("bounded capture no longer advances while toolkit is idle")
	}
}

func TestFrameScheduleCloseCannotTouchReleasedNativeView(t *testing.T) {
	stops := 0
	p := frameSchedule{continuous: func(active bool) {
		if active {
			t.Fatal("closed scheduler restarted")
		}
		stops++
	}}
	p.close()
	p.close()
	p.wake() // Must return before accessing the application's native dispatcher.
	p.afterFrame(true)
	if stops != 1 || p.timer != nil {
		t.Fatalf("native shutdown calls=%d timer=%v", stops, p.timer)
	}
}

// displaySchedule is a schedule on a display clock, as macOS has one.
func displaySchedule(delay *time.Duration, frames *int) (*frameSchedule, *bool) {
	active := new(bool)
	p := &frameSchedule{
		next:         func() time.Duration { return *delay },
		continuous:   func(v bool) { *active = v },
		displayPaced: true,
		stall:        time.Hour,
		request:      func() { *frames++ },
	}
	return p, active
}

func TestFrameScheduleTickAfterAResizeFrameDoesNotDrawItAgain(t *testing.T) {
	delay, frames := time.Duration(0), 0
	p, _ := displaySchedule(&delay, &frames)
	defer p.close()
	p.begin()
	p.afterFrame(false)
	p.aheadOfTick()
	p.tick()
	if frames != 0 {
		t.Fatal("the display drew a frame the resize had just drawn")
	}
	p.tick()
	if frames != 1 {
		t.Fatalf("frames = %d: the tick after next is the display's again", frames)
	}
	// With no clock running there is no tick for it to take the place of.
	delay = -1
	p.afterFrame(false)
	p.aheadOfTick()
	delay = 0
	p.begin()
	p.afterFrame(false)
	p.tick()
	if frames != 2 {
		t.Fatalf("frames = %d: a later clock lost its first tick", frames)
	}
}

func TestFrameScheduleWakeLeavesTheFrameToARunningClock(t *testing.T) {
	delay, frames := time.Duration(0), 0
	p, active := displaySchedule(&delay, &frames)
	defer p.close()
	p.begin()
	p.afterFrame(false)
	if !*active {
		t.Fatal("an animation did not start the clock")
	}
	p.woken()
	if frames != 0 {
		t.Fatalf("a wake drew %d frames beside the clock", frames)
	}
	p.tick()
	if frames != 1 {
		t.Fatalf("the tick drew %d frames", frames)
	}
}

func TestFrameScheduleWakeAfterTheClockStopsIsNotLost(t *testing.T) {
	delay, frames := time.Duration(0), 0
	p, active := displaySchedule(&delay, &frames)
	defer p.close()
	p.begin()
	p.afterFrame(false)
	delay = -1
	p.begin()
	p.afterFrame(false) // the frame that settles; a wake was queued during it
	p.woken()
	if *active || frames != 1 {
		t.Fatalf("active=%t frames=%d: a wake while idle must draw", *active, frames)
	}
}

func TestFrameScheduleStalledClockStillDraws(t *testing.T) {
	delay, frames := time.Duration(0), 0
	p, _ := displaySchedule(&delay, &frames)
	defer p.close()
	p.stall = time.Millisecond
	p.started = time.Now().Add(-time.Second)
	p.afterFrame(false)
	if p.timer == nil {
		t.Fatal("nothing watches for the clock stopping")
	}
	p.woken() // what the stall timer does, and what input does
	if frames != 1 {
		t.Fatalf("a stopped clock left the window with %d frames", frames)
	}
}

func TestFrameScheduleTickIsCancelledWithTheClock(t *testing.T) {
	delay, frames := time.Duration(0), 0
	p, active := displaySchedule(&delay, &frames)
	p.begin()
	p.afterFrame(false)
	p.suspend()
	if *active || p.timer != nil {
		t.Fatalf("suspended with active=%t timer=%v", *active, p.timer)
	}
	p.tick() // one may already be on its way
	if frames != 0 {
		t.Fatal("a tick drew a window that was suspended")
	}
	p.woken() // its return
	if frames != 1 {
		t.Fatal("a suspended window lost the wake of its return")
	}
	p.afterFrame(false)
	p.close()
	p.tick()
	if frames != 1 {
		t.Fatal("a tick drew a closed window")
	}
}

func TestFrameScheduleKeepsCountedRunsAndPlainGamesOffTheDisplay(t *testing.T) {
	delay, frames := time.Duration(0), 0
	p, active := displaySchedule(&delay, &frames)
	defer p.close()
	p.begin()
	p.afterFrame(true)
	if *active || p.timer == nil {
		t.Fatalf("a counted run: active=%t timer=%v", *active, p.timer)
	}
	p.next = nil
	p.afterFrame(false)
	if *active || p.timer == nil {
		t.Fatalf("a plain game: active=%t timer=%v", *active, p.timer)
	}
}

func TestFrameSchedulePeriodIsOnlyForWhatIsAnimating(t *testing.T) {
	asked := 0
	delay := time.Duration(0)
	p := frameSchedule{next: func() time.Duration { return delay }, period: func() time.Duration { asked++; return time.Hour }}
	defer p.close()
	p.begin()
	p.afterFrame(false)
	if asked != 1 {
		t.Fatalf("an animation asked for the period %d times", asked)
	}
	p.afterFrame(true)
	p.next = nil
	p.afterFrame(false)
	if asked != 1 {
		t.Fatalf("a counted run or a plain game followed the display: %d", asked)
	}
}

func TestNextRefreshHoldsTheCadenceAcrossLateTimers(t *testing.T) {
	const period = 10 * time.Millisecond
	p := frameSchedule{started: time.Now()}
	first := p.nextRefresh(period)
	if first <= 0 || first > period {
		t.Fatalf("first wait %v", first)
	}
	due := p.due
	p.started = due.Add(3 * time.Millisecond) // the timer fired late
	p.nextRefresh(period)
	if p.due != due.Add(period) {
		t.Fatalf("a late frame moved the refresh by %v", p.due.Sub(due.Add(period)))
	}
	p.started = p.due.Add(time.Second) // a slow frame, or time idle
	p.nextRefresh(period)
	if p.due != p.started.Add(period) {
		t.Fatal("a run that fell behind did not start again")
	}
}

func TestFrameScheduleWakeLeavesTheFrameToTheNextRefresh(t *testing.T) {
	frames := 0
	delay := time.Duration(0)
	p := frameSchedule{next: func() time.Duration { return delay }, request: func() { frames++ }, period: func() time.Duration { return time.Hour }}
	defer p.close()
	p.begin()
	p.afterFrame(false)
	p.woken()
	if frames != 0 {
		t.Fatalf("a wake drew %d frames before the refresh", frames)
	}
	p.due = time.Now().Add(-time.Millisecond) // the refresh has come
	p.woken()
	if frames != 1 {
		t.Fatalf("the refresh drew %d frames", frames)
	}
	delay = time.Hour
	p.begin()
	p.afterFrame(false)
	p.due = time.Now().Add(time.Hour)
	p.woken()
	if frames != 2 {
		t.Fatalf("a wake waited for a refresh with only a deadline running: %d", frames)
	}
}

func TestRefreshPeriod(t *testing.T) {
	for hz, want := range map[float64]time.Duration{0: time.Second / 60, 1: time.Second / 60, 60: time.Second / 60, 120: time.Second / 120, 144: time.Second / 144, 5000: time.Second / 60} {
		if got := refreshPeriod(hz); got < want-time.Microsecond || got > want+time.Microsecond {
			t.Errorf("refreshPeriod(%v) = %v, want %v", hz, got, want)
		}
	}
}

func TestPostedWorkRunsBeforeDisplayTick(t *testing.T) {
	delay, frames, batches := time.Duration(0), 0, 0
	p, _ := displaySchedule(&delay, &frames)
	defer p.close()
	p.flushPosted = func() bool { batches++; return true }
	p.begin()
	p.afterFrame(false)
	p.woken()
	p.woken()
	if batches != 2 || frames != 0 {
		t.Fatalf("got %d batches, %d frames before refresh", batches, frames)
	}
	p.tick()
	if frames != 1 {
		t.Fatalf("got %d frames at refresh", frames)
	}
}

func TestPostedWorkMayCloseWindow(t *testing.T) {
	frames, batches := 0, 0
	p := frameSchedule{request: func() { frames++ }}
	p.flushPosted = func() bool {
		batches++
		p.close()
		return true
	}
	p.woken()
	p.woken()
	if batches != 1 || frames != 0 {
		t.Fatalf("ran work on a closed window, batches=%d frames=%d", batches, frames)
	}
}

func TestPostedWorkCannotDrainUnboundedChainBetweenFrames(t *testing.T) {
	delay, frames, batches := time.Duration(0), 0, 0
	p, _ := displaySchedule(&delay, &frames)
	defer p.close()
	p.flushPosted = func() bool { batches++; return true }
	p.begin()
	p.afterFrame(false)
	for range 100 {
		p.woken()
	}
	if batches == 0 || batches == 100 || frames != 0 {
		t.Fatalf("batches=%d frames=%d", batches, frames)
	}
	before := batches
	p.begin()
	p.afterFrame(false)
	p.woken()
	if batches != before+1 {
		t.Fatal("the next frame did not restore dispatch")
	}
}

// A window that is hidden or minimised has no next frame, and its posted work cannot wait
// for one.
func TestPostedWorkGoesOnWithoutFrames(t *testing.T) {
	batches, more := 0, true
	p := frameSchedule{}
	p.request = p.suspend // which is all that such a window does
	defer p.close()
	p.flushPosted = func() bool {
		if more {
			batches++
		}
		return more
	}
	for range 100 {
		p.woken()
	}
	spent := batches
	if spent == 0 || spent == 100 {
		t.Fatalf("%d of 100 wakes ran a batch at once", spent)
	}
	if p.timer == nil {
		t.Fatal("nothing comes back for the work that is left")
	}
	p.flushed = time.Now().Add(-hiddenPosts)
	p.woken()
	p.woken()
	if batches != spent+1 {
		t.Fatalf("%d batches ran after the wait, want 1", batches-spent)
	}
	more = false
	p.flushed = time.Now().Add(-hiddenPosts)
	p.woken()
	if p.timer != nil {
		t.Fatal("a window with nothing to do goes on waking")
	}
	p.next = func() time.Duration { return -1 }
	p.request = func() { p.begin(); p.afterFrame(false) } // it can be seen again
	p.flushed = time.Now()
	p.woken()
	if p.timer != nil {
		t.Fatal("a window that has drawn waits for its posted work")
	}
}

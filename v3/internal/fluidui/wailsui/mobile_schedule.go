//go:build darwin || (android && cgo)

package wailsui

import (
	"sync/atomic"
	"time"
)

// requestSchedule asks a host that draws when asked, such as Android's
// GLSurfaceView, for frames. A frame is drawn when asked for and the host's
// thread is free, so frames asked for back to back are paced by the display.
// Its state lives on the thread frames are drawn on; wake may be called from
// anywhere.
type requestSchedule struct {
	request func()
	next    func() time.Duration
	timer   *time.Timer
	closed  atomic.Bool
}

// init follows a game that says when it next needs a frame. Any other game is
// drawn continuously.
func (p *requestSchedule) init(game any) {
	if scheduled, ok := game.(frameScheduler); ok {
		p.next = scheduled.NextFrameDelay
		scheduled.SetFrameWake(p.wake)
	}
}

func (p *requestSchedule) wake() {
	if !p.closed.Load() && p.request != nil {
		p.request()
	}
}

// afterFrame asks for the next frame when the game wants one. A game with nothing
// moving waits for input or its wake.
func (p *requestSchedule) afterFrame() {
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	delay := time.Duration(0)
	if p.next != nil {
		delay = p.next()
	}
	switch {
	case delay == 0:
		p.wake()
	case delay > 0:
		p.timer = time.AfterFunc(delay, p.wake)
	}
}

// close stops asking for frames.
func (p *requestSchedule) close() {
	p.closed.Store(true)
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
}

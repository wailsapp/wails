package automation

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"time"
)

// inputSequence keeps one batch ordered across update ticks. Requests for
// captures and component edits remain serviceable while its pointer is moving.
type inputSequence struct {
	request *request
	events  []InputEvent
	next    int
	move    *pointerMotion
	inspect string
	// scrolled is that the batch scrolled, so that it waits for the scrolling to
	// settle before it replies; settleBy is when it stops waiting.
	scrolled bool
	settleBy time.Time
}

// scrollSettleWait bounds how long a batch that scrolled waits for the scroll to stop.
const scrollSettleWait = 3 * time.Second

type pointerMotion struct {
	event         InputEvent
	x, y, started float64
}

func (s *Session) beginInput(app *fluidui.UI, r *request) bool {
	if s.input != nil {
		r.complete(Reply{}, fmt.Errorf("an input batch is running; wait for it to complete before sending another"))
		return false
	}
	events, inspect, err := parseInput(r.args)
	if err != nil {
		r.complete(Reply{}, err)
		return false
	}
	s.input = &inputSequence{request: r, events: events, inspect: inspect}
	return s.stepInput(app)
}

func (s *Session) stepInput(app *fluidui.UI) bool {
	sequence := s.input
	if sequence == nil {
		return false
	}
	for {
		if err := sequence.request.ctx.Err(); err != nil {
			s.cancelInput(app, err)
			return true
		}
		if sequence.move != nil && !s.advancePointer(app, sequence.move) {
			return true
		}
		sequence.move = nil
		if sequence.next == len(sequence.events) {
			// A wheel's scroll eases over frames: reply once it has arrived, so the
			// bounds the client reads are where the widgets are.
			if sequence.scrolled && app.Scrolling() {
				if sequence.settleBy.IsZero() {
					sequence.settleBy = s.clock().Add(scrollSettleWait)
				}
				if s.clock().Before(sequence.settleBy) {
					return true
				}
			}
			s.finishInput(app, nil)
			return true
		}
		e := sequence.events[sequence.next]
		sequence.next++
		e, err := resolveTarget(app, e)
		if err != nil {
			s.cancelInput(app, err)
			return true
		}
		sequence.scrolled = sequence.scrolled || e.Type == "scroll"
		if e.DurationMS > 0 && s.pointerKnown && !app.ReducedMotion {
			sequence.move = &pointerMotion{event: e, x: s.pointerX, y: s.pointerY, started: app.AnimationTime}
			continue
		}
		if err := s.applyInput(app, e); err != nil {
			s.cancelInput(app, err)
			return true
		}
	}
}

// advancePointer dispatches the position shown on this frame through the real
// input path, so hover, dragging, and hit testing agree with the visual cursor.
func (s *Session) advancePointer(app *fluidui.UI, motion *pointerMotion) bool {
	progress := math.Max(0, math.Min(1, (app.AnimationTime-motion.started)*1000/float64(motion.event.DurationMS)))
	if app.ReducedMotion {
		progress = 1
	}
	eased := progress * progress * (3 - 2*progress)
	e := motion.event
	e.X = motion.x + (e.X-motion.x)*eased
	e.Y = motion.y + (e.Y-motion.y)*eased
	e.DurationMS = 0
	_ = s.applyInput(app, e) // A validated move cannot fail.
	return progress == 1
}

func (s *Session) applyInput(app *fluidui.UI, e InputEvent) error {
	err := dispatchInput(app, e)
	s.trackPointer(e)
	s.Visuals.Observe(e, app.AnimationTime)
	if err == nil && e.Type != "move" {
		err = settleInput(app)
	}
	return err
}

// settlePasses bounds the work one event can cause. Work posted by posted work runs
// on the next pass, as a form's revalidation does after a value lands.
const settlePasses = 4

// settleInput does between two events what a frame does between two presses: what the
// first changed reaches the controls, and the second lands on the layout that shows.
// Actions run off the UI thread, so one that an event started may still be running.
func settleInput(app *fluidui.UI) error {
	for range settlePasses {
		if !app.Flush() {
			break
		}
	}
	return app.Layout(app.Viewport)
}

func (s *Session) finishInput(app *fluidui.UI, err error) {
	var reply Reply
	if err == nil {
		reply.Data, err = s.inspectReply(app, s.input.inspect, !app.Scrolling())
	}
	s.input.request.complete(reply, err)
	s.input = nil
}

func (s *Session) cancelInput(app *fluidui.UI, err error) {
	_ = s.applyInput(app, InputEvent{Type: "reset"})
	s.finishInput(app, err)
}

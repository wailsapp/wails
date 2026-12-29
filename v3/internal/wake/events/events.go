// Package events is the typed hook into a Wake build. A caller of the executor
// sets a Hook and receives the plan, then what happens to each of its steps, as
// it happens. It uses only the standard library, so a tool that wants the events
// from a wails3 it started need not link the planner or the executor to read them.
package events

import (
	"context"
	"sync"
	"time"
)

// Kind says what an Event reports.
type Kind string

const (
	// PlanReady is first: Steps is everything the build will do.
	PlanReady Kind = "plan-ready"
	// StepStarted says a step has begun, and may be followed by the two below.
	StepStarted Kind = "step-started"
	// StepProgress is a remark about a running step, in Message.
	StepProgress Kind = "step-progress"
	// StepOutput is one line a step's command printed, in Message.
	StepOutput Kind = "step-output"
	// StepCached ends a step whose result was up to date. Output says where it is.
	StepCached Kind = "step-cached"
	// StepFinished ends a step that ran. Output says where its result is.
	StepFinished Kind = "step-finished"
	// StepSkipped says a step will not happen, and Message why. It may be all that
	// is heard of a step: one waiting on a failed step never starts.
	StepSkipped Kind = "step-skipped"
	// StepFailed ends a step that went wrong: Error, with ExitCode for a command.
	// What it printed went by as StepOutput; Output is set only when none did.
	StepFailed Kind = "step-failed"
	// StepCanceled ends a step the build's context stopped.
	StepCanceled Kind = "step-canceled"
	// OutputDropped counts StepOutput lines a slow hook missed, in Dropped.
	OutputDropped Kind = "output-dropped"
	// BuildFinished is last. Canceled, and otherwise Error, say how it ended.
	BuildFinished Kind = "build-finished"
)

// Blocked is the Message of a StepSkipped behind a failed step, which has nothing of
// its own to say.
const Blocked = "Blocked by a failed step"

// Step is one operation of a plan, in the plan's own terms.
type Step struct {
	ID        string   `json:"id"`
	Kind      string   `json:"kind"`
	Label     string   `json:"label"`
	Scope     string   `json:"scope,omitempty"`
	Target    string   `json:"target,omitempty"` // "darwin/arm64"
	Format    string   `json:"format,omitempty"` // what a package step makes: "dmg", "deb"
	DependsOn []string `json:"depends_on,omitempty"`
	Output    string   `json:"output,omitempty"` // relative to the project
}

// Event is one thing that happened. Only the fields its Kind names are set.
type Event struct {
	Seq      uint64        `json:"seq"`
	Kind     Kind          `json:"kind"`
	Time     time.Time     `json:"time"`
	Verb     string        `json:"verb,omitempty"`     // PlanReady
	Steps    []Step        `json:"steps,omitempty"`    // PlanReady
	Step     string        `json:"step,omitempty"`     // the Step.ID it is about
	Message  string        `json:"message,omitempty"`  // see Kind
	Output   string        `json:"output,omitempty"`   // see Kind
	Duration time.Duration `json:"duration,omitempty"` // of the step, or the build
	Error    string        `json:"error,omitempty"`
	ExitCode int           `json:"exit_code,omitempty"`
	Canceled bool          `json:"canceled,omitempty"`
	Dropped  int           `json:"dropped,omitempty"`
}

// Hook receives a build's events in order, one at a time, on a goroutine of its
// own. It may take as long as it likes: see Stream.
type Hook func(Event)

const (
	// maxPendingOutput bounds what a stalled hook costs. A compiler's worst day
	// fits, and past it the lines are counted rather than kept.
	maxPendingOutput = 8192
	// flushWait is how long Close gives a hook to catch up.
	flushWait = 3 * time.Second
)

// Stream hands events to a Hook without ever making the build wait for it. Emit
// queues and returns, so a slow hook falls behind and nothing else does. Every
// event about a step's life is kept, and there are few of those: only StepOutput
// can be dropped, and an OutputDropped then says how many went.
type Stream struct {
	hook Hook
	wake chan struct{}
	done chan struct{}
	wait time.Duration

	mu      sync.Mutex
	pending []Event
	lines   int // StepOutput events in pending
	dropped int
	seq     uint64
	closed  bool
}

// NewStream starts delivering to hook. A nil hook gives a Stream that does nothing,
// and a nil Stream is safe to use.
func NewStream(hook Hook) *Stream {
	if hook == nil {
		return nil
	}
	s := &Stream{hook: hook, wake: make(chan struct{}, 1), done: make(chan struct{}), wait: flushWait}
	go s.deliver()
	return s
}

// Emit stamps an event and queues it. It never blocks on the hook.
func (s *Stream) Emit(event Event) {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	if event.Kind == StepOutput {
		if s.lines >= maxPendingOutput {
			s.dropped++
			s.mu.Unlock()
			return
		}
		s.lines++
	} else if s.dropped > 0 {
		s.queue(Event{Kind: OutputDropped, Dropped: s.dropped})
		s.dropped = 0
	}
	s.queue(event)
	s.mu.Unlock()
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Stream) queue(event Event) {
	s.seq++
	event.Seq = s.seq
	if event.Time.IsZero() {
		event.Time = time.Now()
	}
	s.pending = append(s.pending, event)
}

func (s *Stream) deliver() {
	defer close(s.done)
	for {
		s.mu.Lock()
		batch := s.pending
		s.pending = nil
		closed := s.closed
		s.mu.Unlock()
		for _, event := range batch {
			s.hook(event)
			if event.Kind == StepOutput {
				s.mu.Lock()
				s.lines--
				s.mu.Unlock()
			}
		}
		if len(batch) > 0 {
			continue
		}
		if closed {
			return
		}
		<-s.wake
	}
}

// Close lets the hook catch up, for a bounded time. A hook that is still stuck after
// that goes on being called from its own goroutine, and the build ends regardless.
func (s *Stream) Close() {
	if s == nil {
		return
	}
	s.mu.Lock()
	already := s.closed
	s.closed = true
	if s.dropped > 0 && !already {
		s.queue(Event{Kind: OutputDropped, Dropped: s.dropped})
		s.dropped = 0
	}
	s.mu.Unlock()
	select {
	case s.wake <- struct{}{}:
	default:
	}
	timer := time.NewTimer(s.wait)
	defer timer.Stop()
	select {
	case <-s.done:
	case <-timer.C:
	}
}

type outputKey struct{}

// WithOutput gives ctx somewhere for a step's lines to go.
func WithOutput(ctx context.Context, line func(string)) context.Context {
	return context.WithValue(ctx, outputKey{}, line)
}

// OutputFrom returns the line sink of ctx, or nil for code run outside a step.
func OutputFrom(ctx context.Context) func(string) {
	line, _ := ctx.Value(outputKey{}).(func(string))
	return line
}

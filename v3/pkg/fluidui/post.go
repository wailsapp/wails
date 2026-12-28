package fluidui

import (
	"runtime"
	"sync"
	"sync/atomic"
	"weak"
)

// sharedState is what other goroutines reach of a UI. It cannot be a field of UI:
// validating a tree edit swaps the whole struct out and back (see
// stageTreeEditRetained), so another goroutine must never read through *UI.
type sharedState struct {
	mu     sync.Mutex
	work   []func()
	wake   func()
	closed bool

	// pending is the window's action queue, and working that a goroutine serves it.
	pending  []queuedAction
	working  bool
	refusing bool // the queue is full, and someone has been told

	windowDrag atomic.Pointer[windowDragRegions] // for the native window's thread
	popupOpen  atomic.Bool                       // a menu or popup is open: a press closes it

	images *imageCache // what loads ImageSource, and what it has loaded
}

// sharedStates holds each UI's sharedState, for as long as the UI lives.
var sharedStates sync.Map // weak.Pointer[UI] to *sharedState

// shared returns the UI's sharedState, using nothing but the pointer's value.
func (ui *UI) shared() *sharedState {
	key := weak.Make(ui)
	if held, ok := sharedStates.Load(key); ok {
		return held.(*sharedState)
	}
	held, loaded := sharedStates.LoadOrStore(key, &sharedState{})
	if !loaded {
		runtime.AddCleanup(ui, func(key weak.Pointer[UI]) { sharedStates.Delete(key) }, key)
	}
	return held.(*sharedState)
}

func (s *sharedState) post(fn func()) bool {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return false
	}
	s.work = append(s.work, fn)
	wake := s.wake
	s.mu.Unlock()
	if wake != nil {
		wake()
	}
	return true
}

// Post queues fn for the next batch on the UI thread. It may be called from any
// goroutine, and work runs in the order it was posted. It returns false once the
// UI has closed, when fn will not run.
func (ui *UI) Post(fn func()) bool {
	if fn == nil {
		return false
	}
	return ui.shared().post(fn)
}

// Flush runs what was posted, and reports whether there was any. A window's host
// calls it during updates and may also run posted callbacks between frames.
// Work posted meanwhile waits for the next batch.
func (ui *UI) Flush() bool {
	changed := ui.flushPosted()
	for _, flush := range ui.flushers {
		changed = flush() || changed
	}
	return changed
}

func (ui *UI) flushPosted() bool {
	shared := ui.shared()
	shared.mu.Lock()
	work := shared.work
	shared.work = nil
	shared.mu.Unlock()
	if len(work) > 0 {
		ui.noteUsed()
	}
	for _, fn := range work {
		fn()
	}
	return len(work) > 0
}

// SetWake names what to call when work is posted, so a host that sleeps between
// frames can get up to Flush. It may be called from any goroutine.
func (ui *UI) SetWake(wake func()) {
	shared := ui.shared()
	shared.mu.Lock()
	defer shared.mu.Unlock()
	shared.wake = wake
}

// Close ends the UI's connection to application state: bindings stop watching
// their Refs, and Post refuses work. Actions already queued still run, because one
// may be saving what the window showed. A window's host calls it when the window
// closes, so an application only needs it to host a UI itself. Call it on the UI
// thread.
func (ui *UI) Close() {
	shared := ui.shared()
	shared.mu.Lock()
	shared.closed, shared.work, shared.wake = true, nil, nil
	shared.mu.Unlock()
	ui.closeBound()
}

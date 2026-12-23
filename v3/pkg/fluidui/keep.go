package fluidui

import (
	"errors"
	"fmt"
	"log"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"
	"weak"
)

// keeping counts the keepers that have work, for settleKeeps.
var keeping atomic.Int64

// lastUsed is the UI that last ran work, where an error with no window of its own
// is shown. It holds only the pointer's value: see sharedState.
var lastUsed atomic.Pointer[weak.Pointer[UI]]

// shownRef is a Ref that knows which UIs have bound it, so that a failure to keep it
// goes to a window showing it. It holds only pointer values: see sharedState.
type shownRef interface {
	shownIn(view *UI)
	windows() []weak.Pointer[UI]
}

// noteShown records that a control in view is bound to r.
func noteShown[T any](r Ref[T], view *UI) {
	if shown, ok := r.(shownRef); ok {
		shown.shownIn(view)
	}
}

// windowsShowing lists the UIs that have bound r, or what r is made from.
func windowsShowing[T any](r Ref[T]) []weak.Pointer[UI] {
	if shown, ok := r.(shownRef); ok {
		return shown.windows()
	}
	return nil
}

// keeper saves a Ref's value. It runs on a goroutine of its own, only while there
// is something to save.
type keeper[T any] struct {
	ref     Ref[T]
	save    func(T) error
	mu      sync.Mutex
	dirty   bool // the value changed since the last save began
	running bool
	cause   uint64 // the recorded change that made it dirty
}

// Keep calls f with r's value after each change, off the UI thread, to write it
// somewhere lasting:
//
//	fluidui.Keep(notes, saveNotes)
//
// One save runs at a time. Changes made during a save become one more, with the
// value at that moment, so the latest always lands and values in between may never
// be saved. Nothing is saved until r first changes, so load before calling it.
//
// A failure is reported as a failed action is, as an ActionError named "keep", in a
// window with a control bound to r or to a Ref made from it: its OnActionError hears
// it, or the user sees a toast. Where several show r, it is the one last used. A
// custom Ref, or a value no open window shows, is reported in the window that last
// did anything, and with no window open it is logged. A failure a newer save has
// replaced is not reported. In a development build each save is in view_trace as an
// action named "keep", caused by the change it saves, with any error. An application
// with a GPU window waits a moment for a save in progress when it quits, before its
// OnShutdown functions run. Keep lasts as long as r does.
func Keep[T any](r Ref[T], f func(T) error) {
	k := &keeper[T]{ref: r, save: f}
	watchChanges(r, func(_ T, change uint64) { k.changed(change) })
}

func (k *keeper[T]) changed(change uint64) {
	k.mu.Lock()
	k.dirty = true
	k.cause = change
	start := !k.running
	k.running = true
	k.mu.Unlock()
	if start {
		keeping.Add(1)
		go k.run()
	}
}

// run saves until there is nothing newer. A save that ended its goroutine leaves
// what is left to a new one, as the action queue does.
func (k *keeper[T]) run() {
	finished := false
	defer func() {
		if !finished {
			go k.run()
		}
	}()
	for {
		k.mu.Lock()
		if !k.dirty {
			k.running = false
			k.mu.Unlock()
			keeping.Add(-1)
			finished = true
			return
		}
		k.dirty = false
		cause := k.cause
		k.mu.Unlock()
		failure := k.saveLatest(cause)
		k.mu.Lock()
		replaced := k.dirty
		k.mu.Unlock()
		if failure != nil && !replaced {
			k.report(failure)
		}
	}
}

func (k *keeper[T]) report(failure *ActionError) { reportTo(windowsShowing(k.ref), failure) }

// saveLatest saves the value as it is now, and says how that ended, whatever way.
func (k *keeper[T]) saveLatest(cause uint64) (failure *ActionError) {
	stalled := time.AfterFunc(actionStallAfter, func() {
		k.report(&ActionError{Action: "keep", Err: ErrActionStalled})
	})
	returned := false
	defer func() {
		stalled.Stop()
		if returned {
			return
		}
		failure = &ActionError{Action: "keep", Panic: recover()}
		if failure.Panic != nil {
			failure.Err = fmt.Errorf("panicked: %v", failure.Panic)
			return
		}
		failure.Err = errors.New("it ended its goroutine")
		k.report(failure)
	}()
	err := runRecorded(k.recorded(cause), func() error { return k.save(k.ref.Get()) })
	returned = true
	if err != nil {
		return &ActionError{Action: "keep", Err: err}
	}
	return nil
}

// recorded is how a save appears in a recording: as an action, so that a failure is
// where an agent looks for one, with the change it saves as its cause.
func (k *keeper[T]) recorded(cause uint64) queuedAction {
	item := queuedAction{Action: Action{Name: "keep"}, cause: cause, captured: capturedAction{in: k.ref.Get()}}
	if recording := recordingOf(k.ref); recording != nil {
		item.captured.secret, item.captured.arg = recording.Secret(), recording.labelled()
	}
	return item
}

// settleKeeps waits for saves in progress and queued actions, for up to limit, and
// reports whether they finished. An action may be saving what the window showed.
func settleKeeps(limit time.Duration) bool {
	deadline := time.Now().Add(limit)
	for keeping.Load() > 0 || actionsBusy() {
		if !time.Now().Before(deadline) {
			return false
		}
		runtime.Gosched()
		time.Sleep(time.Millisecond)
	}
	return true
}

// actionsBusy reports whether any window's action queue has work.
func actionsBusy() bool {
	busy := false
	sharedStates.Range(func(_, value any) bool {
		state := value.(*sharedState)
		state.mu.Lock()
		busy = state.working || len(state.pending) > 0
		state.mu.Unlock()
		return !busy
	})
	return busy
}

// noteUsed records the UI that last ran work. Call it on the UI thread.
func (ui *UI) noteUsed() {
	key := weak.Make(ui)
	lastUsed.Store(&key)
}

// reportTo reports a failure from any goroutine, in one of the given windows if it
// can, as nothing else says which window it belongs to.
func reportTo(windows []weak.Pointer[UI], failure *ActionError) {
	view := reportingUI(windows)
	if view == nil || !view.Post(func() {
		report := view.actionReporter()
		go report(failure)
	}) {
		log.Printf("ui: %v", failure)
	}
}

// reportingUI finds an open UI. It prefers one of windows, the last used of them if
// that is one, then the last one used, and then one with a host. Only pointer values
// are used, and each UI's sharedState.
func reportingUI(windows []weak.Pointer[UI]) *UI {
	open := func(view *UI) bool {
		held, ok := sharedStates.Load(weak.Make(view))
		if !ok {
			return false
		}
		state := held.(*sharedState)
		state.mu.Lock()
		defer state.mu.Unlock()
		return !state.closed
	}
	last := lastUsed.Load()
	if last != nil && slices.Contains(windows, *last) {
		if view := last.Value(); view != nil && open(view) {
			return view
		}
	}
	for _, key := range windows {
		if view := key.Value(); view != nil && open(view) {
			return view
		}
	}
	if last != nil {
		if view := last.Value(); view != nil && open(view) {
			return view
		}
	}
	var found *UI
	sharedStates.Range(func(key, value any) bool {
		view := key.(weak.Pointer[UI]).Value()
		if view == nil || !open(view) {
			return true
		}
		state := value.(*sharedState)
		state.mu.Lock()
		hosted := state.wake != nil
		state.mu.Unlock()
		if found == nil || hosted {
			found = view
		}
		return !hosted
	})
	return found
}

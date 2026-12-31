package textinput

import (
	"slices"
	"sync/atomic"
)

// Target identifies one editing target across successive committed sessions.
// Use NewTarget for each new target incarnation, and retain it while that target
// exists. The zero value preserves the legacy unnamed-target behavior.
type Target struct{ id uint64 }

var nextTarget atomic.Uint64

// NewTarget allocates an identity independent of application strings or pointers.
func NewTarget() Target {
	id := nextTarget.Add(1)
	if id == 0 {
		panic("textinput: target identity exhausted")
	}
	return Target{id: id}
}

func (s *textInputEvents) selectTarget(target Target) bool {
	s.m.Lock()
	defer s.m.Unlock()
	changed := s.target != target
	s.target = target
	return changed
}

// pendingTargetStates reports edits already received for this named target but
// not yet applied by Composer. Reseeding now would replace newer platform text
// with the application's intermediate state. Abandoning a target clears these
// states before selecting its successor.
func (s *textInputEvents) pendingTargetStates() bool {
	s.m.Lock()
	defer s.m.Unlock()
	return s.target.id != 0 && len(s.queuedStates) > 0 &&
		queuedStatesBelong(s.lastEndTick, s.queuedTick, s.currentTick())
}

// clearCompositions drops what was queued for a composition the platform has just
// discarded. Committed text stays: it is what was typed while the next session was
// starting, and a burst of keys is mostly that.
func (s *textInputEvents) clearCompositions() {
	s.m.Lock()
	defer s.m.Unlock()
	s.queuedStates = slices.DeleteFunc(s.queuedStates, func(state textInputState) bool {
		return !state.CommitKind.committed() && state.Command == nil
	})
}

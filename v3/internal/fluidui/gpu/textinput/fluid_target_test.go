package textinput

import "testing"

func TestTargetIdentityAndQueuedCommitBoundary(t *testing.T) {
	first, second := NewTarget(), NewTarget()
	if first == second || first == (Target{}) || second == (Target{}) {
		t.Fatal("target identities must be distinct and nonzero")
	}
	events := &textInputEvents{tick: func() int64 { return 10 }}
	if !events.selectTarget(first) || events.selectTarget(first) {
		t.Fatal("same target was not retained")
	}
	events.start()
	events.end()
	events.send(textInputState{Text: "one", CommitKind: commitRegular})
	events.send(textInputState{Text: "two", CommitKind: commitRegular})
	if !events.pendingTargetStates() {
		t.Fatal("queued edits must prevent platform reseeding")
	}
	for _, want := range []string{"one", "two"} {
		ch, end := events.start()
		s := &session{ch: ch, end: end, events: events}
		if err := s.Update(); err != nil {
			t.Fatal(err)
		}
		if !s.IsCommitted() || s.Commit().Text() != want {
			t.Fatalf("lost ordered commit %q", want)
		}
	}
	if events.pendingTargetStates() {
		t.Fatal("drained target cannot suppress caller reseeding")
	}
	events.send(textInputState{Text: "abandoned", CommitKind: commitRegular})
	if !events.selectTarget(second) {
		t.Fatal("successor must abandon target")
	}
	// startSession invokes abandonTarget immediately on this transition.
	events.clearQueue()
	if events.pendingTargetStates() {
		t.Fatal("cancelled target left pending edits")
	}
	events.send(textInputState{Text: "legacy", CommitKind: commitRegular})
	events.selectTarget(Target{})
	if events.pendingTargetStates() {
		t.Fatal("unnamed callers changed legacy reseeding behavior")
	}
}

// TestBurstOfCommitsSurvivesTheNextSession is keys arriving faster than sessions
// restart: a password manager, a text expander or an agent. macOS discards marked
// text as a session starts, which is no reason to discard what was committed.
func TestBurstOfCommitsSurvivesTheNextSession(t *testing.T) {
	events := &textInputEvents{tick: func() int64 { return 10 }}
	first, end := events.start()
	events.send(textInputState{Text: "a", CommitKind: commitRegular})
	events.end()
	for _, text := range []string{"b", "c"} {
		events.send(textInputState{Text: text, CommitKind: commitRegular})
	}
	events.send(textInputState{Text: "composing"})
	events.send(textInputState{Text: "d", CommitKind: commitRegular})
	s := &session{ch: first, end: end, events: events}
	if err := s.Update(); err != nil || !s.IsCommitted() || s.Commit().Text() != "a" {
		t.Fatalf("first commit: %v", err)
	}
	for _, want := range []string{"b", "c", "d"} {
		events.clearCompositions() // what starting a session does on macOS
		ch, end := events.start()
		next := &session{ch: ch, end: end, events: events}
		if err := next.Update(); err != nil {
			t.Fatal(err)
		}
		if !next.IsCommitted() || next.Commit().Text() != want {
			t.Fatalf("lost %q", want)
		}
	}
	if events.pendingTargetStates() {
		t.Fatal("a discarded composition stayed queued")
	}
}

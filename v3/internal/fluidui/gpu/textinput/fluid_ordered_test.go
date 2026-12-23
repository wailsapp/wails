//go:build !js

package textinput

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hostinput"
	"testing"
)

// These unit tests do not start a renderer or guest runtime.

func orderedTestSession(t *testing.T, before, after string, state textInputState) *session {
	t.Helper()
	events := &textInputEvents{tick: func() int64 { return 1 }}
	events.selectTarget(NewTarget())
	ch, end := events.start()
	s := &session{ch: ch, end: end, events: events, textBeforeCaret: before, textAfterCaret: after}
	events.send(state)
	t.Cleanup(s.Cancel)
	return s
}

func TestOrderedSessionDefersCompletelyPublishedFutureState(t *testing.T) {
	stream := hostinput.Register()
	defer stream.Close()
	boundary := stream.Drain(nil).Before
	s := orderedTestSession(t, "old", "", textInputState{Text: "X", CommitKind: commitRegular})
	if err := s.updateBefore(boundary); err != nil {
		t.Fatal(err)
	}
	if s.IsCommitted() {
		t.Fatal("future text consumed by prior snapshot")
	}
	if err := s.updateBefore(stream.Drain(nil).Before); err != nil {
		t.Fatal(err)
	}
	if !s.IsCommitted() || s.Commit().Text() != "X" {
		t.Fatal("deferred state was lost")
	}
}

func TestOrderedCommandIsAnEditingBoundary(t *testing.T) {
	stream := hostinput.Register()
	defer stream.Close()
	s := orderedTestSession(t, "old", "", textInputState{Command: &Command{Scope: 9, Code: "KeyA", Control: true}})
	batch := stream.Drain(nil)
	if len(batch.Events) != 1 || !batch.Events[0].PhysicalCommand {
		t.Fatal("missing physical command mirror")
	}
	if err := s.updateBefore(batch.Before); err != nil {
		t.Fatal(err)
	}
	if s.command == nil || !s.IsClosed() || s.IsCommitted() || s.command.Sequence != batch.Events[0].Sequence {
		t.Fatal("command was treated as text or lost ordering")
	}
}

func TestOrderedRelativeEditRequiresExactNonzeroContext(t *testing.T) {
	for _, tc := range []struct {
		name, before, after, text, expectedBefore, expectedAfter, removed string
		start, end                                                        int
		want                                                              bool
	}{
		{name: "insert-at-renderer-selection", before: "fresh", after: "tail", text: "é", expectedBefore: "old", want: true},
		{name: "matching-unicode-delete", before: "aé", after: "tail", expectedBefore: "aé", expectedAfter: "tail", removed: "é", start: -2, want: true},
		{name: "different-context-same-removed-byte", before: "bé", after: "tail", expectedBefore: "aé", expectedAfter: "tail", removed: "é", start: -2},
		{name: "split-utf8", before: "aé", after: "tail", expectedBefore: "aé", expectedAfter: "tail", removed: "\xa9", start: -1},
		{name: "out-of-bounds", before: "a", expectedBefore: "a", start: -2},
		{name: "invalid-insert", before: "a", text: "\xff"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := orderedTestSession(t, tc.before, tc.after, textInputState{Text: tc.text, CommitKind: commitRegular, CommandRelative: true, ExpectedBefore: tc.expectedBefore, ExpectedAfter: tc.expectedAfter, ExpectedRemoved: tc.removed, ReplacementStartInBytes: tc.start, ReplacementEndInBytes: tc.end})
			if err := s.Update(); err != nil {
				t.Fatal(err)
			}
			if s.IsCommitted() != tc.want {
				t.Fatalf("committed=%v want%v", s.IsCommitted(), tc.want)
			}
		})
	}
}

func TestOrderedRevocationDropsNativeCompositionAndCommit(t *testing.T) {
	stream := hostinput.Register()
	defer stream.Close()
	s := orderedTestSession(t, "old", "", textInputState{Text: "stale", CommitKind: commitRegular})
	hostinput.Cancel()
	if err := s.Update(); err != nil {
		t.Fatal(err)
	}
	if s.IsCommitted() || !s.IsClosed() {
		t.Fatal("revoked native state survived")
	}
}

func TestOrderedCommitCallbackRevocationStopsEarlierPublishedNativeStates(t *testing.T) {
	stream := hostinput.Register()
	defer stream.Close()
	events := &textInputEvents{tick: func() int64 { return 1 }}
	events.selectTarget(NewTarget())
	ch, end := events.start()
	first := &session{ch: ch, end: end, events: events}
	events.send(textInputState{Text: "first", CommitKind: commitRegular})
	events.send(textInputState{Text: "second", CommitKind: commitRegular})
	boundary := stream.Drain(nil).Before
	commits, starts := 0, 0
	composer := &Composer{s: first, OnCommit: func(*Commit) { commits++; hostinput.Cancel() }, OnNewSession: func() *SessionOptions { starts++; return &SessionOptions{Target: NewTarget()} }}
	if _, err := composer.UpdateBefore(boundary); err != nil {
		t.Fatal(err)
	}
	if commits != 1 || starts != 0 || composer.s != nil {
		t.Fatalf("revoked callback drained/renewed native owner: commits=%d starts=%d", commits, starts)
	}
}

func TestOrderedCommitCallbackReplacementDoesNotRenewOldComposer(t *testing.T) {
	stream := hostinput.Register()
	defer stream.Close()
	first := orderedTestSession(t, "old", "", textInputState{Text: "first", CommitKind: commitRegular})
	boundary := stream.Drain(nil).Before
	starts := 0
	var successor *hostinput.Stream
	composer := &Composer{s: first, OnCommit: func(*Commit) { successor = hostinput.Register() }, OnNewSession: func() *SessionOptions { starts++; return nil }}
	if _, err := composer.UpdateBefore(boundary); err != nil {
		t.Fatal(err)
	}
	defer successor.Close()
	if starts != 0 || composer.s != nil || !successor.Active() {
		t.Fatal("old composer crossed registration boundary")
	}
}

func TestOrderedRejectedCommandPreservesPopulatedSuccessor(t *testing.T) {
	for _, replaceRegistration := range []bool{false, true} {
		t.Run(map[bool]string{false: "target-only", true: "registration-and-target"}[replaceRegistration], func(t *testing.T) {
			stream := hostinput.Register()
			defer stream.Close()
			events := &theTextInput.events
			events.clearQueue()
			events.selectTarget(NewTarget())
			ch, end := events.start()
			current := &session{ch: ch, end: end, events: events, nativeCommands: true}
			events.setActiveSession(current)
			events.send(textInputState{Command: &Command{Scope: events.commandScope(), Code: "KeyA", Control: true}})
			boundary := stream.Drain(nil).Before
			var successor *session
			var nextStream *hostinput.Stream
			composer := &Composer{s: current, OnCommand: func(Command) bool {
				if replaceRegistration {
					nextStream = hostinput.Register()
				}
				events.clearQueue()
				events.selectTarget(NewTarget())
				next, end := events.start()
				successor = &session{ch: next, end: end, events: events}
				events.setActiveSession(successor)
				events.send(textInputState{Text: "first", CommitKind: commitRegular})
				events.end()
				events.send(textInputState{Text: "queued successor", CommitKind: commitRegular})
				return false
			}}
			t.Cleanup(func() {
				if successor != nil {
					successor.Cancel()
				}
				if nextStream != nil {
					nextStream.Close()
				}
				events.clearQueue()
				events.selectTarget(Target{})
			})
			if _, err := composer.UpdateBefore(boundary); err != nil {
				t.Fatal(err)
			}
			if successor == nil || events.getActiveSession() != successor || !events.pendingTargetStates() {
				t.Fatal("old rejected command abandoned successor states")
			}
		})
	}
}

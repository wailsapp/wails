package testenv

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// heldRecorder is a testing.TB that records a failure instead of stopping the
// test, so the helper's failing path can be checked.
type heldRecorder struct {
	testing.TB
	failed string
}

func (r *heldRecorder) Helper() {}
func (r *heldRecorder) Fatalf(format string, args ...any) {
	r.failed = fmt.Sprintf(format, args...)
}

func TestReturnsWhileHeldWaitsForTheCall(t *testing.T) {
	gate := make(chan struct{})
	defer close(gate)
	ran := false
	ReturnsWhileHeld(t, "a call that doesn't need the gate", func() { ran = true })
	if !ran {
		t.Fatal("ReturnsWhileHeld returned before the call did")
	}
}

func TestReturnsWhileHeldFailsACallThatWaitsOnTheGate(t *testing.T) {
	gate := make(chan struct{})
	defer close(gate)
	r := &heldRecorder{TB: t}
	returnsWhileHeld(r, "an edit", func() { <-gate }, 20*time.Millisecond)
	if !strings.Contains(r.failed, "an edit didn't return while the test held") || !strings.Contains(r.failed, "it waits on it") {
		t.Fatalf("a call blocked on the gate failed with %q", r.failed)
	}
}

func TestHangBoundStopsBeforeTheTestDeadline(t *testing.T) {
	if bound := hangBound(t); bound <= 0 || bound > HangBound {
		t.Fatalf("hang bound = %s, want (0, %s]", bound, HangBound)
	}
	if deadline, ok := t.Deadline(); ok && time.Until(deadline) > HangBound+10*time.Second && hangBound(t) != HangBound {
		t.Fatalf("hang bound = %s with %s left, want %s", hangBound(t), time.Until(deadline), HangBound)
	}
}

func TestReturnsBeforeReleaseRunsOnTheTestGoroutine(t *testing.T) {
	released := false
	ran := false
	ReturnsBeforeRelease(t, "a press", func() { ran = true }, func() { released = true })
	if !ran || released {
		t.Fatalf("ran %v, released %v: want the call run and nothing released", ran, released)
	}
}

func TestReturnsBeforeReleaseFailsACallThatWaits(t *testing.T) {
	gate := make(chan struct{})
	r := &heldRecorder{TB: t}
	returnsBeforeRelease(r, "a press", func() { <-gate }, func() { close(gate) }, 20*time.Millisecond)
	if !strings.Contains(r.failed, "a press didn't return while the test held") || !strings.Contains(r.failed, "only once the test let go") {
		t.Fatalf("a press blocked on the gate failed with %q", r.failed)
	}
}

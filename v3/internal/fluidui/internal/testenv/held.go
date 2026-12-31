package testenv

import (
	"sync/atomic"
	"testing"
	"time"
)

// HangBound is the longest ReturnsWhileHeld waits for a call. It is a bound
// on a hang, not on speed: a call that waits on what the test holds never
// returns while it is held, however long the test waits.
const HangBound = 2 * time.Minute

// ReturnsWhileHeld runs call on its own goroutine while the test holds
// something call must not wait for (a build gate, a blocked save, a scan
// that waits on a channel) and waits for call to return. It fails the test,
// naming what, when call hasn't returned within HangBound or before the
// test's own deadline, whichever is sooner: a call that waits on what the
// test holds never returns while it is held. It never passes or fails on how
// fast call is. Under a loaded machine an edit can take seconds, and a test
// that bounded the wall time measured the load.
//
// call runs on another goroutine, so it must not call t.Fatal; it reports
// through variables the caller reads after ReturnsWhileHeld returns.
func ReturnsWhileHeld(t testing.TB, what string, call func()) {
	t.Helper()
	returnsWhileHeld(t, what, call, hangBound(t))
}

func returnsWhileHeld(t testing.TB, what string, call func(), bound time.Duration) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		call()
	}()
	select {
	case <-done:
	case <-time.After(bound):
		t.Fatalf("%s didn't return while the test held what it must not wait for (waited %s): it waits on it", what, bound)
	}
}

// ReturnsBeforeRelease is ReturnsWhileHeld for a call that must run on the
// test's goroutine, because it uses t (a press through the test's helpers).
// The test holds something call must not wait for; release lets it go. If
// call hasn't returned within the hang bound, release is called so that call
// can return, and the test fails naming what: it returned only once the test
// let go. As with ReturnsWhileHeld, how fast call is never decides the test.
func ReturnsBeforeRelease(t testing.TB, what string, call func(), release func()) {
	t.Helper()
	returnsBeforeRelease(t, what, call, release, hangBound(t))
}

func returnsBeforeRelease(t testing.TB, what string, call func(), release func(), bound time.Duration) {
	t.Helper()
	var hung atomic.Bool
	watch := time.AfterFunc(bound, func() {
		hung.Store(true)
		release()
	})
	call()
	watch.Stop()
	if hung.Load() {
		t.Fatalf("%s didn't return while the test held what it must not wait for (waited %s): it returned only once the test let go", what, bound)
	}
}

// hangBound is HangBound, or less when the test's deadline comes sooner, so
// the failure names the call instead of the test binary's timeout.
func hangBound(t testing.TB) time.Duration {
	bound := HangBound
	if d, ok := t.(interface{ Deadline() (time.Time, bool) }); ok {
		if deadline, set := d.Deadline(); set {
			if left := time.Until(deadline) - 10*time.Second; left < bound {
				bound = max(left, time.Second)
			}
		}
	}
	return bound
}

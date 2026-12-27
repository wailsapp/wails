package testenv

import (
	"testing"
	"time"
)

// WaitBound is how long a test waits for an event it is owed: a status, a
// state, a reload, a launch, a notification. It is HangBound, or less when
// the test's own deadline comes sooner, so a missing event fails naming what
// the test waited for and what it saw instead of as the binary's timeout.
// Like HangBound it bounds a hang, not speed: an event that is coming
// arrives well inside it however loaded the machine is, and a fixed few
// seconds measured the load.
func WaitBound(t testing.TB) time.Duration {
	return hangBound(t)
}

package testenv

import (
	"testing"
	"time"
)

type fixedDeadline struct {
	testing.TB
	at time.Time
}

func (d fixedDeadline) Deadline() (time.Time, bool) { return d.at, true }

func TestWaitBoundIsTheHangBoundUpToTheDeadline(t *testing.T) {
	if got := WaitBound(fixedDeadline{t, time.Now().Add(time.Hour)}); got != HangBound {
		t.Fatalf("wait bound with an hour left = %s, want HangBound %s", got, HangBound)
	}
	if got := WaitBound(fixedDeadline{t, time.Now().Add(40 * time.Second)}); got > 30*time.Second || got < 29*time.Second {
		t.Fatalf("wait bound with 40s left = %s, want about 30s: it fails before the binary's timeout", got)
	}
	if got := WaitBound(fixedDeadline{t, time.Now()}); got != time.Second {
		t.Fatalf("wait bound at the deadline = %s, want 1s", got)
	}
}

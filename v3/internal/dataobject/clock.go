package dataobject

import (
	"sync/atomic"
	"time"
)

// clock is the one clock data reads as now: samples count their dates back from
// it, the data logic fills, stamps and compares with it, and a project's samples
// are seeded at it. It is the machine's clock unless SetClock pinned it.
var clock atomic.Pointer[func() time.Time]

// Now is what data reads as now: the machine's clock, or the one SetClock pinned.
func Now() time.Time {
	if now := clock.Load(); now != nil {
		return (*now)()
	}
	return time.Now()
}

// SetClock makes now the clock data reads until restore is called, so a test that
// compares what it shows with today's date does not move as today does, and can run
// a year ahead. Nil is the machine's clock.
func SetClock(now func() time.Time) (restore func()) {
	before := clock.Load()
	if now == nil {
		clock.Store(nil)
	} else {
		clock.Store(&now)
	}
	return func() { clock.Store(before) }
}

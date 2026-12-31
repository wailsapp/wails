package datalogic

import (
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// Now is the time the data logic reads as now: dataobject's one clock, which
// samples, Preview and seeding read too.
func Now() time.Time { return dataobject.Now() }

// SetClock pins the one clock until restore is called, so that a test comparing
// what it shows with today's date does not move as today does. Nil is the
// machine's clock.
func SetClock(now func() time.Time) (restore func()) { return dataobject.SetClock(now) }

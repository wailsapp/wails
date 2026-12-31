package datasamples

import (
	"testing"
	"time"
)

// portClocks are the days the ledger tests generate rows on: month ends and
// starts, a leap day and Christmas.
var portClocks = []time.Time{
	time.Date(2027, time.January, 1, 8, 30, 0, 0, time.Local),
	time.Date(2027, time.January, 31, 17, 0, 0, 0, time.Local),
	time.Date(2028, time.February, 29, 12, 0, 0, 0, time.Local),
	time.Date(2026, time.December, 25, 9, 45, 0, 0, time.Local),
}

// onClock runs f with the rule clock at now.
func onClock(t *testing.T, now time.Time, f func(t *testing.T)) {
	t.Helper()
	previous := ruleNow
	ruleNow = func() time.Time { return now }
	defer func() { ruleNow = previous }()
	t.Run(now.Format("2006-01-02"), f)
}

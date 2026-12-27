package testenv

import (
	"testing"
	"time"
)

// TestClockShiftReadsYearsAndDurations: 1y and -2y are 365-day years,
// a Go duration reads as one, and anything else is refused.
func TestClockShiftReadsYearsAndDurations(t *testing.T) {
	for text, want := range map[string]time.Duration{"1y": 365 * 24 * time.Hour, "-2y": -2 * 365 * 24 * time.Hour, "4380h": 4380 * time.Hour} {
		if got, err := parseClockShift(text); err != nil || got != want {
			t.Errorf("%s reads %v, %v; want %v", text, got, err, want)
		}
	}
	for _, text := range []string{"1.5y", "soon", "y"} {
		if _, err := parseClockShift(text); err == nil {
			t.Errorf("%s reads as a shift", text)
		}
	}
	t.Setenv(ClockShiftEnv, "")
	if ClockShift() != 0 {
		t.Error("an unset shift moves the clock")
	}
}

package testenv

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// ClockShiftEnv moves the clock the Constructor tests read. Set it
// to a duration (8760h) or a number of years (1y, 2y) and each test binary's
// TestMain moves constructor's rule clock ahead by that much, so a run shows
// which tests expect today to be the day they were written:
//
//	CONSTRUCTOR_TEST_CLOCK_SHIFT=1y go test ./constructor/... ./cmd/constructor/
//
// A test that pins its own clock (SetRuleClock) is unaffected. Unset, the
// tests read the computer's clock as before.
const ClockShiftEnv = "CONSTRUCTOR_TEST_CLOCK_SHIFT"

// ClockShift is how far ClockShiftEnv moves the clock: zero when it is unset.
// A value it can't read stops the run, so a typo never passes as unshifted.
func ClockShift() time.Duration {
	text := strings.TrimSpace(os.Getenv(ClockShiftEnv))
	if text == "" {
		return 0
	}
	shift, err := parseClockShift(text)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s=%q: %v\n", ClockShiftEnv, text, err)
		os.Exit(2)
	}
	return shift
}

// ShiftedClock is the computer's clock moved by shift.
func ShiftedClock(shift time.Duration) func() time.Time {
	return func() time.Time { return time.Now().Add(shift) }
}

// parseClockShift reads 1y or -2y (365 days a year) or a Go duration.
func parseClockShift(text string) (time.Duration, error) {
	if years, ok := strings.CutSuffix(text, "y"); ok {
		n, err := strconv.Atoi(years)
		if err != nil {
			return 0, fmt.Errorf("want a whole number of years (1y) or a duration (8760h)")
		}
		return time.Duration(n) * 365 * 24 * time.Hour, nil
	}
	return time.ParseDuration(text)
}

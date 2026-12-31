package expr

import (
	"strings"
	"time"
)

// A clock change's skipped hour. add_days and add_months work on a
// date and time as written, its wall clock:
// 2027-10-02 02:30 plus a day is 2027-10-03 02:30 in Sydney too, where the
// clocks go from 02:00 to 03:00 that night, and 2027-10-03 02:30 plus no
// days stays 02:30. Reading the date in local time would move a time in the
// skipped hour an hour on (03:30). Times that exist are unchanged, and hours
// still counts the instants between two times, so a day with a clock change
// has 23 or 25 hours; a comparison with the clock reads the written time's
// instant, the skipped hour's as the hour after.

// wallClock is text, a date Date reads, as written: read in UTC, which no
// clock change skips or repeats, unless the text gives its own offset or Z,
// which is kept.
func wallClock(text string) (time.Time, bool) {
	text = strings.TrimSpace(text)
	for _, layout := range dateLayouts {
		if when, err := time.ParseInLocation(layout, text, time.UTC); err == nil {
			return when, true
		}
	}
	return time.Time{}, false
}

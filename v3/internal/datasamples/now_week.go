package datasamples

import "time"

// weekStartOf is the first day of when's week at midnight, in when's
// location: ${now.weekStart}. Weeks start on setting, the
// project's weekStart (week_start.go), as a chart's weeks
// do (chartBucketStart), so "done_on >= now.weekStart" counts the same days
// a weekly chart's last bar does.
func weekStartOf(when time.Time, setting string) time.Time {
	return weekStartOn(when, WeekStartDay(setting))
}

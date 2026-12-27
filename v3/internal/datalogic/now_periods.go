package datalogic

import "time"

// A data file's computed values, checks and rules read the days a period starts and
// ends on, as a view's where does: now.weekStart and now.weekEnd, now.monthStart and
// now.monthEnd, now.quarterStart and now.quarterEnd, and now.yearStart and now.yearEnd,
// each a date, on the clock the expression runs on, so Preview's clock moves them. A
// week starts on Monday, as a view's where, its This week preset and a table grouped
// by week start it, so that a view and a computed value agree on what this week is;
// a quarter starts where a grouped table's quarters do.

// dataPeriod is the date of a period's first or last day that name reads, from moment.
func dataPeriod(name string, moment time.Time) (string, bool) {
	return nowPeriod(name, moment) // date_presets.go
}

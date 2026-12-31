package expr

import (
	"fmt"
	"time"
)

// Working days. workdays(from, to)
// is how many Monday-to-Friday days two dates span, both included, so a
// week's leave from Monday 17 May to Friday 21 May is 5 and two weeks are
// 10, where days(from, to) + 1 counted the weekend between them too. A date
// and time counts from its day, as days does; a null date is null, read in
// order, and a value that isn't a date fails. When to is before from it is
// the working days from to to from, negative, as days is. A working week
// and holidays are its optional third and fourth arguments
// (workdays_week.go).

func init() {
	functions["workdays"] = function{2, 4, "two dates, from and to, then optionally the working week and holidays: workdays(starts_on, ends_on) is how many Monday-to-Friday days they span, both included; workdays(starts_on, ends_on, \"Sun-Thu\", holidays.date) counts Sunday to Thursday and skips the holidays table's dates"}
	Functions = append(Functions, "workdays")
}

// evalWorkdays is workdays(from, to) of args.
func (n *callNode) evalWorkdays(args []any) (any, error) {
	var dates [2]time.Time
	for i, arg := range args {
		if isNull(arg) {
			return nil, nil
		}
		when, ok := Date(arg)
		if !ok {
			return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("workdays needs dates like 2026-12-24; %s is not one", describe(arg))}
		}
		dates[i] = time.Date(when.Year(), when.Month(), when.Day(), 0, 0, 0, 0, time.UTC)
	}
	from, to := dates[0], dates[1]
	if to.Before(from) {
		return -float64(workdaysBetween(to, from)), nil
	}
	return float64(workdaysBetween(from, to)), nil
}

// workdaysBetween is the Monday-to-Friday days from from to to, both
// included, from not after to: five a whole week, then the days left over
// counted from from's weekday, so a span of millennia costs no more than a
// day's.
func workdaysBetween(from, to time.Time) int64 {
	span := daysApart(from, to) + 1
	count := span / 7 * 5
	day := from.Weekday()
	for i := int64(0); i < span%7; i++ {
		if d := (day + time.Weekday(i)) % 7; d != time.Saturday && d != time.Sunday {
			count++
		}
	}
	return count
}

// daysApart is how many days from, a UTC midnight, is before to, another,
// counted in seconds: to.Sub(from) holds no more than about 292 years.
func daysApart(from, to time.Time) int64 {
	return (to.Unix() - from.Unix()) / (24 * 60 * 60)
}

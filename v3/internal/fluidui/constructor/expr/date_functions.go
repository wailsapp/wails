package expr

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// Date arithmetic. An expression could
// count the days between two dates but never make one: a maintenance task's
// next due date (the last done date plus every N days or months) and a
// shift's hours (from its start to its end) couldn't be computed, so the
// agent stored a duration beside the start and end, and wrote a month as 30
// days, which put a task due on the 19th in the week ending the 18th.
//
//   - add_days(date, n) is the date n days on (or back, for a negative n);
//   - add_months(date, n) is the same day n months on, or the month's last
//     day when it has fewer days (31 January plus a month is 28 or 29
//     February, as a monthly bill falls due);
//   - hours(from, to) is the hours from one date and time to another, with
//     its fraction (09:00 to 12:30 is 3.5).
//
// add_days and add_months keep the time of a date and time, write the result
// as the date was written (2027-04-05, or 2027-04-05 09:00), and give a
// whole n: add_days(d, 1.5) moves two days, as round does. A null date or n
// is null, as days' is.

func init() {
	functions["add_days"] = function{2, 2, "a date and a number of days: add_days(last_done, 7) is the date a week after last_done"}
	functions["add_months"] = function{2, 2, "a date and a number of months: add_months(last_done, 3) is the same day three months on, or that month's last day"}
	functions["hours"] = function{2, 2, "two dates and times, from and to: hours(starts_at, ends_at) is how many hours a shift lasts"}
	Functions = append(Functions, "add_days", "add_months", "hours")
}

// dateFunctions are the functions that read dates, besides days.
var dateFunctions = map[string]bool{"add_days": true, "add_months": true, "hours": true}

// checkDate is the type of a call to one of dateFunctions, with argTypes
// its arguments' types.
func (n *callNode) checkDate(argTypes []Type) (Type, error) {
	wants := []Type{DateType, NumberType}
	result := DateType
	if n.fn == "hours" {
		wants, result = []Type{DateType, DateType}, NumberType
	}
	for i, t := range argTypes {
		if t != Any && t != wants[i] {
			return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s needs %s and %s, and %s is %s", n.fn, wants[0], wants[1], sourceOf(n.args[i]), t)}
		}
	}
	if err := n.checkAddDaysHours(); err != nil {
		return Any, err // add_hours.go
	}
	return result, nil
}

// evalDate is the value of a call to one of dateFunctions with args.
func (n *callNode) evalDate(args []any) (any, error) {
	for _, arg := range args {
		if isNull(arg) {
			return nil, nil
		}
	}
	from, ok := Date(args[0])
	if !ok {
		return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s needs a date like 2026-12-24; %s is not one", n.fn, describe(args[0]))}
	}
	if n.fn == "hours" {
		to, ok := Date(args[1])
		if !ok {
			return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("hours needs a date like 2026-12-24 09:30; %s is not one", describe(args[1]))}
		}
		return to.Sub(from).Hours(), nil
	}
	number, null, ok := Number(args[1])
	if !ok {
		return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s needs a number; %s is not one", n.fn, describe(args[1]))}
	}
	if null {
		return nil, nil
	}
	if n.fn == "add_hours" {
		return addHoursValue(from, args[0].(string), number), nil // add_hours.go
	}
	count := int(math.Round(number))
	if wall, ok := wallClock(args[0].(string)); ok {
		from = wall // the wall clock, as written (date_wall_clock.go)
	}
	var when time.Time
	if n.fn == "add_days" {
		when = from.AddDate(0, 0, count)
	} else {
		when = AddMonths(from, count)
	}
	return when.Format(writtenLayout(args[0].(string))), nil
}

// dateArithmeticHint is what a refusal of arithmetic with op on a date
// adds: the functions that do what it meant. The hint for - once
// named days alone, and round 11's agent took days(starts_at, ends_at) * 24
// for a shift's hours, which read 0.
func dateArithmeticHint(op string) string {
	switch op {
	case "-":
		return "; days(from, to) counts the days between two dates, and hours(from, to) the hours between two dates and times"
	case "+":
		return "; add_days(date, n) and add_months(date, n) make the date n days or months on, and add_hours(when, n) the date and time n hours on; a length of time after a date or time says the same, such as starts_at + 2h, starts_at - 30m or due_on + 14d" // durations.go
	}
	return ""
}

// AddMonths is when moved n calendar months, on the same day of the month or
// on the last day of a month too short for it.
func AddMonths(when time.Time, n int) time.Time {
	first := time.Date(when.Year(), when.Month(), 1, when.Hour(), when.Minute(), when.Second(), when.Nanosecond(), when.Location()).AddDate(0, n, 0)
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(when.Day(), last)-1)
}

// writtenLayout is the layout text, a date as Date reads it, is written in:
// a date alone, a date and time to the minute, or to the second.
func writtenLayout(text string) string {
	text = strings.TrimSpace(text)
	switch {
	case len(text) <= len("2006-01-02"):
		return "2006-01-02"
	case len(text) == len("2006-01-02 15:04"):
		return "2006-01-02 15:04"
	}
	return "2006-01-02 15:04:05"
}

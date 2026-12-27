package expr

import (
	"fmt"
	"time"
)

// Age. A patient's or member's age was
// nowhere: born_on gets no periods, and days(born_on,
// now.date) / 365 drifts a day every four years.
//
//   - years(from, to) is the whole years from one date to the other, by
//     their calendar dates as days reads them: a year is reached on the
//     same month and day, so 2000-06-15 to 2026-06-14 is 25 and to
//     2026-06-15 26. Someone born on 29 February turns a year older on 1
//     March in a year without one (28 February is still the year before),
//     and on 29 February in a leap year. When to is before from it is the
//     whole years from to to from, negative, as days is. A null date is
//     null, read in order, and a value that isn't a date fails.
//   - age(date) is years(date, now.date): the whole years to today on the
//     rule clock, read as the name now.date is, so whatever asks whether an
//     expression reads the clock (app.start's totals at a now) finds it.
//
// Both read the dates days reads, wherever the expression runs: Preview, the
// canvas and a built app all evaluate it here, in Go.

func init() {
	functions["years"] = function{2, 2, "two dates, from and to: years(born_on, now.date) is how many whole years from one to the other, a person's age"}
	functions["age"] = function{1, 1, "a date: age(born_on) is the whole years from it to today, years(born_on, now.date)"}
	Functions = append(Functions, "years", "age")
}

// yearsCall reports whether fn counts whole years: years, or age.
func yearsCall(fn string) bool { return fn == "years" || fn == "age" }

// withAgeClock is call with age's second date, now.date, read as the
// expression's other names are, so it is the rule clock's and an
// expression reading age reads the clock.
func withAgeClock(call *callNode) *callNode {
	if call.fn == "age" && len(call.args) == 1 {
		call.args = append(call.args, &nameNode{path: []string{"now", "date"}, pos: call.pos})
	}
	return call
}

// evalYears is years(from, to), or age(date) with now.date, of args.
func (n *callNode) evalYears(args []any) (any, error) {
	var dates [2]time.Time
	for i, arg := range args {
		if isNull(arg) {
			return nil, nil
		}
		when, ok := Date(arg)
		if !ok {
			return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s needs dates like 2026-12-24; %s is not one", n.fn, describe(arg))}
		}
		dates[i] = time.Date(when.Year(), when.Month(), when.Day(), 0, 0, 0, 0, time.UTC)
	}
	return float64(wholeYears(dates[0], dates[1])), nil
}

// wholeYears is the whole years from from to to, negative when to is
// before from.
func wholeYears(from, to time.Time) int {
	if to.Before(from) {
		return -wholeYears(to, from)
	}
	years := to.Year() - from.Year()
	if to.Month() < from.Month() || to.Month() == from.Month() && to.Day() < from.Day() {
		years--
	}
	return years
}

// Years is years(from, to) of two values, as an expression computes it: a
// number, nil, or the error the expression fails with.
func Years(from, to any) (any, error) {
	return (&callNode{fn: "years"}).evalYears([]any{from, to})
}

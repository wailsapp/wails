package expr

import (
	"fmt"
	"math"
	"time"
)

// evalDays is days(from, to) of args: the whole days from one date to the
// other, by their calendar dates, so a date and time counts from its day; a
// null date is null, read in order, and a value that isn't a date fails.
func (n *callNode) evalDays(args []any) (any, error) {
	var dates [2]time.Time
	for i, arg := range args {
		if isNull(arg) {
			return nil, nil
		}
		when, ok := Date(arg)
		if !ok {
			return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("days needs dates like 2026-12-24; %s is not one", describe(arg))}
		}
		dates[i] = when
	}
	from := time.Date(dates[0].Year(), dates[0].Month(), dates[0].Day(), 0, 0, 0, 0, time.UTC)
	to := time.Date(dates[1].Year(), dates[1].Month(), dates[1].Day(), 0, 0, 0, 0, time.UTC)
	return math.Round(to.Sub(from).Hours() / 24), nil
}

// Days is days(from, to) of two values, as an expression computes it: a
// number, nil, or the error the expression fails with (the
// generated app's constructor_days).
func Days(from, to any) (any, error) {
	return (&callNode{fn: "days"}).evalDays([]any{from, to})
}

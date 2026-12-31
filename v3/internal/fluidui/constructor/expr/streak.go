package expr

import (
	"fmt"
	"strings"
	"time"
)

// Streaks. streak(checkins.day), over the rows of a table that
// refer to this one, is how many days in a row have at least one of them:
// counted back from today, or from yesterday when today has none yet, so a
// streak lasts until a whole day goes by without one. A habit checked in
// today, yesterday and the day before has a streak of 3; one last checked
// in two days ago, 0. Dates are read as calendar days, a datetime's where
// it was written; nulls are skipped, and text that is not a date is an
// error. Today is the env's now.date.

func init() {
	functions["streak"] = function{1, 1, "a related table's date column: streak(checkins.day) is how many days in a row, up to today or yesterday, have one"}
	aggregateFunctions["streak"] = true
	Functions = append(Functions, "streak")
}

// Streak is how many consecutive calendar days up to today, or up to
// yesterday when today has none, days holds at least one of.
func Streak(days []time.Time, today time.Time) int {
	seen := make(map[string]bool, len(days))
	key := func(when time.Time) string { return when.Format("2006-01-02") }
	for _, day := range days {
		seen[key(day)] = true
	}
	day := time.Date(today.Year(), today.Month(), today.Day(), 12, 0, 0, 0, time.UTC)
	if !seen[key(day)] {
		day = day.AddDate(0, 0, -1)
	}
	count := 0
	for seen[key(day)] {
		count++
		day = day.AddDate(0, 0, -1)
	}
	return count
}

// evalStreak is streak of n's argument: a List of dates, or one date.
func (n *callNode) evalStreak(env Env) (any, error) {
	values, err := n.aggregateArgs(env)
	if err != nil {
		return nil, err
	}
	today := time.Now()
	if now, found := env([]string{"now", "date"}); found {
		if when, ok := Date(now); ok {
			today = when
		}
	}
	days := make([]time.Time, 0, len(values))
	for _, value := range values {
		if isNull(value) {
			continue
		}
		when, ok := Date(value)
		if !ok {
			return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("streak needs dates like 2026-12-24; %s is not one", describe(value))}
		}
		days = append(days, when)
	}
	return float64(Streak(days, today)), nil
}

// checkStreak checks streak's argument: a related table's column (a List),
// or a date.
func (n *callNode) checkStreak(types TypeEnv) (Type, error) {
	arg := n.args[0]
	var t Type
	if name, ok := arg.(*nameNode); ok {
		found := false
		if t, found = types(name.path); !found {
			return Any, &NameError{Name: strings.Join(name.path, "."), Pos: name.pos}
		}
	} else {
		var err error
		if t, err = arg.check(types); err != nil {
			return Any, err
		}
	}
	if t != Any && t != ListType && t != DateType {
		return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("streak counts days in a row from a related table's date column, such as streak(checkins.day); %s is %s", sourceOf(arg), t)}
	}
	return NumberType, nil
}

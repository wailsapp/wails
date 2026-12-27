package expr

import (
	"fmt"
	"strings"
	"time"
)

// A working week and holidays. workdays(from, to) counts Monday
// to Friday; two more arguments say which days are worked and which dates
// aren't:
//
//	workdays(starts_on, ends_on, "Sun-Thu")
//	workdays(starts_on, ends_on, "Mon-Fri", holidays.date)
//	workdays(starts_on, ends_on, "Mon-Fri", '2026-12-25, 2026-12-28')
//
// The week is text: days by their names or first three letters, and ranges
// that may wrap the weekend ("Mon-Fri", "Sun-Thu", "Mon-Thu, Sat", "Sat-Wed").
// It is written out, so a week that isn't one is an error when the
// expression is checked. A null week is Monday to Friday.
//
// The holidays are another table's date column, every row of it, read
// whether or not that table refers to this one (holidays.date: the Env
// resolves [TableRoot, table, column]), or dates written out, separated by
// commas. A holiday is taken off only when it falls inside the span on a
// working day, once however often it is listed; an empty holiday, or one
// that isn't a date, is skipped, so a half-filled holidays table counts
// what it has.

// TableRoot starts the path an Env resolves to every row's value of a
// table's column, [TableRoot, table, column], as a List, and a TypeEnv to
// that column's type: workdays' holidays read a table that needn't refer to
// the row.
const TableRoot = "\x00table"

// defaultWorkWeek is Monday to Friday.
var defaultWorkWeek = [7]bool{time.Monday: true, time.Tuesday: true, time.Wednesday: true, time.Thursday: true, time.Friday: true}

// weekdayNames are the days a working week names, by their first three
// letters.
var weekdayNames = map[string]time.Weekday{"sun": time.Sunday, "mon": time.Monday, "tue": time.Tuesday, "wed": time.Wednesday, "thu": time.Thursday, "fri": time.Friday, "sat": time.Saturday}

// ParseWorkWeek is the days text names: days and ranges, separated by
// commas or spaces, such as "Mon-Fri", "Sun-Thu" or "Mon-Thu, Sat".
func ParseWorkWeek(text string) ([7]bool, error) {
	var week [7]bool
	fields := strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\t' })
	for _, field := range fields {
		from, to, isRange := strings.Cut(field, "-")
		first, ok := weekday(from)
		last := first
		if ok && isRange {
			last, ok = weekday(to)
		}
		if !ok {
			return week, fmt.Errorf("a working week reads like \"Mon-Fri\" or \"Sun-Thu\": %q is not one", text)
		}
		for day := first; ; day = (day + 1) % 7 {
			week[day] = true
			if day == last {
				break
			}
		}
	}
	for _, worked := range week {
		if worked {
			return week, nil
		}
	}
	return week, fmt.Errorf("a working week reads like \"Mon-Fri\" or \"Sun-Thu\": %q names no day", text)
}

// weekday is the day name names: its first three letters or more, as in
// Mon or Monday.
func weekday(name string) (time.Weekday, bool) {
	name = strings.ToLower(strings.TrimSpace(name))
	if len(name) < 3 {
		return 0, false
	}
	day, ok := weekdayNames[name[:3]]
	if !ok {
		return 0, false
	}
	full := strings.ToLower(day.String())
	return day, strings.HasPrefix(full, name)
}

// holidayDates are the dates value holds, by day: text of dates separated
// by commas, a List of them (a table's column), or one. Nulls and text that
// isn't a date are skipped.
func holidayDates(value any) map[string]time.Time {
	out := map[string]time.Time{}
	var add func(value any)
	add = func(value any) {
		switch typed := value.(type) {
		case nil:
		case List:
			for _, item := range typed {
				add(item)
			}
		case string:
			for _, part := range strings.FieldsFunc(typed, func(r rune) bool { return r == ',' || r == ';' || r == '\n' }) {
				if when, ok := Date(part); ok {
					day := time.Date(when.Year(), when.Month(), when.Day(), 0, 0, 0, 0, time.UTC)
					out[day.Format("2006-01-02")] = day
				}
			}
		default:
			add(Text(typed))
		}
	}
	add(value)
	return out
}

// workdaysIn is the days of week from from to to, both included, from not
// after to, less the holidays among them that fall on a working day.
func workdaysIn(from, to time.Time, week [7]bool, holidays map[string]time.Time) int64 {
	span := daysApart(from, to) + 1 // workdays.go
	perWeek := int64(0)
	for _, worked := range week {
		if worked {
			perWeek++
		}
	}
	count := span / 7 * perWeek
	day := from.Weekday()
	for i := int64(0); i < span%7; i++ {
		if week[(day+time.Weekday(i))%7] {
			count++
		}
	}
	for _, holiday := range holidays {
		if !holiday.Before(from) && !holiday.After(to) && week[holiday.Weekday()] {
			count--
		}
	}
	return count
}

// evalWorkdaysWith is workdays(from, to, week, holidays?): its dates read as
// workdays(from, to) reads them, then the week and the holidays.
func (n *callNode) evalWorkdaysWith(env Env) (any, error) {
	args := make([]any, 0, len(n.args))
	for i, arg := range n.args {
		var value any
		var err error
		if i == 3 {
			value, err = n.workdaysHolidays(env)
		} else {
			value, err = arg.eval(env)
		}
		if err != nil {
			return nil, err
		}
		args = append(args, value)
	}
	return n.workdaysOf(args)
}

// workdaysHolidays is the value of workdays' fourth argument: every row of
// a table's column when it names one (holidays.date), else its value.
func (n *callNode) workdaysHolidays(env Env) (any, error) {
	arg := n.args[3]
	if name, ok := arg.(*nameNode); ok && len(name.path) == 2 {
		if value, found := env(append([]string{TableRoot}, name.path...)); found {
			return value, nil
		}
	}
	return arg.eval(env)
}

// workdaysOf is workdays of its arguments' values: two dates, then an
// optional week and holidays.
func (n *callNode) workdaysOf(args []any) (any, error) {
	var dates [2]time.Time
	for i, arg := range args[:2] {
		if isNull(arg) {
			return nil, nil
		}
		when, ok := Date(arg)
		if !ok {
			return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("workdays needs dates like 2026-12-24; %s is not one", describe(arg))}
		}
		dates[i] = time.Date(when.Year(), when.Month(), when.Day(), 0, 0, 0, 0, time.UTC)
	}
	week := defaultWorkWeek
	if len(args) > 2 && !isNull(args[2]) {
		text, ok := args[2].(string)
		if !ok {
			return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("workdays' working week is text such as \"Mon-Fri\"; %s is not", describe(args[2]))}
		}
		parsed, err := ParseWorkWeek(text)
		if err != nil {
			if len(n.args) > 2 && weekFromData(n.args[2]) { // a cell that isn't a week (workdays_column.go)
				return nil, nil
			}
			return nil, &Error{Pos: n.pos, Msg: "workdays: " + err.Error()}
		}
		week = parsed
	}
	var holidays map[string]time.Time
	if len(args) > 3 {
		holidays = holidayDates(args[3])
	}
	from, to := dates[0], dates[1]
	if to.Before(from) {
		return -float64(workdaysIn(to, from, week, holidays)), nil
	}
	return float64(workdaysIn(from, to, week, holidays)), nil
}

// checkWorkdaysWith checks workdays(from, to, week, holidays?): two dates,
// a working week written out (or a name holding text), and holidays that
// are a table's date column or dates written out.
func (n *callNode) checkWorkdaysWith(types TypeEnv) (Type, error) {
	for i, arg := range n.args[:2] {
		t, err := arg.check(types)
		if err != nil {
			return Any, err
		}
		if t != Any && t != DateType {
			return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("workdays needs dates, and %s is %s", sourceOf(n.args[i]), t)}
		}
	}
	if literal, ok := n.args[2].(*literalNode); ok && literal.text {
		if _, err := ParseWorkWeek(Text(literal.value)); err != nil {
			return Any, &Error{Pos: n.pos, Msg: "workdays: " + err.Error()}
		}
	} else if t, err := n.args[2].check(types); err != nil {
		return Any, err
	} else if t != Any && t != TextType {
		return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("workdays' working week is text such as \"Mon-Fri\", and %s is %s", sourceOf(n.args[2]), t)}
	}
	if len(n.args) < 4 {
		return NumberType, nil
	}
	arg := n.args[3]
	if literal, ok := arg.(*literalNode); ok && literal.text {
		for _, part := range strings.Split(Text(literal.value), ",") {
			if part = strings.TrimSpace(part); part == "" {
				continue
			}
			if _, ok := Date(part); !ok {
				return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("workdays' holidays are dates like 2026-12-25, separated by commas; %q is not one", part)}
			}
		}
		return NumberType, nil
	}
	if name, ok := arg.(*nameNode); ok && len(name.path) == 2 {
		if t, found := types(append([]string{TableRoot}, name.path...)); found {
			if t != Any && t != DateType && t != TextType {
				return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("workdays' holidays are a table's date column, and %s is %s", sourceOf(arg), t)}
			}
			return NumberType, nil
		}
	}
	t, err := arg.check(types)
	if err != nil {
		if _, isName := arg.(*nameNode); isName {
			return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("workdays' holidays are a table's date column, such as holidays.date, or dates written out, such as '2026-12-25, 2026-12-28'; %s is neither", sourceOf(arg))}
		}
		return Any, err
	}
	if t != Any && t != DateType && t != TextType && t != ListType {
		return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("workdays' holidays are dates, and %s is %s", sourceOf(arg), t)}
	}
	return NumberType, nil
}

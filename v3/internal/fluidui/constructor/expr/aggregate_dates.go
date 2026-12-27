package expr

import (
	"fmt"
	"strings"
	"time"
)

// Totals of dates. min and max of a related table's date or date
// and time column (max(movements.on), min(visits.on where kind = 'Check-up'))
// are the earliest and latest of its dates, as written (2026-12-20, or
// 2026-12-20 09:30): a date, typed as one, so it formats as a date, compares
// with now.date and reads in days() and add_days(). They went through the
// numbers path, which validated (a List's values are only known when they
// are read) and typed them as a number, then read empty, since a date is not
// a number. sum and avg of dates mean nothing: they are refused, at Check
// when the column's type is known and when the expression runs otherwise.

// dateTotal is n's total of values when one of them is a date: handled is
// false when none is, or when a value reads as neither a number nor a date,
// which total refuses with its own message.
func (n *callNode) dateTotal(values []any) (result any, handled bool, err error) {
	if n.fn == "count" {
		return nil, false, nil
	}
	var best any
	var bestAt time.Time
	dates, numbers := 0, 0
	for _, value := range values {
		if isNull(value) {
			continue
		}
		if _, _, ok := Number(value); ok {
			numbers++
			continue
		}
		when, ok := Date(value)
		if !ok {
			return nil, false, nil
		}
		dates++
		if best == nil || n.fn == "min" && when.Before(bestAt) || n.fn == "max" && when.After(bestAt) {
			best, bestAt = value, when
		}
	}
	if dates == 0 {
		return nil, false, nil
	}
	if n.fn != "min" && n.fn != "max" {
		return nil, true, &Error{Pos: n.pos, Msg: dateTotalMessage(n.fn, "")}
	}
	if numbers > 0 {
		return nil, true, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s mixes dates and numbers; give it only dates, or only numbers", n.fn)}
	}
	return best, true, nil
}

// dateTotalMessage is the message for sum or avg of dates, source the
// values' name or expression, when known.
func dateTotalMessage(fn, source string) string {
	what := "dates"
	if source != "" {
		what = source + ", which are dates"
	}
	return fmt.Sprintf("%s can't total %s; use min or max for the earliest or latest, count for how many, or days(from, to) for the days between two of them", fn, what)
}

// checkDateTotal types a total whose values are of type value: min and max
// of dates are a date; sum and avg of dates are refused. handled is false
// for values of any other type.
func (n *callNode) checkDateTotal(value Type, source string) (t Type, handled bool, err error) {
	if value != DateType || n.fn == "count" {
		return Any, false, nil
	}
	if n.fn == "min" || n.fn == "max" {
		return DateType, true, nil
	}
	return Any, true, &Error{Pos: n.pos, Msg: dateTotalMessage(n.fn, source)}
}

// listElementType is the type of the values a List name holds, when types
// knows its related table's column: [RowRoot, table, "", column…]. ok is
// false when it doesn't, as for a related table's own name (its ids).
func listElementType(name *nameNode, types TypeEnv) (Type, bool) {
	if len(name.path) < 2 {
		return Any, false
	}
	if _, related := types([]string{RowRoot, name.path[0], ""}); !related {
		return Any, false
	}
	t, ok := types(append([]string{RowRoot, name.path[0], ""}, name.path[1:]...))
	if !ok || t == ListType {
		return Any, false
	}
	return t, true
}

// checkPlainDateTotal types a total of plain arguments (max(movements.on),
// min(a, b)) whose values are dates. handled is false unless one is.
func (n *callNode) checkPlainDateTotal(types TypeEnv) (t Type, handled bool, err error) {
	if n.fn == "count" || n.fn == "streak" {
		return Any, false, nil
	}
	dates, others := 0, []node{}
	for _, arg := range n.args {
		var argType Type
		if name, ok := arg.(*nameNode); ok {
			found := false
			if argType, found = types(name.path); !found {
				return Any, false, nil // checkAggregate says so
			}
			if argType == ListType {
				if argType, found = listElementType(name, types); !found {
					continue
				}
			}
		} else {
			var err error
			if argType, err = arg.check(types); err != nil {
				return Any, false, nil
			}
		}
		switch argType {
		case DateType:
			dates++
		case Any:
		default:
			others = append(others, arg)
		}
	}
	if dates == 0 {
		return Any, false, nil
	}
	if n.fn != "min" && n.fn != "max" {
		source := ""
		if len(n.args) == 1 {
			source = sourceOf(n.args[0])
		}
		return Any, true, &Error{Pos: n.pos, Msg: dateTotalMessage(n.fn, source)}
	}
	if len(others) > 0 {
		return Any, true, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s mixes dates and other values: %s is not a date", n.fn, strings.TrimSpace(sourceOf(others[0])))}
	}
	return DateType, true, nil
}

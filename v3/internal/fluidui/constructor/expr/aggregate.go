package expr

import (
	"fmt"
	"strings"
)

// Totals over related rows. A row can read the rows of another
// table that refer to it, and total them with sum, count, avg, min and max:
//
//	count(deals)          how many deals refer to this contact
//	sum(deals.value)      the total of their value column
//	max(deals.value)      the largest
//
// The caller's Env resolves such a name to a List, the related rows' values
// (or their ids, for the table's own name). A List is only read as the
// argument of one of these functions: anywhere else it is an error that
// says to total it.

// List is the values a name holds for several related rows, from an Env.
type List []any

// ListType is a name that holds a List, for Check.
const ListType Type = DateType + 1

// aggregateFunctions are the functions that total a List.
var aggregateFunctions = map[string]bool{"sum": true, "count": true, "avg": true, "min": true, "max": true}

func init() {
	functions["sum"] = function{1, -1, "numbers, or a related table's column or expression, with an optional where and via: sum(deals.value where stage != 'Lost'), sum(lines.qty * lines.unit_price)"}
	functions["count"] = function{1, 1, "a related table, or one of its columns, with an optional where and via: count(deals), count(deals where stage = 'Won'), count(deals via owner)"}
	functions["avg"] = function{1, -1, "numbers, or a related table's column: avg(deals.value)"}
	functions["min"] = function{1, -1, "one or more numbers, or a related table's column: min(deals.value)"}
	functions["max"] = function{1, -1, "one or more numbers, or a related table's column: max(deals.value)"}
	Functions = append(Functions, "sum", "count", "avg")
}

// listError is the message for a List read where one value is needed.
func listError(n *nameNode) error {
	name := strings.Join(n.path, ".")
	return &Error{Pos: n.pos, Msg: fmt.Sprintf("%s is the values of several related rows; total them with sum(%[1]s), count(%[1]s), avg(%[1]s), min(%[1]s) or max(%[1]s)", name)}
}

// aggregateArgs is a total's arguments, each a List's values spread out:
// a name argument may hold a List.
func (n *callNode) aggregateArgs(env Env) ([]any, error) {
	var values []any
	for _, arg := range n.args {
		if name, ok := arg.(*nameNode); ok {
			value, found := env(name.path)
			if !found {
				return nil, &NameError{Name: strings.Join(name.path, "."), Pos: name.pos}
			}
			if list, isList := value.(List); isList {
				for _, item := range list {
					values = append(values, normalise(item))
				}
				continue
			}
			values = append(values, normalise(value))
			continue
		}
		value, err := arg.eval(env)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

// evalAggregate is sum, count, avg, min or max of n's arguments. Nulls are
// skipped, as SQL skips NULL: a sum of none is 0, a count of none 0, and an
// average, smallest or largest of none null.
func (n *callNode) evalAggregate(env Env) (any, error) {
	if n.fn == "streak" {
		return n.evalStreak(env) // streak.go
	}
	if n.totalsRows() {
		if value, handled, err := n.evalRowsTotal(env); handled { // aggregate_rows.go
			return value, err
		}
	}
	values, err := n.aggregateArgs(env)
	if err != nil {
		return nil, err
	}
	return n.total(values)
}

// total is sum, count, avg, min or max of values.
func (n *callNode) total(values []any) (any, error) {
	if result, handled, err := n.dateTotal(values); handled { // min and max of dates (aggregate_dates.go)
		return result, err
	}
	if n.fn == "count" {
		count := 0.0
		for _, value := range values {
			if !isNull(value) {
				count++
			}
		}
		return count, nil
	}
	numbers := make([]float64, 0, len(values))
	for _, value := range values {
		number, null, ok := Number(value)
		if !ok {
			return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s needs numbers; %s is not one", n.fn, describe(value))}
		}
		if !null {
			numbers = append(numbers, number)
		}
	}
	switch n.fn {
	case "sum", "avg":
		total := compensatedSum(numbers) // keeping the rounding error (sum.go)
		if n.fn == "sum" {
			return total, nil
		}
		if len(numbers) == 0 {
			return nil, nil
		}
		return total / float64(len(numbers)), nil
	}
	if len(numbers) == 0 {
		return nil, nil
	}
	best := numbers[0]
	for _, number := range numbers[1:] {
		if n.fn == "min" && number < best || n.fn == "max" && number > best {
			best = number
		}
	}
	return best, nil
}

// checkAggregate checks a total's arguments: a name may hold a List, and
// every argument but count's must be a number.
func (n *callNode) checkAggregate(types TypeEnv) (Type, error) {
	if n.fn == "streak" {
		return n.checkStreak(types) // streak.go
	}
	if n.totalsRows() {
		if t, handled, err := n.checkRowsTotal(types); handled { // aggregate_rows.go
			return t, err
		}
	}
	if t, handled, err := n.checkPlainDateTotal(types); handled { // min and max of dates (aggregate_dates.go)
		return t, err
	}
	for _, arg := range n.args {
		var t Type
		if name, ok := arg.(*nameNode); ok {
			found := false
			t, found = types(name.path)
			if !found {
				return Any, &NameError{Name: strings.Join(name.path, "."), Pos: name.pos}
			}
			if t == ListType {
				continue // its values are checked when they are read
			}
		} else {
			var err error
			if t, err = arg.check(types); err != nil {
				return Any, err
			}
		}
		if n.fn != "count" && t != Any && t != NumberType {
			return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s needs numbers, and %s is %s", n.fn, sourceOf(arg), t)}
		}
	}
	return NumberType, nil
}

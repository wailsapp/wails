package datalogic

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
)

// Arrangement is which records a data-source shows, and in what order, in the words
// of a view: Order names fields and computed values as a view spells them, each with a
// leading - to reverse it, Where is an expression a record must make true, and Limit
// is the most to show, or zero for all of them.
type Arrangement struct {
	Order []string
	Where string
	Limit int
}

// Query is an Arrangement ready to run on records. The database orders and limits by
// stored fields itself; a computed value is stored nowhere, so ordering by one, or
// keeping only the records a Where makes true, reads every record of the object and
// works each one's values out once, here. That costs a record's computed values each
// time the object's records change, and the records held in memory: fine for the
// thousands a window shows, and the reason a database query is better past that.
type Query struct {
	logic *Logic
	order []sortKey
	where *expr.Expr
	limit int
	// evaluations counts the computed values worked out, for the test that keeps
	// it to one each per record.
	evaluations atomic.Int64
}

type sortKey struct {
	field    string // a field's ID, or
	computed int    // the index of a computed value, when field is ""
	reversed bool
	// choices order a field of choices by where its value is among them.
	choices []string
}

// InGo reports whether an arrangement needs Query: an order naming a computed value,
// or a Where. Otherwise the database can do it all.
func (l *Logic) InGo(a Arrangement) bool {
	if strings.TrimSpace(a.Where) != "" {
		return true
	}
	for _, name := range a.Order {
		spelled := strings.TrimPrefix(name, "-")
		if _, computed := l.computedNamed(spelled); computed {
			return true
		}
		// The database orders text by its letters, and a field of choices goes in the
		// order of its choices: Urgent, High, Normal, Low.
		if field, known := l.object.Field(spelled); known && len(field.Choices) > 0 {
			return true
		}
	}
	return false
}

// Query reads an arrangement, and says what in it is wrong.
func (l *Logic) Query(a Arrangement) (*Query, error) {
	q := &Query{logic: l, limit: a.Limit}
	for _, name := range a.Order {
		spelled, reversed := strings.CutPrefix(strings.TrimSpace(name), "-")
		if at, computed := l.computedNamed(spelled); computed {
			q.order = append(q.order, sortKey{computed: at, reversed: reversed})
			continue
		}
		field, known := l.object.Field(spelled)
		if !known {
			return nil, fmt.Errorf("order names %s, which is neither a field nor a computed value of %s", spelled, l.object.Name)
		}
		q.order = append(q.order, sortKey{field: field.ID, reversed: reversed, choices: field.Choices})
	}
	if source := strings.TrimSpace(a.Where); source != "" {
		parsed, err := expr.Parse(source)
		if err == nil {
			_, err = parsed.Check(l.queryTypes())
		}
		if err != nil {
			return nil, fmt.Errorf("where %q: %v. It reads the fields and computed values of %s", source, err, l.object.Name)
		}
		q.where = parsed
	}
	return q, nil
}

// computedNamed finds a computed value by its name, ID or view name.
func (l *Logic) computedNamed(name string) (int, bool) {
	for i, value := range l.computed {
		if value.view == name || value.id == name || value.view == dataobject.ViewName(name) {
			return i, true
		}
	}
	return 0, false
}

// queryTypes is what a Where may read: the record's fields and computed values, by ID
// or as a view spells them, and now.
func (l *Logic) queryTypes() expr.TypeEnv {
	fields := typeEnv(l.object)
	return func(path []string) (expr.Type, bool) {
		if typed, known := fields(path); known {
			return typed, true
		}
		if len(path) == 2 && strings.EqualFold(path[0], "row") {
			path = path[1:]
		}
		if len(path) != 1 {
			return expr.Any, false
		}
		if _, known := l.object.Field(path[0]); known {
			return expr.Any, true
		}
		_, computed := l.computedNamed(path[0])
		return expr.Any, computed
	}
}

// Apply orders and keeps records, given by field ID, and returns the indexes of the
// ones shown, in the order they are shown. Records that tie keep their order. A
// record whose Where cannot be worked out is not shown.
func (q *Query) Apply(records []map[string]any) []int { return q.ApplyWith(records, nil) }

// ApplyWith is Apply with the records of the other objects the values read, so that
// an order by a total, count(lines), orders by the lines there are, and a where over
// one keeps by them.
func (q *Query) ApplyWith(records []map[string]any, related Related) []int {
	type row struct {
		index    int
		computed []any
		done     []bool
	}
	rows := make([]*row, 0, len(records))
	value := func(r *row, at int) any {
		if !r.done[at] {
			r.computed[at], _ = q.logic.computed[at].expr.Eval(q.logic.envWith(records[r.index], related, 0))
			r.done[at] = true
			q.evaluations.Add(1)
		}
		return r.computed[at]
	}
	for index, record := range records {
		r := &row{index: index, computed: make([]any, len(q.logic.computed)), done: make([]bool, len(q.logic.computed))}
		if q.where != nil {
			env := q.logic.envWith(record, related, 0)
			kept, err := q.where.Eval(func(path []string) (any, bool) {
				own := path
				if len(own) == 2 && strings.EqualFold(own[0], "row") {
					own = own[1:]
				}
				// A computed value is worked out once a record, here and in the order,
				// as one that totals other records costs a pass over them.
				if len(own) == 1 && q.logic.fieldByID(own[0]) == nil {
					if at, computed := q.logic.computedNamed(own[0]); computed {
						return value(r, at), true
					}
				}
				if found, known := env(path); known {
					return found, true
				}
				if len(own) != 1 {
					return nil, false
				}
				if field, known := q.logic.object.Field(own[0]); known {
					return record[field.ID], true
				}
				return nil, false
			})
			if err != nil || !expr.Truthy(kept) {
				continue
			}
		}
		rows = append(rows, r)
	}
	if len(q.order) > 0 {
		slices.SortStableFunc(rows, func(a, b *row) int {
			for _, key := range q.order {
				var left, right any
				if key.field != "" {
					left, right = records[a.index][key.field], records[b.index][key.field]
				} else {
					left, right = value(a, key.computed), value(b, key.computed)
				}
				order := compare(left, right)
				if key.choices != nil {
					order = compareChoices(left, right, key.choices)
				}
				if key.reversed {
					order = -order
				}
				if order != 0 {
					return order
				}
			}
			return 0
		})
	}
	if q.limit > 0 && len(rows) > q.limit {
		rows = rows[:q.limit]
	}
	shown := make([]int, len(rows))
	for i, r := range rows {
		shown[i] = r.index
	}
	return shown
}

// compare orders two values as the database does: nothing first, then numbers by
// size, no before yes, and text ignoring ASCII case.
func compare(a, b any) int {
	if a == nil || b == nil {
		return cmp.Compare(rank(a), rank(b))
	}
	if x, ok := a.(float64); ok {
		if y, ok := b.(float64); ok {
			return cmp.Compare(x, y)
		}
	}
	if x, ok := a.(bool); ok {
		if y, ok := b.(bool); ok {
			return cmp.Compare(rank(x), rank(y))
		}
	}
	return strings.Compare(asciiLower(expr.Text(a)), asciiLower(expr.Text(b)))
}

// compareChoices orders two values of a field of choices as its choices are ordered:
// nothing first, as compare has it, then each choice in its place, then any value
// that is no longer a choice, by its letters.
func compareChoices(a, b any, choices []string) int {
	place := func(value any) int {
		if value == nil || expr.Text(value) == "" {
			return -1
		}
		if at := slices.Index(choices, expr.Text(value)); at >= 0 {
			return at
		}
		return len(choices)
	}
	if order := cmp.Compare(place(a), place(b)); order != 0 || place(a) != len(choices) {
		return order
	}
	return compare(a, b)
}

func rank(value any) int {
	switch value {
	case nil:
		return 0
	case true:
		return 2
	}
	return 1
}

func asciiLower(text string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, text)
}

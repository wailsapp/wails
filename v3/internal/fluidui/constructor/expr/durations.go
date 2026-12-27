package expr

import (
	"fmt"
	"math"
	"strconv"
)

// Lengths of time after a date or time. A cafe's booking form wrote "starts_at < form.starts_at + 2h" for a
// table booked within two hours, and the expression refused the h: only
// hours(a, b) and add_hours(t, n) said it, and no tool named either. A
// number written straight against one of h, m, d or w is now a length of
// time, and a date or time plus or minus one reads as the call that says
// it:
//
//	starts_at + 2h     add_hours(starts_at, 2)
//	starts_at - 30m    add_hours(starts_at, -0.5)
//	due_on + 14d       add_days(due_on, 14)
//	due_on - 2w        add_days(due_on, -14)
//
// m is minutes (add_months says months). Since the call is what's parsed,
// Preview, the generated app and validation read it as they read the call.
// Days and weeks are whole, as add_days counts them: 0.5d is refused,
// naming 12h.
// A length anywhere else (2h + starts_at, x > 2h, -2h) is refused, naming
// what it can do.

// durationUnits are the letters a length of time is written in, and the
// call and the multiplier each turns into.
var durationUnits = map[byte]struct {
	fn    string
	scale float64
	words string
}{
	'h': {"add_hours", 1, "hours"},
	'm': {"add_hours", 1.0 / 60, "minutes"},
	'd': {"add_days", 1, "days"},
	'w': {"add_days", 7, "weeks"},
}

// durationNode is a length of time as written, 2h, before a + or - joins
// it to the date or time it moves. One left over is refused (Parse).
type durationNode struct {
	count float64
	unit  byte
	text  string
	pos   int
}

func (n *durationNode) eval(Env) (any, error)       { return nil, n.refusal() }
func (n *durationNode) check(TypeEnv) (Type, error) { return Any, n.refusal() }

// refusal says where a length of time can go.
func (n *durationNode) refusal() error {
	return &Error{Pos: n.pos, Msg: fmt.Sprintf("%s is a length of time: add it to a date or time, or take it away, such as starts_at + %s or starts_at - %s; hours(a, b) and days(a, b) count the hours or days between two", n.text, n.text, n.text)}
}

// lexDuration reads a unit letter straight after the number that ends at
// i in s: 2h, 30m, 14d, 2w. It returns where lexing goes on, and the unit,
// or 0 when the number has none (2 hours, 2hx and 2 h are not lengths).
func lexDuration(s string, i int) (int, byte) {
	if i >= len(s) {
		return i, 0
	}
	if _, ok := durationUnits[s[i]]; !ok {
		return i, 0
	}
	if i+1 < len(s) && isIdentPart(s[i+1]) {
		return i, 0
	}
	return i + 1, s[i]
}

// joinDuration is left op right, a + or - of a length of time onto a date
// or time, as the call it means: starts_at + 2h is add_hours(starts_at, 2).
// A length on the left (2h + starts_at) is refused; anything else is
// returned as the binary it was.
func joinDuration(op string, left, right node, pos int) (node, error) {
	if length, ok := left.(*durationNode); ok && (op == "+" || op == "-") {
		return nil, &Error{Pos: length.pos, Msg: fmt.Sprintf("%s is a length of time, so it goes after the date or time it moves: starts_at %s %s", length.text, op, length.text)}
	}
	length, ok := right.(*durationNode)
	if !ok || (op != "+" && op != "-") {
		return &binaryNode{op: op, left: left, right: right, pos: pos}, nil
	}
	unit := durationUnits[length.unit]
	count := length.count * unit.scale
	if unit.fn == "add_days" && count != math.Trunc(count) {
		// add_days counts whole days, so 0.5d would round to a day
		return nil, &Error{Pos: length.pos, Msg: fmt.Sprintf("%s is not a whole number of days: write it in hours, such as starts_at + %sh", length.text, strconv.FormatFloat(count*24, 'f', -1, 64))}
	}
	if op == "-" {
		count = -count
	}
	return &callNode{fn: unit.fn, args: []node{left, &literalNode{value: count}}, pos: pos}, nil
}

// durationLeft is the first length of time root still holds, a refusal,
// or nil.
func durationLeft(root node) error {
	var err error
	walk(root, func(n node) {
		if length, ok := n.(*durationNode); ok && err == nil {
			err = length.refusal()
		}
	})
	return err
}

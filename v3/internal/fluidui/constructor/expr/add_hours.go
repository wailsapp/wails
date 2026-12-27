package expr

import (
	"fmt"
	"math"
	"time"
)

// Hours on a date and time. A helpdesk needed a
// ticket's first-response due time: its created time plus its priority's
// SLA hours. No function made a date and time hours on. add_hours was
// unknown, "+ … h" and created_at + n were refused, and the refusal pointed
// at add_days, so the agent wrote add_days(created_at, priority.sla_hours /
// 24). That was accepted, and add_days rounds its count to whole days, so
// every SLA under 12 hours came out due the moment the ticket was created.
//
//   - add_hours(when, n) is the date and time n hours on (or back, for a
//     negative n). A fraction is minutes: 1.5 is an hour and a half.
//   - It counts hours as hours(from, to) does, between instants, so
//     hours(created_at, add_hours(created_at, n)) is n, across a clock
//     change too.
//   - The result is written as when was, to the minute or the second, and
//     a date alone is read as its midnight and written to the minute. Written
//     to the minute, it rounds to the nearest minute.
//   - A null when or n is null, as add_days' is.
//   - add_days(when, n / 24) is refused, naming add_hours: add_days moves
//     whole days, so the hours a count divided by 24 meant are lost. A count
//     written out that 24 divides, add_days(when, 48 / 24), is whole days,
//     and is taken as it always was.

func init() {
	functions["add_hours"] = function{2, 2, "a date and time and a number of hours: add_hours(created_at, 4) is four hours after created_at"}
	Functions = append(Functions, "add_hours")
	dateFunctions["add_hours"] = true
}

// addHoursValue is add_hours of from, a date as Date read it from written,
// and hours.
func addHoursValue(from time.Time, written string, hours float64) string {
	// Rounded once, to what the layout writes: 29.88 seconds on is the same
	// minute, where rounding to the second first made it 30 and the next.
	when := from.Add(time.Duration(math.Round(hours * float64(time.Hour))))
	layout := writtenLayout(written)
	if layout == "2006-01-02" {
		layout = "2006-01-02 15:04"
	}
	if layout == "2006-01-02 15:04" {
		when = when.Round(time.Minute)
	} else {
		when = when.Round(time.Second)
	}
	return when.Format(layout)
}

// checkAddDaysHours refuses add_days of a count divided by 24: hours meant
// as days, which add_days rounds away.
func (n *callNode) checkAddDaysHours() error {
	if n.fn != "add_days" || len(n.args) != 2 {
		return nil
	}
	divide, ok := n.args[1].(*binaryNode)
	if !ok || divide.op != "/" {
		return nil
	}
	literal, ok := divide.right.(*literalNode)
	if !ok || literal.text {
		return nil
	}
	if number, null, ok := Number(literal.value); !ok || null || number != 24 {
		return nil
	}
	if hours, ok := divide.left.(*literalNode); ok && !hours.text {
		if count, null, ok := Number(hours.value); ok && !null && math.Mod(count, 24) == 0 {
			return nil
		}
	}
	hours := sourceOf(divide.left)
	if hours == "the value" {
		hours = "n"
	}
	return &Error{Pos: n.pos, Msg: fmt.Sprintf("add_days moves whole days, so %s / 24 rounds to a whole number of days; add_hours(%s, %s) is %s hours on", hours, sourceOf(n.args[0]), hours, hours)}
}

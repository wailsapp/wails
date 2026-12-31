package datalogic

import (
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// Expressions works out what a table bound to rows says in expressions, its where,
// highlight and row buttons, over a row as a view shows it. It is the one evaluator
// the canvas, Preview and an application use, so they cannot disagree about a row.
//
// A name is a field as a view or a heading spells it, so reorder_level, Reorder level
// and reorderLevel are the same field, and may begin with row. A number is a number
// and true and false are yes and no. now is the time, now.date today's date and
// now.time the time of day; now.weekStart and now.weekEnd, now.monthStart and
// now.monthEnd, now.quarterStart and now.quarterEnd, and now.yearStart and now.yearEnd
// are days.
type Expressions struct {
	// Now is the clock, the data logic's, Now, when nil.
	Now func() time.Time
}

var _ viewdoc.Expressions = Expressions{}

// Eval works out expression over the row field reads.
func (e Expressions) Eval(expression string, field func(name string) (string, bool)) (any, error) {
	now := dataobject.Now()
	if e.Now != nil {
		now = e.Now()
	}
	return expr.Eval(expression, func(path []string) (any, bool) {
		if len(path) > 0 && strings.EqualFold(path[0], "now") {
			switch {
			case len(path) == 1:
				return now, true
			case len(path) == 2 && path[1] == "date":
				return now.Format("2006-01-02"), true
			case len(path) == 2 && path[1] == "time":
				return now.Format("15:04"), true
			case len(path) == 2:
				return nowPeriod(path[1], now) // date_presets.go
			}
			return nil, false
		}
		if len(path) == 2 && strings.EqualFold(path[0], "row") {
			path = path[1:]
		}
		if len(path) != 1 {
			return nil, false
		}
		text, ok := field(viewdoc.FieldOf(path[0]))
		if !ok {
			return nil, false
		}
		return typedText(text), true
	})
}

// typedText is a field's text as the value an expression compares: a number, yes or
// no, or the text.
func typedText(text string) any {
	trimmed := strings.TrimSpace(text)
	if number, err := strconv.ParseFloat(trimmed, 64); err == nil {
		return number
	}
	switch strings.ToLower(trimmed) {
	case "true":
		return true
	case "false":
		return false
	case "yes", "no":
		// A yes or no as a row shows it. It is also the text, so a text field holding
		// Yes still equals 'Yes'.
		return expr.Named{Value: strings.EqualFold(trimmed, "yes"), Shown: trimmed,
			Names: func(other string) bool { return strings.EqualFold(strings.TrimSpace(other), trimmed) }}
	}
	return text
}

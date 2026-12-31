package datalogic

import (
	"testing"
	"time"
)

func TestExpressionsReadARowAsAViewShowsIt(t *testing.T) {
	row := map[string]string{"qty": "4", "reorderLevel": "8", "status": "Open", "done": "false", "times": "2"}
	field := func(name string) (string, bool) { value, ok := row[name]; return value, ok }
	e := Expressions{Now: func() time.Time { return time.Date(2027, 1, 5, 9, 30, 0, 0, time.UTC) }}
	for expression, want := range map[string]any{
		"qty < reorder_level":                    true,
		"row.qty < Reorder level":                nil, // a heading with a space is not one name
		"status != 'Cancelled' and done = false": true,
		"times + 1":                              3.0,
		"now.date":                               "2027-01-05",
		"now.time":                               "09:30",
	} {
		got, err := e.Eval(expression, field)
		if want == nil {
			if err == nil {
				t.Errorf("%s: %v, want an error", expression, got)
			}
			continue
		}
		if err != nil || got != want {
			t.Errorf("%s: %v (%T), %v; want %v", expression, got, got, err, want)
		}
	}
}

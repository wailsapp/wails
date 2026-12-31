package expr

import (
	"strings"
	"testing"
)

// dateTotalsEnv is a product's row: its movements' dates, and its visits'
// dates and times, as Lists.
func dateTotalsEnv(path []string) (any, bool) {
	switch strings.Join(path, ".") {
	case "movements.on":
		return List{"2026-11-02", "", "2026-12-20", nil, "2026-10-15"}, true
	case "visits.at":
		return List{"2026-12-20 09:30", "2026-12-20 17:05", "2026-12-19 23:59"}, true
	case "stamps.at":
		return List{"2026-12-20T08:00:00", "2026-12-20 17:05"}, true
	case "movements.qty":
		return List{3.0, 4.0}, true
	case "none.on":
		return List{}, true
	}
	return nil, false
}

// dateTotalsTypes knows the movements', visits' and nones' columns' types, as a
// schema's TypeEnv does: [RowRoot, table, via, column].
func dateTotalsTypes(path []string) (Type, bool) {
	switch strings.Join(path, ".") {
	case "movements.on", "visits.at", "stamps.at", "movements.qty", "none.on":
		return ListType, true
	case "reorder_level":
		return NumberType, true
	}
	if len(path) >= 3 && path[0] == RowRoot {
		switch path[1] {
		case "movements", "visits", "stamps", "none":
			if len(path) == 3 {
				return Any, true
			}
			switch path[3] {
			case "on", "at":
				return DateType, true
			case "qty":
				return NumberType, true
			}
		}
	}
	return Any, false
}

// TestMinMaxOfDates: min and max of dates are the earliest and the
// latest, as written, skipping nulls; of no dates, null; typed as a date.
func TestMinMaxOfDates(t *testing.T) {
	for _, c := range []struct {
		src  string
		want any
		t    Type
	}{
		{"max(movements.on)", "2026-12-20", DateType},
		{"min(movements.on)", "2026-10-15", DateType},
		{"max(visits.at)", "2026-12-20 17:05", DateType},
		{"min(visits.at)", "2026-12-19 23:59", DateType},
		{"max(stamps.at)", "2026-12-20 17:05", DateType}, // by time, not as text sorts
		{"min(stamps.at)", "2026-12-20T08:00:00", DateType},
		{"max(none.on)", nil, DateType},
		{"add_days(max(movements.on), 1)", "2026-12-21", DateType},
		{"days(min(movements.on), max(movements.on))", 66.0, NumberType},
		{"max(movements.on) > '2026-12-01'", true, Bool},
		{"max(movements.qty)", 4.0, NumberType},
		{"count(movements.on)", 3.0, NumberType},
	} {
		parsed, err := Parse(c.src)
		if err != nil {
			t.Fatalf("%s: %v", c.src, err)
		}
		got, err := parsed.Eval(dateTotalsEnv)
		if err != nil || got != c.want {
			t.Errorf("%s = %#v %v, want %#v", c.src, got, err, c.want)
		}
		if typed, err := parsed.Check(dateTotalsTypes); err != nil || typed != c.t {
			t.Errorf("%s is typed %v %v, want %v", c.src, typed, err, c.t)
		}
	}
}

// TestDatesDontSum: sum and avg of dates, and min or max of dates and
// numbers, are refused at Check, and when the expression runs when the
// values' type isn't known before.
func TestDatesDontSum(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"sum(movements.on)", "sum can't total movements.on, which are dates"},
		{"avg(movements.on where on != '')", "avg can't total movements.on, which are dates"},
		{"max(movements.on, reorder_level)", "max mixes dates and other values"},
	} {
		parsed, err := Parse(c.src)
		if err != nil {
			t.Fatalf("%s: %v", c.src, err)
		}
		if _, err := parsed.Check(dateTotalsTypes); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: Check says %v, want %q", c.src, err, c.want)
		}
	}
	parsed, _ := Parse("sum(movements.on)")
	if _, err := parsed.Eval(dateTotalsEnv); err == nil || !strings.Contains(err.Error(), "can't total dates") {
		t.Errorf("sum of dates when it runs: %v", err)
	}
}

package expr

import (
	"strings"
	"testing"
)

// addHoursRow is a helpdesk ticket: its created time, its priority's SLA
// hours, and one written to the second.
var addHoursRow = map[string]any{
	"created_at":   "2026-03-18 07:00",
	"created_secs": "2026-03-18T07:00:00",
	"created_on":   "2026-03-18",
	"sla_hours":    float64(2),
	"never":        nil,
	"no_sla":       nil,
	"now.datetime": "2026-03-18 10:30",
}

func addHoursEnv(path []string) (any, bool) {
	value, ok := addHoursRow[strings.Join(path, ".")]
	return value, ok
}

func addHoursTypes(path []string) (Type, bool) {
	switch strings.Join(path, ".") {
	case "created_at", "created_secs", "created_on", "never", "now.datetime":
		return DateType, true
	case "sla_hours", "no_sla":
		return NumberType, true
	}
	return Any, false
}

// TestAddHours: add_hours makes the date and time n hours on, a
// fraction as minutes, written as its date and time was, a date alone at
// its midnight to the minute; hours reads n back; a null is null; and a
// comparison with the clock reads it.
func TestAddHours(t *testing.T) {
	for _, test := range []struct {
		src  string
		want any
	}{
		{"add_hours(created_at, sla_hours)", "2026-03-18 09:00"},
		{"add_hours(created_at, 4)", "2026-03-18 11:00"},
		{"add_hours(created_at, 1.5)", "2026-03-18 08:30"},
		{"add_hours(created_at, 0.3333)", "2026-03-18 07:20"},
		{"add_hours(created_at, 0.01)", "2026-03-18 07:01"},
		{"add_hours(created_at, 24 * 3)", "2026-03-21 07:00"},
		{"add_hours(created_at, -8)", "2026-03-17 23:00"},
		{"add_hours(created_secs, 2)", "2026-03-18 09:00:00"},
		{"add_hours(created_secs, 0.0125)", "2026-03-18 07:00:45"},
		{"add_hours(created_on, 9)", "2026-03-18 09:00"},
		{"hours(created_at, add_hours(created_at, 7.5))", 7.5},
		{"add_hours(never, 2)", nil},
		{"add_hours(created_at, no_sla)", nil},
		{"now.datetime > add_hours(created_at, sla_hours)", true},
		{"now.datetime > add_hours(created_at, 4)", false},
	} {
		parsed, err := Parse(test.src)
		if err != nil {
			t.Fatalf("%s: %v", test.src, err)
		}
		if typ, err := parsed.Check(addHoursTypes); err != nil {
			t.Fatalf("%s should check: %v", test.src, err)
		} else if _, compares := test.want.(bool); !compares && test.want != nil && typ != DateType && typ != NumberType {
			t.Fatalf("%s should be a date or a number, not %s", test.src, typ)
		}
		got, err := parsed.Eval(addHoursEnv)
		if err != nil {
			t.Fatalf("%s: %v", test.src, err)
		}
		if got != test.want {
			t.Fatalf("%s = %#v, want %#v", test.src, got, test.want)
		}
	}
}

// TestAddDaysOfHoursIsRefused: add_days of a count divided by 24, the
// hours the dogfood's agent meant as days, is refused, naming add_hours;
// a refusal of + on a date names add_hours too; other add_days counts,
// and a division by something else, still check.
func TestAddDaysOfHoursIsRefused(t *testing.T) {
	for _, src := range []string{"add_days(created_at, sla_hours / 24)", "add_days(created_at, (sla_hours + 1) / 24)"} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		_, err = parsed.Check(addHoursTypes)
		if err == nil || !strings.Contains(err.Error(), "add_days moves whole days") || !strings.Contains(err.Error(), "add_hours(created_at, ") {
			t.Fatalf("%s should be refused, naming add_hours: %v", src, err)
		}
	}
	for _, src := range []string{"add_days(created_at, sla_hours)", "add_days(created_at, sla_hours / 2)", "add_days(created_on, 24 / sla_hours)"} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := parsed.Check(addHoursTypes); err != nil {
			t.Fatalf("%s should check: %v", src, err)
		}
	}
	parsed, err := Parse("created_at + sla_hours / 24")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parsed.Check(addHoursTypes); err == nil || !strings.Contains(err.Error(), "add_hours(when, n)") {
		t.Fatalf("adding a number to a date should name add_hours: %v", err)
	}
	if !strings.Contains(strings.Join(Functions, " "), "add_hours") {
		t.Fatalf("add_hours should be listed among the functions: %v", Functions)
	}
}

// TestAddDaysOfWholeDaysWrittenAsHoursChecks: add_days of a count written out
// that 24 divides is whole days, so a project that has add_days(created_on,
// 48 / 24) still checks, and moves two days, while one that does not divide
// is still refused.
func TestAddDaysOfWholeDaysWrittenAsHoursChecks(t *testing.T) {
	parsed, err := Parse("add_days(created_on, 48 / 24)")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parsed.Check(addHoursTypes); err != nil {
		t.Fatalf("add_days(created_on, 48 / 24) is refused: %v", err)
	}
	got, err := parsed.Eval(func(path []string) (any, bool) { return "2026-12-27", strings.Join(path, ".") == "created_on" })
	if err != nil || got != "2026-12-29" {
		t.Fatalf("add_days(created_on, 48 / 24) = %#v, %v, want 2026-12-29", got, err)
	}
	refused, err := Parse("add_days(created_on, 36 / 24)")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := refused.Check(addHoursTypes); err == nil || !strings.Contains(err.Error(), "add_days moves whole days") {
		t.Fatalf("add_days(created_on, 36 / 24) should be refused: %v", err)
	}
}

package expr

import (
	"strings"
	"testing"
	"time"
)

func TestStreakCountsDaysInARow(t *testing.T) {
	today := time.Date(2027, time.January, 6, 9, 0, 0, 0, time.Local)
	day := func(offset int) time.Time { return today.AddDate(0, 0, offset) }
	for _, test := range []struct {
		name string
		days []time.Time
		want int
	}{
		{"none", nil, 0},
		{"today alone", []time.Time{day(0)}, 1},
		{"today and the two before, twice on one", []time.Time{day(-2), day(0), day(-1), day(-1)}, 3},
		{"up to yesterday, nothing yet today", []time.Time{day(-1), day(-2)}, 2},
		{"a day missed", []time.Time{day(0), day(-2)}, 1},
		{"last two days ago", []time.Time{day(-2), day(-3)}, 0},
		{"a later day does not count", []time.Time{day(1), day(0)}, 1},
	} {
		if got := Streak(test.days, today); got != test.want {
			t.Errorf("%s: streak %d, want %d", test.name, got, test.want)
		}
	}
}

func TestStreakOverRelatedRows(t *testing.T) {
	env := func(path []string) (any, bool) {
		switch strings.Join(path, ".") {
		case "now.date":
			return "2027-01-06", true
		case "checkins.day":
			return List{"2027-01-05", "2027-01-06 08:30:00", nil, "2027-01-04", "2027-01-01"}, true
		case "checkins.note":
			return List{"ran"}, true
		case "name":
			return "Read", true
		case "checkins":
			return List{1.0, 2.0}, true
		}
		return nil, false
	}
	e, err := Parse("streak(checkins.day)")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := e.Eval(env); err != nil || got != 3.0 {
		t.Fatalf("streak(checkins.day) = %v, %v; want 3", got, err)
	}
	notDates, _ := Parse("streak(checkins.note)")
	if _, err := notDates.Eval(env); err == nil || !strings.Contains(err.Error(), `streak needs dates like 2026-12-24; "ran" is not one`) {
		t.Fatalf("a text column: %v", err)
	}
	types := func(path []string) (Type, bool) {
		switch strings.Join(path, ".") {
		case "checkins.day":
			return ListType, true
		case "name":
			return TextType, true
		}
		return Any, false
	}
	if _, err := e.Check(types); err != nil {
		t.Fatalf("check: %v", err)
	}
	text, _ := Parse("streak(name)")
	if _, err := text.Check(types); err == nil || !strings.Contains(err.Error(), "streak counts days in a row from a related table's date column, such as streak(checkins.day); name is text") {
		t.Fatalf("streak of text: %v", err)
	}
}

// TestStreakWithoutAnEnvCounts: an expression evaluated with no Env, as a
// caller with no row does, reads no clock from it, and a streak counts from
// today instead of panicking on the missing lookup.
func TestStreakWithoutAnEnvCounts(t *testing.T) {
	today := time.Now().Format(time.DateOnly)
	for _, eval := range []func(string) (any, error){
		func(src string) (any, error) { return Eval(src, nil) },
		func(src string) (any, error) {
			parsed, err := Parse(src)
			if err != nil {
				return nil, err
			}
			return parsed.Eval(nil)
		},
	} {
		got, err := eval("streak('" + today + "')")
		if err != nil || got != 1.0 {
			t.Fatalf("streak of today with no Env = %#v, %v, want 1", got, err)
		}
	}
}

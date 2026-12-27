package expr

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// yearsEnv is a member born on a leap day, one born in summer, one with
// no birth date and one with text, at a pinned now.date.
func yearsEnv(now string) Env {
	row := map[string]any{"leap": "2000-02-29", "summer": "1990-06-15 08:30", "none": nil, "text": "soon", "now.date": now}
	return func(path []string) (any, bool) {
		value, ok := row[strings.Join(path, ".")]
		return value, ok
	}
}

// TestYearsAndAge: years counts whole years by month and day, a leap
// day's birthday falling on 1 March in a year without one, negative when
// to is before from; age is years to now.date, which it reads as a name;
// a null is null and text fails, read in order, as days does.
func TestYearsAndAge(t *testing.T) {
	for _, test := range []struct {
		src, now string
		want     any
	}{
		{"years('2000-02-29', '2001-02-28')", "", 0.0},
		{"years('2000-02-29', '2001-03-01')", "", 1.0},
		{"years('2000-02-29', '2004-02-28')", "", 3.0},
		{"years('2000-02-29', '2004-02-29')", "", 4.0},
		{"years('2000-02-28', '2001-02-28')", "", 1.0},
		{"years('2001-03-01', '2000-02-29')", "", -1.0},
		{"years('2001-02-28', '2000-02-29')", "", 0.0},
		{"years('1990-06-15', '2026-06-14')", "", 35.0},
		{"years('1990-06-15', '2026-06-15 00:00')", "", 36.0},
		{"years('2026-12-31 23:59', '2027-12-31')", "", 1.0},
		{"age(leap)", "2027-02-28", 26.0},
		{"age(leap)", "2027-03-01", 27.0},
		{"age(leap)", "2028-02-28", 27.0},
		{"age(leap)", "2028-02-29", 28.0},
		{"age(summer)", "2026-06-14", 35.0},
		{"age(summer)", "2026-06-15", 36.0},
		{"age(summer) >= 36", "2026-12-26", true},
		{"years(leap, summer)", "", -9.0},
		{"age(none)", "2026-12-26", nil},
		{"years(none, text)", "", nil},
		{"age(summer) - age(leap)", "2026-12-26", 10.0},
	} {
		parsed, err := Parse(test.src)
		if err != nil {
			t.Fatalf("%s: %v", test.src, err)
		}
		got, err := parsed.Eval(yearsEnv(test.now))
		if err != nil {
			t.Errorf("%s at %s: %v", test.src, test.now, err)
			continue
		}
		if fmt.Sprint(got) != fmt.Sprint(test.want) {
			t.Errorf("%s at %s = %v, want %v", test.src, test.now, got, test.want)
		}
	}
	for src, want := range map[string]string{
		"age(text)":         "age needs dates like 2026-12-24",
		"years(text, none)": "years needs dates like 2026-12-24",
	} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := parsed.Eval(yearsEnv("2026-12-26")); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", src, err, want)
		}
	}
	parsed, err := Parse("age(born_on)")
	if err != nil {
		t.Fatal(err)
	}
	if names := parsed.Names(); !slices.ContainsFunc(names, func(path []string) bool { return strings.Join(path, ".") == "now.date" }) {
		t.Errorf("age reads %v, not the clock", names)
	}
	types := func(path []string) (Type, bool) {
		switch strings.Join(path, ".") {
		case "born_on", "now.date":
			return DateType, true
		case "name":
			return TextType, true
		}
		return Any, false
	}
	if kind, err := parsed.Check(types); err != nil || kind != NumberType {
		t.Errorf("age(born_on) checks as %v, %v", kind, err)
	}
	for _, src := range []string{"age(name)", "years(born_on, name)"} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := parsed.Check(types); err == nil || !strings.Contains(err.Error(), "needs dates") {
			t.Errorf("%s checks: %v", src, err)
		}
	}
	for _, src := range []string{"age()", "age(a, b)", "years(a)"} {
		if _, err := Parse(src); err == nil {
			t.Errorf("%s parses", src)
		}
	}
	if !slices.Contains(Functions, "age") || !slices.Contains(Functions, "years") {
		t.Errorf("Functions: %v", Functions)
	}
}

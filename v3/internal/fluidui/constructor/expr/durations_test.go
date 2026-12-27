package expr

import (
	"strconv"
	"strings"
	"testing"
)

// TestLengthsOfTime: a length of time after a date or time reads as
// the call that says it, in hours, minutes, days and weeks, either way; a
// length anywhere else is refused, naming where it goes; a number with a
// word after it (2 hours, 2hx) is not a length.
func TestLengthsOfTime(t *testing.T) {
	env := func(path []string) (any, bool) {
		switch path[0] {
		case "starts_at":
			return "2026-12-26 09:30", true
		case "due_on":
			return "2026-12-26", true
		case "gap":
			return nil, true
		}
		return nil, false
	}
	for _, tc := range []struct{ src, want, wantErr string }{
		{src: "starts_at + 2h", want: "2026-12-26 11:30"},
		{src: "starts_at - 30m", want: "2026-12-26 09:00"},
		{src: "starts_at + 1.5h", want: "2026-12-26 11:00"},
		{src: "starts_at + 90m", want: "2026-12-26 11:00"},
		{src: "starts_at - 1d", want: "2026-12-25 09:30"},
		{src: "due_on + 14d", want: "2027-01-09"},
		{src: "due_on - 2w", want: "2026-12-12"},
		{src: "due_on + 1w + 1d", want: "2027-01-03"},
		{src: "starts_at + 2h - 15m", want: "2026-12-26 11:15"},
		{src: "starts_at + 2h > starts_at", want: "true"},
		{src: "starts_at + 2h = add_hours(starts_at, 2)", want: "true"},
		{src: "2h + starts_at", wantErr: "2h is a length of time, so it goes after the date or time it moves: starts_at + 2h"},
		{src: "starts_at > 2h", wantErr: "2h is a length of time: add it to a date or time, or take it away, such as starts_at + 2h or starts_at - 2h; hours(a, b) and days(a, b) count the hours or days between two"},
		{src: "-2h", wantErr: "2h is a length of time"},
		{src: "starts_at + 2h * 3", wantErr: "2h is a length of time"},
		{src: "round(2h)", wantErr: "2h is a length of time"},
		{src: "starts_at + 2hours", wantErr: `unexpected "hours"`},
		{src: "starts_at + 2 h", wantErr: `unexpected "h"`},
		{src: "starts_at + 2hx", wantErr: `unexpected "hx"`},
		{src: "1e5", want: "100000"},
		{src: "starts_at + 0.5d", wantErr: "0.5d is not a whole number of days: write it in hours, such as starts_at + 12h"},
		{src: "due_on + 1.5w", wantErr: "1.5w is not a whole number of days: write it in hours, such as starts_at + 252h"},
		{src: "starts_at + 1.25h", want: "2026-12-26 10:45"},
	} {
		got, err := Eval(tc.src, env)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("%s: %v, %v; want the error %q", tc.src, got, err, tc.wantErr)
			}
			continue
		}
		if err != nil || describeValue(got) != tc.want {
			t.Errorf("%s = %v (%v), want %s", tc.src, got, err, tc.want)
		}
	}
	// A length left on its own is refused when it's parsed, so validation
	// names it before anything runs.
	for _, src := range []string{"starts_at > 2h", "-30m", "if(starts_at, 1d, 2d)"} {
		if _, err := Parse(src); err == nil || !strings.Contains(err.Error(), "is a length of time") {
			t.Errorf("Parse(%q): %v", src, err)
		}
	}
	// A length after an empty date is empty, as the call's is.
	if got, err := Eval("gap + 2h", env); err != nil || got != nil {
		t.Errorf("an empty date + 2h = %v, %v", got, err)
	}
	// Checked, starts_at + 2h is a date and 2h alone is refused.
	types := func(path []string) (Type, bool) {
		if path[0] == "starts_at" {
			return DateType, true
		}
		return Any, false
	}
	e, err := Parse("starts_at + 2h")
	if err != nil {
		t.Fatal(err)
	}
	if typ, err := e.Check(types); err != nil || typ != DateType {
		t.Errorf("starts_at + 2h checks as %v, %v", typ, err)
	}
}

// describeValue is v as the cases above write it.
func describeValue(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return describe(v)
}

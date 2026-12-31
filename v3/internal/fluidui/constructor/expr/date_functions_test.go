package expr

import (
	"strings"
	"testing"
)

// dateFunctionsRow is a maintenance task and a volunteer shift, as an Env and as
// the TypeEnv a computed column is checked against.
var dateFunctionsRow = map[string]any{
	"last_done": "2027-01-31",
	"every":     float64(1),
	"starts_at": "2027-04-16 22:00",
	"ends_at":   "2027-04-17 06:30",
	"never":     nil,
	"now.date":  "2027-04-14",
}

func dateFunctionsEnv(path []string) (any, bool) {
	value, ok := dateFunctionsRow[strings.Join(path, ".")]
	return value, ok
}

func dateFunctionsTypes(path []string) (Type, bool) {
	switch strings.Join(path, ".") {
	case "last_done", "starts_at", "ends_at", "never", "now.date":
		return DateType, true
	case "every":
		return NumberType, true
	}
	return Any, false
}

// TestDateFunctions: add_days and add_months make a date, keeping a
// date and time's time and moving to a short month's last day, and hours
// counts the hours between two dates and times, across midnight.
func TestDateFunctions(t *testing.T) {
	for _, test := range []struct {
		src  string
		want any
	}{
		{"add_days(last_done, 7)", "2027-02-07"},
		{"add_days(last_done, -31)", "2026-12-31"},
		{"add_days(last_done, 1.5)", "2027-02-02"},
		{"add_days(starts_at, 1)", "2027-04-17 22:00"},
		{"add_months(last_done, every)", "2027-02-28"},
		{"add_months(last_done, 13)", "2028-02-29"},
		{"add_months(last_done, 3)", "2027-04-30"},
		{"add_months('2027-03-19', 1)", "2027-04-19"},
		{"add_months(last_done, -2)", "2026-11-30"},
		{"add_months(starts_at, 1)", "2027-05-16 22:00"},
		{"hours(starts_at, ends_at)", 8.5},
		{"hours('2027-04-12 09:00', '2027-04-12 12:00:00')", 3.0},
		{"add_days(never, 7)", nil},
		{"hours(starts_at, never)", nil},
		{"add_months(last_done, every) < now.date", true},
		{"days(now.date, add_days(last_done, 90))", 17.0},
		{"if(not never, now.date, add_days(never, 1))", "2027-04-14"},
	} {
		parsed, err := Parse(test.src)
		if err != nil {
			t.Fatalf("%s: %v", test.src, err)
		}
		if _, err := parsed.Check(dateFunctionsTypes); err != nil {
			t.Errorf("%s: check: %v", test.src, err)
		}
		got, err := parsed.Eval(dateFunctionsEnv)
		if err != nil {
			t.Fatalf("%s: %v", test.src, err)
		}
		if got != test.want {
			t.Errorf("%s = %#v, want %#v", test.src, got, test.want)
		}
	}

	for _, test := range []struct{ src, wantType, wantErr string }{
		{src: "add_days(last_done, 7)", wantType: "a date"},
		{src: "add_months(last_done, every)", wantType: "a date"},
		{src: "hours(starts_at, ends_at)", wantType: "a number"},
		{src: "add_days(every, 7)", wantErr: "add_days needs a date and a number, and every is a number"},
		{src: "add_months(last_done, last_done)", wantErr: "add_months needs a date and a number, and last_done is a date"},
		{src: "hours(starts_at, every)", wantErr: "hours needs a date and a date, and every is a number"},
		{src: "add_days(last_done, 1) + 1", wantErr: "not a number"},
		{src: "last_done + every", wantErr: "can't add last_done: it is a date, not a number; add_days(date, n) and add_months(date, n) make the date n days or months on"},
		{src: "ends_at - starts_at", wantErr: "can't subtract ends_at: it is a date, not a number; days(from, to) counts the days between two dates, and hours(from, to) the hours between two dates and times"},
		{src: "add_days(last_done)", wantErr: "add_days takes a date and a number of days"},
	} {
		parsed, err := Parse(test.src)
		if err != nil {
			if test.wantErr == "" || !strings.Contains(err.Error(), test.wantErr) {
				t.Errorf("%s: parse: %v", test.src, err)
			}
			continue
		}
		got, err := parsed.Check(dateFunctionsTypes)
		switch {
		case test.wantErr != "" && (err == nil || !strings.Contains(err.Error(), test.wantErr)):
			t.Errorf("%s: check error %v, want one containing %q", test.src, err, test.wantErr)
		case test.wantErr == "" && (err != nil || got.String() != test.wantType):
			t.Errorf("%s: type %s (%v), want %s", test.src, got, err, test.wantType)
		}
	}

	if _, err := Parse("next_due(last_done)"); err == nil || !strings.Contains(err.Error(), "add_days, add_months, hours") {
		t.Errorf("an unknown function's message should list the date functions: %v", err)
	}
	if _, err := mustParseDateExpr(t, "add_days('soon', 1)").Eval(dateFunctionsEnv); err == nil || !strings.Contains(err.Error(), `add_days needs a date like 2026-12-24; "soon" is not one`) {
		t.Errorf("text that isn't a date should say so: %v", err)
	}
}

func mustParseDateExpr(t *testing.T, src string) *Expr {
	t.Helper()
	parsed, err := Parse(src)
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	return parsed
}

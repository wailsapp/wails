package datalogic_test

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/datasamples"
)

// periodLoanFile is a library's loans, whose computed values, check and rule read the
// days periods start and end on.
const periodLoanFile = `{"version": 1, "name": "Loan", "table": "loan", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "out", "name": "Out", "type": "time"},
	{"id": "note", "name": "Note", "type": "string"}
], "computed": [
	{"id": "quarter", "name": "Quarter", "expr": "now.quarterStart"},
	{"id": "quarterEnds", "name": "QuarterEnds", "expr": "now.quarterEnd"},
	{"id": "thisQuarter", "name": "ThisQuarter", "expr": "days(now.quarterStart, out) >= 0 and days(out, now.quarterEnd) >= 0"},
	{"id": "week", "name": "Week", "expr": "now.weekStart"},
	{"id": "weekEnds", "name": "WeekEnds", "expr": "now.weekEnd"},
	{"id": "month", "name": "Month", "expr": "now.monthStart + ' to ' + now.monthEnd"},
	{"id": "year", "name": "Year", "expr": "now.yearStart + ' to ' + now.yearEnd"}
], "rules": [{"id": "stamp", "on": ["create"], "actions": [{"type": "record.set", "params": {"field": "note", "expr": "'Out since ' + now.quarterStart"}}]}]}`

// A data file's computed values and rules read the days a period starts and ends on,
// on the clock their logic runs on: Preview's moves them, and a week starts on the day
// the environment's locale starts it.
func TestAComputedValueReadsTheDaysAPeriodStartsAndEndsOn(t *testing.T) {
	restore := datasamples.SystemLocale
	defer func() { datasamples.SystemLocale = restore }()
	datasamples.SystemLocale = func() string { return "en_GB.UTF-8" }
	at := time.Date(2027, time.May, 13, 10, 0, 0, 0, time.Local) // a Thursday
	memory, err := datalogic.NewSampleMemoryAt(func() time.Time { return at }, object(t, "loan", periodLoanFile))
	if err != nil {
		t.Fatal(err)
	}
	stored, _, err := memory.Save("loan", map[string]any{"out": "2027-04-02"})
	if err != nil {
		t.Fatal(err)
	}
	if stored["note"] != "Out since 2027-04-01" {
		t.Errorf("the rule read now.quarterStart as %q", stored["note"])
	}
	logic, _ := memory.Logic("loan")
	for name, want := range map[string]string{
		"quarter": "2027-04-01", "quarterEnds": "2027-06-30", "thisQuarter": "Yes",
		"week": "2027-05-10", "weekEnds": "2027-05-16",
		"month": "2027-05-01 to 2027-05-31", "year": "2027-01-01 to 2027-12-31",
	} {
		if got, known := logic.Value(stored, name); !known || got != want {
			t.Errorf("%s reads %q (%v), want %q", name, got, known, want)
		}
	}
	// A view's This week starts on Monday wherever it runs, and so does a data file's.
	datasamples.SystemLocale = func() string { return "en_US.UTF-8" }
	if got, _ := logic.Value(stored, "week"); got != "2027-05-10" {
		t.Errorf("in a locale whose weeks start on Sunday the week starts %q, not on Monday as a view's does", got)
	}
	at = time.Date(2027, time.July, 1, 9, 0, 0, 0, time.Local)
	if got, _ := logic.Value(stored, "quarter"); got != "2027-07-01" {
		t.Errorf("moved to 1 July, the clock's quarter starts %q", got)
	}
	if got, _ := logic.Value(stored, "thisQuarter"); got != "No" {
		t.Errorf("moved to 1 July, a loan out in April is this quarter's: %q", got)
	}
}

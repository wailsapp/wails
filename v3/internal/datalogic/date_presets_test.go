package datalogic

import (
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

func presetObject(t *testing.T, fields string) *dataobject.Object {
	t.Helper()
	object, err := dataobject.Parse("loan", []byte(`{"version": 1, "name": "Loan", "table": "loan", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "due", "name": "DueOn", "type": "time"}`+fields+`]}`))
	if err != nil {
		t.Fatal(err)
	}
	return object
}

// TestDatePresetsKeepTheRowsOfAPeriod: on Wednesday 13 January 2027, each preset keeps
// the rows of its period, This quarter those of January to March, and Overdue only the
// unfinished rows due before today.
func TestDatePresetsKeepTheRowsOfAPeriod(t *testing.T) {
	object := presetObject(t, `, {"id": "returned", "name": "Returned", "type": "bool"}`)
	e := Expressions{Now: func() time.Time { return time.Date(2027, 1, 13, 15, 0, 0, 0, time.UTC) }}
	rows := []map[string]string{
		{"dueOn": "2027-01-13", "returned": "No"},
		{"dueOn": "2027-01-11 09:00", "returned": "No"},
		{"dueOn": "2027-01-10", "returned": "Yes"},
		{"dueOn": "2027-01-31", "returned": "No"},
		{"dueOn": "2026-12-20", "returned": "No"},
		{"dueOn": "", "returned": "No"},
		{"dueOn": "2027-03-31", "returned": "No"},
		{"dueOn": "2027-04-01", "returned": "No"},
	}
	want := map[string]string{
		"Today": "0", "This week": "0 1", "This month": "0 1 2 3", "This quarter": "0 1 2 3 6", "Last 30 days": "0 1 2 4", "Overdue": "1 4",
	}
	presets := DatePresets(object, "due")
	if len(presets) != len(want) {
		t.Fatalf("presets %v", presets)
	}
	for _, preset := range presets {
		var kept []string
		for i, row := range rows {
			got, err := e.Eval(preset.Where, func(name string) (string, bool) { value, ok := row[name]; return value, ok })
			if err != nil {
				t.Fatalf("%s: %s: %v", preset.Label, preset.Where, err)
			}
			if got == true {
				kept = append(kept, string(rune('0'+i)))
			}
		}
		if got := strings.Join(kept, " "); got != want[preset.Label] {
			t.Errorf("%s (%s) keeps %q, want %q", preset.Label, preset.Where, got, want[preset.Label])
		}
	}
	if DatePresets(object, "returned") != nil {
		t.Error("a yes or no has date presets")
	}
}

func TestOpenRowsLeaveOutTheFinished(t *testing.T) {
	for fields, want := range map[string]string{
		`, {"id": "paid", "name": "Paid", "type": "bool"}`:                                                         "not paid",
		`, {"id": "status", "name": "Status", "type": "string", "choices": ["Draft", "Sent", "Paid"]}`:             "status != 'Paid'",
		`, {"id": "stage", "name": "Stage", "type": "string", "choices": ["Lead", "Proposal", "Won", "Lost"]}`:     "stage != 'Won' and stage != 'Lost'",
		`, {"id": "state", "name": "State", "type": "string", "choices": ["To do", "Doing", "Done", "Cancelled"]}`: "state != 'Done' and state != 'Cancelled'",
		`, {"id": "note", "name": "Note", "type": "string"}`:                                                       "",
	} {
		if got := OpenRows(presetObject(t, fields)); got != want {
			t.Errorf("%s: %q, want %q", fields, got, want)
		}
	}
	if got := AndWhere("qty > 0", "not paid"); got != "(qty > 0) and (not paid)" {
		t.Errorf("AndWhere: %q", got)
	}
}

func TestTheOverdueHighlightMarksWhatTheOverduePresetKeeps(t *testing.T) {
	object := presetObject(t, `, {"id": "returned", "name": "Returned", "type": "bool"}`)
	rule, ok := OverdueHighlight(object, "due")
	if !ok || rule["where"] != "days(dueOn, now.date) > 0 and not returned" || rule["tone"] != "danger" || rule["label"] != "Overdue" {
		t.Fatalf("the Overdue highlight is %v (%v)", rule, ok)
	}
	if _, ok := OverdueHighlight(object, "returned"); ok {
		t.Error("a yes or no has an Overdue highlight")
	}
}

// A quarter starts where a grouped table's and a chart's quarters start, so the rows
// This quarter keeps are those a table grouped by quarter heads with this quarter, and
// ${now.quarterStart} in a rule's text reads the same day.
func TestAQuarterStartsWhereAGroupedTablesQuarterDoes(t *testing.T) {
	for _, c := range []struct{ now, start, end string }{
		{"2027-01-13", "2027-01-01", "2027-03-31"},
		{"2027-05-31", "2027-04-01", "2027-06-30"},
		{"2027-09-30", "2027-07-01", "2027-09-30"},
		{"2027-12-01", "2027-10-01", "2027-12-31"},
	} {
		now, _ := time.Parse(time.DateOnly, c.now)
		start, _ := nowPeriod("quarterStart", now.Add(15*time.Hour))
		end, _ := nowPeriod("quarterEnd", now.Add(15*time.Hour))
		if start != c.start || end != c.end {
			t.Errorf("on %s the quarter runs %s to %s, want %s to %s", c.now, start, end, c.start, c.end)
		}
		if got, _ := dataPeriod("quarterEnd", now); got != c.end {
			t.Errorf("on %s a data file's quarter ends %s", c.now, got)
		}
		if got := withNow("${now.quarterStart}", now); got != c.start {
			t.Errorf("on %s ${now.quarterStart} reads %s", c.now, got)
		}
	}
}

// A view's where reads the last day of the week and the first and last of the year, as
// a data file's expressions do.
func TestAViewsWhereReadsTheWeeksAndTheYearsEnds(t *testing.T) {
	now := time.Date(2027, 5, 13, 10, 0, 0, 0, time.UTC) // a Thursday
	for name, want := range map[string]string{"weekStart": "2027-05-10", "weekEnd": "2027-05-16", "yearStart": "2027-01-01", "yearEnd": "2027-12-31"} {
		if got, _ := nowPeriod(name, now); got != want {
			t.Errorf("now.%s is %s, want %s", name, got, want)
		}
	}
}

// A tick box whose name ends in -ed is not a mark that a row is finished unless it is
// one of the words that say so: vaccinated, insured or subscribed rows are not done,
// so the open rows and the Overdue preset leave them in.
func TestATickBoxEndingInEdIsNotAFinishedMark(t *testing.T) {
	for _, name := range []string{"Vaccinated", "Insured", "Subscribed", "Registered", "Licensed"} {
		object := presetObject(t, `, {"id": "flag", "name": "`+name+`", "type": "bool"}`)
		if open := OpenRows(object); open != "" {
			t.Errorf("%s reads as a finished mark: %q", name, open)
		}
	}
	if open := OpenRows(presetObject(t, `, {"id": "returned", "name": "Returned", "type": "bool"}`)); open != "not returned" {
		t.Errorf("Returned is no finished mark: %q", open)
	}
}

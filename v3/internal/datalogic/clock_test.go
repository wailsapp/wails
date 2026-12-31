package datalogic_test

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

const visitFile = `{"version": 1, "name": "Visit", "table": "visit", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "name", "name": "Name", "type": "string"},
	{"id": "arrived", "name": "Arrived", "type": "time", "default": "now"},
	{"id": "seen", "name": "Seen", "type": "time", "onUpdate": "now"}
]}`

// Preview writes its records at the samples' clock: a new record's default now and
// an update's stamp read it, so Preview's records agree with the samples' dates.
func TestPreviewWritesAtTheSampleClock(t *testing.T) {
	at := time.Date(2031, time.May, 6, 9, 30, 0, 0, time.Local)
	defer dataobject.SetClock(func() time.Time { return at })()
	memory, err := datalogic.NewMemory(object(t, "visit", visitFile))
	if err != nil {
		t.Fatal(err)
	}
	stored, _, err := memory.Save("visit", map[string]any{"name": "Ada"})
	if err != nil {
		t.Fatal(err)
	}
	if !atClock(stored["arrived"], at) {
		t.Fatalf("a new record arrived %v, want the clock's %v", stored["arrived"], at)
	}
	outcome, err := memory.Write("visit", "update", map[string]any{"id": stored["id"], "name": "Ada L"})
	if err != nil {
		t.Fatal(err)
	}
	if !atClock(outcome.Stored["seen"], at) {
		t.Fatalf("an update stamped %v, want the clock's %v", outcome.Stored["seen"], at)
	}
}

// atClock reports whether a stored time is the moment at, as Memory keeps it.
func atClock(value any, at time.Time) bool {
	switch typed := value.(type) {
	case time.Time:
		return typed.Equal(at)
	case string:
		return typed == dataobject.FormatTime(at)
	}
	return false
}

// lateLoanFile is a library's loans, which fall due: the computed late, a rule and a
// view's where all read now, and a loan's out date is today by default.
const lateLoanFile = `{"version": 1, "name": "Loan", "table": "loan", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "title", "name": "Title", "type": "string"},
	{"id": "out", "name": "Out", "type": "time", "default": "today"},
	{"id": "due", "name": "Due", "type": "time"},
	{"id": "seen", "name": "Seen", "type": "time", "onUpdate": "now"},
	{"id": "note", "name": "Note", "type": "string"}
], "computed": [{"id": "late", "name": "Late", "expr": "due < now.date"}],
"rules": [{"id": "stamp", "on": ["create"], "actions": [{"type": "record.set", "params": {"field": "note", "expr": "'Lent on ' + now.date"}}]},
	{"id": "say", "on": ["create"], "actions": [{"type": "log", "params": {"message": "${event.title} went out on ${now.date}"}}]}],
"samples": [{"title": "Dune", "out": "2027-01-01", "due": "2027-01-10"}, {"title": "Emma", "out": "2027-01-06", "due": "2027-01-20"}]}`

// Preview and simulate run on a clock of their own, so that a record can be tried on
// another day than today: the defaults and stamps of a write are made at it, and the
// rules, the computed values and a data-source's where read it as now.
func TestMemoryRunsOnItsOwnClock(t *testing.T) {
	at := time.Date(2027, time.January, 15, 9, 30, 0, 0, time.Local)
	memory, err := datalogic.NewSampleMemoryAt(func() time.Time { return at }, object(t, "loan", lateLoanFile))
	if err != nil {
		t.Fatal(err)
	}
	var root viewdoc.Node
	if err := json.Unmarshal([]byte(`{"id": "page", "type": "page", "children": [
		{"id": "late", "type": "data-source", "props": {"object": "loan", "name": "late", "where": "due < now.date"}}]}`), &root); err != nil {
		t.Fatal(err)
	}
	shown := func() []string {
		var titles []string
		for _, row := range memory.ViewRows(&root)["late.rows"] {
			titles = append(titles, row["title"]+" "+row["late"])
		}
		return titles
	}
	if got := shown(); !slices.Equal(got, []string{"Dune Yes"}) {
		t.Fatalf("on the 15th the late loans are %q", got)
	}
	made, err := memory.Write("loan", "create", map[string]any{"title": "Ivanhoe", "due": "2027-01-16"})
	if err != nil {
		t.Fatal(err)
	}
	if got := datalogic.Text(made.Stored["out"]); got != "2027-01-15" {
		t.Fatalf("a loan made on the 15th went out on %q", got)
	}
	if got := made.Stored["note"]; got != "Lent on 2027-01-15" {
		t.Fatalf("the rule read now as %q", got)
	}
	if logs := made.Effects.Logs; len(logs) != 1 || logs[0].Message != "Ivanhoe went out on 2027-01-15" {
		t.Fatalf("the rule's text read now as %+v", logs)
	}
	updated, err := memory.Write("loan", "update", map[string]any{"id": 1, "title": "Dune Messiah"})
	if err != nil {
		t.Fatal(err)
	}
	if got := datalogic.Text(updated.Stored["seen"]); got != "2027-01-15 09:30" {
		t.Fatalf("an update on the 15th was stamped %q", got)
	}
	at = at.AddDate(0, 0, 2)
	if got := shown(); !slices.Equal(got, []string{"Dune Messiah Yes", "Ivanhoe Yes"}) {
		t.Fatalf("on the 17th the late loans are %q", got)
	}

	simulated, err := datalogic.SimulateAt(time.Date(2027, time.March, 1, 8, 0, 0, 0, time.Local), []*dataobject.Object{object(t, "loan", lateLoanFile)}, "loan", "create", map[string]any{"title": "Kim", "due": "2027-02-01"})
	if err != nil {
		t.Fatal(err)
	}
	if simulated.Now != "2027-03-01 08:00" || simulated.Record["out"] != "2027-03-01" || simulated.Record["late"] != "Yes" || simulated.Record["note"] != "Lent on 2027-03-01" {
		t.Fatalf("a simulation on 1 March: now %q, record %v", simulated.Now, simulated.Record)
	}
}

// With no clock of its own, memory reads the data logic's, which a test pins, and not
// the machine's: its defaults, its rules' now and their text all follow it.
func TestMemoryWithoutAClockReadsTheDataLogics(t *testing.T) {
	at := time.Date(2027, time.March, 1, 10, 0, 0, 0, time.Local)
	defer datalogic.SetClock(func() time.Time { return at })()
	memory, err := datalogic.NewSampleMemory(object(t, "loan", lateLoanFile))
	if err != nil {
		t.Fatal(err)
	}
	if got := memory.Now(); !got.Equal(at) {
		t.Fatalf("memory reads now as %v", got)
	}
	made, err := memory.Write("loan", "create", map[string]any{"title": "Ivanhoe", "due": "2027-03-10"})
	if err != nil {
		t.Fatal(err)
	}
	if got := datalogic.Text(made.Stored["out"]); got != "2027-03-01" {
		t.Errorf("a loan made on the 1st went out on %q", got)
	}
	if got := made.Stored["note"]; got != "Lent on 2027-03-01" {
		t.Errorf("the rule read now as %q", got)
	}
	if logs := made.Effects.Logs; len(logs) != 1 || logs[0].Message != "Ivanhoe went out on 2027-03-01" {
		t.Errorf("the rule's text read now as %+v", logs)
	}
}

package datalogic_test

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

func newMemory(t *testing.T, objects ...*dataobject.Object) *datalogic.Memory {
	t.Helper()
	memory, err := datalogic.NewMemory(objects...)
	if err != nil {
		t.Fatal(err)
	}
	return memory
}

// A rule reads the moment as ${now}, ${now.date} and the rest: in the values it sets
// and creates, in what it says, and in its conditions.
func TestARuleReadsNowInItsValuesTextAndConditions(t *testing.T) {
	memory := newMemory(t, object(t, "order", `{
	  "version": 1, "name": "Order", "table": "order",
	  "fields": [
	    {"id": "id", "name": "ID", "type": "int", "key": true},
	    {"id": "due", "name": "Due", "type": "time"},
	    {"id": "placed", "name": "Placed", "type": "time"},
	    {"id": "stamped", "name": "Stamped", "type": "time"},
	    {"id": "month", "name": "Month", "type": "string"},
	    {"id": "note", "name": "Note", "type": "string"}
	  ],
	  "rules": [
	    {"id": "placed", "on": ["create"], "actions": [
	      {"type": "record.set", "params": {"field": "placed", "value": "${now.date}"}},
	      {"type": "record.set", "params": {"field": "stamped", "value": "${now}"}},
	      {"type": "record.set", "params": {"field": "month", "value": "from ${now.monthStart}"}},
	      {"type": "notification.send", "params": {"title": "Placed on ${now.date}", "body": "in ${now.year}"}},
	      {"type": "log", "params": {"message": "at ${now}"}}
	    ]},
	    {"id": "today", "on": ["create"], "conditions": [{"type": "equals", "left": "${event.due}", "right": "${now.date}"}],
	     "actions": [{"type": "record.set", "params": {"field": "note", "value": "due ${now.date}"}}]}
	  ]
	}`))
	began := time.Now()
	today := began.Format(time.DateOnly)
	stored, effects, err := memory.Save("order", map[string]any{"due": today})
	if err != nil {
		t.Fatal(err)
	}
	if time.Now().Format(time.DateOnly) != today {
		t.Skip("the date changed while the order was saved")
	}
	if stored["placed"] != today {
		t.Errorf("placed = %v, want %s", stored["placed"], today)
	}
	if stamped, ok := stored["stamped"].(string); !ok || stamped[:len(today)] != today {
		t.Errorf("stamped = %v, want the moment", stored["stamped"])
	}
	if want := "from " + began.Format("2006-01") + "-01"; stored["month"] != want {
		t.Errorf("month = %v, want %s", stored["month"], want)
	}
	if stored["note"] != "due "+today {
		t.Errorf("note = %v: the condition on ${now.date} did not hold", stored["note"])
	}
	if len(effects.Notices) != 1 || effects.Notices[0].Title != "Placed on "+today || effects.Notices[0].Body != "in "+strconv.Itoa(began.Year()) {
		t.Errorf("the notice said %+v", effects.Notices)
	}
	if len(effects.Logs) != 1 || len(effects.Logs[0].Message) != len("at 2006-01-02 15:04:05") {
		t.Errorf("the log said %+v", effects.Logs)
	}
	stored, _, err = memory.Save("order", map[string]any{"due": "2001-02-03"})
	if err != nil {
		t.Fatal(err)
	}
	if stored["note"] != nil && stored["note"] != "" {
		t.Errorf("note = %v for an order not due today", stored["note"])
	}
}

// An empty yes or no reads as no in a rule, as a checkbox shows it: in conditions on
// the record and on the record as it was, and in what the rule says.
func TestAnEmptyYesOrNoReadsAsNoInARule(t *testing.T) {
	memory := newMemory(t, object(t, "job", `{
	  "version": 1, "name": "Job", "table": "job",
	  "fields": [
	    {"id": "id", "name": "ID", "type": "int", "key": true},
	    {"id": "title", "name": "Title", "type": "string"},
	    {"id": "urgent", "name": "Urgent", "type": "bool"},
	    {"id": "note", "name": "Note", "type": "string"}
	  ],
	  "rules": [
	    {"id": "calm", "on": ["create", "update"], "conditions": [{"type": "equals", "left": "${event.urgent}", "right": "false"}],
	     "actions": [{"type": "record.set", "params": {"field": "note", "value": "urgent: ${event.urgent}"}}]},
	    {"id": "raised", "on": ["update"], "conditions": [{"type": "equals", "left": "${event.before.urgent}", "right": "false"}, {"type": "truthy", "left": "${event.urgent}"}],
	     "actions": [{"type": "notification.send", "params": {"title": "Raised ${event.title}"}}]}
	  ]
	}`))
	job, _, err := memory.Save("job", map[string]any{"title": "Fence"})
	if err != nil {
		t.Fatal(err)
	}
	if job["note"] != "urgent: false" {
		t.Errorf("note = %v, want the empty yes or no read as no", job["note"])
	}
	// Stored without its rules, with no yes or no at all.
	if _, err := memory.Create("job", map[string]any{"title": "Gate"}); err != nil {
		t.Fatal(err)
	}
	gate := memory.Find("job", 2.0)
	gate["urgent"] = true
	_, effects, err := memory.Save("job", gate)
	if err != nil {
		t.Fatal(err)
	}
	if len(effects.Notices) != 1 || effects.Notices[0].Title != "Raised Gate" {
		t.Errorf("raising a job whose yes or no was empty said %+v", effects.Notices)
	}
}

// An empty yes or no is no where a list keeps only the records an expression makes
// true, as the built app, which stores no, finds them.
func TestAnEmptyYesOrNoIsNoInAWhere(t *testing.T) {
	logic, err := datalogic.Compile(object(t, "job", `{"version": 1, "name": "Job", "table": "job", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "active", "name": "Active", "type": "bool"}
	]}`))
	if err != nil {
		t.Fatal(err)
	}
	records := []map[string]any{{"id": 1.0}, {"id": 2.0, "active": false}, {"id": 3.0, "active": true}}
	for where, want := range map[string]string{"active = false": "[0 1]", "not active": "[0 1]", "active": "[2]"} {
		query, err := logic.Query(datalogic.Arrangement{Where: where})
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprint(query.Apply(records)); got != want {
			t.Errorf("where %s keeps %s, want %s", where, got, want)
		}
	}
}

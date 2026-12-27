package datalogic

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// entries is an object whose records stamp the day they were made, as a rule reads it
// in its text, in an expression and in a computed value.
func entries(t *testing.T) *dataobject.Object {
	t.Helper()
	entry, err := dataobject.Parse("entry", []byte(`{"version": 1, "name": "Entry", "table": "entries", "fields": [
	    {"id": "id", "name": "ID", "type": "int", "key": true},
	    {"id": "text", "name": "Text", "type": "string"},
	    {"id": "stamp", "name": "Stamp", "type": "string"},
	    {"id": "said", "name": "Said", "type": "string"},
	    {"id": "read", "name": "Read", "type": "string"}],
	  "computed": [{"id": "today", "name": "Today", "expr": "now.date"}],
	  "rules": [{"id": "stamp", "on": ["create"], "actions": [
	    {"type": "record.set", "params": {"field": "stamp", "value": "${now.date}"}},
	    {"type": "record.set", "params": {"field": "said", "expr": "now.date"}},
	    {"type": "record.set", "params": {"field": "read", "value": "${event.today}"}}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	return entry
}

// A record a schedule's rule creates reads now, in its own rules, at the schedule's
// moment, as the record's defaults do, whatever the day on the data logic's clock.
func TestARecordAScheduleCreatesReadsNowAtItsMoment(t *testing.T) {
	defer SetClock(func() time.Time { return on2026(time.March, 10, 8, 0) })()
	daily := dataobject.Schedule{ID: "daily", At: json.RawMessage(`"08:00"`), Actions: []json.RawMessage{json.RawMessage(`{"type": "record.create", "params": {"object": "entry", "values": {"text": "made"}}}`)}}
	memory, err := NewMemory(notes(daily), entries(t))
	if err != nil {
		t.Fatal(err)
	}
	logic, _ := memory.Logic("note")
	for _, run := range NewSchedules([]*Logic{logic}, memory, &MemoryRan{}).Run(on2026(time.March, 16, 8, 30)) {
		if len(run.Effects.Problems) > 0 {
			t.Fatal(run.Effects.Problems)
		}
	}
	rows := memory.Rows("entry")
	if len(rows) != 1 || rows[0]["stamp"] != "2026-03-16" || rows[0]["said"] != "2026-03-16" || rows[0]["read"] != "2026-03-16" {
		t.Errorf("a schedule run for 16 March made %v, stamped the 16th", rows)
	}
}

// A record a write's rule creates reads now, in its own rules, as the write's rules
// read it, though the clock passes midnight while the write lands.
func TestARecordARuleCreatesReadsNowAsItsWriteDid(t *testing.T) {
	order, err := dataobject.Parse("order", []byte(`{"version": 1, "name": "Order", "table": "orders", "fields": [
	    {"id": "id", "name": "ID", "type": "int", "key": true},
	    {"id": "stamp", "name": "Stamp", "type": "string"},
	    {"id": "said", "name": "Said", "type": "string"}],
	  "rules": [{"id": "log", "on": ["create"], "actions": [
	    {"type": "record.set", "params": {"field": "stamp", "value": "${now.date}"}},
	    {"type": "record.set", "params": {"field": "said", "expr": "now.date"}},
	    {"type": "record.create", "params": {"object": "entry", "values": {"text": "ordered"}}}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	memory, err := NewMemory(order, entries(t))
	if err != nil {
		t.Fatal(err)
	}
	// Midnight passes once the order is stored, before the entry it makes is.
	defer SetClock(func() time.Time {
		if len(memory.Rows("order")) > 0 {
			return on2026(time.March, 17, 0, 0).Add(time.Second)
		}
		return on2026(time.March, 17, 0, 0).Add(-time.Second)
	})()
	stored, _, err := memory.Save("order", map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	made := memory.Rows("entry")
	if stored["stamp"] != "2026-03-16" || stored["said"] != "2026-03-16" {
		t.Fatalf("the order was stamped %v and %v, before midnight", stored["stamp"], stored["said"])
	}
	if len(made) != 1 || made[0]["stamp"] != stored["stamp"] || made[0]["said"] != stored["stamp"] || made[0]["read"] != stored["stamp"] {
		t.Errorf("the order stamped %v made %v", stored["stamp"], made)
	}
}

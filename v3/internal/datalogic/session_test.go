package datalogic_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A shift with places, whose computed places left reads its own fields, and a sample
// of each, which the canvas and Preview start from. The table is not seeded, so a
// built app starts empty, but Preview starts on the samples the canvas showed.
const shiftFile = `{
  "version": 1, "name": "Shift", "table": "shifts",
  "fields": [
    {"id": "id", "name": "ID", "type": "int", "key": true},
    {"id": "name", "name": "Name", "type": "string", "required": true},
    {"id": "capacity", "name": "Capacity", "type": "int", "max": 10},
    {"id": "booked", "name": "Booked", "type": "int"},
    {"id": "stage", "name": "Stage", "type": "string", "default": "Open"}
  ],
  "computed": [{"id": "places_left", "name": "PlacesLeft", "expr": "capacity - booked"}],
  "samples": [
    {"id": 1, "name": "Morning", "capacity": 4, "booked": 4},
    {"id": 2, "name": "Evening", "capacity": 6, "booked": 1}
  ],
  "rules": [
    {"id": "full", "name": "Full shifts close", "on": ["create", "update"],
     "conditions": [{"type": "equals", "left": "${event.booked}", "right": "${event.capacity}"}],
     "actions": [
       {"type": "record.set", "params": {"field": "stage", "value": "Full"}},
       {"type": "notification.send", "params": {"title": "Shift full", "body": "${event.name} is full"}},
       {"type": "record.create", "params": {"object": "audit", "values": {"order": "${event.id}", "note": "${event.name} filled"}}}
     ]}
  ]
}`

func shifts(t *testing.T) *datalogic.Memory {
	t.Helper()
	memory, err := datalogic.NewSampleMemory(object(t, "shift", shiftFile), object(t, "audit", auditFile))
	if err != nil {
		t.Fatal(err)
	}
	return memory
}

func shiftView(t *testing.T, props string) *viewdoc.Node {
	t.Helper()
	var root viewdoc.Node
	if err := json.Unmarshal([]byte(`{"id": "page", "type": "page", "children": [
	  {"id": "shifts", "type": "data-source", "props": `+props+`},
	  {"id": "unknown", "type": "data-source", "props": {"object": "nothing"}}
	]}`), &root); err != nil {
		t.Fatal(err)
	}
	return &root
}

// Preview opens on the rows the canvas shows: the samples, with their defaults and
// computed values, in the data-source's order, whether or not the app seeds them.
func TestPreviewStartsOnTheRowsTheCanvasShows(t *testing.T) {
	memory := shifts(t)
	view := shiftView(t, `{"object": "shift", "order": "-placesLeft"}`)
	rows := memory.ViewRows(view)["shifts.rows"]
	if len(rows) != 2 || rows[0]["name"] != "Evening" || rows[0]["placesLeft"] != "5" || rows[1]["placesLeft"] != "0" {
		t.Fatalf("rows = %v", rows)
	}
	if rows[0]["stage"] != "Open" {
		t.Fatalf("a sample left without a stage takes its default, as the canvas shows it: %v", rows[0])
	}
	if _, found := memory.ViewRows(view)["nothings.rows"]; found {
		t.Fatal("a data-source of a file memory does not hold shows nothing")
	}
	limited := memory.ViewRows(shiftView(t, `{"object": "shift", "name": "open", "where": "placesLeft > 0"}`))["open.rows"]
	if len(limited) != 1 || limited[0]["name"] != "Evening" {
		t.Fatalf("a where keeps the rows it holds for: %v", limited)
	}
	if got := memory.KeyName("shift"); got != "id" {
		t.Fatalf("KeyName = %q", got)
	}
}

// A write in Preview recomputes the record's computed values from what it holds now,
// not from a sample, and says which rules ran, what they set and what they created.
func TestAWriteSaysWhatItsRulesDid(t *testing.T) {
	memory := shifts(t)
	outcome, err := memory.Write("shift", "create", map[string]any{"name": "Night", "capacity": "3", "booked": 3})
	if err != nil {
		t.Fatal(err)
	}
	logic, _ := memory.Logic("shift")
	row := logic.Row(outcome.Stored)
	if row["placesLeft"] != "0" || row["stage"] != "Full" || row["id"] != "3" {
		t.Fatalf("stored = %v", row)
	}
	effects := outcome.Effects
	if !slices.Equal(effects.Ran, []datalogic.Ran{{Object: "shift", Rule: "Full shifts close"}, {Object: "audit", Rule: "noted"}}) {
		t.Fatalf("ran = %v", effects.Ran)
	}
	if effects.Set["stage"] != "Full" || len(effects.Notices) != 1 || effects.Notices[0].Body != "Night is full" {
		t.Fatalf("effects = %+v", effects)
	}
	if len(effects.Created) != 1 || effects.Created[0].Object != "audit" || effects.Created[0].Record["note"] != "Night filled" {
		t.Fatalf("created = %+v", effects.Created)
	}

	// An update names only what changes, and the record's values are worked out again.
	outcome, err = memory.Write("shift", "update", map[string]any{"id": 2, "booked": 2})
	if err != nil {
		t.Fatal(err)
	}
	if row := logic.Row(outcome.Stored); row["placesLeft"] != "4" || row["name"] != "Evening" {
		t.Fatalf("updated = %v", row)
	}
	if logic.Row(outcome.Before)["booked"] != "1" {
		t.Fatalf("before = %v", outcome.Before)
	}
	// Save creates or updates by the key, as a form's does.
	if outcome, err = memory.Write("shift", "save", map[string]any{"id": 2, "booked": 6}); err != nil || logic.Row(outcome.Stored)["stage"] != "Full" {
		t.Fatalf("save = %v, %v", outcome.Stored, err)
	}
}

// A refused write stores nothing, whether a field's checks or a rule refuse it.
func TestARefusedWriteStoresNothing(t *testing.T) {
	memory := shifts(t)
	_, err := memory.Write("shift", "create", map[string]any{"name": "Huge", "capacity": 12})
	var refusal *datalogic.Refusal
	if !errors.As(err, &refusal) || refusal.Field.ID != "capacity" {
		t.Fatalf("err = %v", err)
	}
	if _, err := memory.Write("shift", "create", map[string]any{"capacity": 2}); !errors.As(err, &refusal) || refusal.Field.ID != "name" {
		t.Fatalf("a required field left empty: %v", err)
	}
	if got := len(memory.Rows("shift")); got != 2 {
		t.Fatalf("rows = %d", got)
	}
	if _, err := memory.Write("shift", "update", map[string]any{"id": 9}); err == nil || !strings.Contains(err.Error(), "its records' IDs are 1, 2") {
		t.Fatal("an update of a record that is not there is no write")
	}
	if _, err := memory.Write("shift", "rename", nil); err == nil {
		t.Fatal("rename is not a write")
	}
}

// Preview undoes a change by putting back what memory held before it.
func TestASnapshotPutsTheRecordsBack(t *testing.T) {
	memory := shifts(t)
	before := memory.Snapshot()
	if _, err := memory.Write("shift", "create", map[string]any{"name": "Night", "capacity": 3, "booked": 3}); err != nil {
		t.Fatal(err)
	}
	if _, err := memory.Write("shift", "delete", map[string]any{"id": 1}); err != nil {
		t.Fatal(err)
	}
	after := memory.Snapshot()
	memory.Restore(before)
	if got := len(memory.Rows("shift")); got != 2 || memory.Find("shift", 1.0) == nil || len(memory.Rows("audit")) != 0 {
		t.Fatalf("restored: %v and %v", memory.Rows("shift"), memory.Rows("audit"))
	}
	// A record made after the restore takes the key the undone one had.
	made, err := memory.Write("shift", "create", map[string]any{"name": "Late"})
	if err != nil || made.Stored["id"] != 3.0 {
		t.Fatalf("made = %v, %v", made.Stored, err)
	}
	memory.Restore(after)
	if memory.Find("shift", 1.0) != nil || len(memory.Rows("audit")) != 1 {
		t.Fatalf("redone: %v", memory.Rows("shift"))
	}
}

// wails3 edit data simulate tells an agent what a write would do, from the samples,
// without writing anything.
func TestSimulateSaysWhatAWriteWouldDo(t *testing.T) {
	objects := []*dataobject.Object{object(t, "shift", shiftFile), object(t, "audit", auditFile)}
	sim, err := datalogic.Simulate(objects, "shift", "update", map[string]any{"id": 2, "booked": 6})
	if err != nil {
		t.Fatal(err)
	}
	if sim.Refused != nil || sim.Before["booked"] != "1" || sim.Record["placesLeft"] != "0" || sim.Set["stage"] != "Full" {
		t.Fatalf("sim = %+v", sim)
	}
	if !slices.Equal(sim.Rules, []string{"shift: Full shifts close", "audit: noted"}) || len(sim.Created) != 1 || sim.Created[0].Record["note"] != "Evening filled" {
		t.Fatalf("rules = %v, created = %v", sim.Rules, sim.Created)
	}
	if len(sim.Logs) != 1 || sim.Logs[0] != "audit: audit: Evening filled" {
		t.Fatalf("logs = %v", sim.Logs)
	}
	refused, err := datalogic.Simulate(objects, "shift", "create", map[string]any{"name": "Huge", "capacity": 11})
	if err != nil || refused.Refused == nil || refused.Refused.Field != "capacity" || refused.Record != nil {
		t.Fatalf("refused = %+v, %v", refused, err)
	}
	if _, err := datalogic.Simulate(objects, "shift", "create", map[string]any{"colour": "red"}); err == nil {
		t.Fatal("a field the object does not have is no write")
	}
	encoded, _ := json.Marshal(sim)
	if !strings.Contains(string(encoded), `"notices":[{"title":"Shift full","body":"Evening is full"}]`) {
		t.Fatalf("json = %s", encoded)
	}
}

// The rules run before the checks, as an application's data-source runs them: a rule
// may fill in a required field, and a value a rule sets must pass its field's checks.
func TestTheChecksReadWhatTheRulesSet(t *testing.T) {
	memory, err := datalogic.NewSampleMemory(object(t, "ticket", `{
	  "version": 1, "name": "Ticket", "table": "tickets",
	  "fields": [
	    {"id": "id", "name": "ID", "type": "int", "key": true},
	    {"id": "title", "name": "Title", "type": "string", "required": true},
	    {"id": "priority", "name": "Priority", "type": "int", "max": 5}
	  ],
	  "rules": [
	    {"id": "named", "on": ["create"], "actions": [{"type": "record.set", "params": {"field": "title", "value": "Untitled"}}]},
	    {"id": "urgent", "on": ["update"], "actions": [{"type": "record.set", "params": {"field": "priority", "expr": "priority + 10"}}]}
	  ]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	made, err := memory.Write("ticket", "create", map[string]any{"priority": 1})
	if err != nil || made.Stored["title"] != "Untitled" {
		t.Fatalf("a rule that fills in a required field: %v, %v", made.Stored, err)
	}
	_, err = memory.Write("ticket", "update", map[string]any{"id": 1, "priority": 2})
	var refusal *datalogic.Refusal
	if !errors.As(err, &refusal) || refusal.Field.ID != "priority" {
		t.Fatalf("a rule that sets a value past its max: %v", err)
	}
	if got := memory.Find("ticket", 1.0)["priority"]; got != 1.0 {
		t.Fatalf("the refused update was stored: priority %v", got)
	}
}

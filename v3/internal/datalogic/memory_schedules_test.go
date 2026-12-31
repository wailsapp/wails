package datalogic

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A schedule run in memory, on a clock of its own as Preview's, writes as a write's
// rules do: what it creates takes its defaults on the clock's day and is judged by
// its checks, unique among them, and a run that cannot create everything leaves
// memory as it was and says why.
func TestAScheduleRunInMemoryWritesAsAWritesRulesDo(t *testing.T) {
	entry := &dataobject.Object{File: "entry", Version: dataobject.Version, Name: "Entry", Table: "entries", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "int", Key: true},
		{ID: "text", Name: "Text", Type: "string", Unique: true},
		{ID: "made", Name: "Made", Type: "time", Default: "today"},
	}}
	tally := &dataobject.Object{File: "tally", Version: dataobject.Version, Name: "Tally", Table: "tallies", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "int", Key: true},
		{ID: "note", Name: "Note", Type: "string"},
	}}
	daily := dataobject.Schedule{ID: "daily", At: json.RawMessage(`"08:00"`), Actions: []json.RawMessage{
		json.RawMessage(`{"type": "record.create", "params": {"object": "tally", "values": {"note": "ran"}}}`),
		json.RawMessage(`{"type": "record.create", "params": {"object": "entry", "values": {"text": "the one entry"}}}`)}}
	at := time.Date(2027, time.January, 15, 9, 0, 0, 0, time.Local)
	memory, err := NewSampleMemoryAt(func() time.Time { return at }, notes(daily), entry, tally)
	if err != nil {
		t.Fatal(err)
	}
	logic, _ := memory.Logic("note")
	schedules := NewSchedules([]*Logic{logic}, memory, &MemoryRan{})
	for _, run := range schedules.Run(memory.Now()) {
		if len(run.Effects.Problems) > 0 {
			t.Fatal(run.Effects.Problems)
		}
	}
	entries, tallies := memory.Rows("entry"), memory.Rows("tally")
	if len(entries) != 1 || len(tallies) != 1 {
		t.Fatalf("on the 15th the schedule made entries %v and tallies %v", entries, tallies)
	}
	if made, _ := dateOf(entries[0]["made"]); made.Format(time.DateOnly) != "2027-01-15" {
		t.Errorf("an entry made on the 15th starts with made %v", entries[0]["made"])
	}
	at = at.AddDate(0, 0, 1)
	runs := schedules.Run(memory.Now())
	if len(runs) != 1 || len(runs[0].Effects.Problems) != 1 {
		t.Fatalf("on the 16th, with its entry's text taken, the schedule ran %+v", runs)
	}
	if said := runs[0].Effects.Problems[0].Error(); !strings.Contains(said, "could not create a record of entry: Text must be unique") {
		t.Errorf("the refused run says %q", said)
	}
	if entries, tallies := memory.Rows("entry"), memory.Rows("tally"); len(entries) != 1 || len(tallies) != 1 {
		t.Errorf("a refused run kept entries %v and tallies %v", entries, tallies)
	}
}

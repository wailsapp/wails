package datasamples_test

import (
	"slices"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/datasamples"
)

// parsed is a data file's object, read as wails3 reads one.
func parsed(t *testing.T, file, data string) *dataobject.Object {
	t.Helper()
	object, err := dataobject.Parse(file, []byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return object
}

const memberFile = `{"version": 1, "name": "Member", "table": "members", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "name", "name": "Name", "type": "string", "required": true}
], "samples": [{"id": "m1", "name": "Ada Park"}, {"id": "m2", "name": "Sam Rivera"}, {"id": "m3", "name": "Lee Chen"}]}`

const visitFile = `{"version": 1, "name": "Visit", "table": "visits", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "member", "name": "Member", "type": "string", "references": "member", "required": true},
	{"id": "fee", "name": "Fee", "type": "money", "currency": "JPY"},
	{"id": "opens", "name": "Opens", "type": "timeOfDay"},
	{"id": "visited_on", "name": "VisitedOn", "type": "time"}
]}`

// A field that references another object's records takes the key of one of its
// samples, money takes its currency's minor units (none for yen), and a time of day
// takes a time: each a value the app stores, none of them left empty.
func TestSamplesHoldReferencesMoneyAndTimesOfDay(t *testing.T) {
	defer dataobject.SetClock(func() time.Time { return time.Date(2026, time.March, 17, 9, 0, 0, 0, time.Local) })()
	member, visit := parsed(t, "member", memberFile), parsed(t, "visit", visitFile)
	made := datasamples.Generate([]*dataobject.Object{member, visit}, visit, 6, datasamples.Options{Domain: "Gym"})
	if len(made) != 6 {
		t.Fatalf("made %d visits, want 6", len(made))
	}
	for i, sample := range made {
		if key := sample["Member"]; !slices.Contains([]any{"m1", "m2", "m3"}, key) {
			t.Errorf("visit %d refers to %v, not a member's key", i+1, key)
		}
		fee, ok := sample["Fee"].(float64)
		if !ok || fee <= 0 || fee != float64(int64(fee)) {
			t.Errorf("visit %d costs %v, want a whole number of yen", i+1, sample["Fee"])
		}
		if opens, ok := sample["Opens"].(string); !ok {
			t.Errorf("visit %d opens at %v, want a time of day", i+1, sample["Opens"])
		} else if _, ok := dataobject.ParseTimeOfDay(opens); !ok {
			t.Errorf("visit %d opens at %q, not a time of day", i+1, opens)
		}
	}
}

package datalogic_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

const timedFile = `{"version": 1, "name": "Visit", "table": "visit", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "who", "name": "Who", "type": "string"},
	{"id": "at", "name": "At", "type": "time"}
], "computed": [{"id": "late", "name": "Late", "expr": "who"}]}`

type visit struct {
	ID  string    `data:"id,key"`
	Who string    `data:"who"`
	At  time.Time `data:"at"`
}

// Go orders time fields by the whole time, as the database does: two visits in one
// minute, and one a second after midnight, are not ties.
func TestGoOrdersTimesByTheWholeTime(t *testing.T) {
	logic, err := datalogic.Compile(object(t, "visit", timedFile))
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 3, 1, 0, 0, 0, 0, time.Local)
	visits := []visit{
		{"1", "Ada", day.Add(10*time.Hour + 30*time.Second)},
		{"2", "Bea", day.Add(10*time.Hour + 10*time.Second)},
		{"3", "Cy", day.Add(time.Second)},
		{"4", "Di", day},
		{"5", "Ed", day.Add(10*time.Hour + 10*time.Second + 500*time.Millisecond)},
	}
	records := make([]map[string]any, len(visits))
	for i, v := range visits {
		records[i] = datalogic.Values(v)
	}
	query, err := logic.Query(datalogic.Arrangement{Order: []string{"at"}, Where: "late != \"\""})
	if err != nil {
		t.Fatal(err)
	}
	var shown []string
	for _, index := range query.Apply(records) {
		shown = append(shown, visits[index].Who)
	}
	if want := []string{"Di", "Cy", "Bea", "Ed", "Ada"}; fmt.Sprint(shown) != fmt.Sprint(want) {
		t.Fatalf("ordered by time, the visits are %v, want %v", shown, want)
	}
}

// A time with seconds reads back as the time it was, so a rule that copies one sets
// the field to that time.
func TestATimeWithSecondsReadsBack(t *testing.T) {
	moment := time.Date(2026, 3, 1, 10, 0, 10, 500_000_000, time.Local)
	text := datalogic.Values(visit{At: moment})["at"].(string)
	back, ok := dataobject.ParseTime(text)
	if !ok || !back.Equal(moment) {
		t.Fatalf("%v is written %q and reads back as %v", moment, text, back)
	}
}

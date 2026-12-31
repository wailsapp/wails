package importer_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// visitTables are visits with a day, a day and a time, and a time of day.
const visitTables = `"database": {"tables": [{"id": "visits", "columns": [
	{"name": "who", "type": "text"}, {"name": "booked_on", "type": "date"}, {"name": "starts_at", "type": "datetime"},
	{"name": "left_on", "type": "date"}, {"name": "opens", "type": "time"}],
	"sampleRows": [{"who": "Ada", "booked_on": "2026-03-01", "starts_at": "2026-03-18 09:00", "left_on": "2026-03-19", "opens": "09:30"}]}]}`

// A table shows a date as Constructor did when it gave the column no format: short,
// 18 Mar 2026, 09:00, rather than as a view shows a time it is not told how to,
// 2026-03-18 09:00. A format the table gives stays, and a time of day shows as stored.
func TestAnImportedTableShowsItsDatesAsConstructorDid(t *testing.T) {
	result := withData(t, project(`{"id": "visits", "type": "table", "props": {"source": "visits", "columns": [], "columnFormats": {"left_on": "relative"}}}`, visitTables))
	table := node(t, result, "main.view.json", "visits")
	formats, _ := json.Marshal(table.Props["columnFormats"])
	if want := `{"booked_on":"short","left_on":"relative","starts_at":"short"}`; string(formats) != want {
		t.Errorf("columnFormats %s, want %s", formats, want)
	}
	drawn := layout(t, viewFiles(result), "main.view.json")
	for _, want := range []string{"1 Mar 2026", "18 Mar 2026, 09:00", "09:30"} {
		if !strings.Contains(drawn, want) {
			t.Errorf("the table does not show %q:\n%s", want, drawn)
		}
	}
	if strings.Contains(drawn, "2026-03-18 09:00") {
		t.Errorf("the table shows a date as stored:\n%s", drawn)
	}
}

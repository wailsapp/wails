package datasamples

import (
	"fmt"
	"testing"
	"time"
)

// senseSchema is walkthrough 6's two apps in one schema: people,
// projects and their tasks, rooms and their bookings, and a hotel's stays.
func senseSchema() DatabaseSchema {
	return DatabaseSchema{Tables: []*DatabaseTable{
		{Name: "people", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "email", Type: "text"}}},
		{Name: "projects", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "due_on", Type: "date"}}},
		{Name: "tasks", Columns: []*DatabaseColumn{
			{Name: "title", Type: "text"},
			{Name: "project", Type: ColumnTypeReference, References: "projects"},
			{Name: "assignee", Type: ColumnTypeReference, References: "people"},
			{Name: "priority", Type: "text", Choices: []string{"Low", "High"}},
			{Name: "status", Type: "text", Choices: []string{"To do", "Doing", "Done"}},
			{Name: "Due", Type: "date"},
			{Name: "completed_on", Type: "date"},
			{Name: "reviewed_at", Type: "datetime"},
		}},
		{Name: "rooms", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "capacity", Type: "integer"}}},
		{Name: "bookings", Columns: []*DatabaseColumn{
			{Name: "title", Type: "text"},
			{Name: "room", Type: ColumnTypeReference, References: "rooms"},
			{Name: "startsAt", Type: "datetime"},
			{Name: "endsAt", Type: "datetime"},
		}},
		{Name: "stays", Columns: []*DatabaseColumn{
			{Name: "guest", Type: "text"},
			{Name: "check_in", Type: "date"},
			{Name: "check_out", Type: "date"},
			{Name: "valid_from", Type: "date"},
			{Name: "valid_to", Type: "date"},
		}},
	}}
}

func senseColumn(table *DatabaseTable, column string) []any {
	var out []any
	for _, row := range table.SampleRows {
		out = append(out, row[column])
	}
	return out
}

// TestSampleSenseKeepsWhatItCannotRead: a required completed date stays,
// a table with no status keeps its dates, a unique reference names each
// row once, and a column's declared choices still cycle.
func TestSampleSenseKeepsWhatItCannotRead(t *testing.T) {
	setRuleNow(t, time.Date(2026, time.March, 18, 15, 40, 0, 0, time.UTC))
	required := &DatabaseTable{Name: "tasks", Columns: []*DatabaseColumn{
		{Name: "status", Type: "text", Choices: []string{"Open", "Done"}},
		{Name: "completed_on", Type: "date", Required: true},
	}}
	for i, row := range sampleRowsFor(required, 4) {
		if row["completed_on"] == nil {
			t.Errorf("required row %d lost completed_on", i)
		}
		if want := []string{"Open", "Done"}[i%2]; row["status"] != want {
			t.Errorf("row %d status %v, want %s", i, row["status"], want)
		}
	}
	noStatus := &DatabaseTable{Name: "logs", Columns: []*DatabaseColumn{{Name: "closed_at", Type: "datetime"}, {Name: "priority", Type: "text", Choices: []string{"Low", "High"}}}}
	for i, row := range sampleRowsFor(noStatus, 4) {
		if row["closed_at"] == nil {
			t.Errorf("row %d of a table with no status lost closed_at", i)
		}
	}
	unique := &DatabaseTable{Name: "badges", Columns: []*DatabaseColumn{{Name: "person", Type: ColumnTypeReference, References: "people", Unique: true}}}
	rows := sampleRowsWithOptions(unique, 0, 4, map[string][]string{"person": {"1", "2", "3", "4"}})
	if got := fmt.Sprint(senseColumn(&DatabaseTable{SampleRows: rows}, "person")); got != "[1 2 3 4]" {
		t.Errorf("a unique reference names %s", got)
	}
}

func countOf(list []string, want string) int {
	n := 0
	for _, s := range list {
		if s == want {
			n++
		}
	}
	return n
}

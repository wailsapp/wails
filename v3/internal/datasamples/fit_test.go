package datasamples

import (
	"fmt"
	"testing"
	"time"
)

// fitSchema is agent dogfood 8's and UX walkthrough 7's two apps, and
// walkthrough 6's bookings, in one schema.
func fitSchema() DatabaseSchema {
	return DatabaseSchema{Tables: []*DatabaseTable{
		{Name: "customers", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "email", Type: "text"}}},
		{Name: "invoices", Columns: []*DatabaseColumn{
			{Name: "number", Type: "text"},
			{Name: "customer", Type: ColumnTypeReference, References: "customers"},
			{Name: "issued", Type: "date"},
			{Name: "due", Type: "date"},
			{Name: "status", Type: "text", Choices: []string{"Draft", "Sent", "Paid"}},
		}},
		{Name: "agents", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}}},
		{Name: "tickets", Columns: []*DatabaseColumn{
			{Name: "title", Type: "text"},
			{Name: "category", Type: "text"},
			{Name: "agent", Type: ColumnTypeReference, References: "agents"},
			{Name: "status", Type: "text", Choices: []string{"Open", "Waiting", "Closed"}},
			{Name: "created", Type: "datetime"},
			{Name: "due_by", Type: "datetime"},
		}},
		{Name: "rooms", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "capacity", Type: "integer"}}},
		{Name: "bookings", Columns: []*DatabaseColumn{
			{Name: "title", Type: "text"},
			{Name: "room", Type: ColumnTypeReference, References: "rooms"},
			{Name: "booked_by", Type: "text"},
			{Name: "created_by", Type: "text"},
			{Name: "starts", Type: "datetime"},
			{Name: "ends", Type: "datetime"},
		}},
	}}
}

func fitTable(t *testing.T, schema DatabaseSchema, key string) *DatabaseTable {
	t.Helper()
	table, ok := schema.Table(key)
	if !ok {
		t.Fatalf("no table %s", key)
	}
	return table
}

// TestUniqueDueDatesNeverRepeat: a unique due column gets a new day on every
// row, past the twelve-row cycle and whatever the rows' statuses.
func TestUniqueDueDatesNeverRepeat(t *testing.T) {
	setRuleNow(t, time.Date(2026, time.March, 18, 10, 0, 0, 0, time.UTC))
	for _, table := range []*DatabaseTable{
		{Name: "milestones", Columns: []*DatabaseColumn{{Name: "due", Type: "date", Unique: true}}},
		{Name: "tasks", Columns: []*DatabaseColumn{{Name: "status", Type: "text", Choices: []string{"Open", "Done"}}, {Name: "deadline", Type: "date", Unique: true}}},
		{Name: "tasks", Columns: []*DatabaseColumn{{Name: "status", Type: "text"}, {Name: "due_at", Type: "datetime", Unique: true}}},
	} {
		seen := map[string]int{}
		rows := sampleRowsFor(table, MaxGeneratedSampleRows)
		for i, row := range rows {
			due := fmt.Sprint(row[table.Columns[len(table.Columns)-1].Name])
			if j, ok := seen[due]; ok {
				t.Errorf("%s: rows %d and %d are both due %s", table.Name, j, i, due)
			}
			seen[due] = i
		}
		if len(seen) != MaxGeneratedSampleRows {
			t.Errorf("%s: %d due days for %d rows", table.Name, len(seen), len(rows))
		}
	}
	// The open/done day lists themselves share no day.
	for _, open := range sampleOpenDueOffsets {
		for _, done := range sampleDoneDueOffsets {
			if open == done {
				t.Fatalf("an open and a done row are both due %d days out", open)
			}
		}
	}
}

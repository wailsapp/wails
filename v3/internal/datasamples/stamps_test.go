package datasamples

import (
	"fmt"
	"testing"
	"time"
)

// TestSampleStampsAreNeverAheadOfNow: a column filled on create or update,
// or named like one, holds generated values spread over the past and never
// after now, on any clock, whatever else the table's dates do (PM
// addition: agent dogfood 9's attendees read "Signed up: in 2 weeks").
func TestSampleStampsAreNeverAheadOfNow(t *testing.T) {
	tables := []*DatabaseTable{
		{Name: "attendees", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "status", Type: "text", Choices: []string{"Booked", "Waitlisted", "Cancelled"}}, {Name: "signed_up", Type: "datetime", Default: "now"}}},
		{Name: "sessions", Columns: []*DatabaseColumn{{Name: "title", Type: "text"}, {Name: "starts", Type: "datetime"}, {Name: "created_at", Type: "datetime"}}},
		{Name: "logins", Columns: []*DatabaseColumn{{Name: "user", Type: "text"}, {Name: "logged_in", Type: "datetime"}, {Name: "logged_out", Type: "datetime"}}},
		{Name: "posts", Columns: []*DatabaseColumn{{Name: "title", Type: "text"}, {Name: "created", Type: "date", Default: "now"}, {Name: "changed", Type: "datetime", OnUpdate: "now"}, {Name: "modified", Type: "datetime"}}},
		{Name: "invoices", Columns: []*DatabaseColumn{{Name: "number", Type: "text"}, {Name: "created", Type: "datetime"}, {Name: "due", Type: "datetime"}, {Name: "submitted", Type: "date"}, {Name: "updated", Type: "datetime"}}},
		{Name: "expenses", Columns: []*DatabaseColumn{{Name: "amount", Type: "real"}, {Name: "recorded", Type: "datetime", Default: "now"}}},
	}
	sydney := time.FixedZone("AEDT", 11*60*60)
	clocks := append([]time.Time{
		time.Date(2026, time.March, 18, 0, 5, 0, 0, time.UTC),
		time.Date(2026, time.March, 18, 9, 7, 0, 0, sydney),
	}, deskClocks...)
	for _, now := range clocks {
		setRuleNow(t, now)
		for _, table := range tables {
			rows := sampleRowsFor(table, 12)
			for _, c := range table.Columns {
				if !sampleStampColumn(c) {
					continue
				}
				days := map[string]bool{}
				for i, row := range rows {
					at, ok := sampleParseDate(fmt.Sprint(row[c.Name]))
					if !ok {
						t.Fatalf("on %s %s row %d's %s is %v", now, table.Name, i, c.Name, row[c.Name])
					}
					if at.After(now) {
						t.Errorf("on %s %s row %d's %s is %v, after now", now.Format("2006-01-02 15:04 MST"), table.Name, i, c.Name, row[c.Name])
					}
					days[at.Format(time.DateOnly)] = true
				}
				if len(days) < 6 {
					t.Errorf("on %s %s's %s falls on %d days of 12 rows, not spread over the past", now.Format(time.DateOnly), table.Name, c.Name, len(days))
				}
			}
			if table.Name == "logins" {
				for i, row := range rows {
					in, _ := sampleParseDate(fmt.Sprint(row["logged_in"]))
					out, _ := sampleParseDate(fmt.Sprint(row["logged_out"]))
					if out.Before(in) {
						t.Errorf("on %s login %d ends %v before it starts %v", now, i, row["logged_out"], row["logged_in"])
					}
				}
			}
		}
	}
	// A column neither filled on create nor named like a stamp may lie
	// ahead: a due date still does.
	setRuleNow(t, deskClocks[2])
	for _, c := range tables[4].Columns {
		if c.Name == "due" && sampleStampColumn(c) {
			t.Error("a due date reads as a stamp")
		}
	}
	if sampleStampColumn(&DatabaseColumn{Name: "starts", Type: "datetime"}) || sampleStampColumn(&DatabaseColumn{Name: "created", Type: "text"}) {
		t.Error("a start or a text column reads as a stamp")
	}
}

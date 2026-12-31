package datasamples

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func everydayColumn(rows []map[string]any, column string) []string {
	var out []string
	for _, row := range rows {
		out = append(out, fmt.Sprint(row[column]))
	}
	return out
}

// a meal planner's ingredients are ingredients with units, and its
// plan runs forward from today, two rows a day.
func TestSamplesRound6Meals(t *testing.T) {
	now := time.Date(2026, time.March, 18, 15, 40, 0, 0, time.UTC)
	setRuleNow(t, now)
	ingredients := &DatabaseTable{ID: "ingredients", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "unit", Type: "text"}}}
	rows := sampleRowsFor(ingredients, 4)
	if got := strings.Join(everydayColumn(rows, "name"), ", "); got != "Oats, Milk, Eggs, Flour" {
		t.Fatalf("ingredients %s", got)
	}
	if got := strings.Join(everydayColumn(rows, "unit"), ", "); got != "g, ml, each, g" {
		t.Fatalf("units %s", got)
	}
	plan := &DatabaseTable{ID: "plan", Columns: []*DatabaseColumn{{Name: "date", Type: "date"}, {Name: "recipe", Type: "text"}}}
	rows = sampleRowsFor(plan, 5)
	if got := strings.Join(everydayColumn(rows, "date"), ", "); got != "2026-03-18, 2026-03-18, 2026-03-19, 2026-03-19, 2026-03-20" {
		t.Fatalf("plan dates %s", got)
	}
	if got := rows[0]["recipe"]; got != sampleRecipeNames[0] {
		t.Fatalf("a plan's recipe column names a recipe, got %v", got)
	}
	meals := &DatabaseTable{ID: "meals", Columns: []*DatabaseColumn{{Name: "planned_on", Type: "date"}}}
	if got := sampleRowsFor(meals, 3)[2]["planned_on"]; got != "2026-03-19" {
		t.Fatalf("planned_on runs forward, got %v", got)
	}
}

// event sign-ups keep their people apart from their hosts, and a
// stock tracker's products keep their names.
func TestSamplesRound6EventsAndStock(t *testing.T) {
	setRuleNow(t, time.Date(2026, time.March, 18, 15, 40, 0, 0, time.UTC))
	sessions := &DatabaseTable{ID: "sessions", Columns: []*DatabaseColumn{{Name: "title", Type: "text"}, {Name: "host", Type: "text"}, {Name: "room", Type: "text"}}}
	attendees := &DatabaseTable{ID: "attendees", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}}}
	hosts := everydayColumn(sampleRowsFor(sessions, 5), "host")
	guests := everydayColumn(sampleRowsFor(attendees, 5), "name")
	for _, h := range hosts {
		for _, g := range guests {
			if h == g {
				t.Fatalf("%q hosts and attends: hosts %v, attendees %v", h, hosts, guests)
			}
		}
	}
	if rooms := everydayColumn(sampleRowsFor(sessions, 2), "room"); strings.HasPrefix(rooms[0], "Room ") {
		t.Fatalf("session rooms %v", rooms)
	}
	products := &DatabaseTable{ID: "products", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}}}
	if got := sampleRowsFor(products, 2)[1]["name"]; got != "USB-C cable" {
		t.Fatalf("product names unchanged, got %v", got)
	}
	// A table about nothing Constructor knows names its rows, not "Thing 1".
	things := &DatabaseTable{ID: "gizmos", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}}}
	if got := sampleRowsFor(things, 1)[0]["name"]; got != "Atlas" {
		t.Fatalf("a generic table's first row is %v", got)
	}
}

// a Draft invoice hasn't been sent, so it's due ahead and an
// overdue highlight (status != 'Paid' and due < today) doesn't flag it.
func TestSamplesRound6DraftInvoicesDueAhead(t *testing.T) {
	now := time.Date(2026, time.March, 18, 15, 40, 0, 0, time.UTC)
	setRuleNow(t, now)
	invoices := &DatabaseTable{ID: "invoices", Columns: []*DatabaseColumn{
		{Name: "number", Type: "text"}, {Name: "issued", Type: "date"}, {Name: "due", Type: "date"},
		{Name: "status", Type: "text", Choices: []string{"Paid", "Sent", "Draft"}},
	}}
	rows := sampleRowsFor(invoices, 9)
	drafts, overdueSent := 0, 0
	for i, row := range rows {
		due, err := time.Parse(time.DateOnly, fmt.Sprint(row["due"]))
		if err != nil {
			t.Fatalf("row %d due %v", i, row["due"])
		}
		switch row["status"] {
		case "Draft":
			drafts++
			if !due.After(now) {
				t.Fatalf("Draft row %d is due %s, not ahead", i, row["due"])
			}
		case "Sent":
			if due.Before(now) {
				overdueSent++
			}
		}
	}
	if drafts == 0 || overdueSent == 0 {
		t.Fatalf("%d drafts, %d overdue sent invoices: %v", drafts, overdueSent, rows)
	}
}

// coaches, members, agents and customers each draw names of their
// own: no name or email is in two of them.
func TestSamplesRound6PeopleTablesApart(t *testing.T) {
	setRuleNow(t, time.Date(2026, time.March, 18, 15, 40, 0, 0, time.UTC))
	seen := map[string]string{}
	for _, key := range []string{"coaches", "members", "agents", "customers"} {
		table := &DatabaseTable{ID: key, Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "email", Type: "text"}}}
		for _, row := range sampleRowsFor(table, 12) {
			for _, column := range []string{"name", "email"} {
				value := fmt.Sprint(row[column])
				if other, ok := seen[value]; ok && other != key {
					t.Fatalf("%q is in %s and %s", value, other, key)
				}
				seen[value] = key
			}
		}
	}
	if len(seen) != 4*12*2 {
		t.Fatalf("%d names and emails, want %d", len(seen), 4*12*2)
	}
}

// valid_until and renews mostly lie ahead too, and a meals table's
// date runs forward from today.
func TestSamplesRound6MoreDatesAhead(t *testing.T) {
	now := time.Date(2026, time.March, 18, 15, 40, 0, 0, time.UTC)
	setRuleNow(t, now)
	passes := &DatabaseTable{ID: "passes", Columns: []*DatabaseColumn{{Name: "holder", Type: "text"}, {Name: "valid_until", Type: "date"}, {Name: "renews", Type: "datetime"}}}
	rows := sampleRowsFor(passes, 10)
	for _, column := range []string{"valid_until", "renews"} {
		ahead := 0
		for _, text := range everydayColumn(rows, column) {
			at, ok := sampleParseDate(text)
			if !ok {
				t.Fatalf("%s %q", column, text)
			}
			if at.After(now) {
				ahead++
			}
		}
		if ahead != 8 {
			t.Fatalf("%d of 10 %s lie ahead, want 8: %v", ahead, column, everydayColumn(rows, column))
		}
	}
	meals := &DatabaseTable{ID: "meals", Columns: []*DatabaseColumn{{Name: "date", Type: "date"}, {Name: "recipe", Type: "text"}}}
	if got := strings.Join(everydayColumn(sampleRowsFor(meals, 3), "date"), ", "); got != "2026-03-18, 2026-03-18, 2026-03-19" {
		t.Fatalf("a meals table's dates %s", got)
	}
}

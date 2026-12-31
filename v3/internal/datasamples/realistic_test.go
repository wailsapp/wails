package datasamples

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

// crmDeals is the CRM's deals table from UX walkthrough 5.
func crmDeals() *DatabaseTable {
	return &DatabaseTable{ID: "deals", Columns: []*DatabaseColumn{
		{Name: "title", Type: "text"}, {Name: "stage", Type: "text"}, {Name: "value", Type: "real"},
		{Name: "quantity", Type: "integer"}, {Name: "closes", Type: "date", Default: "now"},
		{Name: "won", Type: "boolean", Default: "true"}, {Name: "lost", Type: "boolean"},
		{Name: "updated", Type: "datetime"}, {Name: "priority", Type: "text"},
	}}
}

// generated dates fall in the weeks up to today, by the rule clock,
// newest first, so "this week" and "this month" totals have rows.
func TestGeneratedSampleDatesAreAroundToday(t *testing.T) {
	now := time.Date(2026, time.March, 18, 15, 40, 0, 0, time.UTC)
	setRuleNow(t, now)
	rows := sampleRowsFor(crmDeals(), 12)
	weekStart := time.Date(2026, time.March, 16, 0, 0, 0, 0, time.UTC)
	thisWeek, thisMonth := 0, 0
	previous := now.Add(time.Hour)
	for i, row := range rows {
		day, err := time.Parse("2006-01-02", fmt.Sprint(row["closes"]))
		if err != nil {
			t.Fatalf("row %d closes %v", i, row["closes"])
		}
		if day.After(now) || now.Sub(day) > 42*24*time.Hour {
			t.Fatalf("row %d closes %s, not in the six weeks to %s", i, day.Format(time.DateOnly), now.Format(time.DateOnly))
		}
		if day.After(previous) {
			t.Fatalf("row %d closes %s, after the row before it", i, day.Format(time.DateOnly))
		}
		previous = day
		if !day.Before(weekStart) {
			thisWeek++
		}
		if day.Month() == now.Month() {
			thisMonth++
		}
		// Stored as a saved row stores a datetime.
		at, err := time.ParseInLocation(nowDateTimeLayout, fmt.Sprint(row["updated"]), time.UTC)
		if err != nil || !at.Before(now) || now.Sub(at) > 43*24*time.Hour || at.Minute()%15 != 0 {
			t.Fatalf("row %d updated %v (%v)", i, row["updated"], err)
		}
	}
	if rows[0]["closes"] != "2026-03-18" || thisWeek < 2 || thisMonth < 5 {
		t.Fatalf("first row closes %v; %d this week, %d this month", rows[0]["closes"], thisWeek, thisMonth)
	}
	// The same day gives the same rows; another day moves them with it.
	if again := sampleRowsFor(crmDeals(), 12); !reflect.DeepEqual(again, rows) {
		t.Fatal("generated rows differ on the same day")
	}
	setRuleNow(t, now.AddDate(0, 0, 10))
	if later := sampleRowsFor(crmDeals(), 1); later[0]["closes"] != "2026-03-28" {
		t.Fatalf("ten days later the first row closes %v", later[0]["closes"])
	}
}

// Booleans lean towards a default of true; stage and priority repeat a few
// values; a deal's value is hundreds to thousands; a quantity is small.
func TestGeneratedSampleValuesAreBelievable(t *testing.T) {
	setRuleNow(t, time.Date(2026, time.March, 18, 9, 0, 0, 0, time.UTC))
	rows := sampleRowsFor(crmDeals(), 10)
	won, lost := 0, 0
	stages, priorities := map[string]int{}, map[string]int{}
	for i, row := range rows {
		if row["won"] == true {
			won++
		}
		if row["lost"] == true {
			lost++
		}
		stages[fmt.Sprint(row["stage"])]++
		priorities[fmt.Sprint(row["priority"])]++
		value, _ := row["value"].(float64)
		if value < 100 || value > 50000 {
			t.Fatalf("row %d value %v", i, row["value"])
		}
		quantity, ok := row["quantity"].(float64)
		if !ok || quantity < 1 || quantity > 12 || quantity != float64(int(quantity)) {
			t.Fatalf("row %d quantity %#v", i, row["quantity"])
		}
	}
	if won != 8 || lost > 4 {
		t.Fatalf("won %d of 10 (default true), lost %d of 10 (no default)", won, lost)
	}
	// The made-up stage follows the deals' age: the four newest
	// keep theirs, older deals are mostly Won, one Lost.
	if want := map[string]int{"Lead": 2, "Lost": 1, "Proposal": 3, "Won": 4}; !reflect.DeepEqual(stages, want) {
		t.Fatalf("stages %v, want %v", stages, want)
	}
	if len(priorities) != 3 {
		t.Fatalf("priorities %v", priorities)
	}
	five := sampleRowsFor(crmDeals(), 5)
	total := 0.
	for _, row := range five {
		total += row["value"].(float64)
	}
	if total != 21750 {
		t.Fatalf("five deals total %v", total)
	}
}

// Every value of a long list is reached in a long table.
func TestSampleRepeatIndexReachesEveryValue(t *testing.T) {
	for n := 1; n <= 8; n++ {
		seen := map[int]bool{}
		for i := 0; i < MaxGeneratedSampleRows; i++ {
			pick := sampleRepeatIndex(i, n)
			if pick < 0 || pick >= n {
				t.Fatalf("n %d row %d picks %d", n, i, pick)
			}
			seen[pick] = true
		}
		if len(seen) != n {
			t.Fatalf("n %d reaches only %v", n, seen)
		}
	}
}

// A chart by category of five generated expenses or tasks draws a few bars
// of several rows each, not five bars of one.
func TestGeneratedCategoriesRepeat(t *testing.T) {
	for _, table := range []*DatabaseTable{
		{ID: "expenses", Columns: []*DatabaseColumn{{Name: "description", Type: "text"}, {Name: "category", Type: "text"}, {Name: "amount", Type: "real"}}},
		{ID: "tasks", Columns: []*DatabaseColumn{{Name: "title", Type: "text"}, {Name: "category", Type: "text"}, {Name: "status", Type: "text"}}},
		{ID: "leads", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "source", Type: "text"}, {Name: "tier", Type: "text"}, {Name: "region", Type: "text"}}},
	} {
		rows := sampleRowsFor(table, 5)
		for _, column := range table.Columns[1:] {
			if column.Name == "amount" {
				continue
			}
			distinct := map[string]bool{}
			for _, row := range rows {
				distinct[fmt.Sprint(row[column.Name])] = true
			}
			if len(distinct) > 3 {
				t.Errorf("%s.%s has %d values in 5 rows: %v", table.ID, column.Name, len(distinct), distinct)
			}
		}
	}
}

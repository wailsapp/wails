package datasamples

import (
	"fmt"
	"testing"
	"time"
)

// cellTextOf is a sample cell as text, "" for none.
func cellTextOf(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

// TestRowsFollowTheirSourcesDayUpToToday: a row follows its source's latest date up
// to today, not an expiry ahead (a quote valid until next month isn't when
// its job happens); a row moved forward keeps its terms, and a date that
// was on or before today, other than a due date, stays on or before it.
func TestRowsFollowTheirSourcesDayUpToToday(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	quotes := &DatabaseTable{Name: "quotes", Columns: []*DatabaseColumn{{Name: "issued_on", Type: "date"}, {Name: "valid_until", Type: "date"}}}
	quotes.SampleRows = []map[string]any{{"issued_on": "2026-03-01", "valid_until": "2026-04-30"}}
	if day, ok := rowDay(quotes, 1); !ok || day.Format(time.DateOnly) != "2026-03-01" {
		t.Errorf("a quote issued 1 Mar, valid until 30 Apr, last moved on %s (%v)", day.Format(time.DateOnly), ok)
	}
	invoices := &DatabaseTable{Name: "invoices", Columns: []*DatabaseColumn{{Name: "issued_on", Type: "date"}, {Name: "paid_on", Type: "date"}, {Name: "due_on", Type: "date"}}}
	row := map[string]any{"issued_on": "2026-03-10", "paid_on": "2026-03-16", "due_on": "2026-04-09"}
	shiftDates(invoices, row, 5, sampleToday())
	if got := fmt.Sprint(row["issued_on"], " ", row["paid_on"], " ", row["due_on"]); got != "2026-03-15 2026-03-18 2026-04-14" {
		t.Errorf("moved five days: %s", got)
	}
}

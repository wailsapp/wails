package datasamples

import (
	"fmt"
	"strings"
	"testing"
)

// samples obey the app. Tests fix the day (walkthroughDay, Wednesday 18
// March 2026, 10:30).

// tradesLines are walkthrough 16's tables, as the New table field
// makes them.
var tradesLines = []string{
	"customers: name, email, phone, address",
	"quotes: customer, title, status(Draft|Sent|Accepted|Declined), issued_on",
	"quote_items: quote, description, quantity integer, unit_price real",
	"jobs: customer, quote, title, scheduled_on, status(Scheduled|In progress|Done|Cancelled)",
	"invoices: customer, job, issued_on, due_on, total real",
	"payments: invoice, amount real, paid_on",
}

// obeyRef is the row a reference cell names, nil for none.
func obeyRef(rows []map[string]any, value any) map[string]any {
	n, ok := sampleNumber(value)
	if !ok || n < 1 || int(n) > len(rows) {
		return nil
	}
	return rows[int(n)-1]
}

// TestTitlesFollowTheirTable: a quote is titled by its work and
// numbered Q-, an estimate EST-, a job by its work; an invoice keeps INV-.
func TestTitlesFollowTheirTable(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	schema := generateAll(t, "Trades", quickSchema(t,
		"quotes: title, number, status(Draft|Sent|Accepted|Declined), issued_on",
		"estimates: reference, issued_on",
		"jobs: title, scheduled_on",
		"invoices: number, issued_on, total real",
	), 5)
	if got := strings.Join(columnTexts(schema, "quotes", "title"), ","); got != "Kitchen rewiring,Boiler service,Bathroom refit,Garden fencing,Loft insulation" {
		t.Errorf("quotes are titled %s", got)
	}
	if got := strings.Join(columnTexts(schema, "quotes", "number"), ","); got != "Q-1001,Q-1002,Q-1003,Q-1004,Q-1005" {
		t.Errorf("quotes are numbered %s", got)
	}
	if got := columnTexts(schema, "estimates", "reference")[0]; got != "EST-1001" {
		t.Errorf("an estimate is numbered %s", got)
	}
	if got := strings.Join(columnTexts(schema, "jobs", "title")[:3], ","); got != "Socket replacement,Tap repair,Gutter clearing" {
		t.Errorf("jobs are titled %s", got)
	}
	if got := columnTexts(schema, "invoices", "number")[0]; got != "INV-1001" {
		t.Errorf("an invoice is numbered %s", got)
	}
	for _, table := range []string{"quotes", "estimates", "jobs"} {
		for _, row := range sampleRowsOf(t, schema, table) {
			for _, value := range row {
				if strings.HasPrefix(fmt.Sprint(value), "INV-") {
					t.Errorf("%s has an invoice's number: %v", table, row)
				}
			}
		}
	}
}

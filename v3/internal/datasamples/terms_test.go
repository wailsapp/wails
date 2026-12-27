package datasamples

import (
	"fmt"
	"testing"
	"time"
)

var

// deskClocks are the days the sample tests run on: a year's first
// and a month's last day, and Christmas.
deskClocks = []time.Time{
	time.Date(2026, time.January, 1, 10, 0, 0, 0, time.UTC),
	time.Date(2026, time.January, 31, 10, 0, 0, 0, time.UTC),
	time.Date(2026, time.December, 25, 10, 0, 0, 0, time.UTC),
}

// TestInvoicesFallDueOnTheirTerms: an invoice's, a quote's or an estimate's
// due date is its issue date plus its payment terms, so an old unpaid
// invoice is overdue and a new one is not, on any day, whatever statuses
// the table offers (a follow-up).
func TestInvoicesFallDueOnTheirTerms(t *testing.T) {
	tables := []*DatabaseTable{
		{Name: "invoices", Columns: []*DatabaseColumn{{Name: "number", Type: "text"}, {Name: "issued", Type: "date"}, {Name: "due", Type: "date"}, {Name: "status", Type: "text", Choices: []string{"Draft", "Sent", "Paid"}}}},
		{Name: "invoices", Columns: []*DatabaseColumn{{Name: "number", Type: "text"}, {Name: "invoice_date", Type: "date"}, {Name: "due_date", Type: "date"}, {Name: "status", Type: "text"}}},
		{Name: "invoices", Columns: []*DatabaseColumn{{Name: "number", Type: "text"}, {Name: "issued", Type: "date"}, {Name: "due", Type: "date"}, {Name: "terms", Type: "integer"}, {Name: "status", Type: "text", Choices: []string{"Paid", "Unpaid"}}}},
		{Name: "quotes", Columns: []*DatabaseColumn{{Name: "title", Type: "text"}, {Name: "created", Type: "datetime"}, {Name: "due_by", Type: "datetime"}, {Name: "payment_terms", Type: "text"}, {Name: "status", Type: "text", Choices: []string{"Sent", "Accepted", "Paid"}}}},
	}
	for _, now := range deskClocks {
		setRuleNow(t, now)
		today := sampleToday()
		for _, table := range tables {
			issuedColumn, dueColumn := table.Columns[1].Name, table.Columns[2].Name
			overdue, ahead := 0, 0
			for i, row := range sampleRowsFor(table, 5) {
				issued, ok := sampleParseDate(fmt.Sprint(row[issuedColumn]))
				due, ok2 := sampleParseDate(fmt.Sprint(row[dueColumn]))
				if !ok || !ok2 {
					t.Fatalf("on %s %s row %d: issued %v, due %v", now.Format(time.DateOnly), table.Name, i, row[issuedColumn], row[dueColumn])
				}
				terms := sampleTermsDays[i%len(sampleTermsDays)]
				issuedDay := time.Date(issued.Year(), issued.Month(), issued.Day(), 0, 0, 0, 0, issued.Location())
				dueDay := time.Date(due.Year(), due.Month(), due.Day(), 0, 0, 0, 0, due.Location())
				want := issuedDay.AddDate(0, 0, terms)
				if fmt.Sprint(row["status"]) == "Draft" {
					want = today.AddDate(0, 0, terms) // not sent yet: due ahead
				}
				if !dueDay.Equal(want) {
					t.Errorf("on %s %s row %d was issued %v and is due %v, want %s (net %d)", now.Format(time.DateOnly), table.Name, i, row[issuedColumn], row[dueColumn], want.Format(time.DateOnly), terms)
				}
				switch table.Columns[3].Name {
				case "terms":
					if row["terms"] != float64(terms) {
						t.Errorf("%s row %d's terms are %v, want %d", table.Name, i, row["terms"], terms)
					}
				case "payment_terms":
					if want := fmt.Sprintf("Net %d", terms); row["payment_terms"] != want {
						t.Errorf("%s row %d's terms are %v, want %s", table.Name, i, row["payment_terms"], want)
					}
				}
				if sampleDoneLike(fmt.Sprint(row["status"])) {
					continue
				}
				if dueDay.Before(today) {
					overdue++
				} else {
					ahead++
				}
			}
			if overdue == 0 || ahead == 0 {
				t.Errorf("on %s %s (%s): %d open rows overdue and %d ahead; want some of each", now.Format(time.DateOnly), table.Name, table.Columns[1].Name, overdue, ahead)
			}
		}
	}
	// Other tables keep the due days around today: a task issued
	// nothing.
	setRuleNow(t, deskClocks[2])
	tasks := &DatabaseTable{Name: "tasks", Columns: []*DatabaseColumn{{Name: "title", Type: "text"}, {Name: "created", Type: "date"}, {Name: "due", Type: "date"}}}
	if row := sampleRowsFor(tasks, 1)[0]; row["due"] != sampleToday().Format(time.DateOnly) {
		t.Errorf("the first task is due %v, want today", row["due"])
	}
}

// TestInvoiceDueDatesNeverRepeat: a unique due column of invoices on terms
// never repeats a day, to the most rows Generate makes.
func TestInvoiceDueDatesNeverRepeat(t *testing.T) {
	setRuleNow(t, deskClocks[1])
	table := &DatabaseTable{Name: "invoices", Columns: []*DatabaseColumn{{Name: "issued", Type: "date"}, {Name: "due", Type: "date", Unique: true}}}
	seen := map[string]int{}
	for i, row := range sampleRowsFor(table, MaxGeneratedSampleRows) {
		due := fmt.Sprint(row["due"])
		if j, ok := seen[due]; ok {
			t.Errorf("invoices %d and %d are both due %s", j, i, due)
		}
		seen[due] = i
	}
}

// TestSpendingSpreadsOverMonths: expenses, payments and transactions are
// dated over months as invoices are, so five rows charted by month draw
// three bars or more on any day.
func TestSpendingSpreadsOverMonths(t *testing.T) {
	for _, now := range deskClocks {
		setRuleNow(t, now)
		for _, name := range []string{"expenses", "payments", "transactions"} {
			table := &DatabaseTable{Name: name, Columns: []*DatabaseColumn{{Name: "description", Type: "text"}, {Name: "amount", Type: "real"}, {Name: "date", Type: "date"}}}
			months := map[string]bool{}
			for i, row := range sampleRowsFor(table, 5) {
				day, ok := sampleParseDate(fmt.Sprint(row["date"]))
				if !ok || day.After(sampleToday()) {
					t.Fatalf("on %s %s row %d is dated %v", now.Format(time.DateOnly), name, i, row["date"])
				}
				months[day.Format("2006-01")] = true
			}
			if len(months) < 3 {
				t.Errorf("on %s five %s fall in %d months: %v", now.Format(time.DateOnly), name, len(months), months)
			}
		}
	}
}

// TestDeskTablesHoldTickets: a help desk's, a service desk's and customer
// service's tables are of tickets, though their last word says nothing and
// "customer" reads as people.
func TestDeskTablesHoldTickets(t *testing.T) {
	for _, name := range []string{"help_desk", "Help desk", "service_desk", "customer_service", "customer_services", "helpDesk", "it_support"} {
		if kind := sampleTableKind(&DatabaseTable{Name: name}); kind != sampleKindTicket {
			t.Errorf("%s reads as %q, want tickets", name, kind)
		}
	}
	for name, want := range map[string]sampleKind{"customers": sampleKindPerson, "services": sampleKindGeneric, "desks": sampleKindGeneric} {
		if kind := sampleTableKind(&DatabaseTable{Name: name}); kind != want {
			t.Errorf("%s reads as %q, want %q", name, kind, want)
		}
	}
	setRuleNow(t, deskClocks[0])
	tickets := map[string]bool{}
	for _, title := range sampleTicketTitles {
		tickets[title] = true
	}
	for i, row := range sampleRowsFor(&DatabaseTable{Name: "help_desk", Columns: []*DatabaseColumn{{Name: "title", Type: "text"}}}, 5) {
		if !tickets[fmt.Sprint(row["title"])] {
			t.Errorf("help desk row %d is %q, not a ticket", i, row["title"])
		}
	}
}

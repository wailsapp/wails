package datasamples

import (
	"strings"
	"testing"
)

// samples round 4. Tests fix the day (walkthroughDay, Wednesday 18 March
// 2026, 10:30).

// roleColumn is each generated row's value of column in table, as text,
// "" for none.
func roleColumn(t *testing.T, schema DatabaseSchema, table, column string) []string {
	t.Helper()
	var out []string
	for _, row := range sampleRowsOf(t, schema, table) {
		out = append(out, cellTextOf(row[column]))
	}
	return out
}

// TestAppointments: interviews, and a café's bookings, include
// tomorrow and earlier today; a past booking still at its first step has
// happened, one earlier today is under way, and none ahead is Seated.
// Dogfood 19's interviews were all past, and a booking was Seated a week
// ahead.
func TestAppointments(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	hiring := generateAll(t, "Recruitment", quickSchema(t, "interviews: interviewer, starts_at datetime"), 5)
	starts := roleColumn(t, hiring, "interviews", "starts_at")
	if !strings.HasPrefix(starts[0], "2026-03-19") || !strings.HasPrefix(starts[1], "2026-03-18") || starts[1] > StoredDateTime(walkthroughDay) {
		t.Errorf("interviews start %v: want tomorrow, then earlier today", starts)
	}
	cafe := generateAll(t, "Café", quickSchema(t,
		"bookings: guest, party_size integer, starts_at datetime, status (Booked, Seated, Completed, No-show, Cancelled) = Booked",
	), 12)
	now := StoredDateTime(walkthroughDay)
	today := 0
	for i, row := range sampleRowsOf(t, cafe, "bookings") {
		at, status := cellTextOf(row["starts_at"]), cellTextOf(row["status"])
		switch {
		case at > now && status == "Seated":
			t.Errorf("booking %d at %s ahead is Seated", i+1, at)
		case at < "2026-03-18" && status == "Booked":
			t.Errorf("booking %d at %s is still Booked", i+1, at)
		case at < now && strings.HasPrefix(at, "2026-03-18") && status == "Booked":
			t.Errorf("booking %d earlier today at %s is still Booked", i+1, at)
		}
		if strings.HasPrefix(at, "2026-03-18") {
			today++
		}
		if party := sampleNumberOf(row["party_size"]); party < 1 || party > 8 {
			t.Errorf("booking %d is for a party of %v", i+1, party)
		}
	}
	if today < 2 {
		t.Errorf("%d bookings today of 12", today)
	}
}

// TestCafeOrders: a café's orders are today's and this week's, the
// newest open and the rest paid, so today's takings have orders; its order
// lines are for one to four.
func TestCafeOrders(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	cafe := generateAll(t, "Café", quickSchema(t,
		"orders: ordered_at datetime = now, status (Open, Paid) = Open",
		"order_lines: order -> orders required, qty integer = 1",
	), 8)
	got := ""
	for _, row := range sampleRowsOf(t, cafe, "orders") {
		got += cellTextOf(row["ordered_at"])[:10] + " " + cellTextOf(row["status"]) + ", "
	}
	if want := "2026-03-18 Open, 2026-03-18 Paid, 2026-03-18 Paid, 2026-03-17 Paid, 2026-03-17 Paid, 2026-03-16 Paid, 2026-03-15 Paid, 2026-03-14 Paid, "; got != want {
		t.Errorf("orders read %s, want %s", got, want)
	}
	for i, qty := range roleColumn(t, cafe, "order_lines", "qty") {
		if qty < "1" || qty > "4" || len(qty) != 1 {
			t.Errorf("line %d is for %s", i+1, qty)
		}
	}
}

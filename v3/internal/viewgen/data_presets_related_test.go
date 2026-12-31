package viewgen

import (
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// presetParsed is a data file's object, read as wails3 reads one.
func presetParsed(t *testing.T, file, data string) *dataobject.Object {
	t.Helper()
	object, err := dataobject.Parse(file, []byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return object
}

// expressions are the presets' expressions.
func expressions(presets []ComputedPreset) []string {
	var out []string
	for _, preset := range presets {
		out = append(out, preset.Expression)
	}
	return out
}

// The records that refer to an object suggest its totals: a class's places left by
// the bookings that take one, its count of each status, and a party's size summed
// where a booking holds one; a product's stock on hand from its movements In and Out;
// a course's average score; an invoice's amount still owed; and the open tickets of
// a queue, those not yet in a final status.
func TestTheRecordsThatReferToAnObjectSuggestItsTotals(t *testing.T) {
	class := presetParsed(t, "class", `{"version": 1, "name": "Class", "table": "classes", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "title", "name": "Title", "type": "string"},
		{"id": "capacity", "name": "Capacity", "type": "int"}]}`)
	booking := presetParsed(t, "booking", `{"version": 1, "name": "Booking", "table": "bookings", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "class", "name": "Class", "type": "int", "references": "class"},
		{"id": "status", "name": "Status", "type": "string", "choices": ["Booked", "Waitlisted", "Cancelled"]},
		{"id": "attended", "name": "Attended", "type": "bool"}]}`)
	got := expressions(ComputedPresetsIn(class, []*dataobject.Object{class, booking}))
	for _, want := range []string{
		"capacity - count(bookings where status = 'Booked')",
		"capacity - count(bookings)",
		"count(bookings)",
		"count(bookings where status = 'Waitlisted')",
		"count(bookings where status != 'Cancelled')",
		"count(bookings where attended)",
	} {
		if !slices.Contains(got, want) {
			t.Errorf("a class is not offered %s: %v", want, got)
		}
	}
	// A count the class already has is what its places left read.
	class.Computed = []dataobject.Computed{{ID: "booked", Name: "Booked", Expr: "count(bookings where status = 'Booked')"}}
	if got := expressions(ComputedPresetsIn(class, []*dataobject.Object{class, booking})); !slices.Contains(got, "capacity - booked") {
		t.Errorf("places left does not read the class's own count: %v", got)
	}

	table := presetParsed(t, "table", `{"version": 1, "name": "Table", "table": "tables", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "seats", "name": "Seats", "type": "int"}]}`)
	reservation := presetParsed(t, "reservation", `{"version": 1, "name": "Reservation", "table": "reservations", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "table", "name": "Table", "type": "int", "references": "table"},
		{"id": "party_size", "name": "PartySize", "type": "int"}]}`)
	if got := expressions(ComputedPresetsIn(table, []*dataobject.Object{table, reservation})); !slices.Contains(got, "seats - sum(reservations.party_size)") {
		t.Errorf("a table's places left do not sum its parties: %v", got)
	}

	product := presetParsed(t, "product", `{"version": 1, "name": "Product", "table": "products", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "reorder_level", "name": "ReorderLevel", "type": "int"}]}`)
	movement := presetParsed(t, "movement", `{"version": 1, "name": "Movement", "table": "movements", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "product", "name": "Product", "type": "int", "references": "product"},
		{"id": "qty", "name": "Qty", "type": "int"},
		{"id": "direction", "name": "Direction", "type": "string", "choices": ["In", "Out"]}]}`)
	presets := ComputedPresetsIn(product, []*dataobject.Object{product, movement})
	at := slices.IndexFunc(presets, func(p ComputedPreset) bool {
		return p.Expression == "sum(movements.qty where direction = 'In') - sum(movements.qty where direction = 'Out')"
	})
	if at < 0 || presets[at].Label != "On hand" || presets[at].Name != "OnHand" {
		t.Errorf("a product is not offered its stock on hand: %v", presets)
	}
	product.Computed = []dataobject.Computed{{ID: "on_hand", Name: "OnHand", Expr: presets[max(at, 0)].Expression}}
	if got := expressions(ComputedPresetsIn(product, []*dataobject.Object{product, movement})); !slices.Contains(got, "on_hand < reorder_level") {
		t.Errorf("a product with its stock on hand is not offered whether to reorder: %v", got)
	}

	course := presetParsed(t, "course", `{"version": 1, "name": "Course", "table": "courses", "fields": [{"id": "id", "name": "ID", "type": "int", "key": true}]}`)
	grade := presetParsed(t, "grade", `{"version": 1, "name": "Grade", "table": "grades", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "course", "name": "Course", "type": "int", "references": "course"},
		{"id": "score", "name": "Score", "type": "float64"}],
		"computed": [{"id": "failed", "name": "Failed", "expr": "score < 40"}]}`)
	got = expressions(ComputedPresetsIn(course, []*dataobject.Object{course, grade}))
	for _, want := range []string{"avg(grades.score)", "count(grades where failed)"} {
		if !slices.Contains(got, want) {
			t.Errorf("a course is not offered %s: %v", want, got)
		}
	}

	invoice := presetParsed(t, "invoice", `{"version": 1, "name": "Invoice", "table": "invoices", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "total", "name": "Total", "type": "money"}]}`)
	payment := presetParsed(t, "payment", `{"version": 1, "name": "Payment", "table": "payments", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "invoice", "name": "Invoice", "type": "int", "references": "invoice"},
		{"id": "amount", "name": "Amount", "type": "money"}]}`)
	if got := expressions(ComputedPresetsIn(invoice, []*dataobject.Object{invoice, payment})); !slices.Contains(got, "total - sum(payments.amount)") {
		t.Errorf("an invoice is not offered what is owed: %v", got)
	}
}

// The records an object refers to suggest its values too: a line's quantity times
// its recipe's planned count, a time entry's hours times its project's rate, an
// invoice due its client's payment days after it was issued, a ticket's response
// due its priority's hours after it was opened, and a grade handed in late.
func TestTheRecordsAnObjectRefersToSuggestItsValues(t *testing.T) {
	project := presetParsed(t, "project", `{"version": 1, "name": "Project", "table": "projects", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "hourly_rate", "name": "HourlyRate", "type": "money"}]}`)
	entry := presetParsed(t, "time-entry", `{"version": 1, "name": "TimeEntry", "table": "time_entries", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "project", "name": "Project", "type": "int", "references": "project"},
		{"id": "starts_at", "name": "StartsAt", "type": "time"}, {"id": "ends_at", "name": "EndsAt", "type": "time"}],
		"computed": [{"id": "hours", "name": "Hours", "expr": "hours(starts_at, ends_at)"}]}`)
	got := expressions(ComputedPresetsIn(entry, []*dataobject.Object{project, entry}))
	if !slices.Contains(got, "hours * project.hourly_rate") {
		t.Errorf("a time entry is not offered its amount: %v", got)
	}
	entry.Computed = nil
	if got := expressions(ComputedPresetsIn(entry, []*dataobject.Object{project, entry})); !slices.Contains(got, "hours(starts_at, ends_at)") {
		t.Errorf("a time entry is not offered its hours: %v", got)
	}

	client := presetParsed(t, "client", `{"version": 1, "name": "Client", "table": "clients", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "payment_days", "name": "PaymentDays", "type": "int"}]}`)
	invoice := presetParsed(t, "invoice", `{"version": 1, "name": "Invoice", "table": "invoices", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "client", "name": "Client", "type": "int", "references": "client"},
		{"id": "issued_on", "name": "IssuedOn", "type": "time"}]}`)
	if got := expressions(ComputedPresetsIn(invoice, []*dataobject.Object{client, invoice})); !slices.Contains(got, "add_days(issued_on, client.payment_days)") {
		t.Errorf("an invoice is not offered its due date: %v", got)
	}

	priority := presetParsed(t, "priority", `{"version": 1, "name": "Priority", "table": "priorities", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "sla_hours", "name": "SlaHours", "type": "int"}]}`)
	ticket := presetParsed(t, "ticket", `{"version": 1, "name": "Ticket", "table": "tickets", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "priority", "name": "Priority", "type": "int", "references": "priority"},
		{"id": "created_at", "name": "CreatedAt", "type": "time"}]}`)
	if got := expressions(ComputedPresetsIn(ticket, []*dataobject.Object{priority, ticket})); !slices.Contains(got, "add_hours(created_at, priority.sla_hours)") {
		t.Errorf("a ticket is not offered when its response is due: %v", got)
	}

	assignment := presetParsed(t, "assignment", `{"version": 1, "name": "Assignment", "table": "assignments", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "due_on", "name": "DueOn", "type": "time"}]}`)
	grade := presetParsed(t, "grade", `{"version": 1, "name": "Grade", "table": "grades", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "assignment", "name": "Assignment", "type": "int", "references": "assignment"},
		{"id": "submitted_on", "name": "SubmittedOn", "type": "time"},
		{"id": "score", "name": "Score", "type": "float64"}, {"id": "weight", "name": "Weight", "type": "float64"}]}`)
	got = expressions(ComputedPresetsIn(grade, []*dataobject.Object{assignment, grade}))
	for _, want := range []string{"submitted_on > assignment.due_on", "score * weight"} {
		if !slices.Contains(got, want) {
			t.Errorf("a grade is not offered %s: %v", want, got)
		}
	}
}

// A chore done every few days or months is offered when it falls due next, and a
// leave request the days it takes, in all and working days only.
func TestRepeatsAndSpansSuggestTheirDates(t *testing.T) {
	chore := presetParsed(t, "chore", `{"version": 1, "name": "Chore", "table": "chores", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "last_done", "name": "LastDone", "type": "time"}, {"id": "every", "name": "Every", "type": "int"},
		{"id": "unit", "name": "Unit", "type": "string", "choices": ["Days", "Months"]}]}`)
	if got := expressions(ComputedPresets(chore)); !slices.Contains(got, "if(not last_done, now.date, if(unit = 'Days', add_days(last_done, every), add_months(last_done, every)))") {
		t.Errorf("a chore is not offered when it is next due: %v", got)
	}
	leave := presetParsed(t, "leave", `{"version": 1, "name": "Leave", "table": "leave", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "starts_on", "name": "StartsOn", "type": "time"}, {"id": "ends_on", "name": "EndsOn", "type": "time"}]}`)
	got := strings.Join(expressions(ComputedPresets(leave)), "; ")
	for _, want := range []string{"days(starts_on, ends_on) + 1", "workdays(starts_on, ends_on)"} {
		if !strings.Contains(got, want) {
			t.Errorf("a leave request is not offered %s: %s", want, got)
		}
	}
}

// A campaign's total suggests its share of the target and what is left to raise, and
// the donations that claim gift aid suggest the quarter it adds.
func TestATotalSuggestsItsShareOfItsTarget(t *testing.T) {
	campaign := presetParsed(t, "campaign", `{"version": 1, "name": "Campaign", "table": "campaigns", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "target", "name": "Target", "type": "money"}],
		"computed": [{"id": "raised", "name": "Raised", "expr": "sum(donations.amount)"}]}`)
	donation := presetParsed(t, "donation", `{"version": 1, "name": "Donation", "table": "donations", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "campaign", "name": "Campaign", "type": "int", "references": "campaign"},
		{"id": "amount", "name": "Amount", "type": "money"}, {"id": "gift_aid_eligible", "name": "GiftAidEligible", "type": "bool"}]}`)
	got := expressions(ComputedPresetsIn(campaign, []*dataobject.Object{campaign, donation}))
	for _, want := range []string{"raised / target", "target - raised"} {
		if !slices.Contains(got, want) {
			t.Errorf("a campaign is not offered %s: %v", want, got)
		}
	}
	if !slices.ContainsFunc(got, func(expression string) bool { return strings.HasSuffix(expression, "* 0.25") }) {
		t.Errorf("a campaign is not offered the gift aid its donations claim: %v", got)
	}
}

// A chore's unit that may be Weeks, or anything but days and months, is not worked out
// as months: no next due date is offered for it.
func TestANextDueDateIsOfferedOnlyInDaysAndMonths(t *testing.T) {
	for _, choices := range []string{`["Days", "Months", "Weeks"]`, `["Days", "Months", "Years"]`} {
		chore := presetParsed(t, "chore", `{"version": 1, "name": "Chore", "table": "chores", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "last_done", "name": "LastDone", "type": "time"}, {"id": "every", "name": "Every", "type": "int"},
		{"id": "unit", "name": "Unit", "type": "string", "choices": `+choices+`}]}`)
		for _, preset := range ComputedPresets(chore) {
			if preset.Name == "NextDue" {
				t.Errorf("a chore in %s is offered %s", choices, preset.Expression)
			}
		}
	}
}

// Two choices that differ only by a space are two statuses, each offered its count:
// an expression's quotes keep their spaces when two are compared.
func TestStatusesThatDifferBySpacesAreCountedApart(t *testing.T) {
	project := presetParsed(t, "project", `{"version": 1, "name": "Project", "table": "projects", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "name", "name": "Name", "type": "string"}]}`)
	task := presetParsed(t, "task", `{"version": 1, "name": "Task", "table": "tasks", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "project", "name": "Project", "type": "int", "references": "project"},
		{"id": "status", "name": "Status", "type": "string", "choices": ["In progress", "Inprogress"]}]}`)
	got := expressions(ComputedPresetsIn(project, []*dataobject.Object{project, task}))
	for _, want := range []string{"count(tasks where status = 'In progress')", "count(tasks where status = 'Inprogress')"} {
		if !slices.Contains(got, want) {
			t.Errorf("%s is not offered: %v", want, got)
		}
	}
	if !sameExpression("count(tasks  where status='Done')", "COUNT(tasks where status = 'Done')") {
		t.Error("spaces outside quotes, and the case of names, tell two expressions apart")
	}
}

// A computed value that compares a filtered count is a yes or no, not a number, so the
// records it is worked out for are not offered its sum.
func TestAComparedFilteredCountIsNoNumber(t *testing.T) {
	class := presetParsed(t, "class", `{"version": 1, "name": "Class", "table": "classes", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "name", "name": "Name", "type": "string"}]}`)
	session := presetParsed(t, "session", `{"version": 1, "name": "Session", "table": "sessions", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "class", "name": "Class", "type": "int", "references": "class"}],
		"computed": [{"id": "booked", "name": "Booked", "expr": "count(bookings where status = 'Booked') > 0"},
		{"id": "places", "name": "Places", "expr": "count(bookings where status = 'Booked')"}]}`)
	got := expressions(ComputedPresetsIn(class, []*dataobject.Object{class, session}))
	if slices.Contains(got, "sum(sessions.booked)") {
		t.Errorf("a class is offered the sum of a yes or no: %v", got)
	}
	if !slices.Contains(got, "sum(sessions.places)") {
		t.Errorf("a class is not offered the sum of a count: %v", got)
	}
	if !slices.ContainsFunc(got, func(e string) bool { return strings.Contains(e, "where booked") }) {
		t.Errorf("a class is not offered the sessions that are booked: %v", got)
	}
}

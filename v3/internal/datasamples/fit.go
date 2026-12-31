package datasamples

import (
	"fmt"
	"time"
)

const (
	sampleKindTicket  sampleKind = "ticket"
	sampleKindInvoice sampleKind = "invoice"
	sampleKindRoom    sampleKind = "room"
)

// Ticket titles are short enough for a list beside a form.
var (

	// Ticket titles are short enough for a list beside a form.
	sampleTicketTitles = []string{
		"Can't log in",
		"Invoice amount is wrong",
		"App crashes on upload",
		"Change my billing email",
		"Order arrived damaged",
		"CSV export misses a column",
		"Two-factor code not arriving",
		"Refund hasn't arrived",
		"Feature request: dark mode",
		"Dashboard is slow",
		"Account locked out",
		"Wrong delivery address",
	}
)

// The first five tickets repeat a few categories, two, two and one, so
// a chart by category has bars of several rows.
var (

	// The first five tickets repeat a few categories, two, two and one, so
	// a chart by category has bars of several rows.
	sampleTicketKinds = []string{"Account", "Billing", "Bug", "Billing", "Shipping", "Bug", "Account", "Billing", "Feature request", "Bug", "Account", "Shipping"}
)

var (
	sampleRoomNames = []string{"Boardroom", "Studio A", "Focus room", "Training room", "Meeting room 2", "Lounge", "Studio B", "Library", "Auditorium", "Phone booth", "Workshop", "Garden room"}
)

// sampleRoomCapacities is how many people each of sampleRoomNames
// holds.
var (

	// sampleRoomCapacities is how many people each of sampleRoomNames
	// holds.
	sampleRoomCapacities = []int{12, 6, 2, 20, 8, 15, 6, 10, 120, 1, 16, 10}
)

var

// samplePersonColumnWords name a text column that holds a person, beyond
// sampleTextValue's own (author, owner, assignee, contact, customer, user,
// person, member). "by" matches booked_by, created_by, requested_by, ….
samplePersonColumnWords = []string{"by", "agent", "assigned", "reporter", "requester", "requestor", "organiser", "organizer", "host", "manager", "recipient", "sender", "guest", "attendee", "speaker", "reviewer", "approver", "rep", "salesperson", "technician", "driver", "coach", "teacher", "student", "patient", "tenant", "borrower", "lender", "renter", "hirer", "landlord"}

// samplePersonColumn reports whether a text column named name (snake_case)
// holds a person's name.
func samplePersonColumn(name string) bool {
	return sampleNameHas(name, samplePersonColumnWords...)
}

// fitTextValue is a text value for the kinds the fit pass adds; ok is false when
// kindTextValue's other rules decide.
func (s sampleRow) fitTextValue(name string, index int) (string, bool) {
	switch s.kind {
	case sampleKindInvoice:
		switch {
		case sampleNameHas(name, "status", "state"):
			return sampleInvoiceStatusByAge(index), true // the newest is a Draft (everyday.go)
		case sampleNameHas(name, "number", "ref", "reference", "code", "name", "title", "no"):
			return fmt.Sprintf("INV-%d", 1001+index), true
		}
	case sampleKindRoom:
		if sampleNameHas(name, "location", "floor", "building", "site") {
			return fmt.Sprintf("Floor %d", 1+index%4), true
		}
	}
	return "", false
}

// fitNumberValue is a number for the kinds the fit pass adds and for capacities;
// ok is false when kindNumberValue's other rules decide.
func (s sampleRow) fitNumberValue(name string, index int) (float64, bool) {
	if !sampleNameHas(name, "capacity", "seats", "max_people", "people", "occupancy", "size") {
		return 0, false
	}
	if s.kind == sampleKindRoom {
		return float64(sampleRoomCapacities[index%len(sampleRoomCapacities)]), true
	}
	if sampleNameHas(name, "capacity", "seats", "occupancy") {
		return float64([]int{8, 4, 12, 6, 20, 2, 10, 16, 30, 6, 14, 40}[index%12]), true
	}
	return 0, false
}

// sampleMonthlyKind reports whether a table's rows are dated over months
// rather than weeks: invoices, orders and expenses (payments, transactions), which charts total by month.
func sampleMonthlyKind(kind sampleKind) bool {
	return kind == sampleKindInvoice || kind == sampleKindOrder || kind == sampleKindExpense
}

var

// sampleMonthlyDayOffsets are how many days before today each invoice or
// order of a twelve-row cycle is dated, newest first: today and three days
// ago, then about four weeks apart from five weeks back, so the first and
// third rows are always in different months and five rows span three
// months on any day of the month.
sampleMonthlyDayOffsets = []int{0, 3, 35, 62, 90, 118, 146, 175, 203, 231, 259, 287}

// sampleDaysBackFor is how many days before today row index of a table of
// kind is dated.
func sampleDaysBackFor(kind sampleKind, index int) int {
	if sampleMonthlyKind(kind) {
		return sampleMonthlyDayOffsets[index%len(sampleMonthlyDayOffsets)] + 300*(index/len(sampleMonthlyDayOffsets))
	}
	return sampleDaysBack(index)
}

var

// sampleTimesOfDay are the minutes after midnight each row of a twelve-row
// cycle is timed at: working hours, on the quarter hour.
sampleTimesOfDay = []int{9*60 + 15, 14*60 + 30, 11 * 60, 16*60 + 45, 10*60 + 30, 13*60 + 15, 15 * 60, 8*60 + 45, 12*60 + 30, 17*60 + 15, 9*60 + 45, 14 * 60}

// sampleTimeOn is row index's datetime on day: its time of day, but never
// later than now when day is today, and never before day's midnight.
func sampleTimeOn(day, now time.Time, index int) time.Time {
	minutes := sampleTimesOfDay[index%len(sampleTimesOfDay)]
	if day.Year() == now.Year() && day.YearDay() == now.YearDay() {
		current := now.Hour()*60 + now.Minute()
		limit := current / 15 * 15
		if limit == current && limit > 0 {
			limit -= 15 // strictly before now, unless now is midnight
		}
		minutes = min(minutes, limit)
	}
	return time.Date(day.Year(), day.Month(), day.Day(), minutes/60, minutes%60, 0, 0, day.Location())
}

var (
	sampleOpenDueOffsets = []int{0, -2, 3, 10, 1, -5, 21, 7, -1, 14, 28, 5}
)

var (
	sampleDoneDueOffsets = []int{-3, -4, -6, -7, -8, -9, -10, -11, -12, -14, -15, -18}
)

// sampleDueDay is the day row index is due, done or not. The first row is
// due today. Later cycles move open rows 60 days further ahead and done rows
// 60 days further back, so no two rows are ever due the same day.
func sampleDueDay(index int, done bool) time.Time {
	cycle := index / len(sampleOpenDueOffsets)
	offset := sampleOpenDueOffsets[index%len(sampleOpenDueOffsets)] + 60*cycle
	if done && index > 0 {
		offset = sampleDoneDueOffsets[index%len(sampleDoneDueOffsets)] - 60*cycle
	}
	return sampleToday().AddDate(0, 0, offset)
}

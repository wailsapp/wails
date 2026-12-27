package datasamples

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

// samples round 6. Tests fix the day (walkthroughDay, Wednesday 18 March
// 2026, 10:30).

// propertyProperty is walkthrough 14's property maintenance tracker.
func propertyProperty(t *testing.T, count int) DatabaseSchema {
	t.Helper()
	schema := generateAll(t, "Property maintenance", quickSchema(t,
		"properties: name, address, city",
		"units: property, name, bedrooms integer",
		"contractors: name, trade, hourly_rate real, call_out_fee real",
		"tenants: name, unit, lease_start date, lease_end date, rent real, deposit real, rent_day integer",
		"requests: unit, title, priority (Urgent, High, Normal, Low), status (Open, Assigned, In progress, Done, Cancelled), contractor, reported_on date, due_on date, hours real, cost real",
		"rent_payments: tenant, paid_on date, amount real"), count)
	return schema
}

// TestPropertySamples: a property project's requests are repairs, its
// buildings and units have names of their own, rent is a month's, and its
// leases run months, so rent falls due this month and some leases end in
// the next 60 days; a support desk's tickets stay tickets.
func TestPropertySamples(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	schema := propertyProperty(t, 12)
	for _, c := range []struct {
		table, column string
		want          []string
	}{
		{"requests", "title", maintenanceTitles},
		{"properties", "name", propertyNames},
	} {
		got := columnTexts(schema, c.table, c.column)
		if !slices.Equal(got, c.want[:len(got)]) {
			t.Errorf("%s %s read %v, want %v", c.table, c.column, got, c.want)
		}
	}
	units := columnTexts(schema, "units", "name")
	if got, want := strings.Join(units[:5], ", "), "Unit 1A, Unit 1B, Unit 2A, Unit 2B, Unit 3A"; got != want {
		t.Errorf("units are named %s, want %s", got, want)
	}
	properties := columnTexts(schema, "properties", "name")
	if slices.ContainsFunc(units, func(unit string) bool { return slices.Contains(properties, unit) }) {
		t.Errorf("units %v share the properties' names %v", units, properties)
	}
	// Contractors are tradespeople, named apart from the tenants, and
	// money is on a property's scale.
	contractors, tenantNames := columnTexts(schema, "contractors", "name"), columnTexts(schema, "tenants", "name")
	if slices.ContainsFunc(contractors, func(name string) bool {
		return slices.Contains(tenantNames, name) || slices.Contains(sampleGenericNames, name)
	}) {
		t.Errorf("contractors %v, want people apart from the tenants %v", contractors, tenantNames)
	}
	if got := columnTexts(schema, "contractors", "trade"); !slices.Equal(got, propertyTrades) {
		t.Errorf("trades read %v, want %v", got, propertyTrades)
	}
	for _, c := range []struct {
		table, column string
		low, high     float64
	}{
		{"contractors", "hourly_rate", 30, 150},
		{"contractors", "call_out_fee", 40, 120},
		{"requests", "cost", 50, 600},
		{"requests", "hours", 0.5, 12},
		{"rent_payments", "amount", 850, 2400},
	} {
		found, _ := schema.Table(c.table)
		for i, row := range found.SampleRows {
			if value, ok := sampleNumber(row[c.column]); !ok || value < c.low || value > c.high {
				t.Errorf("%s %d's %s is %v, want %v to %v", c.table, i, c.column, row[c.column], c.low, c.high)
			}
		}
	}
	tenants, _ := schema.Table("tenants")
	today := sampleToday()
	monthStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
	due, ending := 0, 0
	for i, row := range tenants.SampleRows {
		rent, _ := row["rent"].(float64)
		if rent < 850 || rent > 2400 {
			t.Errorf("tenant %d pays %v rent, want a month's (850 to 2,400)", i, rent)
		}
		if deposit, _ := row["deposit"].(float64); deposit < rent {
			t.Errorf("tenant %d's deposit is %v, less than a month's rent %v", i, deposit, rent)
		}
		start, ok1 := sampleParseDate(fmt.Sprint(row["lease_start"]))
		end, ok2 := sampleParseDate(fmt.Sprint(row["lease_end"]))
		if !ok1 || !ok2 {
			t.Fatalf("tenant %d's lease reads %v to %v", i, row["lease_start"], row["lease_end"])
		}
		if months := end.Sub(start).Hours() / 24 / 30.4; months < 5.9 || months > 12.1 {
			t.Errorf("tenant %d's lease runs %v to %v (%.1f months), want six months or more", i, start, end, months)
		}
		day, _ := row["rent_day"].(float64)
		rentDay := monthStart.AddDate(0, 0, int(day)-1)
		if !start.After(rentDay) && !end.Before(rentDay) {
			due++
		}
		if days := end.Sub(today).Hours() / 24; days >= 0 && days <= 60 {
			ending++
		}
	}
	if first := tenants.SampleRows[:5]; due == 0 || ending == 0 || len(first) < 5 {
		t.Errorf("%d leases have rent due this month and %d end in the next 60 days, want some of each", due, ending)
	}
	five := propertyProperty(t, 5)
	tenants, _ = five.Table("tenants")
	due, ending = 0, 0
	for _, row := range tenants.SampleRows {
		start, _ := sampleParseDate(fmt.Sprint(row["lease_start"]))
		end, _ := sampleParseDate(fmt.Sprint(row["lease_end"]))
		day, _ := row["rent_day"].(float64)
		if rentDay := monthStart.AddDate(0, 0, int(day)-1); !start.After(rentDay) && !end.Before(rentDay) {
			due++
		}
		if days := end.Sub(today).Hours() / 24; days >= 0 && days <= 60 {
			ending++
		}
	}
	if due != 4 || ending != 2 {
		t.Errorf("of five tenants, %d have rent due this month and %d leases end in 60 days, want 4 and 2", due, ending)
	}
	// A support desk's tickets stay a help desk's.
	support := generateAll(t, "Support desk", quickSchema(t, "customers: name, email", "tickets: customer, title, status"), 3)
	if got := columnTexts(support, "tickets", "title"); !slices.Equal(got, sampleTicketTitles[:3]) {
		t.Errorf("support tickets read %v, want %v", got, sampleTicketTitles[:3])
	}
	// Requests under units are repairs even in a project that doesn't say
	// property; a units table without a building is not a flat.
	jobs := generateAll(t, "Jobs", quickSchema(t, "buildings: name", "units: building, label", "requests: unit, summary"), 2)
	if got := strings.Join(columnTexts(jobs, "requests", "summary"), ", "); got != "Leaking tap, Broken heater" {
		t.Errorf("requests under units read %s, want repairs", got)
	}
	if got := strings.Join(columnTexts(jobs, "units", "label"), ", "); got != "Unit 1A, Unit 1B" {
		t.Errorf("a building's units read %s, want Unit 1A, Unit 1B", got)
	}
	// In a property project a tickets table with nothing to say where is
	// still repairs.
	letting := generateAll(t, "Lettings", quickSchema(t, "tenants: name", "tickets: title"), 2)
	if got := strings.Join(columnTexts(letting, "tickets", "title"), ", "); got != "Leaking tap, Broken heater" {
		t.Errorf("a letting agent's tickets read %s, want repairs", got)
	}
	measures := generateAll(t, "Recipes", quickSchema(t, "units: name"), 2)
	if got := columnTexts(measures, "units", "name"); slices.ContainsFunc(got, func(name string) bool { return strings.HasPrefix(name, "Unit ") }) {
		t.Errorf("units of measure read %v, not flats", got)
	}
}

// TestClinicSamples: a clinic's practitioners are people with a
// specialty, its rooms are consulting rooms, some appointments are today,
// and no appointment that hasn't started is a no-show, arrived or done.
func TestClinicSamples(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	schema := generateAll(t, "Clinic", quickSchema(t,
		"patients: name, email",
		"practitioners: name, specialty",
		"rooms: name, capacity integer",
		"appointments: patient, practitioner, room, starts_at datetime, ends_at datetime, status (Booked, Arrived, Done, No-show, Cancelled), fee real"), 12)
	if got := columnTexts(schema, "appointments", "fee"); strings.Join(got[:3], ",") != "65,45,90" {
		t.Errorf("appointment fees read %v, want a consultation's", got)
	}
	practitioners := columnTexts(schema, "practitioners", "name")
	patients := columnTexts(schema, "patients", "name")
	for i, name := range practitioners {
		if slices.Contains(sampleGenericNames, name) || !strings.Contains(name, " ") || slices.Contains(patients, name) {
			t.Errorf("practitioner %d is named %q, want a person who isn't a patient (patients %v)", i, name, patients)
		}
	}
	if got := columnTexts(schema, "practitioners", "specialty"); !slices.Equal(got, propertySpecialties) {
		t.Errorf("specialties read %v, want %v", got, propertySpecialties)
	}
	if got := columnTexts(schema, "rooms", "name"); !slices.Equal(got, clinicRooms) {
		t.Errorf("rooms read %v, want %v", got, clinicRooms)
	}
	appointments, _ := schema.Table("appointments")
	now, today := ruleNow(), sampleToday()
	todays, pastNoShows := 0, 0
	for i, row := range appointments.SampleRows {
		at, ok := sampleParseDate(fmt.Sprint(row["starts_at"]))
		if !ok {
			t.Fatalf("appointment %d starts %v", i, row["starts_at"])
		}
		status := fmt.Sprint(row["status"])
		if linkedDay(at).Equal(today) {
			todays++
		}
		if at.After(now) && slices.Contains([]string{"Arrived", "No-show", "Done"}, status) {
			t.Errorf("appointment %d at %v, after now, is %s", i, at, status)
		}
		if status == "No-show" && at.Before(now) {
			pastNoShows++
		}
	}
	if todays < 2 || pastNoShows == 0 {
		t.Errorf("%d appointments are today and %d past ones are no-shows, want two today and a no-show", todays, pastNoShows)
	}
	first, _ := sampleParseDate(fmt.Sprint(appointments.SampleRows[1]["starts_at"]))
	if !linkedDay(first).Equal(today) || !first.Before(now) || appointments.SampleRows[1]["status"] != "Arrived" {
		t.Errorf("the second appointment is %v %v, want Arrived earlier today", first, appointments.SampleRows[1]["status"])
	}
	// A gym's sessions keep the days, the second three days ahead:
	// no one has attended it yet.
	gym := generateAll(t, "Gym", quickSchema(t, "members: name", "sessions: member, starts_at datetime, status (Booked, Attended, No-show, Cancelled)"), 12)
	sessions, _ := gym.Table("sessions")
	for i, row := range sessions.SampleRows {
		at, _ := sampleParseDate(fmt.Sprint(row["starts_at"]))
		if status := fmt.Sprint(row["status"]); at.After(now) && (status == "Attended" || status == "No-show") {
			t.Errorf("session %d at %v, after now, is %s", i, at, status)
		}
	}
	// At 08:00 a no-show at 16:45 today would be ahead: it isn't one, and
	// nothing has arrived for later today.
	setRuleNow(t, time.Date(2026, 3, 12, 8, 0, 0, 0, time.Local))
	schema = generateAll(t, "Clinic", quickSchema(t,
		"practitioners: name",
		"appointments: practitioner, starts_at datetime, status (Booked, Arrived, Done, No-show, Cancelled)"), 12)
	appointments, _ = schema.Table("appointments")
	for i, row := range appointments.SampleRows {
		at, _ := sampleParseDate(fmt.Sprint(row["starts_at"]))
		if status := fmt.Sprint(row["status"]); at.After(ruleNow()) && slices.Contains([]string{"Arrived", "No-show", "Done"}, status) {
			t.Errorf("at 08:00, appointment %d at %v is %s", i, at, status)
		}
	}
}

// TestPeopleTables: tutors, practitioners and tradespeople are people,
// not Atlas and Beacon, and a tutor's subject is a course.
func TestPeopleTables(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	schema := generateAll(t, "Tutoring", quickSchema(t,
		"students: name",
		"tutors: name, subject, hourly_rate real",
		"lecturers: name",
		"counsellors: name",
		"plumbers: name",
		"staff: name"), 4)
	for _, table := range []string{"tutors", "lecturers", "counsellors", "plumbers", "staff"} {
		for i, name := range columnTexts(schema, table, "name") {
			if slices.Contains(sampleGenericNames, name) || !strings.Contains(name, " ") {
				t.Errorf("%s %d is named %q, want a person", table, i, name)
			}
		}
	}
	if got := columnTexts(schema, "tutors", "subject"); !slices.Equal(got, sampleCourseNames[:4]) {
		t.Errorf("tutors' subjects read %v, want %v", got, sampleCourseNames[:4])
	}
}

// TestGradebookSamples: marks are out of 100, or out of the row's own
// max points or its assignment's, and each course's assignments' weights
// add up to 100.
func TestGradebookSamples(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	schema := generateAll(t, "Gradebook", quickSchema(t,
		"students: name",
		"courses: name",
		"assignments: course, title, weight real, due_on",
		"grades: student, assignment, score real",
		"submissions: assignment, points real, max_points real"), 5)
	if got := columnTexts(schema, "grades", "score"); strings.Join(got, ",") != "72,85,64,91,78" {
		t.Errorf("scores read %v, want marks out of 100", got)
	}
	assignments, _ := schema.Table("assignments")
	perCourse := map[string]float64{}
	for _, row := range assignments.SampleRows {
		perCourse[fmt.Sprint(row["course"])] += row["weight"].(float64)
	}
	for course, total := range perCourse {
		if total != 100 {
			t.Errorf("course %s's weights add up to %v, want 100: %v", course, total, assignments.SampleRows)
		}
	}
	submissions, _ := schema.Table("submissions")
	for i, row := range submissions.SampleRows {
		points, most := row["points"].(float64), row["max_points"].(float64)
		if want := math.Round(most * propertyScores[i] / 100); points != want || points > most {
			t.Errorf("submission %d scored %v of %v, want %v", i, points, most, want)
		}
	}
	// A grade is out of its assignment's max points.
	quizzes := generateAll(t, "Gradebook", quickSchema(t,
		"students: name",
		"assignments: title, max_points integer",
		"grades: student, assignment, score real"), 6)
	assignments, _ = quizzes.Table("assignments")
	grades, _ := quizzes.Table("grades")
	for i, row := range grades.SampleRows {
		id, _ := sampleNumber(row["assignment"])
		most, _ := sampleNumber(assignments.SampleRows[int(id)-1]["max_points"])
		if score, _ := sampleNumber(row["score"]); score > most || score < most/2 || most == 0 {
			t.Errorf("grade %d scored %v on assignment %v, out of %v", i, score, id, most)
		}
	}
	// A rating out of five stays one.
	reviews := generateAll(t, "Reviews", quickSchema(t, "reviews: title, rating integer, score integer"), 3)
	if got := strings.Join(columnTexts(reviews, "reviews", "score"), ","); got != "1,3,5" {
		t.Errorf("review scores read %s, want ratings out of five", got)
	}
}

// TestOrdersDeliveredWhenDelivered: a Paid or Shipped order has no
// delivered date, a Delivered one does; paid dates come with every status
// from Paid on; a ticket's closed date still comes with Resolved.
func TestOrdersDeliveredWhenDelivered(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	schema := generateAll(t, "Shop", quickSchema(t,
		"orders: number, status (Pending, Paid, Shipped, Delivered, Cancelled), ordered_on date, paid_on date, delivered_on date",
		"tickets: title, status (Open, In progress, Resolved, Closed), opened_on date, closed_on date"), 12)
	orders, _ := schema.Table("orders")
	seen := map[string]bool{}
	for i, row := range orders.SampleRows {
		status := fmt.Sprint(row["status"])
		seen[status] = true
		_, delivered := row["delivered_on"]
		_, paid := row["paid_on"]
		if delivered != (status == "Delivered") {
			t.Errorf("order %d is %s with delivered_on %v", i, status, row["delivered_on"])
		}
		if paid != slices.Contains([]string{"Paid", "Shipped", "Delivered"}, status) {
			t.Errorf("order %d is %s with paid_on %v", i, status, row["paid_on"])
		}
	}
	if !seen["Paid"] || !seen["Shipped"] || !seen["Delivered"] {
		t.Errorf("orders' statuses %v miss a step", seen)
	}
	tickets, _ := schema.Table("tickets")
	for i, row := range tickets.SampleRows {
		if status := fmt.Sprint(row["status"]); status == "Resolved" {
			if _, closed := row["closed_on"]; !closed {
				t.Errorf("ticket %d is Resolved without closed_on", i)
			}
		}
	}
}

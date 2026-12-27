package datasamples

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The domains round 6 adds (sampleDomainIn).
const (
	sampleDomainProperty = "property"
	sampleDomainClinic   = "clinic"
)

var

// peopleWords name more tables of people (a tutoring business's
// tutors, a landlord's plumbers), so their rows are named as people, not
// Atlas and Beacon.
peopleWords = []string{"tutor", "lecturer", "counsellor", "counselor", "carer", "caregiver", "stylist", "chef", "cleaner", "mechanic", "consultant", "adviser", "advisor", "accountant", "solicitor", "nanny", "babysitter", "plumber", "electrician", "tradesperson", "tradesman", "builder", "handyman"}

var

// tradeWords name a table of tradespeople: they draw on the staff
// names, apart from the tenants they work for.
tradeWords = []string{"contractor", "tradesperson", "tradesman", "plumber", "electrician", "builder", "handyman"}

var

// clinicStaffWords name a table of a clinic's staff: people, not
// things named Atlas.
clinicStaffWords = []string{"practitioner", "physician", "clinician", "therapist", "dentist", "surgeon", "midwife", "physiotherapist", "physio", "optician", "pharmacist", "vet"}

// maintenanceTitles are a rented home's repairs.
var (

	// maintenanceTitles are a rented home's repairs.
	maintenanceTitles = []string{"Leaking tap", "Broken heater", "Mould in bathroom", "Door lock sticking", "Boiler not firing", "Blocked drain", "Faulty light switch", "Window won't close", "Damp patch on ceiling", "Smoke alarm beeping", "Oven not heating", "Cracked tile"}
)

// maintenanceKinds are the trades maintenanceTitles need.
var (

	// maintenanceKinds are the trades maintenanceTitles need.
	maintenanceKinds = []string{"Plumbing", "Heating", "Damp", "Locks", "Heating", "Plumbing", "Electrical", "Carpentry", "Damp", "Safety", "Appliances", "General"}
)

// propertyTrades are a contractor's trades.
var (

	// propertyTrades are a contractor's trades.
	propertyTrades = []string{"Plumber", "Electrician", "Heating engineer", "Locksmith", "Carpenter", "Roofer", "Painter", "Handyman", "Gas engineer", "Glazier", "Builder", "Cleaner"}
)

// repairCosts are what a repair costs, a call-out to a new boiler.
var (

	// repairCosts are what a repair costs, a call-out to a new boiler.
	repairCosts = []float64{120, 85, 340, 65, 210, 450, 95, 180, 275, 60, 520, 150}
)

// callOutFees are a tradesperson's call-out fee.
var (

	// callOutFees are a tradesperson's call-out fee.
	callOutFees = []float64{60, 75, 85, 50, 95, 65, 70, 80, 55, 90, 45, 100}
)

// clinicFees are what a consultation costs.
var (

	// clinicFees are what a consultation costs.
	clinicFees = []float64{65, 45, 90, 55, 120, 75, 60, 85, 50, 95, 70, 110}
)

// propertyNames are a landlord's buildings.
var (

	// propertyNames are a landlord's buildings.
	propertyNames = []string{"Riverside House", "Oak Court", "Mill Lofts", "Park View", "Station Yard", "Elm Terrace", "Harbour Point", "Kings Gate", "Willow Mews", "Canal Wharf", "Hillside Flats", "Market House"}
)

// propertySpecialties are a clinic's practitioners' specialties.
var (

	// propertySpecialties are a clinic's practitioners' specialties.
	propertySpecialties = []string{"GP", "Physiotherapy", "Dentistry", "Nursing", "Dermatology", "Paediatrics", "Physiotherapy", "GP", "Podiatry", "Occupational therapy", "Nutrition", "Counselling"}
)

// clinicRooms and clinicCapacities are a clinic's rooms, short
// enough for a schedule's row buttons to fit beside them, and how many
// people each holds.
var (

	// clinicRooms and clinicCapacities are a clinic's rooms, short
	// enough for a schedule's row buttons to fit beside them, and how many
	// people each holds.
	clinicRooms = []string{"Room 1", "Room 2", "Treatment room", "Physio room", "Room 3", "Dental suite", "Nurse room", "Room 4", "Minor ops room", "Room 5", "Group room", "Room 6"}
)

var (
	clinicCapacities = []int{2, 2, 3, 4, 2, 3, 2, 2, 4, 2, 10, 2}
)

// propertyRents are a month's rent.
var (

	// propertyRents are a month's rent.
	propertyRents = []float64{1250, 950, 1800, 2100, 1450, 875, 1600, 2350, 1150, 1975, 1050, 1700}
)

// propertyScores are marks out of 100.
var (

	// propertyScores are marks out of 100.
	propertyScores = []float64{72, 85, 64, 91, 78, 58, 88, 95, 69, 81, 76, 90}
)

// maxPoints are what an assignment is marked out of.
var (

	// maxPoints are what an assignment is marked out of.
	maxPoints = []float64{100, 20, 50, 10, 100, 25, 40, 100, 30, 50, 10, 100}
)

// propertyWeights are an assignment's share of its course's grade, before
// a course's shares are made to add up to 100.
var (

	// propertyWeights are an assignment's share of its course's grade, before
	// a course's shares are made to add up to 100.
	propertyWeights = []float64{10, 20, 30, 15, 25, 10, 20, 30, 15, 25, 10, 20}
)

// weightShares are the shares of a course with n assignments
// (index n-1), adding up to 100.
var (

	// weightShares are the shares of a course with n assignments
	// (index n-1), adding up to 100.
	weightShares = [][]float64{{100}, {40, 60}, {20, 30, 50}, {10, 20, 30, 40}, {10, 15, 20, 25, 30}}
)

var

// leaseTerms are each row of a twelve-row cycle's lease: how many
// months and days before today it started, and how many months it runs.
// Two of the first five end in the next 60 days and one has ended.
leaseTerms = []struct{ months, days, term int }{
	{8, 3, 12}, {11, 10, 12}, {3, 0, 6}, {5, 6, 6}, {14, 2, 12}, {1, 4, 12},
	{7, 1, 12}, {6, 12, 6}, {2, 9, 12}, {9, 0, 12}, {4, 15, 6}, {10, 5, 12},
}

var (
	appointmentDayOffsets = []int{1, 0, -2, -6, 3, 0, 8, -9, 10, 13, -13, 15}
)

var (
	earlierToday = []bool{false, true}
)

var

// notYetWords are statuses only an appointment that has started can
// have: the patient came, didn't come, or was seen.
notYetWords = []string{"arrived", "checked in", "attended", "no-show", "no show", "noshow", "did not attend", "dna", "missed"}

// propertyRead marks what round 6 reads from table on row: a maintenance
// table, a table of units and the clinic's staff.
func propertyRead(row sampleRow, table *DatabaseTable) sampleRow {
	if table == nil {
		return row
	}
	row.maintenance = maintenanceTable(row, table)
	row.unitNoun = propertyUnitNoun(row, table)
	return row
}

// propertyReferences reports whether a reference column of table names a
// table whose name has one of words.
func propertyReferences(table *DatabaseTable, words ...string) bool {
	for _, column := range table.Columns {
		if column == nil || !column.IsReference() {
			continue
		}
		for _, word := range sampleWords(column.References) {
			if slices.Contains(words, word) || slices.Contains(words, sampleSingular(word)) {
				return true
			}
		}
	}
	return false
}

// maintenanceTable reports whether table holds a rented home's
// repairs: a table of requests, tickets, jobs or repairs in a property
// project, under units or properties, or with a contractor.
func maintenanceTable(row sampleRow, table *DatabaseTable) bool {
	if row.domain == sampleDomainHome {
		return false // a household's own upkeep (household.go)
	}
	if row.kind != sampleKindTicket && !row.tableIs("job", "repair", "maintenance", "work_order", "fault") {
		return false
	}
	if row.domain == sampleDomainProperty || row.tableIs("repair", "maintenance") {
		return true
	}
	if propertyReferences(table, "unit", "flat", "apartment", "property", "building", "house", "contractor", "tradesperson") {
		return true
	}
	return slices.ContainsFunc(table.Columns, func(c *DatabaseColumn) bool {
		return c != nil && sampleNameHas(sampleSnake(c.Name), "contractor", "tradesperson", "handyman", "plumber", "electrician")
	})
}

// propertyUnitNoun is what a property project's units are called (Unit,
// Flat, Apartment, Suite), or "" when table isn't one.
func propertyUnitNoun(row sampleRow, table *DatabaseTable) string {
	if row.kind != sampleKindGeneric || len(row.words) == 0 {
		return ""
	}
	if row.domain != sampleDomainProperty && !propertyReferences(table, "property", "building", "block", "house") {
		return ""
	}
	switch sampleSingular(row.words[len(row.words)-1]) {
	case "unit":
		return "Unit"
	case "flat":
		return "Flat"
	case "apartment":
		return "Apartment"
	case "suite":
		return "Suite"
	}
	return ""
}

// textValue is a text value round 6 decides; ok is false when
// kindTextValue's other rules do.
func (s sampleRow) textValue(name string, index int) (string, bool) {
	isTitle := sampleNameHas(name, "name", "title", "label", "summary", "subject", "issue", "problem", "fault", "description") && !samplePersonColumn(name)
	switch {
	case s.maintenance && isTitle:
		return schoolNumbered(maintenanceTitles, "Repair", 2, index), true
	case s.maintenance && sampleNameHas(name, "category", "type", "kind", "trade", "area"):
		return maintenanceKinds[index%len(maintenanceKinds)], true
	case s.tableIs(tradeWords...) && sampleNameHas(name, "trade", "skill", "skills", "specialty", "speciality", "type", "kind", "service", "category"):
		return propertyTrades[index%len(propertyTrades)], true
	case s.tableIs("tutor", "teacher", "lecturer", "instructor") && sampleNameHas(name, "subject", "subjects", "course", "specialty", "speciality", "specialism"):
		return sampleIndexed(sampleCourseNames, index), true
	case s.kind == sampleKindGeneric && s.domain == sampleDomainProperty && s.tableIs("property", "building", "block", "estate") && sampleNameHas(name, "name", "title", "label"):
		return sampleIndexed(propertyNames, index), true
	case s.unitNoun != "" && sampleNameHas(name, "name", "title", "label", "number", "unit"):
		label := strconv.Itoa(1+index/2) + string(rune('A'+index%2))
		if sampleNameHas(name, "number") {
			return label, true
		}
		return s.unitNoun + " " + label, true
	case sampleNameHas(name, "specialty", "speciality", "specialism", "specialities", "specialties") && (s.domain == sampleDomainClinic || s.tableIs(clinicStaffWords...) || s.tableIs("doctor", "nurse")):
		return propertySpecialties[index%len(propertySpecialties)], true
	case s.kind == sampleKindRoom && s.domain == sampleDomainClinic && sampleNameHas(name, "name", "title", "label", "room"):
		return sampleIndexed(clinicRooms, index), true
	}
	return "", false
}

// schoolTable reports whether row's table holds a school's marks or
// work: in a school project, or a table named like one.
func (s sampleRow) schoolTable() bool {
	return s.domain == sampleDomainSchool || s.tableIs("grade", "mark", "result", "score", "submission", "assignment", "assessment", "exam", "quiz", "coursework", "homework")
}

// maxColumn reports whether a number column named name holds what a
// mark is out of.
func maxColumn(name string) bool {
	return name == "out_of" || sampleNameHas(name, "max", "maximum", "possible", "out", "total") && sampleNameHas(name, "point", "points", "score", "mark", "marks", "of")
}

// scoreColumn reports whether a number column named name holds a mark.
func scoreColumn(name string) bool {
	return sampleNameHas(name, "score", "mark", "marks", "points", "result", "grade", "percent", "percentage") && !maxColumn(name) && !sampleNameHas(name, "weight", "weighting", "average", "avg")
}

// numberValue is a number round 6 decides; ok is false when
// sampleNumberValue's other rules do.
func (s sampleRow) numberValue(name string, integer bool, index int) (float64, bool) {
	at := func(list []float64) (float64, bool) { return list[index%len(list)], true }
	switch {
	case sampleNameHas(name, "rent") && !sampleNameHas(name, "day", "date", "due", "on", "days", "period", "frequency", "count", "free"):
		return at(propertyRents)
	case sampleNameHas(name, "deposit", "bond") && s.domain == sampleDomainProperty:
		return math.Round(propertyRents[index%len(propertyRents)]*1.5/5) * 5, true
	case s.kind == sampleKindRoom && s.domain == sampleDomainClinic && sampleNameHas(name, "capacity", "seats", "max_people", "people", "occupancy", "size"):
		return float64(clinicCapacities[index%len(clinicCapacities)]), true
	case sampleNameHas(name, "hour", "hours", "hourly", "rate", "count", "number", "qty", "quantity"):
		// an hourly rate, hours worked and counts keep their own rules
	case s.maintenance && sampleNameHas(name, "cost", "costs", "fee", "charge", "price", "amount", "total", "quote", "estimate", "labour", "labor", "parts", "materials"):
		return at(repairCosts)
	case s.tableIs(tradeWords...) && sampleNameHas(name, "fee", "charge", "callout", "call_out", "minimum"):
		return at(callOutFees)
	case s.domain == sampleDomainClinic && sampleNameHas(name, "fee", "fees", "charge", "price", "cost", "amount", "total"):
		return at(clinicFees)
	case s.domain == sampleDomainProperty && s.tableIs("payment", "rent", "arrear", "arrears") && sampleNameHas(name, "amount", "paid", "total", "due"):
		return at(propertyRents) // a month's rent paid
	case !s.schoolTable():
		return 0, false
	case maxColumn(name):
		return at(maxPoints)
	case sampleNameHas(name, "weight", "weighting"):
		return at(propertyWeights)
	case scoreColumn(name):
		return at(propertyScores)
	}
	return 0, false
}

// propertyNumeric reports whether c is a number column without choices.
func propertyNumeric(c *DatabaseColumn) bool {
	kind := NormalizeDatabaseType(c.Type)
	return (kind == "integer" || kind == "real") && len(c.ChoiceList()) == 0
}

// settleReferencedMax puts each mark of table's rows out of the max
// points of the row it names, when its own row has none: a grade of 85 on
// a 20-point quiz is 17. Marks are out of 100 before.
func settleReferencedMax(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any) {
	if table == nil || len(rows) == 0 {
		return
	}
	var score *DatabaseColumn
	for _, c := range table.Columns {
		if c == nil || !propertyNumeric(c) {
			continue
		}
		name := sampleSnake(c.Name)
		if maxColumn(name) {
			return // the row's own max (propertyPlan.settleRow)
		}
		if score == nil && scoreColumn(name) {
			score = c
		}
	}
	if score == nil {
		return
	}
	for _, c := range table.Columns {
		if c == nil || !c.IsReference() {
			continue
		}
		target, ok := schema.ReferencedTable(c)
		if !ok || target.Key() == table.Key() || len(target.SampleRows) == 0 {
			continue
		}
		if !newSampleRowIn(table, nil).schoolTable() && !newSampleRowIn(target, nil).schoolTable() {
			continue
		}
		var most *DatabaseColumn
		for _, other := range target.Columns {
			if other != nil && propertyNumeric(other) && maxColumn(sampleSnake(other.Name)) {
				most = other
				break
			}
		}
		if most == nil {
			continue
		}
		for _, row := range rows {
			id, ok1 := sampleNumber(row[c.Name])
			mark, ok2 := sampleNumber(row[score.Name])
			k, named := sampleRowIndex(id, len(target.SampleRows))
			if !ok1 || !ok2 || !named {
				continue
			}
			if out, ok := sampleNumber(target.SampleRows[k][most.Name]); ok && out > 0 {
				row[score.Name] = fitSampleValue(score, math.Round(out*math.Min(mark, 100)/100))
			}
		}
		return
	}
}

type

// propertyPlan is what round 6 settles across a table's generated rows.
propertyPlan struct {
	table *DatabaseTable
	// score and max are a mark and what it is out of, in the same row.
	score, max *DatabaseColumn
	// weight is an assignment's share and group the course it shares.
	weight, group *DatabaseColumn
	// leaseStart and leaseEnd are a tenancy's dates.
	leaseStart, leaseEnd *DatabaseColumn
	// appointment is a table of appointments: its rows include today.
	appointment bool
	// status and statuses are an event table's status and its values:
	// the sense's status, else one named like a status with choices
	// though none is done-like (Booked, Attended, No-show).
	status   *DatabaseColumn
	statuses []string
}

// newPropertyPlan reads table, whose rows meaning describes, for round 6.
func newPropertyPlan(meaning sampleRow, table *DatabaseTable, sense *sampleSense) *propertyPlan {
	plan := &propertyPlan{table: table}
	if table == nil {
		return plan
	}
	numbers := propertyNumeric
	if meaning.schoolTable() {
		for _, c := range table.Columns {
			if c == nil || !numbers(c) {
				continue
			}
			name := sampleSnake(c.Name)
			switch {
			case maxColumn(name) && plan.max == nil:
				plan.max = c
			case sampleNameHas(name, "weight", "weighting") && plan.weight == nil:
				plan.weight = c
			case scoreColumn(name) && plan.score == nil:
				plan.score = c
			}
		}
		if plan.weight != nil {
			for _, c := range table.Columns {
				if c != nil && c.IsReference() {
					plan.group = c // the course whose grade the weights share
					break
				}
			}
		}
	}
	if sense != nil && (meaning.domain == sampleDomainProperty || meaning.tableIs("tenant", "lease", "tenancy", "letting")) {
		for _, pair := range sense.ranges {
			end, start := pair[0], pair[1]
			if sampleNameHas(sampleSnake(start.Name), "lease", "tenancy", "contract", "let", "start", "move") || meaning.tableIs("lease", "tenancy") {
				plan.leaseStart, plan.leaseEnd = start, end
				break
			}
		}
	}
	plan.appointment = sampleEventTable(table) && (meaning.domain == sampleDomainClinic || meaning.tableIs("appointment", "consultation", "visit") || roleAppointment(meaning)) // interviews, a café's bookings
	if sense != nil && sense.status != nil {
		plan.status, plan.statuses = sense.status, sense.statusValues()
	} else if sampleEventTable(table) {
		for _, c := range table.Columns {
			if c == nil || !sampleNameHas(sampleSnake(c.Name), sampleStatusWords...) {
				continue
			}
			values := c.ChoiceList()
			if len(values) == 0 && sense != nil {
				values = sense.options[c.Name]
			}
			if len(values) > 0 {
				plan.status, plan.statuses = c, values
				break
			}
		}
	}
	return plan
}

// settleAppointmentStart dates row index of a table of appointments so
// some are today (appointmentDayOffsets), when start is its start.
func (p *propertyPlan) settleAppointmentStart(start *DatabaseColumn, row map[string]any, index int) {
	if p == nil || !p.appointment || start == nil {
		return
	}
	cycle := len(appointmentDayOffsets)
	offset := appointmentDayOffsets[index%cycle] + 35*(index/cycle)
	day := sampleToday().AddDate(0, 0, offset)
	if NormalizeDatabaseType(start.Type) == "date" {
		row[start.Name] = day.Format(time.DateOnly)
		return
	}
	minutes := sampleTimesOfDay[index%len(sampleTimesOfDay)]
	at := time.Date(day.Year(), day.Month(), day.Day(), minutes/60, minutes%60, 0, 0, day.Location())
	if index < cycle && index%cycle < len(earlierToday) && earlierToday[index%cycle] {
		at = sampleTimeOn(day, ruleNow(), index) // before now (fit.go)
	}
	row[start.Name] = StoredDateTime(at)
}

// settleEventStatus keeps row index of a table of events, starting at
// start, off a status only a started event can have (Arrived, No-show)
// while it hasn't started, and off a completion later today: it takes one
// of the status's steps instead (the school pass does the days after today).
func (p *propertyPlan) settleEventStatus(start *DatabaseColumn, row map[string]any, index int) {
	if p == nil || p.status == nil || start == nil {
		return
	}
	text, _ := row[start.Name].(string)
	at, ok := sampleParseDate(text)
	if !ok {
		return
	}
	value, _ := row[p.status.Name].(string)
	word := strings.ToLower(strings.TrimSpace(value))
	ahead := linkedDay(at).After(sampleToday())
	if NormalizeDatabaseType(start.Type) == "datetime" {
		ahead = at.After(ruleNow())
	}
	notYet := slices.Contains(notYetWords, word) || NormalizeDatabaseType(start.Type) == "datetime" && slices.Contains(completionWords, word)
	if !ahead || !notYet {
		return
	}
	var steps []string
	for _, choice := range p.statuses {
		lower := strings.ToLower(strings.TrimSpace(choice))
		final := finalIn(p.statuses, choice) // a first Received starts a row, one before Returned is a step
		if !final && !slices.Contains(notYetWords, lower) {
			steps = append(steps, choice)
		}
	}
	if len(steps) == 0 {
		return
	}
	row[p.status.Name] = ParseSampleInput(p.status, steps[index%len(steps)])
}

var

// milestoneWords are done-like statuses that are a step on the way,
// not the end: an order is paid, then shipped, then delivered. A date
// named for a finishing word (closed, completed, resolved) still comes
// with any done-like status.
milestoneWords = []string{"paid", "shipped", "delivered", "dispatched"}

// settleImpliedOrder drops a date a done-like status implies (a
// delivered date) from a row whose status hasn't reached the value the
// date names, when the status's values name it: a Paid or Shipped order
// isn't delivered yet.
func settleImpliedOrder(sense *sampleSense, row map[string]any) {
	if sense == nil || sense.status == nil || len(sense.implied) == 0 {
		return
	}
	status, _ := row[sense.status.Name].(string)
	values := sense.statusValues()
	position := slices.IndexFunc(values, func(v string) bool { return strings.EqualFold(strings.TrimSpace(v), strings.TrimSpace(status)) })
	if position < 0 || !sampleDoneLike(status) {
		return
	}
	for _, c := range sense.implied {
		name := sampleSnake(c.Name)
		named := slices.IndexFunc(values, func(v string) bool {
			word := strings.ToLower(strings.TrimSpace(v))
			return slices.Contains(milestoneWords, word) && sampleNameHas(name, word)
		})
		if named > position {
			delete(row, c.Name)
		}
	}
}

// settleRow makes row's mark fit what it is out of.
func (p *propertyPlan) settleRow(row map[string]any) {
	if p == nil || p.score == nil || p.max == nil {
		return
	}
	score, ok1 := row[p.score.Name].(float64)
	most, ok2 := row[p.max.Name].(float64)
	if !ok1 || !ok2 || most <= 0 {
		return
	}
	row[p.score.Name] = fitSampleValue(p.score, math.Round(most*score/100)) // 72 of 100 is 14 of 20
}

// settleRows makes each course's assignments' weights add up to 100 and
// runs each tenancy six to twelve months, when the rows are a table's
// first (start 0).
func (p *propertyPlan) settleRows(rows []map[string]any, start int) {
	if p == nil {
		return
	}
	if p.weight != nil && start == 0 {
		groups := map[any][]int{}
		var order []any
		for i, row := range rows {
			key := any(nil)
			if p.group != nil {
				key = row[p.group.Name]
			}
			if _, seen := groups[key]; !seen {
				order = append(order, key)
			}
			groups[key] = append(groups[key], i)
		}
		for _, key := range order {
			members := groups[key]
			shares := leaseWeightShares(len(members)) // past five too (consistent.go)
			for j, i := range members {
				rows[i][p.weight.Name] = fitSampleValue(p.weight, shares[j])
			}
		}
	}
	if p.leaseStart != nil && p.leaseEnd != nil {
		for position, row := range rows {
			term := leaseTerms[(start+position)%len(leaseTerms)]
			from := sampleToday().AddDate(0, -term.months, -term.days)
			to := from.AddDate(0, term.term, -1)
			propertySetDate(row, p.leaseStart, from)
			propertySetDate(row, p.leaseEnd, to)
		}
	}
}

// propertySetDate stores day in row's column c, as a date or a datetime.
func propertySetDate(row map[string]any, c *DatabaseColumn, day time.Time) {
	if NormalizeDatabaseType(c.Type) == "datetime" {
		row[c.Name] = StoredDateTime(day.Add(9 * time.Hour))
		return
	}
	row[c.Name] = day.Format(time.DateOnly)
}

func init() {
	sampleDomainWords[sampleDomainProperty] = []string{"property", "tenant", "tenancy", "lease", "landlord", "letting", "lettings"}
	sampleDomainWords[sampleDomainClinic] = []string{"clinic", "patient", "practitioner", "surgery", "dental", "dentist", "physio", "physiotherapy", "therapy"}
	for i, entry := range sampleKindWords {
		if entry.kind == sampleKindPerson {
			sampleKindWords[i].words = append(slices.Clone(entry.words), append(slices.Clone(clinicStaffWords), peopleWords...)...)
		}
	}
	for i, pool := range samplePeoplePools {
		if slices.Contains(pool.words, "doctor") {
			samplePeoplePools[i].words = append(slices.Clone(pool.words), "practitioner", "physician", "clinician", "dentist", "surgeon", "midwife", "physiotherapist", "physio", "optician", "pharmacist", "vet")
			samplePeoplePools[i].words = append(samplePeoplePools[i].words, tradeWords...)
		}
		if slices.Contains(pool.words, "tutor") {
			samplePeoplePools[i].words = append(slices.Clone(pool.words), "lecturer", "counsellor", "counselor", "mentor")
		}
	}
}

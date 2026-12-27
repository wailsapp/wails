package datasamples

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	sampleKindClass      sampleKind = "class"
	sampleKindIngredient sampleKind = "ingredient"
)

var (
	sampleClassNames = []string{"Morning yoga", "Spin", "HIIT", "Pilates", "Boxing", "Zumba", "Barre", "Evening yoga", "Circuit training", "Aqua fit", "Kettlebells", "Stretch and mobility"}
)

var (
	sampleClassRooms = []string{"Studio A", "Spin room", "Studio B", "Studio A", "Main hall", "Studio B", "Studio A", "Studio B", "Main hall", "Pool", "Main hall", "Studio A"}
)

var (
	sampleIngredientNames = []string{"Oats", "Milk", "Eggs", "Flour", "Butter", "Rice", "Onion", "Garlic", "Tomatoes", "Chicken breast", "Red lentils", "Spinach"}
)

var (
	sampleIngredientUnits = []string{"g", "ml", "each", "g", "g", "g", "each", "clove", "each", "g", "g", "g"}
)

// sampleGenericNames name the rows of a table about nothing Constructor
// knows: names of their own, not "Thing 1".
var (

	// sampleGenericNames name the rows of a table about nothing Constructor
	// knows: names of their own, not "Thing 1".
	sampleGenericNames = []string{"Atlas", "Beacon", "Cedar", "Delta", "Ember", "Falcon", "Granite", "Harbor", "Iris", "Juniper", "Kestrel", "Lumen"}
)

// The people who serve and the people served draw names from lists of
// their own (samplePeoplePools), first names apart, so no name or email
// is in two. sampleFirstNames and sampleLastNames are everyone else's.
var (

	// The people who serve and the people served draw names from lists of
	// their own (samplePeoplePools), first names apart, so no name or email
	// is in two. sampleFirstNames and sampleLastNames are everyone else's.
	sampleStaffFirstNames = []string{"Priya", "Marco", "Sam", "Lena", "Tom", "Aisha", "Diego", "Mei", "Noah", "Sofia", "Omar", "Hannah"}
)

var (
	sampleStaffLastNames = []string{"Shah", "Rossi", "Okafor", "Fischer", "Becker", "Khan", "Alvarez", "Chen", "Williams", "Costa", "Haddad", "Lee"}
)

var (
	sampleCoachFirstNames = []string{"Jordan", "Riley", "Casey", "Morgan", "Alex", "Jamie", "Quinn", "Avery", "Rowan", "Drew", "Robin", "Kai"}
)

var (
	sampleCoachLastNames = []string{"Novak", "Silva", "Kowalski", "Moreau", "Lindqvist", "Petrov", "Tanaka", "Nguyen", "Murphy", "Dubois", "Bauer", "Kim"}
)

var (
	sampleMemberFirstNames = []string{"Olivia", "Liam", "Emma", "James", "Ava", "Lucas", "Mia", "Ethan", "Chloe", "Ben", "Zoe", "Max"}
)

var (
	sampleMemberLastNames = []string{"Brown", "Taylor", "Wilson", "Martin", "Clarke", "Walker", "Wright", "Hughes", "Evans", "Turner", "Hill", "Moore"}
)

type

// samplePeoplePool is a list of names for one kind of person, and the
// words that name that kind: a table of them (its last word) or a person
// column of another table.
samplePeoplePool struct {
	words       []string
	first, last []string
}

var

// samplePeoplePools are the people with names of their own: those who
// coach or teach, members, and the staff who serve (agents, technicians).
// Customers, contacts, attendees and anyone else share sampleFirstNames.
samplePeoplePools = []samplePeoplePool{
	{[]string{"coach", "trainer", "instructor", "teacher", "tutor", "therapist", "stylist", "chef"}, sampleCoachFirstNames, sampleCoachLastNames},
	{[]string{"member", "subscriber"}, sampleMemberFirstNames, sampleMemberLastNames},
	{[]string{"agent", "rep", "representative", "technician", "employee", "staff", "doctor", "nurse", "driver", "speaker", "host", "manager", "reviewer", "approver", "organiser", "organizer", "salesperson", "volunteer", "mechanic", "cleaner"}, sampleStaffFirstNames, sampleStaffLastNames},
}

// samplePoolFor is the pool whose words include word (singular), or -1.
func samplePoolFor(word string) int {
	word = sampleSingular(word)
	for i, pool := range samplePeoplePools {
		if slices.Contains(pool.words, word) {
			return i
		}
	}
	return -1
}

// sampleTablePool is the people pool of a person table, from its name's
// last word, or -1 for everyone else's names.
func sampleTablePool(table *DatabaseTable) int {
	if sampleTableKind(table) != sampleKindPerson {
		return -1
	}
	words := sampleWords(firstNonEmpty(table.Key(), table.Name))
	if len(words) == 0 {
		return -1
	}
	return samplePoolFor(words[len(words)-1])
}

// peopleNames are the first and last names a person column named name
// (snake_case) of row's table draws from: its table's pool in a table of
// people; in another table, the pool a word of the column names (a class's
// coach, a booking's member), so a coach column and a coaches table agree.
func (s sampleRow) peopleNames(name string) (first, last []string) {
	pool := s.pool
	if s.kind != sampleKindPerson {
		pool = -1
		for _, word := range strings.Split(name, "_") {
			if found := samplePoolFor(word); found >= 0 {
				pool = found
			}
		}
	}
	if pool >= 0 {
		return samplePeoplePools[pool].first, samplePeoplePools[pool].last
	}
	return sampleFirstNames, sampleLastNames
}

// sampleFullNameFrom is sampleFullName over first and last.
func sampleFullNameFrom(first, last []string) func(int) string {
	return func(index int) string {
		name := first[index%len(first)] + " " + last[index%len(last)]
		if index >= len(first) {
			name += " " + strconv.Itoa(index/len(first)+1)
		}
		return name
	}
}

// sampleRound6Titles is the row-naming list of the kinds round 6 adds.
func sampleRound6Titles(kind sampleKind) (titles, categories []string) {
	switch kind {
	case sampleKindClass:
		return sampleClassNames, nil
	case sampleKindIngredient:
		return sampleIngredientNames, nil
	}
	return sampleRound7Titles(kind) // courses, shifts, leave (household.go)
}

// round6TextValue is a value only round 6's kinds give: a class's room, an
// ingredient's unit.
func (s sampleRow) round6TextValue(name string, index int) (string, bool) {
	switch {
	case s.kind == sampleKindClass && sampleNameHas(name, "room", "studio", "location", "venue", "where"):
		return sampleIndexed(sampleClassRooms, index), true
	case s.kind == sampleKindIngredient && sampleNameHas(name, "unit", "units", "measure", "uom"):
		return sampleIngredientUnits[index%len(sampleIngredientUnits)], true
	}
	return "", false
}

// sampleGenericName is row index's name in a table about nothing
// Constructor knows.
func sampleGenericName(index int) string {
	return sampleIndexed(sampleGenericNames, index)
}

// nounColumnValue is the value of a text column named after a kind of row
// (room, class, recipe, ingredient, project): one of that kind's names. ok
// is false for any other column.
func (s sampleRow) nounColumnValue(name string, index int) (string, bool) {
	words := strings.Split(name, "_")
	if len(words) == 0 {
		return "", false
	}
	last := sampleSingular(words[len(words)-1])
	for _, entry := range sampleKindWords {
		switch entry.kind {
		case sampleKindPerson, sampleKindTask, sampleKindNote, sampleKindGeneric:
			continue
		}
		for _, word := range entry.words {
			if last != word {
				continue
			}
			titles, _ := sampleKindTitles(entry.kind)
			if len(titles) == 0 {
				return "", false
			}
			return sampleIndexed(titles, index), true
		}
	}
	return "", false
}

var

// sampleAheadWords name a date something lasts until: mostly ahead.
sampleAheadWords = []string{"expires", "expiry", "expiration", "expire", "valid_until", "renews", "renewal", "renew", "valid_to", "good_until", "lapses"}

var

// sampleAheadDays are how many days after today each row's expiry falls:
// mostly months ahead, one row in five just past.
sampleAheadDays = []int{200, 45, 320, -6, 120, 250, 15, 365, 90, -20, 150, 60}

var

// samplePlanTableWords name a table of things planned ahead.
samplePlanTableWords = []string{"plan", "planner", "schedule", "rota", "menu", "itinerary", "timetable", "agenda", "meal"}

var

// samplePlanColumnWords name a plan's date column.
samplePlanColumnWords = []string{"date", "day", "on", "for", "when"}

var

// sampleBehindWords name a date something was last done, completed or
// joined on: never after today.
sampleBehindWords = []string{"last", "done", "completed", "completion", "finished", "serviced", "checked", "cleaned", "replaced", "visited", "watered", "inspected", "purchased", "bought", "installed", "hired", "born", "dob", "joined", "renewed"}

// sampleBehindColumn reports whether c is a date something was last done,
// completed or joined on.
func sampleBehindColumn(c *DatabaseColumn) bool {
	if c == nil {
		return false
	}
	if kind := NormalizeDatabaseType(c.Type); kind != "date" && kind != "datetime" {
		return false
	}
	name := sampleSnake(c.Name)
	return sampleNameHas(name, sampleBehindWords...) && !sampleNameHas(name, sampleDueWords...) && !sampleNameHas(name, "next")
}

// readAhead notes table's expiry-like and plan dates (dated, not already
// following another column), and its dates that lie behind.
func (s *sampleSense) readAhead(table *DatabaseTable, dated func(*DatabaseColumn) bool) {
	for _, c := range table.Columns {
		if c != nil && dated(c) && sampleBehindColumn(c) {
			s.behind = append(s.behind, c)
		}
	}
	taken := map[*DatabaseColumn]bool{}
	for _, c := range s.due {
		taken[c] = true
	}
	for _, pair := range s.ranges {
		taken[pair[0]] = true
	}
	for _, c := range s.implied {
		taken[c] = true
	}
	for _, c := range s.stamps {
		taken[c] = true
	}
	plan := false
	for _, word := range sampleWords(firstNonEmpty(table.Key(), table.Name)) {
		for _, candidate := range samplePlanTableWords {
			if word == candidate || sampleSingular(word) == candidate {
				plan = true
			}
		}
	}
	for _, c := range table.Columns {
		if c == nil || taken[c] || !dated(c) {
			continue
		}
		name := sampleSnake(c.Name)
		switch {
		case slices.Contains(s.behind, c): // never ahead
		case sampleNameHas(name, sampleAheadWords...):
			s.ahead = append(s.ahead, c)
		case sampleNameHas(name, "planned", "scheduled", "planned_on", "planned_for", "scheduled_for"),
			plan && sampleNameHas(name, samplePlanColumnWords...):
			s.forward = append(s.forward, c)
		}
	}
}

// settleAhead dates row index's expiries mostly ahead and its plan dates
// forward from today.
func (s *sampleSense) settleAhead(row map[string]any, index int) {
	today := sampleToday()
	put := func(c *DatabaseColumn, day time.Time) {
		if NormalizeDatabaseType(c.Type) == "datetime" {
			row[c.Name] = sampleStoredDateTime(day.Add(9 * time.Hour))
			return
		}
		row[c.Name] = day.Format(time.DateOnly)
	}
	for _, c := range s.ahead {
		put(c, today.AddDate(0, 0, sampleAheadDays[index%len(sampleAheadDays)]))
	}
	for _, c := range s.forward {
		put(c, today.AddDate(0, 0, index/2))
	}
	s.settleBehind(row, index)
}

// settleBehind moves row's dates that lie behind back to as far before
// today as they were after it, then puts each range's end after
// its start again where an expiry or plan date moved the start.
func (s *sampleSense) settleBehind(row map[string]any, index int) {
	now, today := ruleNow(), sampleToday()
	for _, c := range s.behind {
		text, ok := row[c.Name].(string)
		if !ok {
			continue
		}
		at, ok := sampleParseDate(text)
		if !ok {
			continue
		}
		if NormalizeDatabaseType(c.Type) == "datetime" {
			if at.After(now) {
				row[c.Name] = sampleStoredDateTime(now.Add(-at.Sub(now)).Truncate(time.Minute))
			}
			continue
		}
		if at.After(today) {
			row[c.Name] = today.AddDate(0, 0, -int(at.Sub(today).Hours()/24+0.5)).Format(time.DateOnly)
		}
	}
	for _, pair := range s.ranges {
		end, start := pair[0], pair[1]
		endText, _ := row[end.Name].(string)
		startText, _ := row[start.Name].(string)
		to, ok1 := sampleParseDate(endText)
		from, ok2 := sampleParseDate(startText)
		if !ok1 || !ok2 || to.After(from) {
			continue
		}
		if NormalizeDatabaseType(start.Type) == "datetime" && NormalizeDatabaseType(end.Type) == "datetime" {
			to = from.Add(time.Duration(sampleRangeMinutes[index%len(sampleRangeMinutes)]) * time.Minute)
		} else {
			to = from.AddDate(0, 0, sampleRangeDays[index%len(sampleRangeDays)])
		}
		if NormalizeDatabaseType(end.Type) == "datetime" {
			row[end.Name] = sampleStoredDateTime(to)
		} else {
			row[end.Name] = to.Format(time.DateOnly)
		}
	}
}

var

// sampleInvoiceStatusCycle is a generated invoice's status by its age: the
// newest, issued today, is a Draft; the next, three days old, Sent and due
// ahead; an older Sent one is overdue, and the rest are Paid.
sampleInvoiceStatusCycle = []string{"Draft", "Sent", "Paid", "Sent", "Paid", "Paid", "Sent", "Paid", "Sent", "Paid", "Paid", "Sent"}

// sampleInvoiceStatusByAge is row index's generated invoice status.
func sampleInvoiceStatusByAge(index int) string {
	return sampleInvoiceStatusCycle[index%len(sampleInvoiceStatusCycle)]
}

var

// sampleDraftWords are invoice statuses that haven't been sent.
sampleDraftWords = []string{"draft", "drafted", "not sent", "unsent"}

// draftDue is the day a Draft row is due, ahead on its terms; ok is false
// for a row that isn't a draft.
func (s *sampleSense) draftDue(row map[string]any, index int) (time.Time, bool) {
	if s.status == nil || s.issued == nil {
		return time.Time{}, false
	}
	status, _ := row[s.status.Name].(string)
	if !sampleStatusIn(status, sampleDraftWords) {
		return time.Time{}, false
	}
	return sampleToday().AddDate(0, 0, s.termsDays(row, index)), true
}

func init() {
	sampleKindWords = append(sampleKindWords,
		struct {
			kind  sampleKind
			words []string
		}{sampleKindClass, []string{"class", "workout"}}, // courses and lessons are a school's (household.go)
		struct {
			kind  sampleKind
			words []string
		}{sampleKindIngredient, []string{"ingredient", "grocery", "pantry"}},
	)
}

package datasamples

import (
	"slices"
	"strings"
	"time"
)

var

// sampleDoneWords are status values that mean the row is finished, so the
// dates such a status implies are set.
sampleDoneWords = outcomeRoleWords(sampleDone)

var

// sampleImpliedDateWords name a date that a done-like status implies.
sampleImpliedDateWords = []string{"completed", "complete", "completion", "done", "closed", "paid", "shipped", "finished", "resolved", "delivered", "won"}

var

// sampleDueWords name a date something is due by.
sampleDueWords = []string{"due", "deadline"}

var

// sampleStatusWords name a column whose value says where a row is.
sampleStatusWords = []string{"status", "stage", "state"}

var

// sampleRangeEnds maps the word that names a range's end to the words its
// start may be named with: ends_at follows starts_at, check_out check_in.
sampleRangeEnds = map[string][]string{
	"end":       {"start", "begin"},
	"ends":      {"starts", "begins"},
	"ending":    {"starting", "beginning"},
	"finish":    {"start"},
	"finishes":  {"starts"},
	"to":        {"from"},
	"until":     {"from", "since"},
	"out":       {"in"},
	"checkout":  {"checkin"},
	"departure": {"arrival"},
	"return":    {"departure", "depart"},
}

var (
	sampleRangeMinutes = []int{60, 30, 90, 60, 120}
)

var (
	sampleRangeDays = []int{1, 2, 1, 3, 1}
)

type

// sampleSense is what a table's generated rows need beyond each column's
// own value: which reference columns spread, and which date columns follow
// another column.
sampleSense struct {
	seed int
	// references is each reference column's rotation of sampleRepeatCycle,
	// counted back from the table's seed so it doesn't move in step with
	// the category columns, which count forward (seed.go).
	references map[string]int
	due        []*DatabaseColumn
	ranges     [][2]*DatabaseColumn // end, start
	implied    []*DatabaseColumn
	status     *DatabaseColumn
	// issued and terms are an invoice's issue date and payment terms
	// columns, which its due date follows (terms.go).
	issued, terms *DatabaseColumn
	// stamps are the columns a row stamps when saved, never after now
	// (stamps.go).
	stamps []*DatabaseColumn
	// ahead and forward are expiry-like dates, mostly ahead, and a plan's
	// dates, forward from today (everyday.go).
	ahead, forward []*DatabaseColumn
	// behind are dates something was last done, completed or joined on,
	// never after today (everyday.go).
	behind []*DatabaseColumn
	// context is what the rows read from the rest of the project: an
	// invoice's client's terms (invoices.go).
	context *sampleContext
	// options are the values a Select offers for some columns, and madeUp
	// the list a status with neither choices nor options takes its values
	// from (school.go).
	options map[string][]string
	madeUp  []string
}

// newSampleSense reads table's columns, and the values options offers for
// them (SampleColumnOptions), for the dates that follow another column.
func newSampleSense(table *DatabaseTable, options map[string][]string) *sampleSense {
	s := &sampleSense{seed: sampleTableSeed(table), references: map[string]int{}, options: options}
	choices := func(c *DatabaseColumn) []string {
		if declared := c.ChoiceList(); len(declared) > 0 {
			return declared
		}
		return options[c.Name]
	}
	dated := func(c *DatabaseColumn) bool {
		kind := NormalizeDatabaseType(c.Type)
		return (kind == "date" || kind == "datetime") && len(choices(c)) == 0
	}
	byName := map[string]*DatabaseColumn{}
	for _, c := range table.Columns {
		if c != nil && strings.TrimSpace(c.Name) != "" {
			byName[sampleSnake(c.Name)] = c
		}
	}
	// The status: a column named like one, else one with choices, that can
	// be done-like.
	var named, chosen *DatabaseColumn
	for _, c := range table.Columns {
		if c == nil || strings.TrimSpace(c.Name) == "" || dated(c) {
			continue
		}
		values := choices(c)
		if len(values) == 0 {
			if list, ok := sampleCategoryValues(sampleSnake(c.Name)); ok && sampleNameHas(sampleSnake(c.Name), sampleStatusWords...) {
				values = list
			}
		}
		if !slices.ContainsFunc(values, sampleDoneLike) {
			continue
		}
		if named == nil && sampleNameHas(sampleSnake(c.Name), sampleStatusWords...) {
			named = c
		}
		if chosen == nil && len(choices(c)) > 0 {
			chosen = c
		}
	}
	s.status = named
	if s.status == nil {
		s.status = chosen
	}
	for _, c := range table.Columns {
		if c == nil || strings.TrimSpace(c.Name) == "" || !dated(c) {
			continue
		}
		name := sampleSnake(c.Name)
		if start := sampleRangeStart(name, byName); start != nil && dated(start) && start != c {
			s.ranges = append(s.ranges, [2]*DatabaseColumn{c, start})
			continue
		}
		if sampleNameHas(name, sampleDueWords...) {
			s.due = append(s.due, c)
			continue
		}
		if s.status != nil && !c.Required && sampleNameHas(name, sampleImpliedDateWords...) {
			s.implied = append(s.implied, c)
		}
	}
	s.readTerms(table, dated) // terms.go
	s.readStamps(table)       // stamps.go
	s.readAhead(table, dated) // everyday.go
	return s
}

// sampleCategoryValues is the list a category-like column named name repeats
// (sampleCategoryLists).
func sampleCategoryValues(name string) ([]string, bool) {
	for _, list := range sampleCategoryLists {
		if sampleNameHas(name, list.words...) {
			return list.values, true
		}
	}
	return nil, false
}

// sampleDoneLike reports whether a status value means the row is finished.
func sampleDoneLike(value string) bool {
	return slices.Contains(sampleDoneWords, strings.ToLower(strings.TrimSpace(value)))
}

// sampleRangeStart is the column that starts the range whose end is named
// name (snake_case), or nil when name doesn't end a range.
func sampleRangeStart(name string, byName map[string]*DatabaseColumn) *DatabaseColumn {
	words := strings.Split(name, "_")
	for i, word := range words {
		for _, start := range sampleRangeEnds[word] {
			candidate := slices.Clone(words)
			candidate[i] = start
			if c := byName[strings.Join(candidate, "_")]; c != nil {
				return c
			}
		}
	}
	return nil
}

// referencePick is which of n referenced rows row index of a reference
// column names.
func (s *sampleSense) referencePick(column *DatabaseColumn, index, n int) int {
	if n <= 0 {
		return 0
	}
	if column.Unique {
		return index % n
	}
	key := strings.ToLower(column.Name)
	offset, ok := s.references[key]
	if !ok {
		count := len(sampleRepeatRotations)
		offset = sampleRepeatRotations[((s.seed-1-len(s.references))%count+count)%count]
		s.references[key] = offset
	}
	return sampleRepeatIndexAt(index, offset, n)
}

// settle makes row index's dates follow its other columns: due dates ahead,
// range ends after their starts, and dates a status implies only on done
// rows.
func (s *sampleSense) settle(row map[string]any, index int) {
	done := false
	if s.status != nil {
		status, _ := row[s.status.Name].(string)
		done = doneIn(s.status, status) // a first Received is where a row starts, one before Refunded a step
	}
	for _, c := range s.due {
		day := sampleDueDay(index, done) // fit.go
		if onTerms, ok := s.termsDue(row, index); ok {
			day = onTerms // an invoice's issue date plus its terms
		}
		if draft, ok := s.draftDue(row, index); ok {
			day = draft // a Draft isn't sent yet: due ahead
		}
		if following, ok := followingDue(c, row); ok {
			day = following // its own default's gap: issued_on + 14d
		}
		if NormalizeDatabaseType(c.Type) == "datetime" {
			row[c.Name] = sampleStoredDateTime(day.Add(17 * time.Hour))
		} else {
			row[c.Name] = day.Format(time.DateOnly)
		}
	}
	for _, pair := range s.ranges {
		end, start := pair[0], pair[1]
		text, _ := row[start.Name].(string)
		from, ok := sampleParseDate(text)
		if !ok {
			continue
		}
		var to time.Time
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
	if s.status != nil && !done {
		status, _ := row[s.status.Name].(string)
		for _, c := range s.implied {
			if keepsImplied(s.statusValues(), status, c) {
				continue // a Lost deal is closed too
			}
			delete(row, c.Name)
		}
	}
	s.settleAhead(row, index) // everyday.go
	s.settleStamps(row)       // never after now (stamps.go)
}

// sampleStoredDateTime is at as a datetime column stores it, the way a saved
// row stores it (formDateTime, formAutoValue): "2026-12-25 09:45:00", in
// local time.
func sampleStoredDateTime(at time.Time) string {
	return StoredDateTime(at) // stored_datetime.go
}

// sampleParseDate reads a generated date or datetime back, in the rule
// clock's location.
func sampleParseDate(text string) (time.Time, bool) {
	location := ruleNow().Location()
	for _, layout := range []string{nowDateTimeLayout, time.DateOnly} {
		if at, err := time.ParseInLocation(layout, text, location); err == nil {
			return at, true
		}
	}
	return time.Time{}, false
}

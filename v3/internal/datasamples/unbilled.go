package datasamples

import (
	"slices"
	"time"
)

var

// targetWords name a sum a row aims at.
targetWords = []string{"target", "goal", "quota", "objective"}

var

// measureWords name what a target counts when it isn't money.
measureWords = []string{"weight", "kg", "km", "miles", "distance", "steps", "hours", "minutes", "reps", "calories", "count", "times", "days", "pages", "words", "score", "percent", "percentage", "rate", "temperature", "people", "members", "attendees", "units", "visits", "sessions", "per_week", "per_day"}

// targetMoney is row index's value for a target, goal or quota held
// as money: declared money, or a real column whose name says
// nothing it counts; ok is false for any other column, and for one with a
// default to stay around (defaultNumber).
func targetMoney(column *DatabaseColumn, name string, integer bool, index int) (float64, bool) {
	if column == nil || !sampleNameHas(name, targetWords...) || sampleNameHas(name, measureWords...) {
		return 0, false
	}
	if !declaredMoney(column) && NormalizeDatabaseType(column.Type) != "real" {
		return 0, false
	}
	if _, ok := defaultNumber(column, integer, index); ok {
		return 0, false
	}
	return sampleLargeMoney("budget", integer, index) // a budget's scale (realistic.go)
}

var

// endWords name the day a row stops being open.
endWords = []string{"ends", "end", "ending", "closes", "close", "closing", "deadline", "expires", "expiry", "expiration", "expire", "until", "lapses"}

var

// overWords are status words of a row that is over that the outcome
// lists (statusWords) don't hold: a campaign Ended, a membership
// Lapsed.
overWords = []string{"ended", "lapsed", "inactive", "over", "elapsed", "past"}

var

// openDays are how many days after today an open row ends, by index.
openDays = []int{30, 14, 75, 45, 7, 120, 21, 60, 10, 180, 3, 90}

var

// endedDays are how many days before today a row that is over ended.
endedDays = []int{5, 12, 30, 21, 60, 3, 45, 90, 8, 120, 15, 200}

var

// mixedDays are how many days after today (before, when negative) a
// row with no status ends: three rows in five still open, the first
// three of five among them, as a reference names the first rows most.
mixedDays = []int{30, 75, 14, -12, -40, 120, 45, -3, 7, -90, 180, -20}

// endColumns are table's end dates the status dates: dated, with no
// choices, named like an end, not a range's end (which follows its start),
// a completion (closed_on, set only once the row is), a date it is done on
// or a stamp.
func endColumns(sense *sampleSense, table *DatabaseTable) []*DatabaseColumn {
	if sense == nil || table == nil {
		return nil
	}
	var out []*DatabaseColumn
	for _, c := range table.Columns {
		if c == nil || !dateDatabaseType(c.Type) || len(c.ChoiceList()) > 0 || len(sense.options[c.Name]) > 0 || completionDateName(c.Name) {
			continue
		}
		if slices.Contains(sense.stamps, c) || slices.Contains(sense.behind, c) || slices.ContainsFunc(sense.ranges, func(pair [2]*DatabaseColumn) bool { return pair[0] == c || pair[1] == c }) {
			continue
		}
		name := sampleSnake(c.Name)
		if sampleNameHas(name, endWords...) && !sampleNameHas(name, "start", "starts", "next", "last", "due") {
			out = append(out, c)
		}
	}
	return out
}

// unbilledOver reports whether a row whose status is value, one of choices,
// is closed, finished or ended: an outcome where it sits (finalIn),
// a word that ends a row wherever it sits but isn't a step there
// (endedIn: a ticket's first Received isn't), or Ended, Lapsed.
func unbilledOver(choices []string, value string) bool {
	return finalIn(choices, value) || endedIn(&DatabaseColumn{Choices: choices}, value) || sampleStatusIn(value, overWords)
}

// settleEndDates dates each of rows' end dates by its status: on or
// after today while the row is open, before today once it is over; with
// no status, by index (mixedDays). rows start at index start. A row's
// other dates stay before an end in the past.
func settleEndDates(sense *sampleSense, table *DatabaseTable, rows []map[string]any, start int) {
	ends := endColumns(sense, table)
	if len(ends) == 0 {
		return
	}
	today := sampleToday()
	status, choices := sense.status, sense.statusValues()
	if status == nil {
		// Active, Lapsed has no done status for sense to read.
		if status = obeyStatusColumn(table); status != nil {
			choices = status.ChoiceList()
		}
	}
	for position, row := range rows {
		index := start + position
		for _, c := range ends {
			at, ok := clubDay(row[c.Name])
			if !ok {
				continue // an empty end stays empty
			}
			at = linkedDay(at)
			var day time.Time
			switch {
			case status == nil:
				if slices.Contains(sense.ahead, c) {
					continue // an expiry already lies mostly ahead
				}
				day = today.AddDate(0, 0, mixedDays[index%len(mixedDays)])
			case obeyText(row[status.Name]) == "":
				continue
			case unbilledOver(choices, obeyText(row[status.Name])):
				if at.Before(today) {
					continue
				}
				day = today.AddDate(0, 0, -endedDays[index%len(endedDays)])
			default:
				if !at.Before(today) {
					continue
				}
				day = today.AddDate(0, 0, openDays[index%len(openDays)])
			}
			day = keepAfterOthers(table, row, ends, day, today)
			putDay(row, c, day)
		}
	}
}

// keepAfterOthers is day, an end of row of table, after the row's
// other dates: one in the future moves the end a week past it; one after
// an end in the past moves back to the day before the end.
func keepAfterOthers(table *DatabaseTable, row map[string]any, ends []*DatabaseColumn, day, today time.Time) time.Time {
	for _, c := range table.Columns {
		if c == nil || !dateDatabaseType(c.Type) || len(c.ChoiceList()) > 0 || slices.Contains(ends, c) || sampleNameHas(sampleSnake(c.Name), sampleDueWords...) {
			continue
		}
		at, ok := clubDay(row[c.Name])
		if !ok || !linkedDay(at).After(day) {
			continue
		}
		if !day.Before(today) {
			day = linkedDay(at).AddDate(0, 0, 7)
			continue
		}
		putDay(row, c, day.AddDate(0, 0, -1))
	}
	return day
}

// settleBilledOnce bills each piece of work once: table's rows from
// position from on (those just generated) that bill work an earlier row
// already bills bill work no row bills instead (firstUnbilled), which is
// finished and dated back to the invoice's own date when it was after it,
// and the invoice takes its customer. Only an invoice-kind table of work
// that follows a decided row (a job of an accepted quote) is settled, as
// the obey pass bills it.
func settleBilledOnce(schema *DatabaseSchema, table *DatabaseTable, from int) {
	if schema == nil || table == nil || from < 0 || from >= len(table.SampleRows) || sampleTableKind(table) != sampleKindInvoice || obeyDecision(table) != nil || partOf(table) {
		return
	}
	own := ownDate(table)
	for _, ref := range tableReferenceColumns(table) {
		work, ok := schema.ReferencedTable(ref)
		if !ok || work.Key() == table.Key() || len(work.SampleRows) == 0 || obeyDecision(work) != nil || partOf(work) {
			continue
		}
		var via *DatabaseColumn
		for _, c := range tableReferenceColumns(work) {
			if t, ok := schema.ReferencedTable(c); ok && t.Key() != work.Key() && obeyDecision(t) != nil {
				via = c
				break
			}
		}
		status := obeyStatusColumn(work)
		if via == nil || status == nil {
			continue
		}
		done := ""
		for _, choice := range status.ChoiceList() {
			if doneIn(status, choice) {
				done = choice
				break
			}
		}
		if done == "" {
			continue
		}
		billed := map[float64]int{}
		for _, row := range table.SampleRows {
			if id, ok := sampleNumber(row[ref.Name]); ok {
				billed[id]++
			}
		}
		seen := map[float64]bool{}
		for i, row := range table.SampleRows {
			id, ok := sampleNumber(row[ref.Name])
			if !ok {
				continue
			}
			if !seen[id] || i < from {
				seen[id] = true
				continue
			}
			pick := firstUnbilled(work, status, via, billed)
			if pick == 0 {
				continue // nothing left to bill: as the work-lines pass left it
			}
			job := work.SampleRows[int(pick)-1]
			job[status.Name] = ParseSampleInput(status, done)
			if at, ok := clubDay(row[workName(own)]); ok && own != nil {
				for _, c := range work.Columns {
					if c == nil || !dateDatabaseType(c.Type) || len(c.ChoiceList()) > 0 || sampleNameHas(sampleSnake(c.Name), sampleDueWords...) {
						continue
					}
					if day, ok := clubDay(job[c.Name]); ok && linkedDay(day).After(linkedDay(at)) {
						putDay(job, c, linkedDay(at))
					}
				}
			}
			billed[id]--
			billed[pick]++
			seen[pick] = true
			row[ref.Name] = pick
			followSource(*schema, table, []map[string]any{row}, ref, work) // its customer
		}
		return
	}
}

// firstUnbilled is the id of work's row no invoice bills (billed) that an
// invoice may: no source (via), not cancelled; done first, else the one
// furthest along status's choices, the first of a tie. 0 when none is.
func firstUnbilled(work *DatabaseTable, status, via *DatabaseColumn, billed map[float64]int) float64 {
	choices := status.ChoiceList()
	pick, step := 0.0, -1
	for i, row := range work.SampleRows {
		id := float64(i + 1)
		value := obeyText(row[status.Name])
		if _, sourced := sampleNumber(row[via.Name]); billed[id] > 0 || sourced || value == "" || outcomeRoles(value)&outcomeCancelled != 0 {
			continue
		}
		at := slices.Index(choices, value)
		if doneIn(status, value) {
			at = len(choices)
		}
		if at > step {
			pick, step = id, at
		}
	}
	return pick
}

package datasamples

import (
	"slices"
	"strings"
	"time"
)

var

// workLines are a piece of work's line descriptions, in order within it.
workLines = []string{"Labour", "Materials", "Parts", "Call-out charge", "Travel", "Waste removal", "Equipment hire", "Fixings and sundries"}

var

// workWorkWords are table-name words of a piece of work whose lines are
// work: a quote's, an estimate's, a job's.
workWorkWords = []string{"quote", "quotation", "estimate", "proposal", "job", "visit", "callout"}

var

// lineTextWords name a line's description column.
lineTextWords = []string{"description", "details", "item", "line", "service", "summary", "work", "title"}

var

// startedWords are status values of a row under way.
startedWords = []string{"in progress", "started", "under way", "underway", "ongoing", "on site", "in hand"}

var

// stepDateWords name a date a row reaches a step on, which a status
// choice may name too: Submitted and submitted_on.
stepDateWords = []string{"submitted", "handed_in", "turned_in", "sent", "published", "posted", "filed", "lodged"}

var

// storedTotalWords name a stored money column a source may bill when
// its total has nothing to add up.
storedTotalWords = []string{"total", "amount", "price", "value", "cost", "fee", "quoted", "estimate", "charge", "sum"}

// workStarted reports whether value is a status of a row under way.
func workStarted(value string) bool {
	return slices.Contains(startedWords, strings.ToLower(strings.TrimSpace(value)))
}

// workFirstStep is the status a row that hasn't started takes: the
// column's default, else its first choice that is neither under way nor
// final; "" when there is none.
func workFirstStep(sense *sampleSense) string {
	choices := sense.statusValues()
	waiting := func(value string) bool {
		return value != "" && slices.Contains(choices, value) && !workStarted(value) && !finalIn(choices, value)
	}
	if value := strings.TrimSpace(sense.status.Default); waiting(value) {
		return value
	}
	for _, value := range choices {
		if waiting(value) {
			return value
		}
	}
	return ""
}

// workSettleWorkDates dates rows' done work back over months, the newest
// done row first, and gives a row under way planned after today the
// status's first step.
func workSettleWorkDates(sense *sampleSense, rows []map[string]any) {
	if sense == nil || sense.status == nil || len(sense.forward) == 0 {
		return
	}
	today := sampleToday()
	first := workFirstStep(sense)
	rank := 0
	for _, row := range rows {
		status := obeyText(row[sense.status.Name])
		switch {
		case doneIn(sense.status, status):
			n := len(sampleMonthlyDayOffsets)
			back := sampleMonthlyDayOffsets[rank%n] + 300*(rank/n)
			rank++
			for _, c := range sense.forward {
				if _, ok := row[c.Name]; ok {
					putDay(row, c, today.AddDate(0, 0, -back))
				}
			}
		case first != "" && workStarted(status):
			for _, c := range sense.forward {
				if day, ok := clubDay(row[c.Name]); ok && linkedDay(day).After(today) {
					row[sense.status.Name] = ParseSampleInput(sense.status, first)
					break
				}
			}
		}
	}
}

// putDay sets row's date column c to day, at nine for a datetime.
func putDay(row map[string]any, c *DatabaseColumn, day time.Time) {
	if NormalizeDatabaseType(c.Type) == "datetime" {
		row[c.Name] = sampleStoredDateTime(linkedDay(day).Add(9 * time.Hour))
		return
	}
	row[c.Name] = linkedDay(day).Format(time.DateOnly)
}

// settleStepDates empties row's dates named by a later status choice
// than the row's (submitted_on while Draft): the row hasn't reached that
// step. A required date is the person's and stays.
func settleStepDates(sense *sampleSense, table *DatabaseTable, row map[string]any) {
	if table == nil {
		return
	}
	status := obeyStatusColumn(table) // Draft, Submitted, Graded has no done status for sense to read
	var choices []string
	switch {
	case status != nil:
		choices = status.ChoiceList()
	case sense != nil && sense.status != nil:
		status, choices = sense.status, sense.statusValues()
	default:
		return
	}
	at := slices.Index(choices, obeyText(row[status.Name]))
	if at < 0 {
		return
	}
	for _, c := range table.Columns {
		if c == nil || c.Required || !dateDatabaseType(c.Type) || len(c.ChoiceList()) > 0 {
			continue
		}
		name := sampleSnake(c.Name)
		if !sampleNameHas(name, stepDateWords...) || sampleNameHas(name, sampleDueWords...) {
			continue
		}
		for _, choice := range choices[at+1:] {
			if workNames(name, sampleSnake(choice)) {
				delete(row, c.Name)
				break
			}
		}
	}
}

// workNames reports whether snake-case name holds words as whole words:
// submitted_on holds submitted, date_handed_in handed_in.
func workNames(name, words string) bool {
	if words == "" {
		return false
	}
	return name == words || strings.HasPrefix(name, words+"_") || strings.HasSuffix(name, "_"+words) || strings.Contains(name, "_"+words+"_")
}

// settleWorkLines describes the lines of a piece of work (a quote's
// items) as work, in order within the row they belong to.
func settleWorkLines(table *DatabaseTable, rows []map[string]any) {
	if table == nil || len(rows) == 0 || !partOf(table) {
		return
	}
	words := sampleWords(table.Key() + " " + table.Name)
	if !obeyHas(words, "item", "line") || !obeyHas(words, workWorkWords...) {
		return
	}
	var parent, text *DatabaseColumn
	for _, c := range table.Columns {
		if c == nil {
			continue
		}
		name := sampleSnake(c.Name)
		switch {
		case c.IsReference():
			if parent == nil || obeyHas(sampleWords(c.Name), workWorkWords...) && !obeyHas(sampleWords(parent.Name), workWorkWords...) {
				parent = c
			}
		case text == nil && !c.Unique && len(c.ChoiceList()) == 0 && NormalizeDatabaseType(c.Type) == "text" && sampleNameHas(name, lineTextWords...):
			text = c
		}
	}
	if text == nil {
		return
	}
	position := map[float64]int{}
	for i, row := range rows {
		n := i
		if parent != nil {
			if id, ok := sampleNumber(row[parent.Name]); ok {
				n = position[id]
				position[id]++
			}
		}
		row[text.Name] = fitSampleValue(text, workLines[n%len(workLines)])
	}
}

// ownDate is the date a row of table happens on: its first date that
// isn't a due date and has no choices; nil when it has none.
func ownDate(table *DatabaseTable) *DatabaseColumn {
	for _, c := range table.Columns {
		if c != nil && dateDatabaseType(c.Type) && len(c.ChoiceList()) == 0 && !sampleNameHas(sampleSnake(c.Name), sampleDueWords...) {
			return c
		}
	}
	return nil
}

// rowDay is the day row id of table last moved on: its latest date
// that isn't a due date and isn't after today (an expiry is no step).
func rowDay(table *DatabaseTable, id float64) (time.Time, bool) {
	if table == nil {
		return time.Time{}, false
	}
	k, named := sampleRowIndex(id, len(table.SampleRows))
	if !named {
		return time.Time{}, false
	}
	row := table.SampleRows[k]
	var latest time.Time
	found := false
	for _, c := range table.Columns {
		if c == nil || !dateDatabaseType(c.Type) || sampleNameHas(sampleSnake(c.Name), sampleDueWords...) {
			continue
		}
		if day, ok := clubDay(row[c.Name]); ok && !linkedDay(day).After(sampleToday()) && (!found || day.After(latest)) {
			latest, found = linkedDay(day), true
		}
	}
	return latest, found
}

// pointByDate points each of rows (an invoice of table) at work: the
// least billed of done (work row ids) done on or before the row's own
// date, the newest first; else the oldest of done, least billed first;
// else, with no date to go by or nothing done, the least billed of order,
// in order, as the obey pass did.
func pointByDate(table *DatabaseTable, rows []map[string]any, ref *DatabaseColumn, work *DatabaseTable, done, order []float64) {
	own := ownDate(table)
	used := map[float64]int{}
	for _, row := range rows {
		pick, picked := 0.0, false
		if at, ok := clubDay(row[workName(own)]); ok && own != nil {
			var pickDay time.Time
			for _, id := range done {
				day, ok := rowDay(work, id)
				if !ok || day.After(linkedDay(at)) {
					continue
				}
				if !picked || used[id] < used[pick] || used[id] == used[pick] && day.After(pickDay) {
					pick, pickDay, picked = id, day, true
				}
			}
		}
		if !picked && own != nil && row[own.Name] != nil {
			// None done by then: the oldest done, least billed first, so
			// an old invoice moves forward least (settleDatedAfter).
			var pickDay time.Time
			for _, id := range done {
				day, ok := rowDay(work, id)
				if !ok {
					continue
				}
				if !picked || used[id] < used[pick] || used[id] == used[pick] && day.Before(pickDay) {
					pick, pickDay, picked = id, day, true
				}
			}
		}
		if !picked {
			for _, id := range order {
				if !picked || used[id] < used[pick] {
					pick, picked = id, true
				}
			}
		}
		used[pick]++
		row[ref.Name] = pick
	}
}

// workName is c's name, "" for none.
func workName(c *DatabaseColumn) string {
	if c == nil {
		return ""
	}
	return c.Name
}

// workFollows reports whether table's rows follow source's in time: a
// follow-on of a decided row (a job of a quote), an invoice of work that
// follows one (an invoice of a job), a payment.
func workFollows(schema DatabaseSchema, table, source *DatabaseTable) bool {
	if partOf(table) || partOf(source) {
		return false
	}
	if obeyDecision(source) != nil {
		return true
	}
	if obeyHas(sampleWords(table.Key()), paymentWords...) {
		return sampleTableKind(source) == sampleKindInvoice // a member's payment isn't after its expiry
	}
	if sampleTableKind(table) != sampleKindInvoice || obeyDecision(table) != nil {
		return false
	}
	for _, c := range tableReferenceColumns(source) {
		if t, ok := schema.ReferencedTable(c); ok && t.Key() != source.Key() && obeyDecision(t) != nil {
			return true
		}
	}
	return false
}

// settleDatedAfter dates rows on or after the rows they follow (their
// latest date up to today), moving each row's other dates by as many days.
func settleDatedAfter(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any) {
	if table == nil || len(rows) == 0 {
		return
	}
	own := ownDate(table)
	if own == nil {
		return
	}
	today := sampleToday()
	for _, ref := range tableReferenceColumns(table) {
		source, ok := schema.ReferencedTable(ref)
		if !ok || source.Key() == table.Key() || len(source.SampleRows) == 0 || !workFollows(schema, table, source) {
			continue
		}
		for _, row := range rows {
			id, ok := sampleNumber(row[ref.Name])
			if !ok {
				continue
			}
			from, ok := rowDay(source, id)
			if !ok {
				continue
			}
			at, ok := clubDay(row[own.Name])
			if !ok || !linkedDay(at).Before(from) {
				continue
			}
			shiftDates(table, row, int(from.Sub(linkedDay(at)).Hours()/24+0.5), today)
		}
	}
}

// shiftDates moves row's dates days later; a date that wasn't after
// today, other than a due date, stays on or before it.
func shiftDates(table *DatabaseTable, row map[string]any, days int, today time.Time) {
	for _, c := range table.Columns {
		if c == nil || !dateDatabaseType(c.Type) || len(c.ChoiceList()) > 0 {
			continue
		}
		at, ok := clubDay(row[c.Name])
		if !ok {
			continue
		}
		if when, timed := sampleParseDate(obeyText(row[c.Name])); timed {
			at = when // a datetime keeps its time of day
		}
		moved := at.AddDate(0, 0, days)
		if !linkedDay(at).After(today) && linkedDay(moved).After(today) && !sampleNameHas(sampleSnake(c.Name), sampleDueWords...) {
			moved = today.Add(at.Sub(linkedDay(at)))
		}
		if NormalizeDatabaseType(c.Type) == "datetime" {
			row[c.Name] = sampleStoredDateTime(moved)
		} else {
			row[c.Name] = linkedDay(moved).Format(time.DateOnly)
		}
	}
}

// storedTotal is table's stored money column a row with nothing to
// add up bills: a quote's price; nil when it has none.
func storedTotal(table *DatabaseTable) *DatabaseColumn {
	for _, c := range table.Columns {
		if c == nil || !propertyNumeric(c) || c.IsReference() {
			continue
		}
		name := sampleSnake(c.Name)
		if sampleNameHas(name, storedTotalWords...) && !sampleNameHas(name, "unit", "quantity", "qty", "rate", "tax", "discount") {
			return c
		}
	}
	return nil
}

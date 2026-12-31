package datasamples

import (
	"slices"
	"strings"
	"time"
)

var

// positiveOutcomes are outcome words that end a row the way it was
// meant to go, beside the done-like words (sampleDoneWords) and the
// completion words (completionWords).
positiveOutcomes = outcomeRoleWords(outcomePositive)

var

// closedDateWords name an implied date that any outcome sets: a deal
// lost is closed too.
closedDateWords = []string{"closed", "decided", "ended"}

const

// agedTail is what each row past the first cycle of choices takes:
// S the last step before the outcomes, F a positive outcome, N a negative
// one (a positive one when there is none).
agedTail = "SFNFSFFNFFSF"

// statusOrder splits choices into the steps a row moves through and its
// trailing outcomes, positive (Paid, Won, Done) and negative (Lost,
// Cancelled), each read where it sits (finalIn: Received before
// Returned is a step). With no positive outcome, the step an outcome
// undoes is where an old row rests and stands in for one (outcomeRests:
// Ordered, Received, Returned). ok is false unless there is at least one
// step and one positive outcome.
func statusOrder(choices []string) (steps, positive, negative []string, ok bool) {
	first := len(choices)
	for first > 0 && finalIn(choices, choices[first-1]) {
		first--
	}
	if first == 0 || first == len(choices) {
		return nil, nil, nil, false
	}
	for _, choice := range choices[first:] {
		if positiveIn(choices, choice) {
			positive = append(positive, choice)
		} else {
			negative = append(negative, choice)
		}
	}
	if len(positive) == 0 && first > 1 && outcomeRests(choices, choices[first-1]) {
		return choices[:first-1], choices[first-1 : first], negative, true // outcome_words_positions.go
	}
	return choices[:first], positive, negative, len(positive) > 0
}

// agedFinal reports whether a status value ends a row, one way or the
// other.
func agedFinal(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	return sampleDoneLike(value) || slices.Contains(outcomeWords, lower) || slices.Contains(completionWords, lower) || slices.Contains(sampleCancelledWords, lower)
}

// agedPositive reports whether a final status value ends a row the way it
// was meant to go.
func agedPositive(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	return sampleDoneLike(value) || slices.Contains(completionWords, lower) || slices.Contains(positiveOutcomes, lower)
}

// agedPick is which of choices row index of a dated table takes, its
// rows newest first: the first rows take the choices in order, older rows
// mostly an outcome (agedTail). ok is false for choices that aren't
// steps then outcomes (statusOrder).
func agedPick(choices []string, index int) (int, bool) {
	steps, positive, negative, ok := statusOrder(choices)
	if !ok {
		return 0, false
	}
	if index < len(choices) {
		return index, true
	}
	tail := index - len(choices)
	var value string
	switch agedTail[tail%len(agedTail)] {
	case 'S':
		value = steps[len(steps)-1]
	case 'N':
		if len(negative) > 0 {
			value = negative[(tail/len(agedTail))%len(negative)]
			break
		}
		fallthrough
	default:
		value = positive[(tail/len(agedTail))%len(positive)]
	}
	return slices.Index(choices, value), true
}

// agedStatus is table's status column whose sample values follow the
// rows' age (agedPick), or nil: a status (the sampleSense status) whose
// declared choices, Select's options or made-up values end in outcomes
// (sampleSense.statusAges) on a table with a date of its own.
func agedStatus(table *DatabaseTable, sense *sampleSense) *DatabaseColumn {
	if table == nil || sense == nil || sense.status == nil || !sense.statusAges() {
		return nil
	}
	for _, c := range table.Columns {
		if c == nil || len(c.ChoiceList()) > 0 {
			continue
		}
		if kind := NormalizeDatabaseType(c.Type); kind == "date" || kind == "datetime" {
			return sense.status
		}
	}
	return nil
}

// keepsImplied reports whether a row whose status is value, one of
// choices (sampleSense.statusValues), keeps its implied date c: a positive
// outcome keeps them all, a negative one only a closed date.
func keepsImplied(choices []string, value string, c *DatabaseColumn) bool {
	if c == nil || !finalIn(choices, value) || positiveIn(choices, value) || !slices.Contains(choices, value) {
		return false
	}
	if _, _, _, ok := statusOrder(choices); !ok {
		return false
	}
	return sampleNameHas(sampleSnake(c.Name), closedDateWords...)
}

// startColumn is the date a row of table starts on, which the dates
// its status implies never fall before: an invoice's issue date, else the
// first date that isn't due, implied, the end of a range or stamped.
func startColumn(table *DatabaseTable, sense *sampleSense) *DatabaseColumn {
	if sense.issued != nil {
		return sense.issued
	}
	for _, c := range table.Columns {
		if c == nil || len(c.ChoiceList()) > 0 {
			continue
		}
		if kind := NormalizeDatabaseType(c.Type); kind != "date" && kind != "datetime" {
			continue
		}
		if slices.Contains(sense.due, c) || slices.Contains(sense.implied, c) || slices.Contains(sense.stamps, c) || slices.Contains(sense.ahead, c) || slices.Contains(sense.forward, c) {
			continue
		}
		if slices.ContainsFunc(sense.ranges, func(pair [2]*DatabaseColumn) bool { return pair[0] == c }) {
			continue
		}
		if completionDateName(c.Name) {
			continue
		}
		return c
	}
	return nil
}

// settleImpliedAfterStart moves an implied date that falls before its
// row's start date onto it.
func settleImpliedAfterStart(sense *sampleSense, table *DatabaseTable, rows []map[string]any) {
	if sense == nil || len(sense.implied) == 0 {
		return
	}
	start := startColumn(table, sense)
	if start == nil {
		return
	}
	for _, row := range rows {
		text, _ := row[start.Name].(string)
		begin, ok := sampleParseDate(text)
		if !ok {
			continue
		}
		for _, c := range sense.implied {
			text, ok := row[c.Name].(string)
			if !ok {
				continue
			}
			at, ok := sampleParseDate(text)
			if !ok || !linkedDay(at).Before(linkedDay(begin)) {
				continue
			}
			if NormalizeDatabaseType(c.Type) == "datetime" {
				row[c.Name] = sampleStoredDateTime(begin)
			} else {
				row[c.Name] = linkedDay(begin).Format(time.DateOnly)
			}
		}
	}
}

// followingDue is the day row's due column c falls on by its default when
// that follows another of the row's dates ("issued_on + 14d");
// ok is false otherwise.
func followingDue(c *DatabaseColumn, row map[string]any) (time.Time, bool) {
	f, ok := parseFollowDefault(c.Default)
	if !ok {
		return time.Time{}, false
	}
	var text string
	for name, value := range row {
		if strings.EqualFold(name, f.Source) {
			text, _ = value.(string)
		}
	}
	from, ok := sampleParseDate(text)
	if !ok {
		return time.Time{}, false
	}
	return linkedDay(from).AddDate(0, f.Months, f.Days), true
}

const

// loanGapDays is how long a loan is out before it's due in a table with
// no due column: the gap a following default starts with, not a
// week.
loanGapDays = followDefaultDays

// virtualDue is when a loan out on begin is due back in a table with
// no due column (story reads it as if it had one).
func virtualDue(begin time.Time) time.Time {
	return begin.AddDate(0, 0, loanGapDays)
}

var

// sampleDealTitles name the rows of a deals table: the work a deal is for,
// not the company it's with. They are short, as a pipeline's titles are
// read beside the company: a Table of open deals keeps room for its row
// buttons.
sampleDealTitles = []string{"Renewal", "Pilot", "Redesign", "Upgrade", "Audit", "Rollout", "Expansion", "Training", "Migration", "Support plan", "Licences", "Onboarding"}

var

// dealWords name a table of deals.
dealWords = []string{"deal", "opportunity", "opportunitie"}

// dealTitle is row index's title in a table of deals; ok is false in
// any other table.
func (s sampleRow) dealTitle(index int) (string, bool) {
	if len(s.words) == 0 {
		return "", false
	}
	last := sampleSingular(s.words[len(s.words)-1])
	if !slices.Contains(dealWords, last) {
		return "", false
	}
	return sampleIndexed(sampleDealTitles, index), true
}

// settleEnrolledParts keeps a row's references to a person and to a
// part of something the person is linked to together (walkthrough
// 13): a grade names a student and an assignment, an assignment belongs to
// a course, and enrolments link students to courses, so the grade's
// assignment belongs to a course its student is enrolled in, when there is
// one. Rows are of table; a unique reference keeps its row.
func settleEnrolledParts(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any) {
	for _, owner := range table.Columns {
		if owner == nil || !owner.IsReference() {
			continue
		}
		people, ok := schema.ReferencedTable(owner)
		if !ok || people.Key() == table.Key() {
			continue
		}
		for _, part := range table.Columns {
			if part == nil || part == owner || !part.IsReference() || part.Unique {
				continue
			}
			parts, ok := schema.ReferencedTable(part)
			if !ok || parts.Key() == table.Key() || parts.Key() == people.Key() || len(parts.SampleRows) == 0 {
				continue
			}
			for _, of := range parts.Columns {
				if of == nil || !of.IsReference() {
					continue
				}
				whole, ok := schema.ReferencedTable(of)
				if !ok || whole.Key() == people.Key() || whole.Key() == parts.Key() || whole.Key() == table.Key() {
					continue
				}
				if agedReferences(schema, table, whole) {
					continue // the row names the whole itself
				}
				linked := linkedPairs(schema, table, people, whole)
				if linked == nil {
					continue
				}
				settleParts(rows, owner, part, of, parts, linked)
			}
		}
	}
}

// agedReferences reports whether table has a reference to target.
func agedReferences(schema DatabaseSchema, table, target *DatabaseTable) bool {
	for _, c := range table.Columns {
		if c != nil && c.IsReference() {
			if t, ok := schema.ReferencedTable(c); ok && t.Key() == target.Key() {
				return true
			}
		}
	}
	return false
}

// linkedPairs is, by person row id, the ids of the wholes a link table
// (one other than table, referring to both) pairs them with; nil when no
// link table has sample rows.
func linkedPairs(schema DatabaseSchema, table, people, whole *DatabaseTable) map[float64][]float64 {
	for _, link := range schema.Tables {
		if link == nil || link.Key() == table.Key() || link.Key() == people.Key() || link.Key() == whole.Key() || len(link.SampleRows) == 0 {
			continue
		}
		var toPeople, toWhole *DatabaseColumn
		for _, c := range link.Columns {
			if c == nil || !c.IsReference() {
				continue
			}
			target, ok := schema.ReferencedTable(c)
			if !ok {
				continue
			}
			switch {
			case toPeople == nil && target.Key() == people.Key():
				toPeople = c
			case toWhole == nil && target.Key() == whole.Key():
				toWhole = c
			}
		}
		if toPeople == nil || toWhole == nil {
			continue
		}
		pairs := map[float64][]float64{}
		for _, row := range link.SampleRows {
			p, ok1 := sampleNumber(row[toPeople.Name])
			w, ok2 := sampleNumber(row[toWhole.Name])
			if ok1 && ok2 && !slices.Contains(pairs[p], w) {
				pairs[p] = append(pairs[p], w)
			}
		}
		return pairs
	}
	return nil
}

// settleParts moves each row's part onto one of the parts of a whole
// its owner is linked to, when it isn't one already and there is one.
func settleParts(rows []map[string]any, owner, part, of *DatabaseColumn, parts *DatabaseTable, linked map[float64][]float64) {
	used := map[float64]int{}
	for _, row := range rows {
		person, ok := sampleNumber(row[owner.Name])
		if !ok {
			continue
		}
		wholes := linked[person]
		if len(wholes) == 0 {
			continue
		}
		if have, ok := referencedValue(parts, row[part.Name], of.Name); ok && slices.Contains(wholes, have) {
			continue
		}
		var candidates []float64
		for i, other := range parts.SampleRows {
			if value, ok := sampleNumber(other[of.Name]); ok && slices.Contains(wholes, value) {
				candidates = append(candidates, float64(i+1))
			}
		}
		if len(candidates) == 0 {
			continue
		}
		row[part.Name] = candidates[used[person]%len(candidates)]
		used[person]++
	}
}

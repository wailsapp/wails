package datasamples

import (
	"math"
	"slices"
	"strings"
	"time"
)

var (
	noShowWords = []string{"no-show", "no show", "noshow", "did not attend", "missed"}
)

var (
	underWayWords = []string{"seated", "arrived", "checked in", "in progress", "started"}
)

var

// visitDelays are how many minutes after its visit started a row made
// at it (an order at a booking) was made, in a six-row cycle.
visitDelays = []int{10, 25, 15, 40, 5, 30}

// offerChoice is the first of choices one of words names, or "".
func offerChoice(choices, words []string) string {
	for _, choice := range choices {
		if slices.Contains(words, strings.ToLower(strings.TrimSpace(choice))) {
			return choice
		}
	}
	return ""
}

type

// offerStage is how a later step's table (interviews, offers) follows
// the stage of the table it references (applications): the reference,
// that table and its stage column, the step the table is named for (at)
// and the step after it that succeeds (success, -1 for none), and the
// referenced rows' ids by how far they got.
offerStage struct {
	ref     *DatabaseColumn
	target  *DatabaseTable
	stage   *DatabaseColumn
	choices []string
	at      int
	success int
	// reached rows are at the step or after it, atStep at it, past at the
	// step that succeeds it (Hired), closed at a step after it that ends
	// the row another way (Rejected, Withdrawn).
	reached, atStep, past, closed []float64
}

// stageOf is table's stage reference: its first reference to a table
// with a stage column one of whose choices is named for table (an offers
// table's applications at Offer) and some of whose rows reached it.
func stageOf(schema DatabaseSchema, table *DatabaseTable) (offerStage, bool) {
	if table == nil {
		return offerStage{}, false
	}
	words := sampleWords(firstNonEmpty(table.Key(), table.Name))
	if len(words) == 0 {
		return offerStage{}, false
	}
	noun := sampleSingular(words[len(words)-1])
	for _, ref := range table.Columns {
		if ref == nil || !ref.IsReference() {
			continue
		}
		target, ok := schema.ReferencedTable(ref)
		if !ok || target.Key() == table.Key() || len(target.SampleRows) == 0 {
			continue
		}
		stage := obeyStatusColumn(target)
		if stage == nil {
			continue
		}
		choices := stage.ChoiceList()
		at := slices.IndexFunc(choices, func(choice string) bool {
			lower := strings.ToLower(strings.TrimSpace(choice))
			return lower == noun || sampleSingular(lower) == noun || lower == noun+"ed" || lower == noun+"d"
		})
		if at < 0 {
			continue
		}
		s := offerStage{ref: ref, target: target, stage: stage, choices: choices, at: at, success: -1}
		for i := at + 1; i < len(choices); i++ {
			if outcomeRoles(choices[i])&(outcomeCancelled|outcomeNegative) == 0 {
				s.success = i
				break
			}
		}
		for i, r := range target.SampleRows {
			id := float64(i + 1)
			switch step := slices.Index(choices, obeyText(r[stage.Name])); {
			case step == at:
				s.atStep = append(s.atStep, id)
				s.reached = append(s.reached, id)
			case step == s.success:
				s.past = append(s.past, id)
				s.reached = append(s.reached, id)
			case step > at:
				s.reached = append(s.reached, id)
				if outcomeRoles(choices[step])&outcomeCancelled != 0 {
					s.closed = append(s.closed, id)
				}
			}
		}
		if len(s.reached) == 0 {
			continue
		}
		return s, true
	}
	return offerStage{}, false
}

// offerDecisions are a decision row's statuses: the one it starts at
// (Pending), the one that accepts it (Accepted) and the one that turns it
// down (Declined); ok is false for a table whose status accepts nothing.
func offerDecisions(table *DatabaseTable) (status *DatabaseColumn, pending, accepted, declined string, ok bool) {
	status = obeyStatusColumn(table)
	if status == nil {
		return nil, "", "", "", false
	}
	choices := status.ChoiceList()
	pending = roleFirstStep(status, choices)
	for _, choice := range choices {
		switch roles := outcomeRoles(choice); {
		case accepted == "" && roles&outcomePositive != 0:
			accepted = choice
		case declined == "" && choice != pending && roles&outcomeCancelled != 0:
			declined = choice
		}
	}
	return status, pending, accepted, declined, accepted != "" && pending != ""
}

// settleOneEach gives each row of a later step's decision table (an
// offer) a referenced row of its own, none other of existing's or rows'
// is on: an accepted offer a hired application, a pending one an
// application at Offer, a declined one an application that went no
// further (Withdrawn, Rejected) or is still at Offer. A pending offer
// with no application at Offer left is declined on one that went no
// further, if one is free; a row with nowhere to go is left out, so no
// candidate holds four offers. It returns the rows kept, in their order.
func settleOneEach(schema DatabaseSchema, table *DatabaseTable, existing, rows []map[string]any) []map[string]any {
	if table == nil || len(rows) == 0 {
		return rows
	}
	status, pending, accepted, declined, ok := offerDecisions(table)
	if !ok {
		return rows
	}
	s, ok := stageOf(schema, table)
	if !ok {
		return rows
	}
	held := map[float64]bool{}
	for _, row := range existing {
		if id, ok := sampleNumber(row[s.ref.Name]); ok {
			held[id] = true
		}
	}
	slots := func(value string) []float64 {
		switch value {
		case accepted:
			return s.past
		case pending:
			return s.atStep
		}
		return slices.Concat(s.closed, s.atStep)
	}
	place := func(row map[string]any, ids []float64) bool {
		if current, ok := sampleNumber(row[s.ref.Name]); ok && slices.Contains(ids, current) && !held[current] {
			held[current] = true
			return true
		}
		for _, id := range ids {
			if !held[id] {
				row[s.ref.Name], held[id] = id, true
				return true
			}
		}
		return false
	}
	kept := make([]bool, len(rows))
	// Accepted offers first, then pending ones, then the rest, so the
	// pending offers take the applications at Offer before a declined one.
	for _, pass := range []func(string) bool{
		func(v string) bool { return v == accepted },
		func(v string) bool { return v == pending },
		func(v string) bool { return v != accepted && v != pending },
	} {
		for i, row := range rows {
			value := obeyText(row[status.Name])
			if !pass(value) {
				continue
			}
			switch {
			case place(row, slots(value)):
				kept[i] = true
			case value == pending && declined != "" && place(row, s.closed):
				row[status.Name] = ParseSampleInput(status, declined) // nothing at Offer left to wait on
				kept[i] = true
			}
		}
	}
	out := make([]map[string]any, 0, len(rows))
	for i, row := range rows {
		if kept[i] {
			out = append(out, row)
		}
	}
	return out
}

// settleAfterParent dates each row of a later step's table (an
// interview, an offer) on or after the day the row it is of was made (its
// application's applied date), moving its other dates by as many days.
func settleAfterParent(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any) {
	own := ownDate(table)
	if own == nil || len(rows) == 0 {
		return
	}
	s, ok := stageOf(schema, table)
	if !ok {
		return
	}
	theirs := ownDate(s.target)
	if theirs == nil {
		return
	}
	today := sampleToday()
	for _, row := range rows {
		from, ok := obeyRow(s.target, row[s.ref.Name])
		if !ok {
			continue
		}
		made, ok := clubDay(from[theirs.Name])
		if !ok {
			continue
		}
		at, ok := clubDay(row[own.Name])
		if !ok || !linkedDay(at).Before(linkedDay(made)) {
			continue
		}
		shiftDates(table, row, int(linkedDay(made).Sub(linkedDay(at)).Hours()/24+0.5), today)
	}
}

// settleNoShowThisWeek puts a No-show this week: when none of an
// appointment table's rows missed this week (from the week's start, as
// the project's weekStart sets it, to yesterday) and a generated one
// missed in an earlier week, it swaps with the latest generated visit kept
// this week, or with none kept yet moves to yesterday, so "No-shows this
// week" counts one; on the week's first day it stays where it fell.
func settleNoShowThisWeek(schema DatabaseSchema, table *DatabaseTable, existing, rows []map[string]any, options map[string][]string) {
	start := sampleEventStart(table, options)
	status := obeyStatusColumn(table)
	if start == nil || status == nil || len(rows) == 0 {
		return
	}
	choices := status.ChoiceList()
	missed, kept := offerChoice(choices, noShowWords), offerChoice(choices, completionWords)
	if missed == "" || kept == "" {
		return
	}
	weekStart, today := weekStartOf(ruleNow(), schema.weekStart), sampleToday()
	day := func(row map[string]any) (time.Time, bool) {
		return sampleParseDate(obeyText(row[start.Name]))
	}
	thisWeek := func(row map[string]any) bool {
		at, ok := day(row)
		return ok && !at.Before(weekStart) && at.Before(today)
	}
	for _, row := range slices.Concat(existing, rows) {
		if obeyText(row[status.Name]) == missed && thisWeek(row) {
			return
		}
	}
	var away, visit map[string]any
	var latest time.Time
	for _, row := range rows {
		switch value := obeyText(row[status.Name]); {
		case value == missed && away == nil:
			away = row
		case value == kept && thisWeek(row):
			if at, _ := day(row); visit == nil || at.After(latest) {
				visit, latest = row, at
			}
		}
	}
	switch yesterday := today.AddDate(0, 0, -1); {
	case away == nil:
	case visit != nil:
		away[status.Name], visit[status.Name] = visit[status.Name], away[status.Name]
	case !yesterday.Before(weekStart):
		// No visit kept this week yet (a Tuesday's): the No-show moves to
		// yesterday, at its time of day.
		if at, ok := clubDay(away[start.Name]); ok && at.Before(yesterday) {
			shiftDates(table, away, int(math.Round(yesterday.Sub(at).Hours()/24)), today)
		}
	}
}

// visitOf is table's reference to the visits its rows are made at:
// its first reference to an appointment table (a café's bookings, the
// roleAppointment) with a start and a status, and that start column.
func visitOf(schema DatabaseSchema, table *DatabaseTable) (ref *DatabaseColumn, visits *DatabaseTable, start *DatabaseColumn, ok bool) {
	for _, c := range tableReferenceColumns(table) {
		target, found := schema.ReferencedTable(c)
		if !found || target.Key() == table.Key() || len(target.SampleRows) == 0 || obeyStatusColumn(target) == nil {
			continue
		}
		options := sampleColumnOptions(schema, target)
		if !roleAppointment(newSampleRowIn(target, options)) {
			continue
		}
		if at := sampleEventStart(target, options); at != nil {
			return c, target, at, true
		}
	}
	return nil, nil, nil, false
}

// settleVisitRows makes rows made at a visit (a café's orders at
// bookings) follow it: each row with a visit is at one under way or kept,
// none other of existing's or rows' is at, before now; a row at its first
// step (an Open order) at a visit under way (a party Seated), any other
// (Paid) at one kept (Completed) or under way. It takes the visit's
// references it shares (its table) and is made a few minutes after the
// visit started, never after now. A row with no such visit left is a
// walk-in, its visit cleared, unless the reference is required.
func settleVisitRows(schema DatabaseSchema, table *DatabaseTable, existing, rows []map[string]any) {
	if table == nil || len(rows) == 0 || partOf(table) {
		return
	}
	own := ownDate(table)
	if own == nil {
		return
	}
	ref, visits, start, ok := visitOf(schema, table)
	if !ok {
		return
	}
	visitStatus := obeyStatusColumn(visits)
	now := ruleNow()
	var underWay, kept []float64
	for i, r := range visits.SampleRows {
		at, ok := sampleParseDate(obeyText(r[start.Name]))
		if !ok || at.After(now) {
			continue
		}
		switch value := strings.ToLower(strings.TrimSpace(obeyText(r[visitStatus.Name]))); {
		case slices.Contains(underWayWords, value):
			underWay = append(underWay, float64(i+1))
		case slices.Contains(completionWords, value):
			kept = append(kept, float64(i+1))
		}
	}
	status := obeyStatusColumn(table)
	first := ""
	if status != nil {
		first = roleFirstStep(status, status.ChoiceList())
	}
	used := map[float64]bool{}
	for _, row := range existing {
		if id, ok := sampleNumber(row[ref.Name]); ok {
			used[id] = true
		}
	}
	for position, row := range rows {
		if _, ok := sampleNumber(row[ref.Name]); !ok {
			continue // a walk-in already
		}
		want := slices.Concat(kept, underWay)
		if status != nil && obeyText(row[status.Name]) == first {
			want = underWay // an open order is of a party still seated
		}
		id := 0.0
		for _, candidate := range want {
			if !used[candidate] {
				id = candidate
				break
			}
		}
		if id == 0 {
			if !ref.Required {
				delete(row, ref.Name) // a walk-in
			}
			continue
		}
		used[id] = true
		row[ref.Name] = id
		visit := visits.SampleRows[int(id)-1]
		followVisit(schema, table, visits, ref, row, visit)
		began, _ := sampleParseDate(obeyText(visit[start.Name]))
		made := began.Add(time.Duration(visitDelays[(len(existing)+position)%len(visitDelays)]) * time.Minute)
		if made.After(now) {
			made = now.Truncate(time.Minute)
		}
		if NormalizeDatabaseType(own.Type) == "date" {
			row[own.Name] = made.Format(time.DateOnly)
		} else {
			row[own.Name] = StoredDateTime(made)
		}
	}
}

// followVisit gives row the references it shares with its visit: an
// order at a booking is at the booking's table.
func followVisit(schema DatabaseSchema, table, visits *DatabaseTable, ref *DatabaseColumn, row, visit map[string]any) {
	for _, own := range tableReferenceColumns(table) {
		if own == ref {
			continue
		}
		target, ok := schema.ReferencedTable(own)
		if !ok {
			continue
		}
		for _, theirs := range tableReferenceColumns(visits) {
			if t, ok := schema.ReferencedTable(theirs); ok && t.Key() == target.Key() && visit[theirs.Name] != nil {
				row[own.Name] = visit[theirs.Name]
				break
			}
		}
	}
}

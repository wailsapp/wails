package datasamples

import (
	"math"
	"strings"
	"time"
)

const

// netDays is the payment terms of a client whose terms are empty.
netDays = 30

var

// linesPerInvoice is how many rows each invoice has, by turns, when
// there are enough: totals of two, one and three entries.
linesPerInvoice = []int{2, 1, 3, 2, 1}

var

// workedBefore are how many days before its invoice was issued each of
// the invoice's rows was dated, when it fell after: in the week before.
workedBefore = []int{1, 3, 6}

type

// sampleContext is what a table's generated rows read from the rest of the
// project (Project.GenerateSampleRows); nil for a table on its own.
sampleContext struct {
	// clientTerms is the payment terms in days of the client row an
	// invoice row names; ok is false when its client has no terms column.
	clientTerms func(row map[string]any) (int, bool)
}

// newSampleContext reads schema for table's generated rows: an invoice's
// client's terms.
func newSampleContext(schema DatabaseSchema, table *DatabaseTable) *sampleContext {
	if table == nil || sampleTableKind(table) != sampleKindInvoice {
		return nil
	}
	for _, column := range table.Columns {
		if column == nil || !column.IsReference() {
			continue
		}
		target, ok := schema.ReferencedTable(column)
		if !ok || target.Key() == table.Key() || len(target.SampleRows) == 0 {
			continue
		}
		terms := termsColumn(target)
		if terms == nil {
			continue
		}
		reference, rows := column.Name, target.SampleRows
		return &sampleContext{clientTerms: func(row map[string]any) (int, bool) {
			id, ok := sampleNumber(row[reference])
			if !ok || id < 1 || int(id) > len(rows) {
				return 0, false
			}
			if days, ok := sampleNumber(rows[int(id)-1][terms.Name]); ok && days > 0 {
				return int(days), true
			}
			if text, ok := rows[int(id)-1][terms.Name].(string); ok {
				if days, ok := netText(text); ok {
					return days, true
				}
			}
			return netDays, true
		}}
	}
	return nil
}

// termsColumn is table's payment terms column in days (a client's
// payment_terms_days, terms, net_days), or nil.
func termsColumn(table *DatabaseTable) *DatabaseColumn {
	for _, c := range table.Columns {
		if c == nil || len(c.ChoiceList()) > 0 {
			continue
		}
		name := sampleSnake(c.Name)
		if !sampleNameHas(name, sampleTermsWords...) && !(sampleNameHas(name, "payment") && sampleNameHas(name, "days")) {
			continue
		}
		switch NormalizeDatabaseType(c.Type) {
		case "integer", "real", "text":
			return c
		}
	}
	return nil
}

// netText reads terms written as text: "Net 30", "30 days", "14".
func netText(text string) (int, bool) {
	for _, word := range strings.Fields(text) {
		n := 0
		for _, r := range word {
			if r < '0' || r > '9' {
				n = -1
				break
			}
			n = n*10 + int(r-'0')
		}
		if n > 0 {
			return n, true
		}
	}
	return 0, false
}

// termsDays is row index's payment terms: its client's, else the by
// turns.
func (s *sampleSense) termsDays(row map[string]any, index int) int {
	if s.context != nil && s.context.clientTerms != nil {
		if days, ok := s.context.clientTerms(row); ok {
			return days
		}
	}
	return sampleTermsDays[index%len(sampleTermsDays)]
}

// invoicePlan is the invoice (counted from 1) each of total rows names,
// in order, for invoices invoices: one each while there are no more rows
// than invoices, then one to three each (linesPerInvoice), an
// invoice's rows together; 0 for a row past three each, which keeps the
// invoice it was given.
func invoicePlan(invoices, total int) []int {
	plan := make([]int, total)
	if invoices <= 0 {
		return plan
	}
	if total <= invoices {
		for i := range plan {
			plan[i] = i + 1
		}
		return plan
	}
	counts := make([]int, invoices)
	for i := range counts {
		counts[i] = 1
	}
	extra := min(total, 3*invoices) - invoices
	// Those wanting two get a second, those wanting three a third, then
	// any with fewer than three another, until the rows run out.
	for round := 2; extra > 0; round++ {
		for i := range counts {
			if extra == 0 {
				break
			}
			want := linesPerInvoice[i%len(linesPerInvoice)]
			if round > 3 {
				want = 3
			}
			if counts[i] < min(want, round) {
				counts[i]++
				extra--
			}
		}
	}
	at := 0
	for i, n := range counts {
		for range n {
			plan[at] = i + 1
			at++
		}
	}
	return plan
}

// issueColumn is the date an invoice table's rows were issued on
// (issued_on, invoice_date, created), or nil: not a due date, a completion
// date or a stamp.
func issueColumn(table *DatabaseTable) *DatabaseColumn {
	var best *DatabaseColumn
	rank := len(sampleIssueWords)
	for _, c := range table.Columns {
		if !setDate(c) {
			continue
		}
		name := sampleSnake(c.Name)
		if sampleNameHas(name, sampleDueWords...) || completionDateName(c.Name) || sampleNameHas(name, sampleImpliedDateWords...) {
			continue
		}
		for i, word := range sampleIssueWords[:rank] {
			if sampleNameHas(name, word) {
				best, rank = c, i
				break
			}
		}
	}
	return best
}

// workColumn is the date a row of an invoice's table was worked or
// dated on (worked_on, date, logged_at), or nil: its first date a person
// sets that isn't due or a completion.
func workColumn(table *DatabaseTable) *DatabaseColumn {
	for _, c := range table.Columns {
		if !setDate(c) || len(c.ChoiceList()) > 0 {
			continue
		}
		name := sampleSnake(c.Name)
		if sampleNameHas(name, sampleDueWords...) || completionDateName(c.Name) || sampleBehindColumn(c) {
			continue
		}
		return c
	}
	return nil
}

// setDate reports whether c is a date or datetime a person sets: not
// stamped when the row is saved.
func setDate(c *DatabaseColumn) bool {
	if c == nil {
		return false
	}
	if kind := NormalizeDatabaseType(c.Type); kind != "date" && kind != "datetime" {
		return false
	}
	return !strings.EqualFold(strings.TrimSpace(c.Default), ColumnDefaultNow) && strings.TrimSpace(c.OnUpdate) == ""
}

// settleWorkDates moves rows' dates (rows[i] being row start+i of
// table) that fall after the invoice they name was issued to the week
// before it, so no entry was worked after its invoice went out.
func settleWorkDates(table *DatabaseTable, reference *DatabaseColumn, invoices *DatabaseTable, rows []map[string]any) {
	work, issued := workColumn(table), issueColumn(invoices)
	if work == nil || issued == nil {
		return
	}
	seen := map[float64]int{}
	for _, row := range rows {
		id, ok := sampleNumber(row[reference.Name])
		invoice, named := sampleRowIndex(id, len(invoices.SampleRows))
		if !ok || !named {
			continue
		}
		text, _ := invoices.SampleRows[invoice][issued.Name].(string)
		on, ok := sampleParseDate(text)
		if !ok {
			continue
		}
		k := seen[id]
		seen[id]++
		mine, _ := row[work.Name].(string)
		at, ok := sampleParseDate(mine)
		if ok && !linkedDay(at).After(linkedDay(on)) {
			continue
		}
		day := linkedDay(on).AddDate(0, 0, -workedBefore[k%len(workedBefore)])
		if NormalizeDatabaseType(work.Type) == "datetime" {
			clock := 9 * time.Hour
			if ok {
				clock = at.Sub(linkedDay(at))
			}
			row[work.Name] = StoredDateTime(day.Add(clock))
		} else {
			row[work.Name] = day.Format(time.DateOnly)
		}
	}
}

var

// invoiceHours are the hours of each row's work, by turns: the first five as
// n × 1.5 gave them, then less than a day each.
invoiceHours = []float64{1.5, 3, 4.5, 6, 7.5, 2, 3.5, 1, 5, 2.5}

// hoursValue is row index's value for a column of hours worked (hours,
// hrs, hours_worked); ok is false for another column, or one counting
// hours of something else (opening hours, an estimate in hours is kept).
func hoursValue(name string, integer bool, index int) (float64, bool) {
	if !sampleNameHas(name, fractionalWords...) || sampleNameHas(name, "estimate", "estimated", "budget", "budgeted", "opening", "limit", "max", "min", "total") {
		return 0, false
	}
	value := invoiceHours[index%len(invoiceHours)]
	if integer {
		value = math.Max(1, math.Round(value))
	}
	return value, true
}

// settleBelongsTo keeps a row's references to a thing and to one of
// its parts together (walkthrough 13): a deal names a company and
// a contact, and a contact works at a company, so the deal's contact is
// one of its company's contacts, when the company has any. Rows (rows[i]
// following existing) are of table; a unique reference keeps its row.
func settleBelongsTo(schema DatabaseSchema, table *DatabaseTable, rows []map[string]any) {
	for _, owner := range table.Columns {
		if owner == nil || !owner.IsReference() {
			continue
		}
		parent, ok := schema.ReferencedTable(owner)
		if !ok || parent.Key() == table.Key() {
			continue
		}
		for _, part := range table.Columns {
			if part == nil || part == owner || !part.IsReference() || part.Unique {
				continue
			}
			parts, ok := schema.ReferencedTable(part)
			if !ok || parts.Key() == table.Key() || parts.Key() == parent.Key() || len(parts.SampleRows) == 0 {
				continue
			}
			var link *DatabaseColumn
			for _, c := range parts.Columns {
				if c != nil && c.IsReference() {
					if target, ok := schema.ReferencedTable(c); ok && target.Key() == parent.Key() {
						link = c
						break
					}
				}
			}
			if link == nil {
				continue
			}
			used := map[float64]int{}
			for _, row := range rows {
				want, ok := sampleNumber(row[owner.Name])
				if !ok {
					continue
				}
				if have, ok := referencedValue(parts, row[part.Name], link.Name); ok && have == want {
					continue
				}
				var candidates []float64
				for i, other := range parts.SampleRows {
					if value, ok := sampleNumber(other[link.Name]); ok && value == want {
						candidates = append(candidates, float64(i+1))
					}
				}
				if len(candidates) == 0 {
					continue
				}
				row[part.Name] = candidates[used[want]%len(candidates)]
				used[want]++
			}
		}
	}
}

package datasamples

import (
	"slices"
	"strings"
)

var

// stepWords are completion words (form_completion_dates.go) that mark
// a step, not the end: an invoice sent or a parcel shipped is still open.
stepWords = outcomeStepWords()

var

// outWords are end dates that bring something back: their open rows
// are "out".
outWords = []string{"returned", "collected"}

// endColumn is table's end date: an optional, defaultless completion
// date (completionDateName: returned_on, completed_at) beside
// another date a person sets (out_on, due_on), whose row is open until it
// is set; nil when there is none. A step's date (sent_on) isn't one.
func endColumn(table *DatabaseTable) *DatabaseColumn {
	if table == nil {
		return nil
	}
	for _, c := range table.Columns {
		if c == nil || c.Required || strings.TrimSpace(c.Default) != "" || !completionDateName(c.Name) {
			continue
		}
		if kind := NormalizeDatabaseType(c.Type); kind != "date" && kind != "datetime" {
			continue
		}
		first, _, _ := strings.Cut(strings.ToLower(identifierFrom(c.Name)), "_")
		if !slices.Contains(stepWords, first) && (hasOtherSetDate(table, c.Name) || hasComputedDate(table)) { // a computed due_back counts (computed_due_date.go)
			return c
		}
	}
	return nil
}

package datasamples

import "strings"

const

// outcomeUndoes can only come after a row's receipt and undoes it: Refunded,
// Returned. A Received before it is a step (stepIn).
outcomeUndoes outcomeRole = 1 << 9

// stepIn reports whether choice, a word that can also start a row
// (Received, mayStart), is one of column's steps rather than its end:
// the column's first choice, or followed by a choice that undoes it.
func stepIn(column *DatabaseColumn, choice string) bool {
	if column == nil || outcomeRoles(choice)&mayStart == 0 {
		return false
	}
	if outcomeStartsAt(column, choice) {
		return true
	}
	choice = strings.TrimSpace(choice)
	after := false
	for _, c := range column.Choices {
		c = strings.TrimSpace(c)
		if after && outcomeRoles(c)&outcomeUndoes != 0 {
			return true
		}
		if strings.EqualFold(c, choice) {
			after = true
		}
	}
	return false
}

// doneIn reports whether choice is a sample's done status
// (sampleDoneLike) where it sits in column: not a step there.
func doneIn(column *DatabaseColumn, choice string) bool {
	return sampleDoneLike(choice) && !stepIn(column, choice)
}

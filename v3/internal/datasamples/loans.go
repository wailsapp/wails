package datasamples

import (
	"slices"
	"strings"
	"time"
)

// returnEnd reports whether end is a date something comes back on
// (returned_on, collected_at: outWords).
func returnEnd(end *DatabaseColumn) bool {
	if end == nil {
		return false
	}
	first, _, _ := strings.Cut(strings.ToLower(identifierFrom(end.Name)), "_")
	return slices.Contains(outWords, first)
}

// openWithoutDue reports whether row index, out on begin and due back
// by due (virtualDue), is still out in a table with no due column: the
// second newest is, while it is within its gap.
func openWithoutDue(index int, begin, due, today time.Time) bool {
	return index == 1 && !begin.After(today) && !due.Before(today)
}

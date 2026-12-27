package datasamples

import (
	"strings"
	"time"
)

// dateDatabaseType reports whether a column type holds dates.
func dateDatabaseType(columnType string) bool {
	switch NormalizeDatabaseType(columnType) {
	case "date", "datetime":
		return true
	}
	return false
}

// parseDatabaseTime reads a date or datetime cell in any form a form, a
// sample row or an agent stores: RFC 3339, "YYYY-MM-DD HH:MM[:SS]" (or with a
// T), or a date alone.
func parseDatabaseTime(cell string) (time.Time, bool) {
	text := strings.TrimSpace(cell)
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02"} {
		if when, err := time.Parse(layout, text); err == nil {
			return when, true
		}
	}
	return time.Time{}, false
}

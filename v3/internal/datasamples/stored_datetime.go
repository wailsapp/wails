package datasamples

import (
	"time"
)

const

// StoredDateTimeLayout is how a datetime column stores its value:
// "2026-12-25 09:45:00", in local time.
StoredDateTimeLayout = nowDateTimeLayout

var

// storedDateTimeInputs are the datetime spellings a writer accepts besides
// RFC 3339, each normalised to StoredDateTimeLayout.
storedDateTimeInputs = []string{StoredDateTimeLayout, "2006-01-02 15:04", "2006-01-02T15:04:05", "2006-01-02T15:04"}

// StoredDateTime is at as a datetime column stores it.
func StoredDateTime(at time.Time) string {
	return at.Format(StoredDateTimeLayout)
}

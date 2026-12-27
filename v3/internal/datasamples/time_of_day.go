package datasamples

import "strings"

const

// ColumnTypeTime is the time-of-day column type.
ColumnTypeTime = "time"

// formTimeValue is what a time column stores for text: "09:30" for 9:30,
// 09:30:00 or 9:30 AM; ok is false for text that isn't a time.
// NormalizeStoredTime is text as a time column stores it, HH:MM, which
// sorts as times do: 9:30 PM is 21:30. It is false when text is no time.
func NormalizeStoredTime(text string) (string, bool) {
	stored, ok := formTimeValue(text)
	return stored, ok && stored != ""
}

func formTimeValue(text string) (string, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", true
	}
	if clock, ok := formClock(text); ok { // form_clock.go
		return clock, true
	}
	return "", false
}

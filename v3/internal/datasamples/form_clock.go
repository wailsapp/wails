package datasamples

import (
	"strings"
	"time"
)

// formClock reads a time field's text as "15:04": 9:30, 09:30, 21:30:15,
// 9, 9:30 PM and 9 PM, as a form's time field accepts them.
func formClock(text string) (string, bool) {
	text = strings.ToUpper(strings.Join(strings.Fields(text), " "))
	if text == "" {
		return "", false
	}
	for _, layout := range []string{"15:04", "15:04:05", "15", "3:04 PM", "3:04:05 PM", "3 PM", "3:04PM", "3PM"} {
		if when, err := time.Parse(layout, text); err == nil {
			return when.Format("15:04"), true
		}
	}
	if alt, ok := clockAlternative(text); ok { // 0930, 9.30 PM (clock_alternatives.go)
		return formClock(alt)
	}
	return "", false
}

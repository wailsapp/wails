package dataobject

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// A field of type timeOfDay holds a time on no particular day, such as an opening
// hour, as the text HH:MM on a 24-hour clock: 09:30, 17:00. It is always written that
// way, so 9:30 never sorts after 17:00, and it is read however people type it: 0930,
// 9.30, 9:30pm, 9.30 PM, 21:30, 9 am.

// TimeOfDayLayout is how a time of day is written.
const TimeOfDayLayout = "15:04"

// ParseTimeOfDay reads a time of day as someone types it, and writes it as HH:MM. ok is
// false for text that is not one, such as 25:00 or soon.
func ParseTimeOfDay(text string) (string, bool) {
	text = strings.ToLower(strings.TrimSpace(text))
	text = strings.ReplaceAll(text, " ", "")
	text = strings.ReplaceAll(text, ".", ":")
	meridiem := ""
	for _, suffix := range []string{"am", "pm", "a", "p"} {
		if strings.HasSuffix(text, suffix) {
			meridiem, text = suffix[:1], strings.TrimSuffix(text, suffix)
			break
		}
	}
	hours, minutes := text, "00"
	switch {
	case strings.Contains(text, ":"):
		// A time with seconds, as 09:30:00 or 09:30:00.000, keeps its hour and minute
		// once its seconds are seconds.
		parts := strings.Split(text, ":")
		hours, minutes = parts[0], parts[1]
		if len(minutes) != 2 || len(parts) > 2 && !secondsAndFraction(parts[2:]) {
			return "", false
		}
	case len(text) == 3 || len(text) == 4:
		hours, minutes = text[:len(text)-2], text[len(text)-2:]
	}
	if hours == "" || len(hours) > 2 {
		return "", false
	}
	hour, err := strconv.Atoi(hours)
	minute, err2 := strconv.Atoi(minutes)
	if err != nil || err2 != nil || hour < 0 || minute < 0 || minute > 59 {
		return "", false
	}
	switch meridiem {
	case "a", "p":
		if hour < 1 || hour > 12 {
			return "", false
		}
		if hour == 12 {
			hour = 0
		}
		if meridiem == "p" {
			hour += 12
		}
	default:
		if hour > 24 || hour == 24 && minute > 0 {
			return "", false
		}
		if hour == 24 {
			hour = 0
		}
	}
	return fmt.Sprintf("%02d:%02d", hour, minute), true
}

// secondsAndFraction reports whether parts are a time's seconds, 00 to 59, and an
// optional fraction of digits, which ParseTimeOfDay has split at the point.
func secondsAndFraction(parts []string) bool {
	digits := func(text string) bool {
		return text != "" && strings.Trim(text, "0123456789") == ""
	}
	if len(parts) > 2 || len(parts[0]) != 2 || !digits(parts[0]) || parts[0] > "59" {
		return false
	}
	return len(parts) == 1 || digits(parts[1])
}

// TimeOfDayAt is the time of day of a moment, to the minute.
func TimeOfDayAt(moment time.Time) string { return moment.Format(TimeOfDayLayout) }

package datasamples

import "strings"

// clockAlternative is text, a time formClock couldn't read, written in
// a way it can: "0930" as "09:30", "9.30 PM" as "9:30 PM", "9:30P.M." as
// "9:30PM". ok is false when nothing changes, so formClock tries once.
func clockAlternative(text string) (string, bool) {
	upper := strings.ToUpper(strings.Join(strings.Fields(text), " "))
	alt := strings.NewReplacer("A.M.", "AM", "P.M.", "PM", "A.M", "AM", "P.M", "PM").Replace(upper)
	digits, suffix := alt, ""
	for _, meridiem := range []string{"AM", "PM"} {
		if strings.HasSuffix(digits, meridiem) {
			digits, suffix = strings.TrimSpace(strings.TrimSuffix(digits, meridiem)), " "+meridiem
			break
		}
	}
	// 9.30 and 9h30 write the minutes after a point or an h.
	if i := strings.IndexAny(digits, ".H"); i > 0 && i < len(digits)-1 && clockDigits(digits[:i]) && clockDigits(digits[i+1:]) {
		digits = digits[:i] + ":" + digits[i+1:]
	}
	// 0930 and 930 are four or three digits with no separator.
	if clockDigits(digits) && (len(digits) == 3 || len(digits) == 4) {
		digits = digits[:len(digits)-2] + ":" + digits[len(digits)-2:]
	}
	alt = strings.Join(strings.Fields(digits+suffix), " ")
	return alt, alt != upper
}

// clockDigits reports whether text is one or more ASCII digits.
func clockDigits(text string) bool {
	if text == "" {
		return false
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// sampleTimeCellText is a time column's sample value as its cell holds it:
// HH:MM when it reads as a time; ok is false for any other column or value.
func sampleTimeCellText(columnType string, value any) (string, bool) {
	text, isText := value.(string)
	if columnType != ColumnTypeTime || !isText {
		return "", false
	}
	return NormalizeStoredTime(text)
}

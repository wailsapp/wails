package datasamples

import (
	"strconv"
	"strings"
)

// fitSampleText cuts text to column's maxLength. In a unique column a cut can
// make two values equal ("Chapter one" and "Chapter two" both cut to
// "Chapter"), so when the cut text is taken it gets a suffix, " 2", " 3", …,
// fitted inside the length by cutting more of the text. taken
// reports whether another row already holds a value.
func fitSampleText(column *DatabaseColumn, text string, taken func(string) bool) string {
	limit := 0
	if column != nil && column.MaxLength != nil && *column.MaxLength > 0 {
		limit = *column.MaxLength
	}
	cut := func(value string, length int) string {
		runes := []rune(value)
		if length >= 0 && len(runes) > length {
			runes = runes[:length]
		}
		return strings.TrimSpace(string(runes))
	}
	fitted := text
	if limit > 0 {
		fitted = cut(text, limit)
	}
	if column == nil || !column.Unique || taken == nil || !taken(fitted) {
		return fitted
	}
	for n := 2; n < 10000; n++ {
		suffix := strconv.Itoa(n)
		room := -1
		if limit > 0 {
			room = limit - len(suffix) - 1
			if room < 0 {
				room = limit - len(suffix) // no room for the space either
			}
			if room < 0 {
				break
			}
		}
		head := cut(text, room)
		candidate := suffix
		if head != "" {
			candidate = head + " " + suffix
			if limit > 0 && len([]rune(candidate)) > limit {
				candidate = head + suffix
			}
		}
		if !taken(candidate) {
			return candidate
		}
	}
	return fitted
}

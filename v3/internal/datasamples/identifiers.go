package datasamples

import (
	"strings"
	"unicode"
)

// identifierFrom turns a label into a lower-case identifier: letters and
// digits, with every other run of characters as one underscore. An
// identifier can't start with a digit, so one gets a "c_" prefix.
func identifierFrom(label string) string {
	out := lowerSnake(label)
	if out != "" && unicode.IsDigit(rune(out[0])) {
		out = "c_" + out
	}
	return out
}

// lowerSnake is a label's ASCII letters and digits in lower case, with every
// other run of characters as one underscore.
func lowerSnake(label string) string {
	var b strings.Builder
	underscore := false
	for _, r := range strings.ToLower(strings.TrimSpace(label)) {
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			if underscore && b.Len() > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r)
			underscore = false
			continue
		}
		underscore = true
	}
	return b.String()
}

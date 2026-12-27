package datasamples

import (
	"strconv"
	"strings"
	"unicode"
)

// HumanizeColumnName turns a column identifier into a label: underscores,
// dashes and camelCase boundaries become spaces and only the first letter is
// upper case, so "due_at" and "dueAt" both read "Due at". Acronyms keep their
// case ("userID" reads "User ID").
func HumanizeColumnName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	runes := []rune(name)
	var words []string
	var word []rune
	flush := func() {
		if len(word) > 0 {
			words = append(words, string(word))
			word = word[:0]
		}
	}
	for i, r := range runes {
		switch {
		case r == '_' || r == '-' || r == ' ' || r == '.':
			flush()
			continue
		case unicode.IsUpper(r) && len(word) > 0:
			previous := runes[i-1]
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(previous) || unicode.IsDigit(previous) || (unicode.IsUpper(previous) && nextLower) {
				flush()
			}
		}
		word = append(word, r)
	}
	flush()
	for i, w := range words {
		allUpper := len(w) > 1 && strings.ToUpper(w) == w
		switch {
		case allUpper && !strings.EqualFold(w, "id"):
			// An acronym such as URL or API keeps its case.
		case strings.EqualFold(w, "id"):
			words[i] = "ID"
		case acronymWord(w):
			words[i], _ = labelSampleAcronym(w) // sku reads SKU (labels.go)
		case i == 0:
			r := []rune(strings.ToLower(w))
			r[0] = unicode.ToUpper(r[0])
			words[i] = string(r)
		default:
			words[i] = strings.ToLower(w)
		}
	}
	return strings.Join(words, " ")
}

// formNumber writes a number the way a person types it: 5, 2.5.
func formNumber(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }

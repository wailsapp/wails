package datasamples

import "strings"

// moneyWordsOf is name as moneyColumnNames are matched: lower case, words
// joined by underscores ("Unit price" is unit_price).
func moneyWordsOf(name string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return r == ' ' || r == '_' || r == '-' || r == '.' || r == '(' || r == ')'
	}), "_")
}

// readsAsMoney reports whether a number column called name reads as money:
// a money word, or value or total when countsUnlikely (a real column).
func readsAsMoney(name string, countsUnlikely bool) bool {
	words := moneyWordsOf(name)
	return sampleNameHas(words, moneyColumnNames...) || countsUnlikely && sampleNameHas(words, "value", "total")
}

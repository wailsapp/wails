package datasamples

import "strings"

// presetRowNoun is one row of table in words: leave_requests is "leave
// request".
func presetRowNoun(table *DatabaseTable) string {
	words := labelLower(HumanizeColumnName(table.Key()))
	switch {
	case strings.HasSuffix(words, "ies"):
		return strings.TrimSuffix(words, "ies") + "y"
	case strings.HasSuffix(words, "sses"), strings.HasSuffix(words, "xes"), strings.HasSuffix(words, "ches"), strings.HasSuffix(words, "shes"):
		return strings.TrimSuffix(words, "es")
	case strings.HasSuffix(words, "s") && !strings.HasSuffix(words, "ss"):
		return strings.TrimSuffix(words, "s")
	}
	return words
}

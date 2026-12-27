package datasamples

import (
	"slices"
	"strings"
)

// nameHasWord reports whether name (snake_case) has word as one of its
// parts, or is word.
func nameHasWord(name, word string) bool {
	name = strings.ToLower(name)
	if name == word {
		return true
	}
	return slices.Contains(strings.Split(name, "_"), word) || strings.Contains("_"+name+"_", "_"+word+"_")
}

func nameHasAny(name string, words []string) bool {
	return slices.ContainsFunc(words, func(word string) bool { return nameHasWord(name, word) })
}

package datasamples

// labelSampleAcronym is word in capitals when it is a common acronym: the
// shared list is labelAcronyms (label_acronyms.go).
func labelSampleAcronym(word string) (string, bool) {
	return labelAcronym(word)
}

// acronymWord reports whether word is a common acronym.
func acronymWord(word string) bool {
	_, ok := labelSampleAcronym(word)
	return ok
}

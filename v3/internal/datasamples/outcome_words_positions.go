package datasamples

// finalIn reports whether value ends a row where it sits among
// choices: a final status (agedFinal) that isn't a step there
// (stepIn: the first choice, or followed by a choice that undoes it).
func finalIn(choices []string, value string) bool {
	return agedFinal(value) && !stepIn(&DatabaseColumn{Choices: choices}, value)
}

// positiveIn reports whether value ends a row the way it was meant to
// go where it sits among choices (agedPositive, finalIn).
func positiveIn(choices []string, value string) bool {
	return agedPositive(value) && !stepIn(&DatabaseColumn{Choices: choices}, value)
}

// outcomeRests reports whether value, one of choices, is where an old row
// rests when choices have no positive outcome: a step only because a later
// choice undoes it (Received before Returned), not a column's first.
func outcomeRests(choices []string, value string) bool {
	column := &DatabaseColumn{Choices: choices}
	return stepIn(column, value) && !outcomeStartsAt(column, value)
}

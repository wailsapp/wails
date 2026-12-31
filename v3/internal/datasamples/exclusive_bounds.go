package datasamples

import "math"

// exclusiveProblem says why number isn't beyond the column's exclusive
// bounds; "", "" when it is.
func (c *DatabaseColumn) exclusiveProblem(number float64) (problem, rule string) {
	if c.ExclusiveMin != nil && number <= *c.ExclusiveMin {
		return "must be more than " + formNumber(*c.ExclusiveMin), ConstraintExclusiveMin
	}
	if c.ExclusiveMax != nil && number >= *c.ExclusiveMax {
		return "must be less than " + formNumber(*c.ExclusiveMax), ConstraintExclusiveMax
	}
	return "", ""
}

// fitBeyondBounds moves number past an exclusive bound it reaches, by the
// column's step (or 1), so a generated sample row is one the column
// accepts.
func (c *DatabaseColumn) fitBeyondBounds(number float64) float64 {
	nudge := 1.0
	if c.Step != nil && *c.Step > 0 {
		nudge = *c.Step
	}
	integer := NormalizeDatabaseType(c.Type) == "integer"
	if c.ExclusiveMin != nil && number <= *c.ExclusiveMin {
		number = *c.ExclusiveMin + nudge
		if integer {
			number = math.Floor(*c.ExclusiveMin) + 1
		}
	}
	if c.ExclusiveMax != nil && number >= *c.ExclusiveMax {
		number = *c.ExclusiveMax - nudge
		if integer {
			number = math.Ceil(*c.ExclusiveMax) - 1
		}
	}
	return number
}

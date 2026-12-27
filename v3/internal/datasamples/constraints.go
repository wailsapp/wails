package datasamples

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Constraint rules, as ColumnConstraintError.Rule names them.
const (
	ConstraintRequired  = "required"
	ConstraintUnique    = "unique"
	ConstraintMin       = "min"
	ConstraintMax       = "max"
	ConstraintStep      = "step"
	ConstraintMaxLength = "maxLength"
	// ConstraintExclusiveMin and ConstraintExclusiveMax are bounds a value
	// must be beyond (exclusive_bounds.go).
	ConstraintExclusiveMin = "exclusiveMin"
	ConstraintExclusiveMax = "exclusiveMax"
)

// numberRange is the min and max a column enforces: neither when min is
// above max, which ValidateConstraints reports instead.
func (c *DatabaseColumn) numberRange() (low, high *float64) {
	if c.Min != nil && c.Max != nil && *c.Min > *c.Max {
		return nil, nil
	}
	return c.Min, c.Max
}

// ConstraintProblem explains why value breaks the column's min, max, step or
// maxLength, as the words after its label ("must be 5 or less"), and names
// the rule; it returns "", "" when value fits. Numbers may be given as text,
// as a rule's ${node.<id>.value} gives them. Empty values, values of another
// type (the type checks report those) and constraints the column's type
// doesn't use are not judged; nor are required and unique, which need the
// row or the table.
func (c *DatabaseColumn) ConstraintProblem(value any) (problem, rule string) {
	if c == nil || value == nil {
		return "", ""
	}
	switch NormalizeDatabaseType(c.Type) {
	case "integer", "real":
		number, ok := constraintNumber(value)
		if !ok || c.admitsNoWholeNumber() { // whole_numbers.go
			return "", ""
		}
		low, high := c.numberRange()
		if low != nil && number < *low {
			return "must be " + formNumber(*low) + " or more", ConstraintMin
		}
		if high != nil && number > *high {
			return "must be " + formNumber(*high) + " or less", ConstraintMax
		}
		if problem, rule := c.exclusiveProblem(number); problem != "" {
			return problem, rule
		}
		if c.Step != nil && *c.Step > 0 {
			base := 0.0
			if low != nil {
				base = *low
			}
			if !onStep(number, base, *c.Step) {
				if base == 0 {
					return "must be a multiple of " + formNumber(*c.Step), ConstraintStep
				}
				return "must go up in steps of " + formNumber(*c.Step) + " from " + formNumber(base), ConstraintStep
			}
		}
	case "text":
		if problem := c.choicesProblem(value); problem != "" { // choices.go
			return problem, ConstraintChoices
		}
		if c.MaxLength == nil || *c.MaxLength < 1 {
			return "", ""
		}
		text, ok := value.(string)
		if ok && utf8.RuneCountInString(text) > *c.MaxLength {
			return "must be at most " + plural(*c.MaxLength, "character"), ConstraintMaxLength
		}
	}
	return "", ""
}

// constraintNumber reads a number given as any JSON or Go number, or as text.
func constraintNumber(value any) (float64, bool) {
	if text, ok := value.(string); ok {
		number, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			return 0, false
		}
		return number, true
	}
	switch v := value.(type) {
	case int32:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint64:
		return float64(v), true
	}
	number, ok := sampleNumber(value)
	if !ok || math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, false
	}
	return number, true
}

// onStep reports whether number is base plus a whole number of steps,
// allowing for floating-point error: 0.1 + 0.2 is on a step of 0.1.
func onStep(number, base, step float64) bool {
	steps := (number - base) / step
	return math.Abs(steps-math.Round(steps)) <= 1e-9*math.Max(1, math.Abs(steps))
}

// fitToConstraints returns the nearest number the column accepts: inside its
// range and on its step.
func (c *DatabaseColumn) fitToConstraints(number float64) float64 {
	low, high := c.numberRange()
	if c.Step != nil && *c.Step > 0 {
		base := 0.0
		if low != nil {
			base = *low
		}
		number = base + math.Round((number-base) / *c.Step)**c.Step
		// Rounded to the step's decimals, so 0.1 steps give 0.3, not
		// 0.30000000000000004.
		scale := math.Pow(10, float64(stepDecimals(*c.Step)))
		number = math.Round(number*scale) / scale
		if high != nil && number > *high {
			number -= *c.Step
		}
	}
	if low != nil && number < *low {
		number = *low
	}
	if high != nil && number > *high {
		number = *high
	}
	if NormalizeDatabaseType(c.Type) == "integer" {
		number = math.Round(number)
	}
	return c.fitBeyondBounds(number)
}

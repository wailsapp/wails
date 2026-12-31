package datasamples

import (
	"fmt"
	"slices"
	"strings"
)

const

// ConstraintChoices names the choices rule in ColumnConstraintError.
ConstraintChoices = "choices"

// ChoiceList is the column's choices as they are enforced: trimmed, without
// blanks or repeats (compared without regard to case), in order. Nil for a
// column that isn't text, or has none.
func (c *DatabaseColumn) ChoiceList() []string {
	if c == nil || len(c.Choices) == 0 || NormalizeDatabaseType(c.Type) != "text" {
		return nil
	}
	var list []string
	for _, choice := range c.Choices {
		choice = strings.TrimSpace(choice)
		if choice == "" || slices.ContainsFunc(list, func(have string) bool { return strings.EqualFold(have, choice) }) {
			continue
		}
		list = append(list, choice)
	}
	return list
}

// choicesWords lists the choices as a sentence does: "To do, Doing or Done".
func choicesWords(choices []string) string {
	quoted := make([]string, len(choices))
	copy(quoted, choices)
	if len(quoted) < 2 {
		return strings.Join(quoted, "")
	}
	return strings.Join(quoted[:len(quoted)-1], ", ") + " or " + quoted[len(quoted)-1]
}

// choicesProblem is the words after the column's label for a value that
// isn't one of its choices: `must be one of To do, Doing or Done; did you
// mean "Done"?`. "" when value is one of them, isn't text, or is empty
// (required judges empty values).
func (c *DatabaseColumn) choicesProblem(value any) string {
	choices := c.ChoiceList()
	text, ok := value.(string)
	if len(choices) == 0 || !ok || strings.TrimSpace(text) == "" || slices.Contains(choices, text) {
		return ""
	}
	problem := "must be one of " + choicesWords(choices)
	if near := NearestChoice(text, choices); near != "" {
		problem += fmt.Sprintf("; did you mean %q?", near)
	}
	return problem
}

// NearestChoice is the choice a value most likely meant: the same words in
// another case or with other spaces, or one a typo or two away. "" when
// none is near.
func NearestChoice(value string, choices []string) string {
	trimmed := strings.TrimSpace(value)
	for _, choice := range choices {
		if strings.EqualFold(choice, trimmed) || strings.EqualFold(strings.Join(strings.Fields(choice), ""), strings.Join(strings.Fields(trimmed), "")) {
			return choice
		}
	}
	return nearestName(trimmed, choices) // reference_columns.go
}

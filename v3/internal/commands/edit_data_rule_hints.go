package commands

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A rule an agent writes whose condition compares with nothing never runs: the
// application skips the rule until the comparison has a value, as the Rules tab says
// of a condition a person is still writing. An agent is told so, and what it most
// likely meant, before anything is written: "is not empty" is truthy.

// comparisons are the tests that compare left with right.
var comparisons = []string{"equals", "notEquals", "contains"}

// emptyComparison refuses a rule with a condition that tests nothing, saying which
// condition to write instead.
func emptyComparison(rule dataobject.Rule) error {
	for index, raw := range rule.Conditions {
		var condition struct {
			Type  string `json:"type"`
			Left  any    `json:"left"`
			Right any    `json:"right"`
		}
		if json.Unmarshal(raw, &condition) != nil {
			continue // the check that runs the rule says what is wrong with it
		}
		left, right := conditionSide(condition.Left), conditionSide(condition.Right)
		at := fmt.Sprintf("condition %d", index+1)
		if left == "" && condition.Type != "" {
			return fmt.Errorf(`%s has no left, the value it tests, so the rule never runs: give one such as {"type": %q, "left": "${event.status}"}`, at, condition.Type)
		}
		if right != "" || !slices.Contains(comparisons, condition.Type) {
			continue
		}
		said := fmt.Sprintf("%s: %s with nothing to compare with never runs, as the application skips the rule until right has a value", at, condition.Type)
		quoted, _ := json.Marshal(left)
		truthy := fmt.Sprintf(`{"type": "truthy", "left": %s}`, quoted)
		switch condition.Type {
		case "notEquals":
			return fmt.Errorf("%s. To run only when %s is not empty, use %s", said, left, truthy)
		case "equals":
			return fmt.Errorf("%s. A condition cannot test that a value is empty; %s tests that it has one", said, truthy)
		}
		return fmt.Errorf("%s: give the text it must contain", said)
	}
	return nil
}

// conditionSide is a side of a condition as text, as the application reads it.
func conditionSide(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(typed)
	}
	return fmt.Sprint(value)
}

package datalogic

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// setValueProblem is why a set's value, given as it is with no ${...} in it, cannot
// be what its field holds: text for a number, or a date that is not one. On a rule
// with no conditions, which follows every write, it is also a value the field's
// checks refuse, a choice it does not have or a number or a length past its bounds,
// as every such write would be refused. A rule with conditions may set one on
// purpose, so that a write it matches is refused, and is checked when it runs, as is
// a value that reads the event. An action that is off runs on no write, so always is
// false for it too.
func setValueProblem(field dataobject.Field, raw json.RawMessage, always bool) string {
	if len(raw) == 0 || strings.Contains(string(raw), "${") {
		return ""
	}
	// With nothing to read into it, the value is the JSON as it is (given).
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return ""
	}
	value, err := Convert(field, value)
	if err != nil {
		return fmt.Sprintf("%s cannot be set to it: %v", field.Name, err)
	}
	if value == nil || !always {
		return ""
	}
	if problem, _ := field.Problem(value); problem != "" {
		return fmt.Sprintf("%s %s, and the rule follows every write, so each would be refused", field.Title(), problem)
	}
	return ""
}

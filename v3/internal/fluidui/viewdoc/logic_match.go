package viewdoc

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// A rule's trigger, conditions and text are read here, by the editor's simulator
// and by a running application alike, so what the simulator says a rule does is what
// it does.

// LogicTriggerMatches reports whether a rule's trigger fires for an event of kind simulated
// ("element", "event" or "app.start") on target or named eventName, and why not
// when it cannot be told. The editor's simulator and a running application's rules
// both read triggers through it.
func LogicTriggerMatches(rule LogicTrigger, simulated, target, eventName string) (bool, string) {
	switch rule.Type {
	case "element":
		if simulated != "element" {
			return false, ""
		}
		dom := StringParam(rule.Params, "dom")
		if dom != "" && dom != "click" {
			return false, fmt.Sprintf("element event %q is unsupported; only click can be simulated.", dom)
		}
		return StringParam(rule.Params, "node") == target, ""
	case "event":
		if simulated != "event" {
			return false, ""
		}
		return StringParam(rule.Params, "name") == eventName, ""
	case "app.start":
		return simulated == "app.start", ""
	case "menu":
		return false, "menu selection simulation is not supported yet."
	default:
		return false, fmt.Sprintf("trigger %q is unsupported by the simulator.", rule.Type)
	}
}

// LogicConditionsMatch reports whether every condition holds for event, and if not
// which one stopped the rule.
func LogicConditionsMatch(conditions []LogicCondition, event any, targetPlatform string) (bool, string) {
	for index, condition := range conditions {
		leftText, rightText := strings.TrimSpace(condition.Left), strings.TrimSpace(condition.Right)
		if leftText == "" {
			return false, fmt.Sprintf("Skipped: condition %d has no value to check.", index+1)
		}
		if (condition.Type == "equals" || condition.Type == "notEquals" || condition.Type == "contains") && rightText == "" {
			return false, fmt.Sprintf("Skipped: condition %d has no comparison value.", index+1)
		}
		left, right := LogicEventValue(leftText, event), LogicEventValue(rightText, event)
		matched := false
		switch condition.Type {
		case "equals":
			matched = fmt.Sprint(left) == fmt.Sprint(right)
		case "notEquals":
			matched = fmt.Sprint(left) != fmt.Sprint(right)
		case "contains":
			matched = strings.Contains(fmt.Sprint(left), fmt.Sprint(right))
		case "truthy":
			matched = LogicTruthy(left)
		case "platform":
			matched = strings.EqualFold(targetPlatform, fmt.Sprint(left))
		default:
			return false, fmt.Sprintf("Skipped: condition operator %q is unsupported.", condition.Type)
		}
		if !matched {
			return false, fmt.Sprintf("Skipped: condition %d (%s) did not match.", index+1, condition.Type)
		}
	}
	return true, ""
}

// LogicEventValue reads a condition's side: ${event} or ${event.a.b} from event, or
// the text itself.
func LogicEventValue(value string, event any) any {
	value = strings.TrimSpace(value)
	if value == "${event}" {
		return event
	}
	if !strings.HasPrefix(value, "${event.") || !strings.HasSuffix(value, "}") {
		return value
	}
	current := event
	for _, part := range strings.Split(strings.TrimSuffix(strings.TrimPrefix(value, "${event."), "}"), ".") {
		object, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current, ok = object[part]
		if !ok {
			return nil
		}
	}
	return current
}

// LogicTruthy is the truthy condition.
func LogicTruthy(value any) bool {
	switch value := value.(type) {
	case nil:
		return false
	case bool:
		return value
	case string:
		return value != ""
	case float64:
		return value != 0
	case json.Number:
		number, err := value.Float64()
		return err == nil && number != 0
	default:
		valueOf := reflect.ValueOf(value)
		switch valueOf.Kind() {
		case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
			return valueOf.Len() > 0
		case reflect.Ptr, reflect.Interface:
			return !valueOf.IsNil()
		case reflect.Bool:
			return valueOf.Bool()
		default:
			return true
		}
	}
}

// LogicInterpolate replaces each ${event...} in value with what it reads.
func LogicInterpolate(value string, event any) string {
	var output strings.Builder
	for {
		start := strings.Index(value, "${event")
		if start < 0 {
			output.WriteString(value)
			return output.String()
		}
		relativeEnd := strings.IndexByte(value[start:], '}')
		if relativeEnd < 0 {
			output.WriteString(value)
			return output.String()
		}
		end := start + relativeEnd + 1
		token := value[start:end]
		output.WriteString(value[:start])
		if token == "${event}" || strings.HasPrefix(token, "${event.") {
			output.WriteString(fmt.Sprint(LogicEventValue(token, event)))
		} else {
			output.WriteString(token)
		}
		value = value[end:]
	}
}

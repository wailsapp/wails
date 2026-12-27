package datalogic

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// Advice is what a rule's author is told about a rule that is written correctly but
// cannot do what it means. A record a rule creates must pass its object's checks, and a
// write and the records its rules create land together or not at all, so a create that
// leaves out a field its object requires would undo every write the rule follows.
type Advice struct {
	// Object is the data file the rule is in, and Rule its ID.
	Object, Rule string
	// Action is the create's place among the rule's actions, from 0.
	Action int
	// Creates is the data file the record is created of, and Field the ID of the
	// field it leaves out.
	Creates, Field string
	// Value is what the create could give the field, as the rule would write it: a
	// value of the record the rule follows, the moment, or the field's first choice.
	// It is "" when nothing the rule reads would do.
	Value string
	// Message says what is wrong and what to do.
	Message string
}

// AdviseRules is the advice on the rules of a set of objects taken together.
func AdviseRules(objects []*dataobject.Object) []Advice {
	byFile := map[string]*dataobject.Object{}
	for _, object := range objects {
		byFile[object.File] = object
	}
	var advice []Advice
	for _, object := range objects {
		for _, written := range object.Rules {
			for index, raw := range written.Actions {
				var given viewdoc.LogicAction
				if json.Unmarshal(raw, &given) != nil || given.Type != ActionCreate || given.Disabled {
					continue
				}
				target := byFile[viewdoc.StringParam(given.Params, "object")]
				if target == nil {
					continue // CheckRules says so
				}
				var values map[string]json.RawMessage
				if raw := given.Params["values"]; len(raw) > 0 && json.Unmarshal(raw, &values) != nil {
					continue
				}
				for _, field := range target.Fields {
					if !field.Required || field.Key || field.Default != "" || givenField(target, values, field.ID) || setOnCreate(target, field.ID) {
						continue
					}
					value := followOnValue(object, target, field)
					rule := written.Name
					if rule == "" {
						rule = written.ID
					}
					message := fmt.Sprintf("Rule %s creates %s %s without %s, which it requires, so every write the rule follows would be undone. ",
						rule, article(target.Name), target.Name, field.Title())
					if value != "" {
						message += fmt.Sprintf("Give it %s.", value)
					} else {
						message += fmt.Sprintf("Give it a value, or a default in %s%s.", target.File, dataobject.Extension)
					}
					advice = append(advice, Advice{Object: object.File, Rule: written.ID, Action: index, Creates: target.File, Field: field.ID, Value: value, Message: message})
				}
			}
		}
	}
	return advice
}

// givenField reports whether a create's values give the field, by its ID, name or
// view name.
func givenField(target *dataobject.Object, values map[string]json.RawMessage, id string) bool {
	for name := range values {
		if field, known := target.Field(name); known && field.ID == id {
			return true
		}
	}
	return false
}

// setOnCreate reports whether a rule of the target that follows a create sets the
// field, which a created record's own rules do before its checks.
func setOnCreate(target *dataobject.Object, id string) bool {
	for _, rule := range target.Rules {
		if !slices.Contains(rule.On, "create") {
			continue
		}
		for _, raw := range rule.Actions {
			var given viewdoc.LogicAction
			if json.Unmarshal(raw, &given) != nil || given.Type != ActionSet || given.Disabled {
				continue
			}
			if field, known := target.Field(viewdoc.StringParam(given.Params, "field")); known && field.ID == id {
				return true
			}
		}
	}
	return false
}

// followOnValue is what a create of target can give field from the record the rule
// follows, which is only ever a value that record has:
//
//   - a field of the record of the same ID or name, as a follow-on record copies it;
//   - the record's key, where the field is named after the record's object: a
//     history's task is the task's ID;
//   - the moment, for a time;
//   - the field's first choice.
func followOnValue(source, target *dataobject.Object, field dataobject.Field) string {
	for _, from := range source.Fields {
		if from.Key {
			continue
		}
		if from.ID == field.ID || strings.EqualFold(from.Name, field.Name) {
			return "${event." + from.ID + "}"
		}
	}
	if strings.EqualFold(field.ID, source.File) || strings.EqualFold(field.Name, source.Name) {
		for _, key := range source.Fields {
			if key.Key {
				return "${event." + key.ID + "}"
			}
		}
	}
	if field.Type == "time" {
		return "${now.date}"
	}
	if len(field.Choices) > 0 {
		return field.Choices[0]
	}
	return ""
}

// article is a or an before a name.
func article(name string) string {
	if name != "" && strings.ContainsRune("AEIOUaeiou", rune(name[0])) {
		return "an"
	}
	return "a"
}

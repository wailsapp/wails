package datalogic

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A field whose choices are a flow, Draft, Sent, Paid, can be kept moving only
// forward: an invoice that has been sent is never a draft again. That is a rule of the
// data file, one per choice after the first, which refuses an update from it to an
// earlier one, or to none, by the field, so the canvas, Preview, a development run and
// a shipped application refuse it alike and a form shows why beside the field. A
// status cleared after Sent would otherwise be free to become Draft:
//
//	{"id": "status-only-forward-from-sent", "name": "Status only moves forward", "on": ["update"],
//	 "conditions": [{"type": "equals", "left": "${event.before.status}", "right": "Sent"},
//	                {"type": "notEquals", "left": "${event.status}", "right": "Sent"},
//	                {"type": "notEquals", "left": "${event.status}", "right": "Paid"}],
//	 "actions": [{"type": "record.refuse", "params": {"field": "status",
//	   "message": "Status only moves forward: once Sent, it can only be Sent or Paid."}}]}
//
// SetForwardOnly writes or removes them, and IsForwardOnly reads whether a field has
// them. The rules are ordinary ones, which a person can read and change in the Logic
// tab; setting a field forward-only again, after its choices change, writes them for
// the choices it has.

// forwardRuleID is the ID of a field's forward-only rule for one choice.
func forwardRuleID(field dataobject.Field, choice string) string {
	return field.ID + "-only-forward-from-" + slug(choice)
}

// forwardRulePrefix starts the IDs of a field's forward-only rules.
func forwardRulePrefix(field dataobject.Field) string { return field.ID + "-only-forward-from-" }

func slug(text string) string {
	var out strings.Builder
	for _, r := range strings.ToLower(text) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			out.WriteRune(r)
		case out.Len() > 0 && !strings.HasSuffix(out.String(), "-"):
			out.WriteByte('-')
		}
	}
	return strings.TrimSuffix(out.String(), "-")
}

// ForwardOnlyRules are the rules that keep field moving only forward through its
// choices: for each choice after the first, a refusal of an update from it to any
// choice before it, or to no choice at all.
func ForwardOnlyRules(field dataobject.Field) ([]dataobject.Rule, error) {
	if len(field.Choices) < 2 {
		return nil, fmt.Errorf("%s needs two or more choices to move forward through", field.Title())
	}
	name := field.Title() + " only moves forward"
	var rules []dataobject.Rule
	for at := 1; at < len(field.Choices); at++ {
		from := field.Choices[at]
		conditions := []map[string]string{{"type": "equals", "left": "${event.before." + field.ID + "}", "right": from}}
		for _, later := range field.Choices[at:] {
			conditions = append(conditions, map[string]string{"type": "notEquals", "left": "${event." + field.ID + "}", "right": later})
		}
		// The message names where it may go, since where it was sent may be nowhere.
		refuse := map[string]any{"type": ActionRefuse, "params": map[string]string{
			"field":   field.ID,
			"message": fmt.Sprintf("%s only moves forward: once %s, it can only be %s.", field.Title(), from, dataobject.ChoiceWords(field.Choices[at:])),
		}}
		rule := dataobject.Rule{ID: forwardRuleID(field, from), Name: name, On: []string{"update"}}
		for _, condition := range conditions {
			raw, err := json.Marshal(condition)
			if err != nil {
				return nil, err
			}
			rule.Conditions = append(rule.Conditions, raw)
		}
		raw, err := json.Marshal(refuse)
		if err != nil {
			return nil, err
		}
		rule.Actions = []json.RawMessage{raw}
		rules = append(rules, rule)
	}
	return rules, nil
}

// IsForwardOnly reports whether a field of object has its forward-only rules.
func IsForwardOnly(object *dataobject.Object, fieldID string) bool {
	field, found := object.Field(fieldID)
	if !found {
		return false
	}
	return slices.ContainsFunc(object.Rules, func(rule dataobject.Rule) bool { return strings.HasPrefix(rule.ID, forwardRulePrefix(*field)) })
}

// SetForwardOnly writes a field's forward-only rules into object, in place of any it
// had, or with on false removes them. Its other rules are kept, in their order, and
// the new ones go where the old ones were, or last.
func SetForwardOnly(object *dataobject.Object, fieldID string, on bool) error {
	field, found := object.Field(fieldID)
	if !found {
		return fmt.Errorf("%s has no field %s", object.Name, fieldID)
	}
	at := slices.IndexFunc(object.Rules, func(rule dataobject.Rule) bool { return strings.HasPrefix(rule.ID, forwardRulePrefix(*field)) })
	object.Rules = slices.DeleteFunc(object.Rules, func(rule dataobject.Rule) bool { return strings.HasPrefix(rule.ID, forwardRulePrefix(*field)) })
	if !on {
		return nil
	}
	rules, err := ForwardOnlyRules(*field)
	if err != nil {
		return err
	}
	if at < 0 || at > len(object.Rules) {
		at = len(object.Rules)
	}
	object.Rules = slices.Insert(object.Rules, at, rules...)
	return nil
}

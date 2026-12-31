package viewgen

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// These change an object's rules in place, beside RuleID, ApplyRule and
// ApplyRemoveRule (data_settings.go), for UpdateObject to check, write and sync.
// Constructor's Rules tab makes every rule change through them, so that the same
// rule is the same bytes as wails3 edit data and the wails_data_* tools write.

// ApplyMoveRule moves a rule by places, up for a negative number. Rules run in the
// order the file gives them, so this changes which sees what another set.
func ApplyMoveRule(object *dataobject.Object, id string, by int) error {
	at := slices.IndexFunc(object.Rules, func(r dataobject.Rule) bool { return r.ID == id })
	if at < 0 {
		return fmt.Errorf("%s has no rule %s", object.Name, id)
	}
	to := min(max(at+by, 0), len(object.Rules)-1)
	if to == at {
		return fmt.Errorf("rule %s is already %s", id, map[bool]string{true: "first", false: "last"}[by < 0])
	}
	rule := object.Rules[at]
	object.Rules = slices.Insert(slices.Delete(object.Rules, at, at+1), to, rule)
	return nil
}

// RuleOn reports whether any of a rule's actions runs. A data file's rule has no
// switch of its own: an action does, its disabled key, and a rule whose actions are
// all off does nothing.
func RuleOn(rule dataobject.Rule) bool {
	for _, raw := range rule.Actions {
		var action struct {
			Disabled bool `json:"disabled"`
		}
		if json.Unmarshal(raw, &action) == nil && !action.Disabled {
			return true
		}
	}
	return false
}

// ApplySwitchRule turns every action of a rule on or off, which is how a data file
// keeps a rule that should not run for now.
func ApplySwitchRule(object *dataobject.Object, id string, on bool) error {
	at := slices.IndexFunc(object.Rules, func(r dataobject.Rule) bool { return r.ID == id })
	if at < 0 {
		return fmt.Errorf("%s has no rule %s", object.Name, id)
	}
	rule := object.Rules[at]
	rule.Actions = slices.Clone(rule.Actions)
	for index, raw := range rule.Actions {
		var action map[string]json.RawMessage
		if err := json.Unmarshal(raw, &action); err != nil {
			return fmt.Errorf("rule %s, action %d: %w", id, index+1, err)
		}
		if on {
			delete(action, "disabled")
		} else {
			action["disabled"] = json.RawMessage("true")
		}
		changed, err := json.Marshal(action)
		if err != nil {
			return err
		}
		rule.Actions[index] = changed
	}
	return ApplyRule(object, rule)
}

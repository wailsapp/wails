package constructor

import (
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var logicConditionOperators = []fluidui.SelectOption{
	{Value: "equals", Label: "equals"},
	{Value: "notEquals", Label: "does not equal"},
	{Value: "contains", Label: "contains"},
	{Value: "truthy", Label: "is truthy"},
	{Value: "platform", Label: "platform is"},
}

var logicConditionPlatforms = []fluidui.SelectOption{
	{Value: "macos", Label: "macOS"},
	{Value: "windows", Label: "Windows"},
	{Value: "linux", Label: "Linux"},
	{Value: "ios", Label: "iOS"},
	{Value: "android", Label: "Android"},
}

func (e *Editor) appendLogicConditionEditor(parent string, width, y float64, defs *[]*fluidui.Widget) float64 {
	var rules []viewdoc.LogicRule
	if err := json.Unmarshal([]byte(e.logicDraft["rules"]), &rules); err != nil {
		*defs = append(*defs, &fluidui.Widget{ID: "logic:conditions:invalid", Parent: parent, Kind: fluidui.TextKind, Text: "Fix the Rules JSON before editing conditions here.", Size: 10, Flex: absolute(0, y, width, 24)})
		return y + 28
	}
	*defs = append(*defs, &fluidui.Widget{ID: "logic:conditions:title", Parent: parent, Kind: fluidui.TextKind, Text: "Conditions · all must pass", Size: 11, Weight: 600, Tooltip: "Conditions use AND logic. Values may reference custom event data with ${event.field}.", Flex: absolute(0, y, width, 20)})
	y += 24
	for ruleIndex, rule := range rules {
		name := viewdoc.FirstNonEmpty(rule.Name, rule.ID, fmt.Sprintf("Rule %d", ruleIndex+1))
		*defs = append(*defs, &fluidui.Widget{ID: fmt.Sprintf("logic:conditions:rule:%d", ruleIndex), Parent: parent, Kind: fluidui.TextKind, Text: name, Size: 10, Weight: 600, Flex: absolute(0, y, width, 18)})
		y += 20
		for conditionIndex, condition := range rule.Conditions {
			prefix := fmt.Sprintf("logic:condition:%d:%d", ruleIndex, conditionIndex)
			// Each condition's controls are named by their rule and place, which a screen
			// reader says, as every rule's conditions have controls alike.
			named := func(what string) *fluidui.AccessibilityOptions {
				return &fluidui.AccessibilityOptions{Label: ptr(fmt.Sprintf("%s, condition %d: %s", name, conditionIndex+1, what))}
			}
			*defs = append(*defs, &fluidui.Widget{ID: prefix + ":operator", Parent: parent, Kind: fluidui.SelectKind, Choice: condition.Type, Options: logicConditionOperators, Tooltip: "Choose how this value is checked", Accessibility: named("how it is checked"), Flex: absolute(0, y, width, 30), OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Change {
					e.updateLogicConditions(ruleIndex, func(items []viewdoc.LogicCondition) []viewdoc.LogicCondition {
						if conditionIndex < len(items) {
							items[conditionIndex].Type = fmt.Sprint(ev.Value)
						}
						return items
					})
				}
			}})
			y += 34
			if condition.Type == "platform" {
				*defs = append(*defs, &fluidui.Widget{ID: prefix + ":platform", Parent: parent, Kind: fluidui.SelectKind, Choice: condition.Left, Options: logicConditionPlatforms, Tooltip: "The rule runs only on this operating system", Accessibility: named("platform"), Flex: absolute(0, y, width, 30), OnEvent: func(ev fluidui.Event) {
					if ev.Type == fluidui.Change {
						e.updateLogicCondition(ruleIndex, conditionIndex, func(item *viewdoc.LogicCondition) { item.Left = fmt.Sprint(ev.Value) })
					}
				}})
				y += 34
			} else if condition.Type != "truthy" {
				*defs = append(*defs, &fluidui.Widget{ID: prefix + ":left", Parent: parent, Kind: fluidui.InputKind, Text: condition.Left, Placeholder: "Value or ${event.field}", Tooltip: "Value to check; custom event rules can use ${event.field}", Accessibility: named("value"), Flex: absolute(0, y, width, 30), OnEvent: func(ev fluidui.Event) {
					if ev.Type == fluidui.Change {
						e.updateLogicCondition(ruleIndex, conditionIndex, func(item *viewdoc.LogicCondition) { item.Left = fmt.Sprint(ev.Value) })
					}
				}})
				y += 34
			}
			if condition.Type == "equals" || condition.Type == "notEquals" || condition.Type == "contains" {
				*defs = append(*defs, &fluidui.Widget{ID: prefix + ":right", Parent: parent, Kind: fluidui.InputKind, Text: condition.Right, Placeholder: "Compare with", Tooltip: "Comparison value; supports ${event.field} in custom event rules", Accessibility: named("compared with"), Flex: absolute(0, y, width, 30), OnEvent: func(ev fluidui.Event) {
					if ev.Type == fluidui.Change {
						e.updateLogicCondition(ruleIndex, conditionIndex, func(item *viewdoc.LogicCondition) { item.Right = fmt.Sprint(ev.Value) })
					}
				}})
				y += 34
			}
			buttonWidth := (width - 8) / 3
			for _, control := range []struct {
				name, label string
				action      func([]viewdoc.LogicCondition) []viewdoc.LogicCondition
			}{
				{"up", "Move up", func(items []viewdoc.LogicCondition) []viewdoc.LogicCondition {
					return moveLogicCondition(items, conditionIndex, -1)
				}},
				{"down", "Move down", func(items []viewdoc.LogicCondition) []viewdoc.LogicCondition {
					return moveLogicCondition(items, conditionIndex, 1)
				}},
				{"remove", "Remove", func(items []viewdoc.LogicCondition) []viewdoc.LogicCondition {
					return removeLogicCondition(items, conditionIndex)
				}},
			} {
				item := control
				*defs = append(*defs, &fluidui.Widget{ID: prefix + ":" + item.name, Parent: parent, Kind: fluidui.ButtonKind, Text: item.label, Variant: fluidui.Ghost, Accessibility: &fluidui.AccessibilityOptions{Label: ptr(fmt.Sprintf("%s, %s condition %d", item.label, name, conditionIndex+1))}, Flex: absolute(float64(indexLogicControl(item.name))*(buttonWidth+4), y, buttonWidth, 26), OnEvent: func(ev fluidui.Event) {
					if ev.Type == fluidui.Click {
						e.updateLogicConditions(ruleIndex, item.action)
					}
				}})
			}
			y += 30
		}
		*defs = append(*defs, &fluidui.Widget{ID: fmt.Sprintf("logic:condition:%d:add", ruleIndex), Parent: parent, Kind: fluidui.ButtonKind, Text: "Add condition", Variant: fluidui.Ghost, Accessibility: &fluidui.AccessibilityOptions{Label: ptr("Add condition to " + name)}, Flex: absolute(0, y, width, 28), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.updateLogicConditions(ruleIndex, func(items []viewdoc.LogicCondition) []viewdoc.LogicCondition {
					return append(items, viewdoc.LogicCondition{Type: "equals", Left: "${event}"})
				})
			}
		}})
		y += 32
	}
	if len(rules) == 0 {
		*defs = append(*defs, &fluidui.Widget{ID: "logic:conditions:empty", Parent: parent, Kind: fluidui.TextKind, Text: "Add a rule in Rules JSON to define conditions.", Size: 10, Flex: absolute(0, y, width, 24)})
		y += 28
	}
	return y
}

func indexLogicControl(name string) int {
	switch name {
	case "up":
		return 0
	case "down":
		return 1
	default:
		return 2
	}
}

func moveLogicCondition(items []viewdoc.LogicCondition, index, direction int) []viewdoc.LogicCondition {
	other := index + direction
	if index < 0 || index >= len(items) || other < 0 || other >= len(items) {
		return items
	}
	items[index], items[other] = items[other], items[index]
	return items
}

func removeLogicCondition(items []viewdoc.LogicCondition, index int) []viewdoc.LogicCondition {
	if index < 0 || index >= len(items) {
		return items
	}
	return append(items[:index], items[index+1:]...)
}

func (e *Editor) updateLogicCondition(ruleIndex, conditionIndex int, update func(*viewdoc.LogicCondition)) {
	e.updateLogicConditionDraft(ruleIndex, func(items []viewdoc.LogicCondition) []viewdoc.LogicCondition {
		if conditionIndex >= 0 && conditionIndex < len(items) {
			update(&items[conditionIndex])
		}
		return items
	})
}

func (e *Editor) updateLogicConditions(ruleIndex int, update func([]viewdoc.LogicCondition) []viewdoc.LogicCondition) {
	e.updateLogicConditionDraft(ruleIndex, update)
	e.inspectorDirty = true
}

func (e *Editor) updateLogicConditionDraft(ruleIndex int, update func([]viewdoc.LogicCondition) []viewdoc.LogicCondition) {
	var rules []viewdoc.LogicRule
	if err := json.Unmarshal([]byte(e.logicDraft["rules"]), &rules); err != nil || ruleIndex < 0 || ruleIndex >= len(rules) {
		e.Status = "Fix the Rules JSON before editing conditions"
		return
	}
	rules[ruleIndex].Conditions = update(rules[ruleIndex].Conditions)
	encoded, err := json.MarshalIndent(rules, "", "  ")
	if err != nil {
		e.Status = "Could not save condition draft: " + err.Error()
		return
	}
	e.logicDraft["rules"] = string(encoded)
	e.invalidateSimulation("")
	e.Status = "Condition draft updated · apply to validate"
}

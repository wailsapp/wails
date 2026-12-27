package constructor

import (
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"strings"
)

var logicSections = []string{"services", "events", "rules"}

func (e *Editor) appendSimulationPanel(parent string, width, y float64, defs *[]*fluidui.Widget) float64 {
	_, events, _, err := e.Document.Project.Logic()
	if err != nil {
		*defs = append(*defs, &fluidui.Widget{ID: "logic:simulation:error", Parent: parent, Kind: fluidui.TextKind, Text: "Simulation unavailable until services, events, and rules JSON is valid.", Size: 10, Flex: absolute(0, y, width, 32)})
		return y + 36
	}
	*defs = append(*defs, &fluidui.Widget{ID: "logic:simulation:title", Parent: parent, Kind: fluidui.TextKind, Text: "Simulate · read only", Size: 13, Weight: 600, Flex: absolute(0, y, width, 20)})
	y += 24
	draftPending := e.logicDraftPending()
	if draftPending {
		*defs = append(*defs, &fluidui.Widget{ID: "logic:simulation:pending", Parent: parent, Kind: fluidui.TextKind, Text: "Apply and validate logic edits before simulating.", Size: 10, Flex: absolute(0, y, width, 24)})
		y += 27
	}
	selected := e.Document.Node(e.Document.Selected)
	clickText := "Simulate selected click"
	if selected == nil {
		clickText = "Select an element to simulate a click"
	}
	if draftPending {
		clickText = "Apply changes before simulating"
	}
	*defs = append(*defs, &fluidui.Widget{ID: "logic:simulation:platform-label", Parent: parent, Kind: fluidui.TextKind, Text: "Target platform", Size: 10, Weight: 500, Tooltip: "Platform conditions are simulated against this target; the saved project is unchanged", Flex: absolute(0, y, width, 18)})
	y += 20
	if e.simulationPlatform == "" {
		e.simulationPlatform = defaultSimulationPlatform()
	}
	*defs = append(*defs, &fluidui.Widget{ID: "logic:simulation:platform", Parent: parent, Kind: fluidui.SelectKind, Choice: e.simulationPlatform, Options: logicConditionPlatforms, Tooltip: "Choose the operating system used by platform conditions in simulation and preview", Accessibility: &fluidui.AccessibilityOptions{Label: ptr("Target platform")}, Flex: absolute(0, y, width, 30), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			platform := strings.ToLower(strings.TrimSpace(fmt.Sprint(ev.Value)))
			if viewdoc.SupportedLogicPlatform(platform) {
				e.simulationPlatform = platform
				e.invalidateSimulation("logic:simulation:platform")
				e.inspectorDirty = true
				e.Status = "Simulation target: " + platform + " · saved project unchanged"
			}
		}
	}})
	y += 34
	*defs = append(*defs,
		&fluidui.Widget{ID: "logic:simulation:click", Parent: parent, Kind: fluidui.ButtonKind, Text: "Simulate click", Variant: fluidui.Outline, Disabled: selected == nil || draftPending, Tooltip: clickText, Flex: absolute(0, y, width/2-2, 30), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click && !e.logicDraftPending() && e.Document.Node(e.Document.Selected) != nil {
				e.runSimulation("element", e.Document.Selected, "", "{}")
			}
		}},
		&fluidui.Widget{ID: "logic:simulation:app-start", Parent: parent, Kind: fluidui.ButtonKind, Text: "Simulate app start", Variant: fluidui.Outline, Disabled: draftPending, Tooltip: "Check app-start rules without running actions or changing the saved project", Flex: absolute(width/2+2, y, width/2-2, 30), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click && !e.logicDraftPending() {
				e.runSimulation("app.start", "", "", "{}")
			}
		}},
	)
	y += 34
	options := make([]fluidui.SelectOption, 0, len(events))
	for _, event := range events {
		if event.Name != "" {
			options = append(options, fluidui.SelectOption{Value: event.Name, Label: event.Name})
		}
	}
	if len(options) > 0 {
		found := false
		for _, option := range options {
			if option.Value == e.simulationEvent {
				found = true
				break
			}
		}
		if !found {
			e.simulationEvent = options[0].Value
		}
		*defs = append(*defs, &fluidui.Widget{ID: "logic:simulation:event", Parent: parent, Kind: fluidui.SelectKind, Choice: e.simulationEvent, Options: options, Tooltip: "Choose a declared custom event to simulate", Accessibility: &fluidui.AccessibilityOptions{Label: ptr("Event to simulate")}, Flex: absolute(0, y, width, 30), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				e.simulationEvent = fmt.Sprint(ev.Value)
				e.invalidateSimulation("logic:simulation:event")
			}
		}})
	} else {
		*defs = append(*defs, &fluidui.Widget{ID: "logic:simulation:no-events", Parent: parent, Kind: fluidui.TextKind, Text: "Declare a custom event to simulate event rules.", Size: 10, Flex: absolute(0, y, width, 22)})
	}
	y += 34
	*defs = append(*defs, &fluidui.Widget{ID: "logic:simulation:payload-label", Parent: parent, Kind: fluidui.TextKind, Text: "Sample event data · JSON", Size: 10, Weight: 500, Flex: absolute(0, y, width, 18)})
	y += 20
	*defs = append(*defs, &fluidui.Widget{ID: "logic:simulation:payload", Parent: parent, Kind: fluidui.TextareaKind, Text: e.simulationPayload, Tooltip: "Editable sample payload used by event conditions; this does not edit the project", Accessibility: &fluidui.AccessibilityOptions{Label: ptr("Sample event data")}, Flex: absolute(0, y, width, 64), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			e.simulationPayload = fmt.Sprint(ev.Value)
			e.invalidateSimulation("logic:simulation:payload")
		}
	}})
	y += 68
	*defs = append(*defs,
		&fluidui.Widget{ID: "logic:simulation:fire", Parent: parent, Kind: fluidui.ButtonKind, Text: "Fire event", Variant: fluidui.Outline, Disabled: len(options) == 0 || draftPending, Flex: absolute(0, y, width/2-2, 30), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click && len(options) > 0 && !e.logicDraftPending() {
				e.runSimulation("event", "", e.simulationEvent, e.simulationPayload)
			}
		}},
		&fluidui.Widget{ID: "logic:simulation:reset", Parent: parent, Kind: fluidui.ButtonKind, Text: "Reset", Variant: fluidui.Ghost, Flex: absolute(width/2+2, y, width/2-2, 30), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.simulationReport = nil
				e.simulationPayload = "{}"
				e.simulationPlatform = defaultSimulationPlatform()
				if _, events, _, err := e.Document.Project.Logic(); err == nil {
					e.simulationEvent = ""
					for _, event := range events {
						if event.Name != "" {
							e.simulationEvent = event.Name
							break
						}
					}
				}
				e.Status = "Simulation reset · saved project unchanged"
				e.inspectorDirty = true
			}
		}},
	)
	y += 34
	if e.simulationReport == nil {
		*defs = append(*defs, &fluidui.Widget{ID: "logic:simulation:hint", Parent: parent, Kind: fluidui.TextKind, Text: "Actions are shown for review and are never executed.", Size: 10, Flex: absolute(0, y, width, 24)})
		return y + 28
	}
	matched, skipped := 0, 0
	for index, result := range e.simulationReport.Rules {
		status := "Skipped"
		if result.Matched {
			matched++
			status = "Matched"
		} else {
			skipped++
		}
		*defs = append(*defs, &fluidui.Widget{ID: fmt.Sprintf("logic:simulation:rule:%d", index), Parent: parent, Kind: fluidui.TextKind, Text: status + " · " + result.Name, Size: 10, Weight: 600, Tooltip: result.Reason, Flex: absolute(0, y, width, 20)})
		y += 21
		if result.Reason != "" && result.Reason != "Matched" {
			*defs = append(*defs, &fluidui.Widget{ID: fmt.Sprintf("logic:simulation:reason:%d", index), Parent: parent, Kind: fluidui.TextKind, Text: result.Reason, Size: 9, Flex: absolute(0, y, width, 30)})
			y += 31
		}
		for actionIndex, action := range result.Actions {
			*defs = append(*defs, &fluidui.Widget{ID: fmt.Sprintf("logic:simulation:action:%d:%d", index, actionIndex), Parent: parent, Kind: fluidui.TextKind, Text: "  → " + action, Size: 9, Flex: absolute(0, y, width, 30)})
			y += 31
		}
	}
	*defs = append(*defs, &fluidui.Widget{ID: "logic:simulation:summary", Parent: parent, Kind: fluidui.TextKind, Text: fmt.Sprintf("%d matched · %d skipped", matched, skipped), Size: 10, Weight: 600, Flex: absolute(0, y, width, 20)})
	y += 23
	for index, diagnostic := range e.simulationReport.Diagnostics {
		*defs = append(*defs, &fluidui.Widget{ID: fmt.Sprintf("logic:simulation:diagnostic:%d", index), Parent: parent, Kind: fluidui.TextKind, Text: "⚠ " + diagnostic, Size: 9, Flex: absolute(0, y, width, 38)})
		y += 39
	}
	return y + 4
}

func (e *Editor) logicDraftPending() bool {
	for _, section := range logicSections {
		if draft, exists := e.logicDraft[section]; exists && strings.TrimSpace(draft) != viewdoc.FormatLogic(e.Document.Project.Extra[section]) {
			return true
		}
	}
	return false
}

func (e *Editor) runSimulation(trigger, target, eventName, payload string) {
	report := simulateRules(e.Document.Project, trigger, target, eventName, payload, e.simulationPlatform)
	e.simulationReport = &report
	if trigger == "element" {
		e.Status = "Simulated click on " + target + " · actions were not executed"
	} else if trigger == "app.start" {
		e.Status = "Simulated app start · actions were not executed"
	} else {
		e.Status = "Simulated event " + eventName + " · actions were not executed"
	}
	e.inspectorDirty = true
}

func (e *Editor) buildLogicInspector(parent string, width float64) error {
	root := &fluidui.Widget{ID: "editor:inspector", Parent: parent, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{X: 12, Y: 10, W: width}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(width)}}
	defs := []*fluidui.Widget{root}
	y := 0.0
	addText := func(id, text string, size, height float64, weight int) {
		defs = append(defs, &fluidui.Widget{ID: id, Parent: root.ID, Kind: fluidui.TextKind, Text: text, Size: size, Weight: weight, Flex: absolute(0, y, width, height)})
		y += height + 4
	}
	defs = append(defs, e.inspectorTabs(root.ID, width, &y)...)
	defs = append(defs,
		&fluidui.Widget{ID: "logic:design", Parent: root.ID, Kind: fluidui.ButtonKind, Text: "Back to design", Variant: fluidui.Ghost, Tooltip: "Return to component properties", Flex: absolute(0, y, width/2-2, 28), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.inspectorTab = "Properties"
				e.inspectorDirty = true
			}
		}},
		&fluidui.Widget{ID: "logic:add-app-start-rule", Parent: root.ID, Kind: fluidui.ButtonKind, Text: "Add app-start rule", Variant: fluidui.Ghost, Tooltip: "Runs once after the app and its services start", Flex: absolute(width/2+2, y, width/2-2, 28), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.addLogicStarter("app.start")
			}
		}},
	)
	y += 32
	addText("logic:help", "Saved in constructor.json; nothing generates from these rules. Element triggers use {\"type\":\"element\",\"params\":{\"node\":\"ID\",\"dom\":\"click\"}}.", 10, 44, 400)
	for _, section := range logicSections {
		label := strings.ToUpper(section[:1]) + section[1:]
		addText("logic:label:"+section, label+" JSON", 11, 18, 600)
		text, exists := e.logicDraft[section]
		if !exists {
			text = viewdoc.FormatLogic(e.Document.Project.Extra[section])
			e.logicDraft[section] = text
		}
		id := "logic:" + section
		defs = append(defs, &fluidui.Widget{ID: id, Parent: root.ID, Kind: fluidui.TextareaKind, Text: text, Tooltip: "Edit the " + section + " array in constructor.json; unknown fields are preserved", Accessibility: &fluidui.AccessibilityOptions{Label: ptr(label + " JSON")}, Flex: absolute(0, y, width, 104), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				e.logicDraft[section] = fmt.Sprint(ev.Value)
				e.invalidateSimulation(id)
			}
		}})
		y += 110
	}
	y = e.appendLogicConditionEditor(root.ID, width, y, &defs)
	defs = append(defs, &fluidui.Widget{ID: "logic:apply", Parent: root.ID, Kind: fluidui.ButtonKind, Text: "Apply and validate", Variant: fluidui.Outline, Flex: absolute(0, y, width, 30), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			_ = e.applyLogicDraft()
		}
	}})
	y += 34
	selected := e.Document.Node(e.Document.Selected)
	if selected != nil {
		defs = append(defs,
			&fluidui.Widget{ID: "logic:add-service-rule", Parent: root.ID, Kind: fluidui.ButtonKind, Text: "Add service action to " + selected.ID, Variant: fluidui.Ghost, Tooltip: "Adds an element click rule that calls the first declared service method", Flex: absolute(0, y, width, 30), OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click {
					e.addLogicStarter("service.call")
				}
			}},
			&fluidui.Widget{ID: "logic:add-event-rule", Parent: root.ID, Kind: fluidui.ButtonKind, Text: "Add event reaction", Variant: fluidui.Ghost, Tooltip: "Adds a rule triggered by the first declared event", Flex: absolute(0, y+31, width, 30), OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click {
					e.addLogicStarter("event")
				}
			}},
		)
		y += 64
	}
	y = e.appendSimulationPanel(root.ID, width, y, &defs)
	issues := e.Document.Project.ValidateLogic()
	e.LogicIssues = issues
	if len(issues) > 0 {
		addText("logic:issues-title", fmt.Sprintf("Issues (%d) · select to navigate", len(issues)), 11, 22, 600)
		for i, issue := range issues {
			item := issue
			defs = append(defs, &fluidui.Widget{ID: fmt.Sprintf("logic:issue:%d", i), Parent: root.ID, Kind: fluidui.ButtonKind, Text: "↗ " + issue.Message, Variant: fluidui.Ghost, Tooltip: "Select to navigate to the affected element", Flex: absolute(0, y, width, 38), OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click {
					e.navigateLogicIssue(item)
				}
			}})
			y += 40
		}
	} else {
		addText("logic:valid", "No missing service, method, or event references", 10, 28, 500)
	}
	root.Flex.Width = fluidui.Percent(100)
	root.Flex.Height = fluidui.Px(y + 12)
	if err := e.installInspector(defs); err != nil {
		return err
	}
	if e.inspectorFocus != "" {
		e.UI.RestoreFocus(e.inspectorFocus)
		e.inspectorFocus = ""
	}
	return nil
}

func (e *Editor) invalidateSimulation(focus string) {
	if e.simulationReport == nil {
		return
	}
	e.simulationReport = nil
	if focus == "" {
		focus = e.focusedWidget().ID
	}
	if strings.HasPrefix(focus, "logic:") || strings.HasPrefix(focus, "inspector:") {
		e.inspectorFocus = focus
	}
	e.inspectorDirty = true
}

func (e *Editor) applyLogicDraft() bool {
	var services []viewdoc.ServiceReference
	var events []viewdoc.EventDefinition
	var rules []viewdoc.LogicRule
	for _, item := range []struct {
		key string
		dst any
	}{{"services", &services}, {"events", &events}, {"rules", &rules}} {
		if err := json.Unmarshal([]byte(e.logicDraft[item.key]), item.dst); err != nil {
			e.Status = item.key + ": enter a valid JSON array (" + err.Error() + ")"
			return false
		}
	}
	err := e.Document.edit("Edit Wails logic", func(next *Document) error {
		return next.Project.SetLogic(services, events, rules)
	})
	if err != nil {
		e.Status = err.Error()
		return false
	}
	e.LogicIssues = e.Document.Project.ValidateLogic()
	e.Status = fmt.Sprintf("Logic saved · %d reference issue(s)", len(e.LogicIssues))
	e.inspectorDirty = true
	return true
}

func (e *Editor) addLogicStarter(kind string) {
	if len(e.logicDraft) > 0 {
		if !e.applyLogicDraft() {
			return
		}
	}
	services, events, rules, err := e.Document.Project.Logic()
	if err != nil {
		e.Status = err.Error()
		return
	}
	if kind == "app.start" {
		rules = append(rules, viewdoc.LogicRule{ID: nextLogicID(rules, "rule"), Name: "App start", Enabled: true, Trigger: viewdoc.LogicTrigger{Type: "app.start"}, Actions: []viewdoc.LogicAction{{Type: "log", Params: viewdoc.RawParams(map[string]any{"message": "Application started"})}}})
	} else if kind == "service.call" {
		node := e.Document.Node(e.Document.Selected)
		if node == nil {
			e.Status = "Select an element before adding an action"
			return
		}
		service, method := "", ""
		if len(services) > 0 {
			service = viewdoc.FirstNonEmpty(services[0].ID, services[0].Name)
			if len(services[0].Methods) > 0 {
				method = services[0].Methods[0].Name
			}
		}
		rules = append(rules, viewdoc.LogicRule{ID: nextLogicID(rules, "rule"), Name: node.Name + " click", Enabled: true, Trigger: viewdoc.LogicTrigger{Type: "element", Params: viewdoc.RawParams(map[string]any{"node": node.ID, "dom": "click"})}, Actions: []viewdoc.LogicAction{{Type: "service.call", Params: viewdoc.RawParams(map[string]any{"service": service, "method": method, "args": []any{}})}}})
	} else {
		name := ""
		if len(events) > 0 {
			name = events[0].Name
		}
		rules = append(rules, viewdoc.LogicRule{ID: nextLogicID(rules, "rule"), Name: "React to " + name, Enabled: true, Trigger: viewdoc.LogicTrigger{Type: "event", Params: viewdoc.RawParams(map[string]any{"name": name})}, Actions: []viewdoc.LogicAction{{Type: "log", Params: viewdoc.RawParams(map[string]any{"message": "Received ${event}"})}}})
	}
	err = e.Document.edit("Add Wails logic rule", func(next *Document) error { return next.Project.SetLogic(services, events, rules) })
	if err != nil {
		e.Status = err.Error()
		return
	}
	e.logicDraft = map[string]string{}
	e.LogicIssues = e.Document.Project.ValidateLogic()
	e.Status = "Added a starter rule; edit its parameters in Rules JSON"
	e.inspectorDirty = true
}

func nextLogicID(rules []viewdoc.LogicRule, prefix string) string {
	used := map[string]bool{}
	for _, rule := range rules {
		used[rule.ID] = true
	}
	for i := 1; ; i++ {
		id := fmt.Sprintf("%s-%d", prefix, i)
		if !used[id] {
			return id
		}
	}
}

func (e *Editor) navigateLogicIssue(issue viewdoc.Issue) {
	if issue.NodeID != "" && e.Document.Node(issue.NodeID) != nil {
		e.Document.Selected = issue.NodeID
		e.Status = "Selected " + issue.NodeID + " · " + issue.Message
	} else {
		e.Status = issue.Message
	}
	e.inspectorTab = "Logic"
	e.inspectorDirty = true
}

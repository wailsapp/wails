package constructor

import (
	"encoding/json"
	"fmt"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// SimulationReport is an editor-only explanation of one hypothetical event.
// It deliberately contains no mutable Project or Document state.
type SimulationReport struct {
	Rules       []SimulatedRule
	Diagnostics []string
}

type SimulatedRule struct {
	Name    string
	Matched bool
	Reason  string
	Actions []string
}

// Constructor platform names used by platform conditions and the editor's
// target-platform selector. They are editor targets, not serialised project
// state, so changing one never edits or dirties the document.
var constructorPlatformNames = []string{"macos", "windows", "linux", "ios", "android"}

// constructorPlatformForHost maps a Go host operating system to Constructor's
// platform name. Darwin is the host name for the macOS target.
func constructorPlatformForHost(host string) string {
	switch strings.ToLower(strings.TrimSpace(host)) {
	case "darwin":
		return "macos"
	case "windows", "linux", "ios", "android":
		return strings.ToLower(strings.TrimSpace(host))
	default:
		// No Constructor target corresponds to other hosts. Linux is the
		// least surprising fallback and keeps the selector value selectable.
		return "linux"
	}
}

// defaultSimulationPlatform is the initial editor-only target for simulations:
// the host platform translated to Constructor's platform names.
func defaultSimulationPlatform() string {
	return constructorPlatformForHost(runtime.GOOS)
}

// normaliseSimulationPlatform accepts either a Constructor platform name or a
// host-style name and falls back to the current host's default.
func normaliseSimulationPlatform(platform string) string {
	platform = strings.ToLower(strings.TrimSpace(platform))
	if platform == "darwin" {
		platform = "macos"
	}
	if viewdoc.SupportedLogicPlatform(platform) {
		return platform
	}
	return defaultSimulationPlatform()
}

func simulateRules(project *viewdoc.Project, trigger, target, eventName, payload, targetPlatform string) SimulationReport {
	targetPlatform = normaliseSimulationPlatform(targetPlatform)
	report := SimulationReport{}
	if project == nil {
		report.Diagnostics = append(report.Diagnostics, "No project is available to simulate.")
		return report
	}
	var eventData any = map[string]any{}
	if trigger == "event" {
		// Keep encoding/json's float64 decoding: event conditions compare values
		// with fmt.Sprint, so saved rules keep their number formatting.
		if err := json.Unmarshal([]byte(payload), &eventData); err != nil {
			report.Diagnostics = append(report.Diagnostics, "Event payload must be valid JSON: "+err.Error())
			return report
		}
		if eventData == nil {
			eventData = map[string]any{}
		}
	}
	services, events, rules, err := project.Logic()
	if err != nil {
		report.Diagnostics = append(report.Diagnostics, err.Error())
		return report
	}
	declaredEvents := map[string]bool{}
	for _, event := range events {
		declaredEvents[event.Name] = true
	}
	if trigger == "event" && !declaredEvents[eventName] {
		report.Diagnostics = append(report.Diagnostics, fmt.Sprintf("Event %q is not declared in this project.", eventName))
	}
	serviceMethods := map[string]map[string]bool{}
	for _, service := range services {
		id := viewdoc.FirstNonEmpty(service.ID, service.Name)
		serviceMethods[id] = map[string]bool{}
		for _, method := range service.Methods {
			serviceMethods[id][method.Name] = true
		}
	}
	for _, issue := range project.ValidateLogic() {
		report.Diagnostics = append(report.Diagnostics, "Validation: "+issue.Message)
	}
	for _, rule := range rules {
		result := SimulatedRule{Name: viewdoc.FirstNonEmpty(rule.Name, rule.ID, "Unnamed rule")}
		if !rule.Enabled {
			result.Reason = "Rule is disabled."
			report.Rules = append(report.Rules, result)
			continue
		}
		matches, reason := simulationTriggerMatches(rule.Trigger, trigger, target, eventName)
		if reason != "" {
			report.Diagnostics = append(report.Diagnostics, fmt.Sprintf("Rule %q: %s", result.Name, reason))
		}
		if !matches {
			result.Reason = "Trigger did not match this simulation."
			report.Rules = append(report.Rules, result)
			continue
		}
		conditionOK, conditionReason := simulationConditionsMatch(rule.Conditions, eventData, targetPlatform)
		if !conditionOK {
			result.Reason = conditionReason
			report.Rules = append(report.Rules, result)
			continue
		}
		result.Matched = true
		result.Reason = "Matched"
		result.Actions = simulationActions(rule.Actions, eventData, serviceMethods, &report.Diagnostics, result.Name)
		report.Rules = append(report.Rules, result)
	}
	return report
}

func simulationTriggerMatches(rule viewdoc.LogicTrigger, simulated, target, eventName string) (bool, string) {
	return viewdoc.LogicTriggerMatches(rule, simulated, target, eventName)
}

func simulationConditionsMatch(conditions []viewdoc.LogicCondition, event any, targetPlatform string) (bool, string) {
	return viewdoc.LogicConditionsMatch(conditions, event, targetPlatform)
}

func simulationConditionValue(value string, event any) any {
	return viewdoc.LogicEventValue(value, event)
}

func simulationTruthy(value any) bool {
	return viewdoc.LogicTruthy(value)
}

func simulationActions(actions []viewdoc.LogicAction, event any, services map[string]map[string]bool, diagnostics *[]string, rule string) []string {
	var planned []string
	for _, action := range actions {
		if action.Disabled {
			continue
		}
		switch action.Type {
		case "service.call":
			service, method := viewdoc.StringParam(action.Params, "service"), viewdoc.StringParam(action.Params, "method")
			if !services[service][method] {
				*diagnostics = append(*diagnostics, fmt.Sprintf("Rule %q references unresolved service method %s.%s.", rule, service, method))
			}
			planned = append(planned, fmt.Sprintf("Would call %s.%s (not executed).", service, method))
		case "event.emit":
			name := viewdoc.StringParam(action.Params, "name")
			planned = append(planned, fmt.Sprintf("Would emit event %q (not executed).", name))
		case "log":
			message := viewdoc.StringParam(action.Params, "message")
			planned = append(planned, "Would log: "+simulationInterpolate(message, event))
		case "dialog.message":
			kind := viewdoc.StringParam(action.Params, "kind")
			planned = append(planned, fmt.Sprintf("Would show %s dialog: %s", viewdoc.FirstNonEmpty(kind, "message"), simulationInterpolate(viewdoc.StringParam(action.Params, "message"), event)))
			if kind == "question" && (len(action.Then) > 0 || len(action.Else) > 0) {
				*diagnostics = append(*diagnostics, fmt.Sprintf("Rule %q has a question response branch; the simulator does not choose a user response, so conditional actions were not run.", rule))
			} else if len(action.Then) > 0 || len(action.Else) > 0 {
				*diagnostics = append(*diagnostics, fmt.Sprintf("Rule %q has conditional actions after a dialog; the simulator does not execute those branches.", rule))
			}
		default:
			*diagnostics = append(*diagnostics, fmt.Sprintf("Rule %q uses unsupported action %q; no action was run.", rule, action.Type))
		}
		if action.Type != "dialog.message" && (len(action.Then) > 0 || len(action.Else) > 0) {
			*diagnostics = append(*diagnostics, fmt.Sprintf("Rule %q has conditional actions after %q; the simulator does not execute a success or failure branch.", rule, action.Type))
		}
	}
	return planned
}

func simulationInterpolate(value string, event any) string {
	return viewdoc.LogicInterpolate(value, event)
}

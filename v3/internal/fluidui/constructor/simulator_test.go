package constructor

import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func simulatorFixture(t *testing.T) *viewdoc.Project {
	t.Helper()
	project := viewdoc.NewProject()
	services := []viewdoc.ServiceReference{{ID: "Notes", Methods: []viewdoc.ServiceMethod{{Name: "Save"}}}}
	events := []viewdoc.EventDefinition{{Name: "notes:changed", DataType: "map[string]any"}}
	rules := []viewdoc.LogicRule{
		{ID: "click", Name: "Save click", Enabled: true, Trigger: viewdoc.LogicTrigger{Type: "element", Params: viewdoc.RawParams(map[string]any{"node": "heading", "dom": "click"})}, Actions: []viewdoc.LogicAction{{Type: "service.call", Params: viewdoc.RawParams(map[string]any{"service": "Notes", "method": "Save"})}}},
		{ID: "event-match", Name: "Created event", Enabled: true, Trigger: viewdoc.LogicTrigger{Type: "event", Params: viewdoc.RawParams(map[string]any{"name": "notes:changed"})}, Conditions: []viewdoc.LogicCondition{{Type: "equals", Left: "${event.kind}", Right: "created"}, {Type: "truthy", Left: "${event.id}"}}, Actions: []viewdoc.LogicAction{{Type: "event.emit", Params: viewdoc.RawParams(map[string]any{"name": "notes:changed"})}, {Type: "log", Params: viewdoc.RawParams(map[string]any{"message": "created ${event.id}"})}}},
		{ID: "event-skip", Name: "Updated only", Enabled: true, Trigger: viewdoc.LogicTrigger{Type: "event", Params: viewdoc.RawParams(map[string]any{"name": "notes:changed"})}, Conditions: []viewdoc.LogicCondition{{Type: "equals", Left: "${event.kind}", Right: "updated"}}, Actions: []viewdoc.LogicAction{{Type: "log", Params: viewdoc.RawParams(map[string]any{"message": "updated"})}}},
		{ID: "disabled", Name: "Disabled", Enabled: false, Trigger: viewdoc.LogicTrigger{Type: "event", Params: viewdoc.RawParams(map[string]any{"name": "notes:changed"})}},
		{ID: "app-start", Name: "App start", Enabled: true, Trigger: viewdoc.LogicTrigger{Type: "app.start"}, Conditions: []viewdoc.LogicCondition{{Type: "platform", Left: "macos"}}, Actions: []viewdoc.LogicAction{{Type: "log", Params: viewdoc.RawParams(map[string]any{"message": "Application started"})}}},
	}
	if err := project.SetLogic(services, events, rules); err != nil {
		t.Fatal(err)
	}
	return project
}

func TestSimulateSelectedElementClickShowsMatchedActionsWithoutExecutingThem(t *testing.T) {
	project := simulatorFixture(t)
	report := simulateRules(project, "element", "heading", "", "{}", "")
	if len(report.Rules) != 5 || !report.Rules[0].Matched || report.Rules[0].Actions[0] != "Would call Notes.Save (not executed)." {
		t.Fatalf("unexpected click simulation: %+v", report)
	}
	if report.Rules[1].Matched || report.Rules[1].Reason != "Trigger did not match this simulation." {
		t.Fatalf("event rule should not match an element click: %+v", report.Rules[1])
	}
	if len(report.Diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", report.Diagnostics)
	}
}

func TestSimulateAppStartEvaluatesConditionsWithoutMutatingProject(t *testing.T) {
	project := simulatorFixture(t)
	before, err := json.Marshal(project)
	if err != nil {
		t.Fatal(err)
	}
	matched := simulateRules(project, "app.start", "", "", "{}", "macos")
	if !matched.Rules[4].Matched || len(matched.Rules[4].Actions) != 1 || matched.Rules[4].Actions[0] != "Would log: Application started" {
		t.Fatalf("app-start rule was not explained as a match: %+v", matched.Rules[4])
	}
	skipped := simulateRules(project, "app.start", "", "", "{}", "windows")
	if skipped.Rules[4].Matched || !strings.Contains(skipped.Rules[4].Reason, "did not match") {
		t.Fatalf("app-start platform condition was not evaluated: %+v", skipped.Rules[4])
	}
	after, err := json.Marshal(project)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("app-start simulation mutated the saved project")
	}
}

func TestSimulateDeclaredEventEvaluatesConditionsAndPlansActions(t *testing.T) {
	report := simulateRules(simulatorFixture(t), "event", "", "notes:changed", `{"kind":"created","id":"n-7"}`, "")
	if !report.Rules[1].Matched || len(report.Rules[1].Actions) != 2 {
		t.Fatalf("event rule did not match: %+v", report.Rules[1])
	}
	if report.Rules[1].Actions[0] != `Would emit event "notes:changed" (not executed).` || report.Rules[1].Actions[1] != "Would log: created n-7" {
		t.Fatalf("unexpected planned actions: %+v", report.Rules[1].Actions)
	}
	if report.Rules[2].Matched || !strings.Contains(report.Rules[2].Reason, "did not match") {
		t.Fatalf("failed condition should be shown as skipped: %+v", report.Rules[2])
	}
	if report.Rules[3].Matched || !strings.Contains(report.Rules[3].Reason, "disabled") {
		t.Fatalf("disabled rule should be shown as skipped: %+v", report.Rules[3])
	}
}

func TestSimulationInterpolationDoesNotRescanPayloadAndSkipsLookalikeTokens(t *testing.T) {
	event := map[string]any{"id": "${event.id}"}
	got := simulationInterpolate("keep ${events} then ${event.id}", event)
	if got != "keep ${events} then ${event.id}" {
		t.Fatalf("payload tokens should be inserted literally and lookalikes should not stop scanning: %q", got)
	}
	got = simulationInterpolate("keep ${events} then ${event.id}", map[string]any{"id": "done"})
	if got != "keep ${events} then done" {
		t.Fatalf("lookalike token prevented a later valid placeholder from resolving: %q", got)
	}
}

func TestSimulationKeepsEventNumberFormatting(t *testing.T) {
	project := viewdoc.NewProject()
	if err := project.SetLogic(nil, []viewdoc.EventDefinition{{Name: "numbers"}}, []viewdoc.LogicRule{{
		ID: "number-rule", Name: "Number rule", Enabled: true,
		Trigger:    viewdoc.LogicTrigger{Type: "event", Params: viewdoc.RawParams(map[string]any{"name": "numbers"})},
		Conditions: []viewdoc.LogicCondition{{Type: "equals", Left: "${event.count}", Right: "1e+06"}},
		Actions:    []viewdoc.LogicAction{{Type: "log", Params: viewdoc.RawParams(map[string]any{"message": "id=${event.id}"})}},
	}}); err != nil {
		t.Fatal(err)
	}
	report := simulateRules(project, "event", "", "numbers", `{"count":1000000,"id":1234567}`, "")
	if !report.Rules[0].Matched || report.Rules[0].Actions[0] != "Would log: id=1.234567e+06" {
		t.Fatalf("simulation must keep encoding/json number formatting: %+v", report.Rules[0])
	}
}

func TestSimulationReportsBadPayloadAndUnsupportedFeatures(t *testing.T) {
	project := simulatorFixture(t)
	if report := simulateRules(project, "event", "", "notes:changed", "{", ""); len(report.Diagnostics) == 0 || !strings.Contains(report.Diagnostics[0], "valid JSON") {
		t.Fatalf("invalid payload diagnostic missing: %+v", report)
	}
	services, events, rules, err := project.Logic()
	if err != nil {
		t.Fatal(err)
	}
	rules = append(rules,
		viewdoc.LogicRule{ID: "menu", Name: "Menu", Enabled: true, Trigger: viewdoc.LogicTrigger{Type: "menu"}},
		viewdoc.LogicRule{ID: "unsupported", Name: "Unsupported", Enabled: true, Trigger: viewdoc.LogicTrigger{Type: "timer"}, Actions: []viewdoc.LogicAction{{Type: "element.append"}}},
		viewdoc.LogicRule{ID: "unsupported-action", Name: "Unsupported action", Enabled: true, Trigger: viewdoc.LogicTrigger{Type: "element", Params: viewdoc.RawParams(map[string]any{"node": "heading", "dom": "click"})}, Actions: []viewdoc.LogicAction{{Type: "element.append"}}},
	)
	if err := project.SetLogic(services, events, rules); err != nil {
		t.Fatal(err)
	}
	report := simulateRules(project, "element", "heading", "", "{}", "")
	diagnostics := strings.Join(report.Diagnostics, "\n")
	for _, expected := range []string{"menu selection simulation is not supported", `trigger "timer" is unsupported`, `action "element.append"`} {
		if !strings.Contains(diagnostics, expected) {
			t.Fatalf("missing %q in diagnostics: %s", expected, diagnostics)
		}
	}
}

func TestChangingProjectLogicInvalidatesPreviousSimulation(t *testing.T) {
	doc, err := NewDocument(simulatorFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.runSimulation("element", "heading", "", "{}")
	if e.simulationReport == nil {
		t.Fatal("simulation setup failed")
	}
	if err := e.Document.edit("Change rule", func(next *Document) error {
		services, events, rules, err := next.Project.Logic()
		if err != nil {
			return err
		}
		rules[0].Name = "Renamed rule"
		return next.Project.SetLogic(services, events, rules)
	}); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if e.simulationReport != nil {
		t.Fatal("stale results remained after project logic changed")
	}
}

func TestSimulationIsDisabledForUnappliedLogicDraft(t *testing.T) {
	e := editorFixture(t)
	e.inspectorTab = "Logic"
	e.inspectorDirty = true
	e.Tick()
	e.logicDraft["rules"] = `[{"id":"draft-only","name":"Draft only","enabled":true,"trigger":{"type":"element","params":{"node":"heading","dom":"click"}},"actions":[]}]`
	e.inspectorDirty = true
	e.Tick()
	if !editorInfo(e, "logic:simulation:click").Disabled || !editorInfo(e, "logic:simulation:app-start").Disabled || !editorInfo(e, "logic:simulation:fire").Disabled {
		t.Fatal("simulation controls must wait for logic drafts to be applied and validated")
	}
	if editorInfo(e, "logic:simulation:pending").ID == "" {
		t.Fatal("unapplied draft guidance is missing")
	}
}

func TestAppStartSimulationButtonShowsActionsWithoutRunningThem(t *testing.T) {
	project := viewdoc.NewProject()
	rule := viewdoc.LogicRule{ID: "startup", Name: "Initialize", Enabled: true, Trigger: viewdoc.LogicTrigger{Type: "app.start"}, Actions: []viewdoc.LogicAction{{Type: "log", Params: viewdoc.RawParams(map[string]any{"message": "Ready"})}}}
	if err := project.SetLogic(nil, nil, []viewdoc.LogicRule{rule}); err != nil {
		t.Fatal(err)
	}
	doc, err := NewDocument(project)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.inspectorTab = "Logic"
	e.inspectorDirty = true
	e.Tick()
	activateInspectorAction(t, e, "logic:simulation:app-start")
	if e.Status != "Simulated app start · actions were not executed" || e.simulationReport == nil || !e.simulationReport.Rules[0].Matched {
		t.Fatalf("app-start simulation did not explain the rule: status=%q report=%+v", e.Status, e.simulationReport)
	}
	if e.Document.Dirty() {
		t.Fatal("app-start simulation dirtied the project")
	}
}

func TestSimulationDoesNotMutateDocumentAndResetClearsReport(t *testing.T) {
	doc, err := NewDocument(simulatorFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	before, err := json.Marshal(e.Document.Project)
	if err != nil {
		t.Fatal(err)
	}
	e.Document.Selected = "heading"
	e.inspectorTab = "Logic"
	e.inspectorDirty = true
	e.Tick()
	host := inspectorBody
	clickBounds, ok := e.UI.Bounds("logic:simulation:click")
	if !ok {
		t.Fatal("simulation controls were not mounted")
	}
	view, _ := e.UI.Bounds(host)
	if err := e.UI.ScrollTo(host, 0, clickBounds.Y-view.Y-20); err != nil {
		t.Fatal(err)
	}
	editorClick(t, e, "logic:simulation:click")
	if e.simulationReport == nil || !e.simulationReport.Rules[0].Matched {
		t.Fatal("selected-element simulation did not produce a result")
	}
	if !e.UI.FocusWidget("logic:simulation:payload") {
		t.Fatal("sample payload is not editable")
	}
	e.UI.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Meta: true})
	e.UI.TextInput(`{"kind":"created","id":"n-7"}`)
	e.Tick()
	if e.simulationPayload != `{"kind":"created","id":"n-7"}` {
		t.Fatalf("sample payload was not retained in isolated editor state: %q", e.simulationPayload)
	}
	fireBounds, ok := e.UI.Bounds("logic:simulation:fire")
	if !ok {
		t.Fatal("custom event simulation control missing")
	}
	view, _ = e.UI.Bounds(host)
	if fireBounds.Y+fireBounds.H > view.Y+view.H {
		if err := e.UI.ScrollTo(host, 0, fireBounds.Y-view.Y-20); err != nil {
			t.Fatal(err)
		}
		e.Tick()
	}
	editorClick(t, e, "logic:simulation:fire")
	if e.simulationReport == nil || !e.simulationReport.Rules[1].Matched {
		t.Fatalf("editable event payload did not drive the event rule: report=%+v status=%q payload=%q", e.simulationReport, e.Status, e.simulationPayload)
	}
	after, err := json.Marshal(e.Document.Project)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) || e.Document.Dirty() {
		t.Fatal("simulation mutated or dirtied the saved document")
	}
	resetBounds, _ := e.UI.Bounds("logic:simulation:reset")
	view, _ = e.UI.Bounds(host)
	if resetBounds.Y+resetBounds.H > view.Y+view.H {
		scrolled, err := e.UI.ScrollState(host)
		if err != nil {
			t.Fatal(err)
		}
		if err := e.UI.ScrollTo(host, 0, scrolled.Offset.Y+resetBounds.Y-view.Y-20); err != nil {
			t.Fatal(err)
		}
		e.Tick()
	}
	editorClick(t, e, "logic:simulation:reset")
	if e.simulationReport != nil || e.simulationPayload != "{}" || e.Document.Dirty() {
		t.Fatalf("reset did not clear isolated simulation state: report=%+v payload=%q dirty=%v", e.simulationReport, e.simulationPayload, e.Document.Dirty())
	}
}

func platformSimulationFixture(t *testing.T) *viewdoc.Project {
	t.Helper()
	project := viewdoc.NewProject()
	rules := make([]viewdoc.LogicRule, 0, len(constructorPlatformNames))
	for _, platform := range constructorPlatformNames {
		rules = append(rules, viewdoc.LogicRule{
			ID:      platform,
			Name:    platform,
			Enabled: true,
			Trigger: viewdoc.LogicTrigger{Type: "event", Params: viewdoc.RawParams(map[string]any{"name": "platform-check"})},
			Conditions: []viewdoc.LogicCondition{{
				Type: "platform",
				Left: platform,
			}},
			Actions: []viewdoc.LogicAction{{Type: "log", Params: viewdoc.RawParams(map[string]any{"message": platform})}},
		})
	}
	if err := project.SetLogic(nil, []viewdoc.EventDefinition{{Name: "platform-check"}}, rules); err != nil {
		t.Fatal(err)
	}
	return project
}

func TestSimulationPlatformConditionsFollowSelectedTarget(t *testing.T) {
	for _, target := range []string{"macos", "windows", "linux"} {
		t.Run(target, func(t *testing.T) {
			report := simulateRules(platformSimulationFixture(t), "event", "", "platform-check", "{}", target)
			if len(report.Rules) != len(constructorPlatformNames) {
				t.Fatalf("unexpected rules: %+v", report.Rules)
			}
			for _, rule := range report.Rules {
				if rule.Name == target && !rule.Matched {
					t.Fatalf("%s target did not match its platform condition: %+v", target, report)
				}
				if rule.Name != target && rule.Matched {
					t.Fatalf("%s target unexpectedly matched rule %q: %+v", target, rule.Name, report)
				}
			}
			if len(report.Diagnostics) != 0 {
				t.Fatalf("unexpected diagnostics: %+v", report.Diagnostics)
			}
		})
	}
}

func TestDefaultSimulationPlatformMapsTheCurrentHost(t *testing.T) {
	want := map[string]string{
		"darwin":  "macos",
		"windows": "windows",
		"linux":   "linux",
		"ios":     "ios",
		"android": "android",
	}[runtime.GOOS]
	if want == "" {
		want = "linux"
	}
	if got := defaultSimulationPlatform(); got != want {
		t.Fatalf("default simulation platform = %q, want %q for host %q", got, want, runtime.GOOS)
	}
	if got := defaultSimulationPlatform(); !viewdoc.SupportedLogicPlatform(got) {
		t.Fatalf("default simulation platform %q is not a Constructor platform", got)
	}
	if got := constructorPlatformForHost("darwin"); got != "macos" {
		t.Fatalf("darwin host should map to macos, got %q", got)
	}
}

func TestSimulationPlatformSelectorIsEditorOnlyAndChangesResults(t *testing.T) {
	doc, err := NewDocument(platformSimulationFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.inspectorTab = "Logic"
	e.inspectorDirty = true
	e.Tick()
	before, err := json.Marshal(e.Document.Project)
	if err != nil {
		t.Fatal(err)
	}
	selected, ok := e.UI.SelectValue("logic:simulation:platform")
	if !ok || selected != defaultSimulationPlatform() {
		t.Fatalf("target platform selector = %q (mounted=%v), want host default %q", selected, ok, defaultSimulationPlatform())
	}

	if err := e.UI.OpenSelect("logic:simulation:platform"); err != nil {
		t.Fatal(err)
	}
	e.UI.KeyDown(fluidui.KeyHome, false)
	e.UI.KeyDown(fluidui.KeyDown, false)
	e.UI.KeyDown(fluidui.KeyEnter, false)
	if selected, _ := e.UI.SelectValue("logic:simulation:platform"); selected != "windows" {
		t.Fatalf("target platform selector did not select windows: %q", selected)
	}
	if e.simulationPlatform != "windows" {
		t.Fatalf("editor target platform = %q, want windows", e.simulationPlatform)
	}
	e.Tick()
	if e.simulationReport != nil {
		t.Fatal("changing the target platform did not invalidate the old simulation")
	}

	e.runSimulation("event", "", "platform-check", "{}")
	if e.simulationReport == nil {
		t.Fatal("simulation did not run with the selected target")
	}
	matched := map[string]bool{}
	for _, rule := range e.simulationReport.Rules {
		matched[rule.Name] = rule.Matched
	}
	if !matched["windows"] || matched["macos"] || matched["linux"] {
		t.Fatalf("platform conditions did not follow the selected target: %+v", e.simulationReport.Rules)
	}
	after, err := json.Marshal(e.Document.Project)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) || e.Document.Dirty() {
		t.Fatal("changing the simulation target mutated or dirtied the saved document")
	}

	host := inspectorBody
	resetBounds, ok := e.UI.Bounds("logic:simulation:reset")
	if !ok {
		t.Fatal("simulation reset control missing")
	}
	view, _ := e.UI.Bounds(host)
	if resetBounds.Y+resetBounds.H > view.Y+view.H {
		scrolled, err := e.UI.ScrollState(host)
		if err != nil {
			t.Fatal(err)
		}
		if err := e.UI.ScrollTo(host, 0, scrolled.Offset.Y+resetBounds.Y-view.Y-20); err != nil {
			t.Fatal(err)
		}
		e.Tick()
	}
	editorClick(t, e, "logic:simulation:reset")
	if e.simulationPlatform != defaultSimulationPlatform() {
		t.Fatalf("reset target platform = %q, want host default %q; status=%q reset=%+v", e.simulationPlatform, defaultSimulationPlatform(), e.Status, editorInfo(e, "logic:simulation:reset"))
	}
	if e.simulationReport != nil || e.Document.Dirty() {
		t.Fatalf("reset did not clear editor-only simulation state: report=%+v dirty=%v", e.simulationReport, e.Document.Dirty())
	}
}

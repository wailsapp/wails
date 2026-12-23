package constructor

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

func TestLogicInspectorAppliesAndNavigatesReferenceIssues(t *testing.T) {
	e := editorFixture(t)
	e.inspectorTab = "Logic"
	e.logicDraft = map[string]string{
		"services": `[{"id":"Notes","methods":[{"name":"Save"}]}]`,
		"events":   `[{"name":"notes:saved","futureEvent":"preserve"}]`,
		"rules":    `[{"id":"save","name":"Save button","enabled":true,"trigger":{"type":"element","params":{"node":"save","dom":"click"}},"actions":[{"type":"service.call","params":{"service":"Notes","method":"Delete"}}],"futureRule":{"revision":3}}]`,
	}
	e.inspectorDirty = true
	e.Tick()
	if editorInfo(e, "logic:apply").ID == "" {
		t.Fatalf("Logic inspector tab was not mounted: status=%s tab=%s", e.Status, e.inspectorTab)
	}
	activateInspectorAction(t, e, "logic:apply")
	if len(e.LogicIssues) != 1 || !strings.Contains(e.LogicIssues[0].Message, "Delete") {
		t.Fatalf("logic references were not validated: %+v status=%s", e.LogicIssues, e.Status)
	}
	if !strings.Contains(string(e.Document.Project.Extra["events"]), "futureEvent") || !strings.Contains(string(e.Document.Project.Extra["rules"]), "futureRule") {
		t.Fatal("unrelated nested fields did not survive applying logic")
	}
	activateInspectorAction(t, e, "logic:issue:0")
	if e.Document.Selected != "save" || e.inspectorTab != "Logic" {
		t.Fatalf("reference issue did not navigate to the affected element: selected=%s tab=%s", e.Document.Selected, e.inspectorTab)
	}
}

func TestLogicStarterBuildsElementServiceAndEventRules(t *testing.T) {
	e := editorFixture(t)
	services := []viewdoc.ServiceReference{{ID: "Notes", Methods: []viewdoc.ServiceMethod{{Name: "Save"}}}}
	events := []viewdoc.EventDefinition{{Name: "notes:saved"}}
	if err := e.Document.Project.SetLogic(services, events, nil); err != nil {
		t.Fatal(err)
	}
	e.Document.Selected = "save"
	e.addLogicStarter("service.call")
	e.addLogicStarter("event")
	e.addLogicStarter("app.start")
	_, _, rules, err := e.Document.Project.Logic()
	if err != nil || len(rules) != 3 {
		t.Fatalf("starter rules missing: %+v %v", rules, err)
	}
	if viewdoc.StringParam(rules[0].Trigger.Params, "node") != "save" || viewdoc.StringParam(rules[0].Actions[0].Params, "service") != "Notes" || viewdoc.StringParam(rules[0].Actions[0].Params, "method") != "Save" {
		t.Fatalf("service starter did not target the selected element: %+v", rules[0])
	}
	if rules[1].Trigger.Type != "event" || viewdoc.StringParam(rules[1].Trigger.Params, "name") != "notes:saved" {
		t.Fatalf("event starter did not use the declared event: %+v", rules[1])
	}
	if rules[2].Trigger.Type != "app.start" || !rules[2].Enabled || len(rules[2].Actions) != 1 || rules[2].Actions[0].Type != "log" {
		t.Fatalf("app-start starter was not enabled with a supported action: %+v", rules[2])
	}
	if len(e.Document.undo) == 0 {
		t.Fatal("logic starter should be undoable")
	}
}

func TestLogicInspectorCanAddAppStartRuleWithoutSelectedElement(t *testing.T) {
	e := editorFixture(t)
	e.inspectorTab = "Logic"
	e.inspectorDirty = true
	e.Tick()
	if editorInfo(e, "logic:add-app-start-rule").ID == "" {
		t.Fatal("app-start rule action is missing from the Logic inspector")
	}
	activateInspectorAction(t, e, "logic:add-app-start-rule")
	_, _, rules, err := e.Document.Project.Logic()
	if err != nil || len(rules) != 1 || rules[0].Trigger.Type != "app.start" || !rules[0].Enabled {
		t.Fatalf("app-start rule was not added from the Logic inspector: rules=%+v err=%v", rules, err)
	}
}

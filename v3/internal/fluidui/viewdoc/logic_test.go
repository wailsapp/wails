package viewdoc

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestLogicMetadataRoundTripsUnknownFields(t *testing.T) {
	raw := `{"id":"notes","name":"Notes","package":"app","methods":[{"name":"Save","futureMethod":{"revision":2}}],"futureService":{"keep":true}}`
	var service ServiceReference
	if err := json.Unmarshal([]byte(raw), &service); err != nil {
		t.Fatal(err)
	}
	service.Name = "Notes service"
	encoded, err := json.Marshal(service)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"futureService":{"keep":true}`, `"futureMethod":{"revision":2}`, `"name":"Notes service"`} {
		if !strings.Contains(string(encoded), want) {
			t.Fatalf("unknown metadata was lost (%s): %s", want, encoded)
		}
	}

	project := NewProject()
	project.Extra["unrelated"] = json.RawMessage(`{"opaque":[1,2,3]}`)
	if err := project.SetLogic([]ServiceReference{service}, []EventDefinition{{Name: "notes:saved", Extra: map[string]json.RawMessage{"vendor": json.RawMessage(`"kept"`)}}}, nil); err != nil {
		t.Fatal(err)
	}
	if string(project.Extra["unrelated"]) != `{"opaque":[1,2,3]}` || !strings.Contains(string(project.Extra["events"]), `"vendor":"kept"`) {
		t.Fatalf("project metadata was not preserved: %#v", project.Extra)
	}

	var rule LogicRule
	if err := json.Unmarshal([]byte(`{"id":"r","name":"R","enabled":true,"trigger":{"type":"event","params":{"name":"notes:saved","counter":9007199254740993}},"actions":[{"type":"event.emit","params":{"name":"notes:saved","opaque":9007199254740995}}]}`), &rule); err != nil {
		t.Fatal(err)
	}
	encoded, err = json.Marshal(rule)
	if err != nil || !strings.Contains(string(encoded), "9007199254740993") || !strings.Contains(string(encoded), "9007199254740995") {
		t.Fatalf("unknown numeric rule data was changed: %s (%v)", encoded, err)
	}
}

func TestLogicConditionsRoundTripUnknownFields(t *testing.T) {
	var condition LogicCondition
	if err := json.Unmarshal([]byte(`{"type":"equals","left":"${event.id}","right":"42","futureCondition":{"mode":"strict"}}`), &condition); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(condition)
	if err != nil || !strings.Contains(string(encoded), `"futureCondition":{"mode":"strict"}`) {
		t.Fatalf("condition metadata was not preserved: %s (%v)", encoded, err)
	}
}

func TestValidateLogicReportsUnsupportedAndIncompleteConditions(t *testing.T) {
	project := NewProject()
	rule := LogicRule{ID: "filtered", Name: "Filtered", Conditions: []LogicCondition{{Type: "greater", Left: "${event.count}"}, {Type: "contains", Left: "${event.label}"}}}
	if err := project.SetLogic(nil, nil, []LogicRule{rule}); err != nil {
		t.Fatal(err)
	}
	issues := project.ValidateLogic()
	if len(issues) != 2 {
		t.Fatalf("expected unsupported operator and missing comparison issues, got %+v", issues)
	}
	for _, phrase := range []string{"unsupported operator", "needs a comparison value"} {
		found := false
		for _, issue := range issues {
			found = found || strings.Contains(issue.Message, phrase)
		}
		if !found {
			t.Fatalf("missing actionable %q diagnostic: %+v", phrase, issues)
		}
	}
}

func TestValidateLogicFindsMissingReferencesAndTargetsElement(t *testing.T) {
	project := NewProject()
	services := []ServiceReference{{ID: "Notes", Methods: []ServiceMethod{{Name: "Save"}}}}
	events := []EventDefinition{{Name: "notes:saved"}}
	rules := []LogicRule{{ID: "save", Name: "Save button", Enabled: true,
		Trigger: LogicTrigger{Type: "element", Params: RawParams(map[string]any{"node": "save", "dom": "click"})},
		Actions: []LogicAction{{Type: "service.call", Params: RawParams(map[string]any{"service": "Notes", "method": "Delete"})}, {Type: "event.emit", Params: RawParams(map[string]any{"name": "notes:removed"})}},
	}}
	if err := project.SetLogic(services, events, rules); err != nil {
		t.Fatal(err)
	}
	issues := project.ValidateLogic()
	if len(issues) != 2 || issues[0].NodeID != "save" || issues[1].NodeID != "save" {
		t.Fatalf("expected actionable issues on the element, got %+v", issues)
	}
	if !strings.Contains(issues[0].Message, "method") || !strings.Contains(issues[1].Message, "event") {
		t.Fatalf("missing actionable messages: %+v", issues)
	}
}

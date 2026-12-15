package constructor

import (
	"encoding/json"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestLogicConditionEditorAddsReordersAndRemovesTypedConditions(t *testing.T) {
	e := editorFixture(t)
	e.inspectorTab = "Logic"
	e.logicDraft = map[string]string{
		"services": "[]",
		"events":   "[]",
		"rules":    `[{"id":"filtered","name":"Filtered","enabled":true,"trigger":{"type":"event","params":{"name":"changed"}},"conditions":[{"type":"equals","left":"${event.kind}","right":"created","futureCondition":{"keep":true}},{"type":"truthy","left":"${event.id}"}],"actions":[],"futureRule":{"keep":true}}]`,
	}
	e.inspectorDirty = true
	e.Tick()
	if editorInfo(e, "logic:condition:0:0:operator").ID == "" || editorInfo(e, "logic:condition:0:0:left").ID == "" {
		t.Fatalf("structured condition controls were not mounted: %s", e.Status)
	}
	left := "logic:condition:0:0:left"
	if !e.UI.FocusWidget(left) {
		t.Fatal("condition value input could not be focused")
	}
	e.UI.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Control: true})
	e.UI.TextInput("${event.status}")
	e.Tick()
	if info := editorInfo(e, left); !info.Focused || info.Text != "${event.status}" {
		t.Fatalf("editing a condition lost input focus: %+v", info)
	}
	activateInspectorAction(t, e, "logic:condition:0:add")
	var rules []viewdoc.LogicRule
	if err := json.Unmarshal([]byte(e.logicDraft["rules"]), &rules); err != nil {
		t.Fatal(err)
	}
	if len(rules[0].Conditions) != 3 || rules[0].Conditions[2].Type != "equals" || rules[0].Conditions[0].Left != "${event.status}" {
		t.Fatalf("Add condition did not update the structured draft: %+v", rules[0].Conditions)
	}
	activateInspectorAction(t, e, "logic:condition:0:2:up")
	if err := json.Unmarshal([]byte(e.logicDraft["rules"]), &rules); err != nil {
		t.Fatal(err)
	}
	if rules[0].Conditions[1].Type != "equals" || rules[0].Conditions[1].Left != "${event}" {
		t.Fatalf("Move up did not reorder conditions: %+v", rules[0].Conditions)
	}
	activateInspectorAction(t, e, "logic:condition:0:1:remove")
	if err := json.Unmarshal([]byte(e.logicDraft["rules"]), &rules); err != nil {
		t.Fatal(err)
	}
	if len(rules[0].Conditions) != 2 || rules[0].Conditions[0].Extra["futureCondition"] == nil || rules[0].Extra["futureRule"] == nil {
		t.Fatalf("Remove condition lost unrelated project metadata: %+v", rules[0])
	}
}

package viewgen

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

func rulesObject() *dataobject.Object {
	action := func(text string) json.RawMessage { return json.RawMessage(text) }
	return &dataobject.Object{Name: "Task", File: "task", Rules: []dataobject.Rule{
		{ID: "a", On: []string{"create"}, Actions: []json.RawMessage{action(`{"type":"log","params":{"message":"a"}}`)}},
		{ID: "b", On: []string{"update"}, Actions: []json.RawMessage{action(`{"type":"log","params":{"message":"b"}}`), action(`{"disabled":true,"params":{"message":"c"},"type":"log"}`)}},
		{ID: "c", On: []string{"delete"}, Actions: []json.RawMessage{action(`{"type":"log","params":{"message":"d"}}`)}},
	}}
}

func ruleIDs(object *dataobject.Object) []string {
	var ids []string
	for _, rule := range object.Rules {
		ids = append(ids, rule.ID)
	}
	return ids
}

func TestApplyMoveRuleMovesWithinTheList(t *testing.T) {
	object := rulesObject()
	if err := ApplyMoveRule(object, "c", -1); err != nil {
		t.Fatal(err)
	}
	if got := ruleIDs(object); !slices.Equal(got, []string{"a", "c", "b"}) {
		t.Fatalf("moved up: %v", got)
	}
	if err := ApplyMoveRule(object, "a", 1); err != nil {
		t.Fatal(err)
	}
	if got := ruleIDs(object); !slices.Equal(got, []string{"c", "a", "b"}) {
		t.Fatalf("moved down: %v", got)
	}
	if err := ApplyMoveRule(object, "c", -1); err == nil {
		t.Fatal("the first rule moved up")
	}
	if err := ApplyMoveRule(object, "b", 1); err == nil {
		t.Fatal("the last rule moved down")
	}
	if err := ApplyMoveRule(object, "nope", 1); err == nil {
		t.Fatal("a rule that is not there moved")
	}
}

func TestApplySwitchRuleTurnsEveryActionOffAndOn(t *testing.T) {
	object := rulesObject()
	if !RuleOn(object.Rules[1]) {
		t.Fatal("a rule with one action on reads as off")
	}
	if err := ApplySwitchRule(object, "b", false); err != nil {
		t.Fatal(err)
	}
	if RuleOn(object.Rules[1]) {
		t.Fatal("a rule switched off still runs")
	}
	want := []string{`{"disabled":true,"params":{"message":"b"},"type":"log"}`, `{"disabled":true,"params":{"message":"c"},"type":"log"}`}
	for i, raw := range object.Rules[1].Actions {
		if string(raw) != want[i] {
			t.Fatalf("action %d off: %s, want %s", i+1, raw, want[i])
		}
	}
	if err := ApplySwitchRule(object, "b", true); err != nil {
		t.Fatal(err)
	}
	for i, raw := range object.Rules[1].Actions {
		if string(raw) != `{"params":{"message":"`+string(rune('b'+i))+`"},"type":"log"}` {
			t.Fatalf("action %d on: %s", i+1, raw)
		}
	}
	if err := ApplySwitchRule(object, "nope", true); err == nil {
		t.Fatal("a rule that is not there switched")
	}
}

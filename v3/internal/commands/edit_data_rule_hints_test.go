package commands

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// A rule whose condition compares with nothing never runs, so an agent's is refused
// with the condition it meant: "is not empty" is truthy, and that rule does run, for a
// record with the value and not for one without. Nothing is written for a refusal.
func TestAnEmptyComparisonPointsToTruthy(t *testing.T) {
	inProcessDataLogic(t)
	inProcessSimulate(t)
	server, root := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	_, err := newObject(root, "booking", []viewgen.FieldSpec{{Name: "Name", Type: "string"}, {Name: "Note", Type: "string"}})
	require.NoError(t, err)
	before := viewFiles(t, root)
	rule := func(condition map[string]any) error {
		_, _, err := server.dataSetRule(ctx, nil, mcpDataRuleInput{mcpAuthInput: auth, Object: "booking", Rule: mcpDataRule{Name: "Noted", On: []string{"create"},
			Conditions: []any{condition},
			Actions:    []any{map[string]any{"type": "log", "params": map[string]any{"message": "noted ${event.name}"}}}}})
		return err
	}
	for _, test := range []struct {
		condition map[string]any
		said      string
	}{
		{map[string]any{"type": "notEquals", "left": "${event.note}", "right": ""},
			`condition 1: notEquals with nothing to compare with never runs, as the application skips the rule until right has a value. To run only when ${event.note} is not empty, use {"type": "truthy", "left": "${event.note}"}`},
		{map[string]any{"type": "notEquals", "left": "${event.note}"}, `use {"type": "truthy", "left": "${event.note}"}`},
		{map[string]any{"type": "equals", "left": "${event.note}", "right": " "}, `A condition cannot test that a value is empty; {"type": "truthy", "left": "${event.note}"} tests that it has one`},
		{map[string]any{"type": "contains", "left": "${event.note}", "right": ""}, "give the text it must contain"},
		{map[string]any{"type": "truthy", "left": ""}, "has no left, the value it tests"},
	} {
		err := rule(test.condition)
		require.Error(t, err, "%v", test.condition)
		require.Contains(t, err.Error(), test.said)
		require.Equal(t, before, viewFiles(t, root), "%v was written", test.condition)
	}
	require.NoError(t, rule(map[string]any{"type": "truthy", "left": "${event.note}"}))
	for note, runs := range map[string]bool{"Window seat": true, "": false} {
		_, sim, err := server.dataSimulate(ctx, nil, mcpDataSimulateInput{Object: "booking", Write: "create", Values: map[string]any{"name": "Ada", "note": note}})
		require.NoError(t, err)
		require.Equal(t, runs, len(sim["rules"].([]any)) == 1, "a note of %q: %v", note, sim)
	}
}

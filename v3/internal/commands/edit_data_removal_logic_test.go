package commands

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// A computed value that a rule of its object reads is not removed, with force or
// without, by the tool or the CLI, as the application could no longer run the rule;
// nothing is written. Once the rule has gone, the value goes.
func TestAComputedValueARuleReadsIsNotRemoved(t *testing.T) {
	inProcessDataLogic(t)
	server, root := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	_, err := newObject(root, "product", []viewgen.FieldSpec{{Name: "Qty", Type: "int"}})
	require.NoError(t, err)
	_, _, err = server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "product", Name: "Value", Expr: "qty * 2"})
	require.NoError(t, err)
	_, _, err = server.dataSetRule(ctx, nil, mcpDataRuleInput{mcpAuthInput: auth, Object: "product", Rule: mcpDataRule{Name: "Big", On: []string{"create"},
		Conditions: []any{map[string]any{"type": "equals", "left": "${event.value}", "right": "4"}},
		Actions:    []any{map[string]any{"type": "notification.send", "params": map[string]any{"title": "A big order"}}}}})
	require.NoError(t, err)
	before := viewFiles(t, root)
	for _, force := range []bool{false, true} {
		_, _, err = server.dataRemoveComputed(ctx, nil, mcpDataRemoveComputedInput{mcpAuthInput: auth, Object: "product", Name: "Value", Force: force})
		require.ErrorContains(t, err, "a computed value, a rule or a schedule uses Value")
		require.ErrorContains(t, err, "${event.value} reads nothing")
		require.Equal(t, before, viewFiles(t, root), "the tool removed a value a rule reads, force %v", force)
	}
	t.Chdir(root)
	said := stderrOf(t, func() error {
		return EditDataRemoveComputed(&EditDataRemoveComputedOptions{Force: true}, "product", "Value")
	})
	require.Contains(t, said, "a computed value, a rule or a schedule uses Value")
	require.Equal(t, before, viewFiles(t, root), "the CLI removed a value a rule reads")

	_, _, err = server.dataRemoveRule(ctx, nil, mcpDataNamedInput{mcpAuthInput: auth, Object: "product", Name: "big"})
	require.NoError(t, err)
	_, _, err = server.dataRemoveComputed(ctx, nil, mcpDataRemoveComputedInput{mcpAuthInput: auth, Object: "product", Name: "Value"})
	require.NoError(t, err, "with nothing to read it, nothing stops it")
}

// A removal is not blamed for a check that fails whatever is removed: a rule already
// broken in the data file, or a check that cannot start. The refusal says what is
// wrong, and does not tell the person to change logic that does not read the field.
func TestARemovalIsNotBlamedForACheckThatFailsAnyway(t *testing.T) {
	inProcessDataLogic(t)
	_, root := dataMCPProject(t)
	data := filepath.Join(root, viewsDirectory, "data")
	require.NoError(t, os.MkdirAll(data, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(data, "product.data.json"), []byte(`{"version": 1, "name": "Product", "table": "products", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "qty", "name": "Qty", "type": "int"}, {"id": "note", "name": "Note", "type": "string"}],
	  "computed": [{"id": "value", "name": "Value", "expr": "qty * 2"}],
	  "rules": [{"id": "broken", "name": "Broken", "on": ["create"], "conditions": [{"type": "equals", "left": "${event.gone}", "right": "1"}],
	    "actions": [{"type": "notification.send", "params": {"title": "Gone"}}]}]}`), 0o644))
	before := viewFiles(t, root)
	_, err := removeField(root, "product", "note", false)
	require.ErrorContains(t, err, "${event.gone} reads nothing")
	require.NotContains(t, err.Error(), "uses Note", "the rule was broken before Note went")
	_, err = removeComputed(root, "product", "Value", false)
	require.ErrorContains(t, err, "${event.gone} reads nothing")
	require.NotContains(t, err.Error(), "uses Value")
	require.Equal(t, before, viewFiles(t, root))

	// With no go to run the check, the check is what failed.
	dataLogicTool = func(string, string, []byte) ([]byte, error) {
		return nil, &os.PathError{Op: "exec", Path: "go", Err: os.ErrNotExist}
	}
	_, err = removeField(root, "product", "note", false)
	require.ErrorIs(t, err, os.ErrNotExist)
	require.NotContains(t, err.Error(), "uses Note")
	require.Equal(t, before, viewFiles(t, root))
}

// Sample records that cannot be made say why, even when the tool said nothing, as
// when go is not there to run it.
func TestSampleRecordsThatCannotBeMadeSayWhy(t *testing.T) {
	_, root := dataMCPProject(t)
	_, err := newObject(root, "product", []viewgen.FieldSpec{{Name: "Name", Type: "string"}})
	require.NoError(t, err)
	t.Setenv("PATH", t.TempDir())
	_, err = suggestSamples(root, "product", 3, nil)
	require.ErrorContains(t, err, "could not make sample records")
	require.ErrorContains(t, err, "executable file not found")
}

// JSON given to the CLI is refused with anything after it, a closing bracket
// included, and nothing is written; space after it is not anything.
func TestDataJSONWithAnythingAfterItIsRefused(t *testing.T) {
	for _, text := range []string{
		`{"on": ["create"], "actions": []} {}`,
		`{"on": ["create"], "actions": []}}`,
		`{"on": ["create"], "actions": []}]`,
		`{"on": ["create"], "actions": []},`,
	} {
		var into map[string]any
		require.ErrorContains(t, readDataJSON(text, &into), "there is more after it", text)
	}
	var into map[string]any
	require.NoError(t, readDataJSON("{\"on\": [\"create\"]} \r\n\t", &into))

	inProcessDataLogic(t)
	_, root := dataMCPProject(t)
	_, err := newObject(root, "product", []viewgen.FieldSpec{{Name: "Name", Type: "string"}})
	require.NoError(t, err)
	before := viewFiles(t, root)
	t.Chdir(root)
	said := stderrOf(t, func() error {
		return EditDataRule("product", `{"name": "Say hello", "on": ["create"], "actions": [{"type": "notification.send", "params": {"title": "Added"}}]}}`)
	})
	require.Contains(t, said, "there is more after it")
	require.Equal(t, before, viewFiles(t, root), "a rule with more after it was written")
}

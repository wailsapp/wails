package commands

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/features"
)

// ruleOrderFiles are customers with a tier and orders for a customer, which have no
// computed value but a rule that reads the customer's tier through the reference.
var ruleOrderFiles = map[string]string{
	"customer.data.json": `{"version": 1, "name": "Customer", "table": "customers", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "name", "name": "Name", "type": "string"},
	  {"id": "tier", "name": "Tier", "type": "string"}]}`,
	"order.data.json": `{"version": 1, "name": "Order", "table": "orders", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "customer", "name": "Customer", "type": "string", "references": "customer", "display": "name"}],
	  "rules": [{"id": "gold", "name": "A gold customer's order", "on": ["create"],
	    "conditions": [{"type": "equals", "left": "${event.customer.tier}", "right": "Gold"}],
	    "actions": [{"type": "notification.send", "params": {"title": "A gold order"}}]}]}`,
}

// Taking away a reference that a rule reads through is refused by the tool and the
// CLI, as one a computed value reads through is, naming the rule, and nothing is
// written: the gold rule reads customer.tier.
func TestTakingAwayAReferenceARuleReadsIsRefused(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	inProcessDataLogic(t)
	server, root := dataMCPProject(t)
	data := filepath.Join(root, viewsDirectory, "data")
	require.NoError(t, os.MkdirAll(data, 0o755))
	for file, content := range ruleOrderFiles {
		require.NoError(t, os.WriteFile(filepath.Join(data, file), []byte(content), 0o644))
	}
	before := viewFiles(t, root)
	_, _, err := server.dataSetField(context.Background(), nil, mcpDataSetFieldInput{mcpAuthInput: mcpAuthInput{Token: "test"}, Object: "order", Field: "customer", References: strPtr("")})
	require.ErrorContains(t, err, "rule gold")
	require.ErrorContains(t, err, "${event.customer.tier} reads nothing: Customer is a value of its own")
	require.Equal(t, before, viewFiles(t, root), "the tool wrote an order whose rule reads nothing")

	working, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(root))
	t.Cleanup(func() { _ = os.Chdir(working) })
	said := stderrOf(t, func() error {
		return EditDataSetField(&EditDataSetFieldOptions{Clear: "references"}, "order", "customer")
	})
	require.Contains(t, said, "rule gold, condition 1: ${event.customer.tier} reads nothing")
	require.Equal(t, before, viewFiles(t, root), "the CLI wrote an order whose rule reads nothing")
}

// stderrOf is what run says on stderr, which must refuse.
func stderrOf(t *testing.T, run func() error) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	was := os.Stderr
	os.Stderr = writer
	failed := run()
	os.Stderr = was
	require.NoError(t, writer.Close())
	said, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.Error(t, failed)
	return string(said)
}

// A field that another object's rule reads through a reference is not removed, with
// force or without, by the tool or the CLI, and nor is the reference it is read
// through taken away from the object between: the order's rule reads
// ${event.customer.tier}, and the visit's ${event.customer.region.name}. Nothing is
// written.
func TestAFieldAnotherObjectsRuleReadsIsNotTakenAway(t *testing.T) {
	inProcessDataLogic(t)
	server, root := dataMCPProject(t)
	data := filepath.Join(root, viewsDirectory, "data")
	require.NoError(t, os.MkdirAll(data, 0o755))
	files := map[string]string{
		"customer.data.json": `{"version": 1, "name": "Customer", "table": "customers", "fields": [
		  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "name", "name": "Name", "type": "string"},
		  {"id": "tier", "name": "Tier", "type": "string"},
		  {"id": "region", "name": "Region", "type": "string", "references": "region", "display": "name"}]}`,
		"region.data.json": `{"version": 1, "name": "Region", "table": "regions", "fields": [
		  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "name", "name": "Name", "type": "string"}]}`,
		"order.data.json": ruleOrderFiles["order.data.json"],
		"visit.data.json": `{"version": 1, "name": "Visit", "table": "visits", "fields": [
		  {"id": "id", "name": "ID", "type": "int", "key": true},
		  {"id": "customer", "name": "Customer", "type": "string", "references": "customer", "display": "name"}],
		  "rules": [{"id": "north", "name": "A visit in the north", "on": ["create"],
		    "conditions": [{"type": "equals", "left": "${event.customer.region.name}", "right": "North"}],
		    "actions": [{"type": "notification.send", "params": {"title": "A northern visit"}}]}]}`,
	}
	for file, content := range files {
		require.NoError(t, os.WriteFile(filepath.Join(data, file), []byte(content), 0o644))
	}
	before := viewFiles(t, root)
	auth := mcpAuthInput{Token: "test"}
	for _, force := range []bool{false, true} {
		_, _, err := server.dataRemoveField(context.Background(), nil, mcpDataRemoveFieldInput{mcpAuthInput: auth, Object: "customer", Field: "tier", Force: force})
		require.ErrorContains(t, err, "uses Tier")
		require.ErrorContains(t, err, "order.data.json: rule gold, condition 1: ${event.customer.tier} reads nothing")
		require.Equal(t, before, viewFiles(t, root), "the tool removed a field the order's rule reads, force %v", force)
	}
	_, _, err := server.dataSetField(context.Background(), nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "customer", Field: "region", References: strPtr("")})
	require.ErrorContains(t, err, "visit.data.json: rule north")
	require.Equal(t, before, viewFiles(t, root), "the tool took away the reference the visit's rule reads through")

	t.Chdir(root)
	said := stderrOf(t, func() error {
		return EditDataRemoveField(&EditDataRemoveFieldOptions{Force: true}, "customer", "tier")
	})
	require.Contains(t, said, "order.data.json: rule gold")
	said = stderrOf(t, func() error {
		return EditDataSetField(&EditDataSetFieldOptions{Clear: "references"}, "customer", "region")
	})
	require.Contains(t, said, "visit.data.json: rule north")
	require.Equal(t, before, viewFiles(t, root), "the CLI took away what another object's rule reads")
}

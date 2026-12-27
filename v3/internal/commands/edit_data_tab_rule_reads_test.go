package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// tabRuleReadsFiles are customers in regions, with points worked out that their own
// welcome rule reads by ID, orders whose rule reads a customer's tier through the
// reference, and visits whose rule reads a customer's region's name through two.
var tabRuleReadsFiles = map[string]string{
	"customer.data.json": `{"version": 1, "name": "Customer", "table": "customers", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "name", "name": "Name", "type": "string"},
	  {"id": "tier", "name": "Tier", "type": "string"}, {"id": "visits", "name": "Visits", "type": "int"},
	  {"id": "region", "name": "Region", "type": "string", "references": "region", "display": "name"}],
	  "computed": [{"id": "points", "name": "Points", "expr": "visits * 10"}],
	  "rules": [{"id": "welcome", "name": "A customer with points", "on": ["update"],
	    "conditions": [{"type": "equals", "left": "${event.before.points}", "right": "0"}],
	    "actions": [{"type": "notification.send", "params": {"title": "Welcome"}}]}]}`,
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

// Constructor's Data tab and the CLI refuse the same changes to what a rule reads,
// each naming the rule, and neither writes anything: removing the customer's tier,
// which an order's rule reads through its reference; removing the customer's points,
// which its own rule reads by ID; and taking away the customer's region, which a
// visit's rule reads a region's name through. The Data tab's side is the viewgen call
// it makes (editor_data_objects.go, editor_data_names.go, editor_data_references.go).
func TestTheDataTabAndTheCLIKeepWhatARuleReads(t *testing.T) {
	inProcessDataLogic(t)
	_, tab := dataMCPProject(t)
	_, cli := dataMCPProject(t)
	for _, root := range []string{tab, cli} {
		data := filepath.Join(root, viewsDirectory, dataobject.Folder)
		require.NoError(t, os.MkdirAll(data, 0o755))
		for file, content := range tabRuleReadsFiles {
			require.NoError(t, os.WriteFile(filepath.Join(data, file), []byte(content), 0o644))
		}
	}
	tabViews := filepath.Join(tab, viewsDirectory)
	tabBefore, cliBefore := viewFiles(t, tab), viewFiles(t, cli)
	t.Chdir(cli)
	for _, c := range []struct {
		name  string
		tab   func() error
		cli   func() error
		names []string
	}{
		{"the customer's tier", func() error {
			_, err := viewgen.RemoveField(tabViews, "customer", "Tier", false, nil)
			return err
		}, func() error {
			return EditDataRemoveField(&EditDataRemoveFieldOptions{}, "customer", "Tier")
		}, []string{"order.data.json", "rule gold", "condition 1", "Tier"}},
		{"the customer's points", func() error {
			_, err := viewgen.RemoveComputed(tabViews, "customer", "Points", false)
			return err
		}, func() error {
			return EditDataRemoveComputed(&EditDataRemoveComputedOptions{}, "customer", "Points")
		}, []string{"customer.data.json", "rule welcome", "condition 1", "Points"}},
		{"the customer's region", func() error {
			none := ""
			objects, err := viewgen.Objects(tabViews)
			if err != nil {
				return err
			}
			settings, err := viewgen.FieldSettings{References: &none, Display: &none}.WithReferenceTarget(objects)
			if err != nil {
				return err
			}
			_, err = viewgen.UpdateObject(tabViews, "customer", func(object *dataobject.Object) error {
				return viewgen.ApplyFieldSettings(object, "region", settings)
			})
			return err
		}, func() error {
			return EditDataSetField(&EditDataSetFieldOptions{Clear: "references"}, "customer", "region")
		}, []string{"visit.data.json", "rule north", "condition 1"}},
	} {
		tabSaid := c.tab()
		require.Error(t, tabSaid, "the Data tab took away %s", c.name)
		cliSaid := stderrOf(t, c.cli)
		for _, name := range c.names {
			require.Contains(t, tabSaid.Error(), name, "the Data tab's refusal of %s", c.name)
			require.Contains(t, cliSaid, name, "the CLI's refusal of %s", c.name)
		}
		require.Equal(t, tabBefore, viewFiles(t, tab), "the Data tab wrote %s away", c.name)
		require.Equal(t, cliBefore, viewFiles(t, cli), "the CLI wrote %s away", c.name)
	}
}

package constructor

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// ruleReadsData are customers in regions, with points worked out that their own
// welcome rule reads by ID, orders whose rule reads a customer's tier through the
// reference, and visits whose rule reads a customer's region's name through two.
var ruleReadsData = map[string]string{
	"customer": `{"version": 1, "name": "Customer", "table": "customers", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "name", "name": "Name", "type": "string"},
	  {"id": "tier", "name": "Tier", "type": "string"}, {"id": "visits", "name": "Visits", "type": "int"},
	  {"id": "region", "name": "Region", "type": "string", "references": "region", "display": "name"}],
	  "computed": [{"id": "points", "name": "Points", "expr": "visits * 10"}],
	  "rules": [{"id": "welcome", "name": "A customer with points", "on": ["update"],
	    "conditions": [{"type": "equals", "left": "${event.before.points}", "right": "0"}],
	    "actions": [{"type": "notification.send", "params": {"title": "Welcome"}}]}]}`,
	"region": `{"version": 1, "name": "Region", "table": "regions", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "name", "name": "Name", "type": "string"}]}`,
	"order": `{"version": 1, "name": "Order", "table": "orders", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "customer", "name": "Customer", "type": "string", "references": "customer", "display": "name"}],
	  "rules": [{"id": "gold", "name": "A gold customer's order", "on": ["create"],
	    "conditions": [{"type": "equals", "left": "${event.customer.tier}", "right": "Gold"}],
	    "actions": [{"type": "notification.send", "params": {"title": "A gold order"}}]}]}`,
	"visit": `{"version": 1, "name": "Visit", "table": "visits", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "customer", "name": "Customer", "type": "string", "references": "customer", "display": "name"}],
	  "rules": [{"id": "north", "name": "A visit in the north", "on": ["create"],
	    "conditions": [{"type": "equals", "left": "${event.customer.region.name}", "right": "North"}],
	    "actions": [{"type": "notification.send", "params": {"title": "A northern visit"}}]}]}`,
}

// The Data tab does not take away what a rule reads, as wails3 edit data does not:
// the customer's tier, which an order's rule reads through its reference, the
// customer's points, which its own rule reads by ID, and the customer's region, which
// a visit's rule reads a region's name through. Remove is off and says which rule
// reads the field or value; pressed anyway, as each choice of the reference is, the
// tab refuses with what viewgen says for the command, naming the rule, and writes
// nothing.
func TestTheDataTabKeepsWhatARuleReadsAsTheCommandDoes(t *testing.T) {
	views := viewsProject(t)
	if err := os.MkdirAll(filepath.Join(views, dataobject.Folder), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range ruleReadsData {
		if err := os.WriteFile(filepath.Join(views, dataobject.Folder, name+dataobject.Extension), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := viewgen.Sync(views); err != nil {
		t.Fatal(err)
	}
	checkData(t, views)
	cli := copyFolder(t, views)
	before := folderState(t, views)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	openDataObject(t, e, "customer")

	refused := func(what, rule string, command error) {
		t.Helper()
		if got := folderState(t, views); !mapsEqual(got, before) {
			t.Fatalf("%s: the Data tab wrote what a rule reads away; status %q", what, e.Status)
		}
		if !strings.Contains(e.Status, rule) {
			t.Fatalf("%s: the refusal does not name the rule that reads it: %q", what, e.Status)
		}
		if command == nil || command.Error() != e.Status {
			t.Fatalf("%s: the command says %v, the Data tab %q", what, command, e.Status)
		}
		sameFolders(t, what, views, cli)
	}
	off := func(what, id, rule, link string) {
		t.Helper()
		remove, ok := e.UI.Lookup(id + ":remove")
		if !ok {
			t.Fatalf("%s has no Remove", what)
		}
		if !remove.Disabled || !strings.Contains(remove.Tooltip, rule) {
			t.Fatalf("%s can be removed while %s reads it: off %v, %q", what, rule, remove.Disabled, remove.Tooltip)
		}
		if used, ok := e.UI.Lookup(id + ":used"); !ok || !strings.Contains(used.Text, rule) {
			t.Fatalf("the tab does not say %s reads %s", rule, what)
		}
		if _, ok := e.UI.Lookup(id + ":used:rule:" + link); !ok {
			t.Fatalf("the tab offers no way to the rule that reads %s", what)
		}
	}

	// wails3 edit data remove-field customer Tier
	pressWidget(t, e, "data:object:customer:field:tier")
	off("the customer's tier", "data:object:customer:field:tier", "data/order.data.json (rule gold, condition 1)", "order:gold")
	pressWidget(t, e, "data:object:customer:field:tier:remove")
	_, err := viewgen.RemoveField(cli, "customer", "Tier", false, nil)
	var inUse *viewgen.NameInUse
	if !errors.As(err, &inUse) {
		t.Fatalf("the command removed the tier an order's rule reads: %v", err)
	}
	refused("the customer's tier", "data/order.data.json (rule gold, condition 1)", err)

	// wails3 edit data remove-computed customer Points
	off("the customer's points", "data:object:customer:computed:points", "data/customer.data.json (rule welcome, condition 1)", "customer:welcome")
	pressWidget(t, e, "data:object:customer:computed:points:remove")
	_, err = viewgen.RemoveComputed(cli, "customer", "Points", false)
	refused("the customer's points", "data/customer.data.json (rule welcome, condition 1)", err)

	// wails3 edit data set-field customer region --clear references
	pressWidget(t, e, "data:object:customer:field:region")
	chooseOption(t, e, "data:object:customer:field:region:reference:object", dataNoReference)
	_, err = viewgen.UpdateObject(cli, "customer", func(object *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(object, "region", viewgen.FieldSettings{Clear: []string{"references"}})
	})
	var kept *viewgen.ReferenceInUse
	if !errors.As(err, &kept) {
		t.Fatalf("the command took away the region a visit's rule reads through: %v", err)
	}
	refused("the customer's region", "data/visit.data.json (rule north, condition 1)", err)
}

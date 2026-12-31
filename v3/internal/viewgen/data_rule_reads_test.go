package viewgen

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// ruleReadsProject is customers in regions, with points worked out that their own
// welcome rule reads by ID, as they were and as they are, orders whose rules read a
// customer's tier and points through the reference, visits whose rule reads a
// customer's region's name through two, and areas that have a name as regions do.
func ruleReadsProject(t *testing.T) string {
	t.Helper()
	dir := dataProject(t)
	for name, content := range map[string]string{
		"customer": `{"version": 1, "name": "Customer", "table": "customers", "fields": [
		  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "name", "name": "Name", "type": "string"},
		  {"id": "tier", "name": "Tier", "type": "string"}, {"id": "note", "name": "Note", "type": "string"},
		  {"id": "visits", "name": "Visits", "type": "int"},
		  {"id": "region", "name": "Region", "type": "string", "references": "region", "display": "name"}],
		  "computed": [{"id": "points", "name": "Points", "expr": "visits * 10"}],
		  "rules": [{"id": "welcome", "name": "A customer with points", "on": ["update"],
		    "conditions": [{"type": "equals", "left": "${event.before.points}", "right": "0"}],
		    "actions": [{"type": "notification.send", "params": {"title": "Welcome, with ${event.points} points"}}]}]}`,
		"region": `{"version": 1, "name": "Region", "table": "regions", "fields": [
		  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "name", "name": "Name", "type": "string"}]}`,
		"area": `{"version": 1, "name": "Area", "table": "areas", "fields": [
		  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "name", "name": "Name", "type": "string"}]}`,
		"order": `{"version": 1, "name": "Order", "table": "orders", "fields": [
		  {"id": "id", "name": "ID", "type": "int", "key": true},
		  {"id": "customer", "name": "Customer", "type": "string", "references": "customer", "display": "name"}],
		  "rules": [{"id": "gold", "name": "A gold customer's order", "on": ["create"],
		    "conditions": [{"type": "equals", "left": "${event.customer.tier}", "right": "Gold"}],
		    "actions": [{"type": "notification.send", "params": {"title": "A gold order"}}]},
		   {"id": "loyal", "name": "A loyal customer's order", "on": ["create"],
		    "actions": [{"type": "notification.send", "params": {"title": "An order from a customer with ${event.customer.points} points"}}]}]}`,
		"visit": `{"version": 1, "name": "Visit", "table": "visits", "fields": [
		  {"id": "id", "name": "ID", "type": "int", "key": true},
		  {"id": "customer", "name": "Customer", "type": "string", "references": "customer", "display": "name"}],
		  "rules": [{"id": "north", "name": "A visit in the north", "on": ["create"],
		    "conditions": [{"type": "equals", "left": "${event.customer.region.name}", "right": "North"}],
		    "actions": [{"type": "notification.send", "params": {"title": "A northern visit"}}]}]}`,
	} {
		put(t, filepath.Join(dir, dataobject.Folder, name+dataobject.Extension), content)
	}
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

// dataFiles are the project's data files, by name, to show a refusal wrote nothing.
func dataFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, dataobject.Folder, "*"+dataobject.Extension))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		files[filepath.Base(path)] = string(content)
	}
	return files
}

func usePlaces(uses []Use) []string {
	places := make([]string, len(uses))
	for i, use := range uses {
		places[i] = use.String()
	}
	return places
}

// A computed value that its own object's rule reads by ID, or another object's rule
// reads through a reference, is in use there, and is not removed, with force or
// without: the customer's welcome would compare nothing, and the order's notice say
// nothing.
func TestAComputedValueARuleReadsIsNotRemoved(t *testing.T) {
	dir := ruleReadsProject(t)
	before := dataFiles(t, dir)
	customer, err := LoadObject(dir, "customer")
	if err != nil {
		t.Fatal(err)
	}
	uses, err := NameUses(dir, customer, "Points")
	if err != nil {
		t.Fatal(err)
	}
	places := usePlaces(uses)
	for _, want := range []string{
		"data/customer.data.json (rule welcome, condition 1)",
		"data/customer.data.json (rule welcome, action 1 (notification.send))",
		"data/order.data.json (rule loyal, action 1 (notification.send))",
	} {
		if !slices.Contains(places, want) {
			t.Errorf("the uses of the customer's points are %v, want %s among them", places, want)
		}
	}
	for _, force := range []bool{false, true} {
		_, err := RemoveComputed(dir, "customer", "Points", force)
		var inUse *NameInUse
		if !errors.As(err, &inUse) || !strings.Contains(err.Error(), "data/customer.data.json (rule welcome, condition 1)") {
			t.Fatalf("removing the points the welcome rule reads, force %v, gave %v", force, err)
		}
	}
	if !mapsMatch(before, dataFiles(t, dir)) {
		t.Fatal("a refused removal of a computed value wrote the data files")
	}
}

// A field another object's rule reads through a reference, one reference or two, is
// in use there, as is each reference the rule reads through, and none of them is
// removed, with force or without. What no rule reads goes.
func TestAFieldARuleReadsThroughAReferenceIsNotRemoved(t *testing.T) {
	dir := ruleReadsProject(t)
	before := dataFiles(t, dir)
	for _, c := range []struct {
		file, name, want string
	}{
		{"customer", "Tier", "data/order.data.json (rule gold, condition 1)"},
		{"customer", "Region", "data/visit.data.json (rule north, condition 1)"},
		{"region", "Name", "data/visit.data.json (rule north, condition 1)"},
		{"order", "Customer", "data/order.data.json (rule gold, condition 1)"},
	} {
		object, err := LoadObject(dir, c.file)
		if err != nil {
			t.Fatal(err)
		}
		uses, err := NameUses(dir, object, c.name)
		if err != nil {
			t.Fatal(err)
		}
		if places := usePlaces(uses); !slices.Contains(places, c.want) {
			t.Errorf("the uses of %s's %s are %v, want %s among them", c.file, c.name, places, c.want)
		}
		for _, force := range []bool{false, true} {
			_, err := RemoveField(dir, c.file, c.name, force, nil)
			var inUse *NameInUse
			if !errors.As(err, &inUse) || !strings.Contains(err.Error(), c.want) {
				t.Errorf("removing %s's %s, force %v, gave %v, want it refused naming %s", c.file, c.name, force, err, c.want)
			}
		}
	}
	if !mapsMatch(before, dataFiles(t, dir)) {
		t.Fatal("a refused removal wrote the data files")
	}
	customer, _ := LoadObject(dir, "customer")
	if uses, err := NameUses(dir, customer, "Note"); err != nil || len(uses) != 0 {
		t.Fatalf("the customer's note, which nothing reads, is used by %v, %v", uses, err)
	}
	if _, err := RemoveField(dir, "customer", "Note", false, nil); err != nil {
		t.Fatalf("the customer's note, which nothing reads, was kept: %v", err)
	}
}

// A reference a rule reads a record through is not taken away, which would leave the
// rule reading nothing, and nothing is written; one moved to an object that has what
// the rule reads is, as the rule still reads it.
func TestAReferenceARuleReadsThroughIsKept(t *testing.T) {
	dir := ruleReadsProject(t)
	before := dataFiles(t, dir)
	clear := func(object *dataobject.Object) error {
		return ApplyFieldSettings(object, "region", FieldSettings{Clear: []string{"references"}})
	}
	_, err := UpdateObject(dir, "customer", clear)
	var kept *ReferenceInUse
	if !errors.As(err, &kept) || !strings.Contains(err.Error(), "data/visit.data.json (rule north, condition 1)") || !strings.Contains(err.Error(), "Region") {
		t.Fatalf("taking away the region a visit's rule reads through gave %v", err)
	}
	if !mapsMatch(before, dataFiles(t, dir)) {
		t.Fatal("a refused change wrote the data files")
	}
	area := "area"
	if _, err := UpdateObject(dir, "customer", func(object *dataobject.Object) error {
		return ApplyFieldSettings(object, "region", FieldSettings{References: &area})
	}); err != nil {
		t.Fatalf("a region moved to areas, which have a name, was refused: %v", err)
	}
	if customer, _ := LoadObject(dir, "customer"); func() string { region, _ := customer.Field("region"); return region.References }() != "area" {
		t.Fatal("the moved reference was not written")
	}
}

func mapsMatch(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for key, value := range a {
		if other, ok := b[key]; !ok || other != value {
			return false
		}
	}
	return true
}

package datalogic_test

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
)

// productWithRulesFile is a product whose create rules read its name: Count sets its
// quantity from the name, which only a name that is a number can give, and Empty
// sets it to 0, which the quantity's minimum refuses.
const productWithRulesFile = `{"version": 1, "name": "Product", "table": "products", "fields": [
	{"id": "id", "name": "ID", "type": "int", "key": true},
	{"id": "name", "name": "Name", "type": "string", "required": true},
	{"id": "qty", "name": "Qty", "type": "int", "min": 1},
	{"id": "counted", "name": "Counted", "type": "bool"}
], "rules": [
	{"id": "count", "on": ["create"], "conditions": [{"type": "truthy", "left": "${event.counted}"}],
	 "actions": [{"type": "record.set", "params": {"field": "qty", "value": "${event.name}"}}]},
	{"id": "empty", "on": ["create"], "conditions": [{"type": "equals", "left": "${event.name}", "right": "Empty"}],
	 "actions": [{"type": "record.set", "params": {"field": "qty", "value": 0}}]}
]}`

// A sample whose create rules cannot finish is one the app would not save, whatever
// the rule's error: a quantity set from the name Cable is no number, and the save
// fails with it, though no rule refused it.
func TestASampleWhoseRulesFailIsRefused(t *testing.T) {
	product := object(t, "product", productWithRulesFile)
	options := datalogic.SampleOptions("Shop")
	if !options.Refuses(product, map[string]any{"Name": "Cable", "Qty": 3.0, "Counted": true}, nil) {
		t.Fatal("a sample whose rule could not set its quantity was kept")
	}
	if options.Refuses(product, map[string]any{"Name": "7", "Qty": 3.0, "Counted": true}, nil) {
		t.Fatal("a sample whose rule sets its quantity to 7 was refused")
	}
}

// A sample's checks judge what its create rules make of it, as a save's do: a
// quantity of 3 that the Empty rule sets to 0 is below the minimum, and refused.
func TestASampleIsCheckedAfterItsRules(t *testing.T) {
	product := object(t, "product", productWithRulesFile)
	options := datalogic.SampleOptions("Shop")
	if !options.Refuses(product, map[string]any{"Name": "Empty", "Qty": 3.0}, nil) {
		t.Fatal("a sample its rule sets to a quantity of 0 was kept")
	}
	if options.Refuses(product, map[string]any{"Name": "Cable", "Qty": 3.0}, nil) {
		t.Fatal("a sample of 3 Cables was refused")
	}
	// A rule that reads another object's records reads none here, and what it leaves
	// empty is judged as the sample gives it.
	order := object(t, "order", `{"version": 1, "name": "Order", "table": "orders", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "customer", "name": "Customer", "type": "int", "references": "customer"},
		{"id": "tier", "name": "Tier", "type": "string", "required": true}
	], "rules": [{"id": "tier", "on": ["create"],
		"actions": [{"type": "record.set", "params": {"field": "tier", "value": "${event.customer.tier}"}}]}]}`)
	if options.Refuses(order, map[string]any{"Customer": 1.0, "Tier": "Gold"}, nil) {
		t.Fatal("a sample whose rule reads its customer, who is not here, was refused")
	}
	// A sample is seeded as the data file keeps it, with no rules, so one its rules
	// would mend is still refused as it stands.
	if !options.Refuses(product, map[string]any{"Name": "2", "Qty": 0.0, "Counted": true}, nil) {
		t.Fatal("a sample of quantity 0 was kept because its rule would set 2")
	}
}

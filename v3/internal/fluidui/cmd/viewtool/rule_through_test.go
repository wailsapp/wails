package main

import (
	"strings"
	"testing"
	"testing/fstest"
)

// A rule that reads through a field that is not a reference reads nothing, and check
// says so on the rule: an order's customer is a value of its own, so a rule cannot
// read ${event.customer.tier}, nor, through a reference, a customer's town's name when
// the town is a value of its own.
func TestCheckFindsARuleReadingThroughAValueOfItsOwn(t *testing.T) {
	for through, want := range map[string]string{
		"${event.customer.tier}":      "rule gold, action 1 (notification.send): ${event.customer.tier} reads nothing: Customer is a value of its own, not a reference to a record, so it has no tier",
		"${event.buyer.town.name}":    "rule gold, action 1 (notification.send): ${event.buyer.town.name} reads nothing: Town is a value of its own, not a reference to a record, so it has no name",
		"${event.before.customer.id}": "rule gold, action 1 (notification.send): ${event.before.customer.id} reads nothing: Customer is a value of its own, not a reference to a record, so it has no id",
	} {
		files := fstest.MapFS{"a.view.json": viewFile(``),
			"data/customer.data.json": {Data: []byte(`{"version": 1, "name": "Customer", "table": "customers", "fields": [
			  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "tier", "name": "Tier", "type": "string"},
			  {"id": "town", "name": "Town", "type": "string"}]}`)},
			"data/order.data.json": {Data: []byte(`{"version": 1, "name": "Order", "table": "orders", "fields": [
			  {"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "customer", "name": "Customer", "type": "string"},
			  {"id": "buyer", "name": "Buyer", "type": "string", "references": "customer"}],
			  "rules": [{"id": "gold", "name": "A gold customer's order", "on": ["create", "update"],
			    "actions": [{"type": "notification.send", "params": {"title": "` + through + `"}}]}]}`)}}
		found := checkData(files)
		if len(found) != 1 || found[0].File != "data/order.data.json" || !strings.Contains(found[0].Message, want) {
			t.Errorf("%s: check found %+v, want %q", through, found, want)
		}
	}
}

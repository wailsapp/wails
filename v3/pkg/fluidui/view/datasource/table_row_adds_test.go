package datasource_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Purchase orders and the stock movements receiving one makes. Receive is a row
// button that sets an order's status; the order's data file has a rule on that
// update that adds a stock-in movement for its product and quantity, so one press
// adds a row to another object's table, in one transaction with the order's write.
const receiveView = `{"version": 1, "windows": [{"id": "main", "width": 600, "height": 560, "root": {"id": "root", "type": "page", "props": {"gap": "8px"}, "children": [
	{"id": "orders", "type": "data-source", "props": {"object": "order", "name": "orders", "order": "product"}},
	{"id": "movements", "type": "data-source", "props": {"object": "movement", "name": "movements", "order": "product"}},
	{"id": "orders_table", "type": "table", "props": {"columns": ["Product", "Quantity", "Status"], "rowActions": ["receive = Receive"],
		"rowActionsSet": {"receive": {"status": "'Received'"}}, "rowActionsShowWhen": {"receive": "status != 'Received'"}},
		"bindings": {"rows": {"source": "orders.rows", "mode": "oneWay"}}},
	{"id": "movements_table", "type": "table", "props": {"columns": ["Product", "Quantity", "Direction"]}, "bindings": {"rows": {"source": "movements.rows", "mode": "oneWay"}}},
	{"id": "toasts", "type": "toaster"}
]}}]}`

const receiveOrder = `{"version": 1, "name": "Order", "table": "order", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "product", "name": "Product", "type": "string"},
	{"id": "quantity", "name": "Quantity", "type": "int"},
	{"id": "status", "name": "Status", "type": "string", "default": "Ordered"}
], "samples": [{"product": "Cable", "quantity": 20, "status": "Ordered"}, {"product": "Hub", "quantity": 5, "status": "Ordered"}], "seed": true,
"rules": [{"id": "receiving", "name": "Receiving adds stock", "on": ["update"],
	"conditions": [{"type": "equals", "left": "${event.status}", "right": "Received"}],
	"actions": [{"type": "record.create", "params": {"object": "movement", "values": {"product": "${event.product}", "quantity": "${event.quantity}", "direction": "In"}}}]}]}`

const receiveMovement = `{"version": 1, "name": "Movement", "table": "movement", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "product", "name": "Product", "type": "string"},
	{"id": "quantity", "name": "Quantity", "type": "int", "min": 1},
	{"id": "direction", "name": "Direction", "type": "string", "choices": ["In", "Out"]}
]}`

// TestARowButtonAddsARowToAnotherObject: pressing Receive on an order marks it
// received and adds its stock-in movement, through the order's rule.
func TestARowButtonAddsARowToAnotherObject(t *testing.T) {
	w := tableInApp(t, viewFiles(receiveView, map[string]string{"order": receiveOrder, "movement": receiveMovement}), "app.view.json")
	w.pressRow("orders_table", 0, "receive") // Cable
	w.until("Cable's movement", func() bool { return len(w.cells("movements_table", 3)) == 1 })
	if got := fmt.Sprint(w.cells("movements_table", 3)); got != "[[Cable 20 In]]" {
		t.Fatalf("the movements are %s", got)
	}
	if got := fmt.Sprint(w.cells("orders_table", 3)); got != "[[Cable 20 Received] [Hub 5 Ordered]]" {
		t.Fatalf("the orders are %s", got)
	}
}

// TestARowButtonsWriteAndTheRowItAddsLandTogether: an order of nothing is refused by
// the movement's check, so the order is not marked received either, and the press
// fails saying nothing was saved. A view in a window of its own shows that failure
// as a toast; this one is embedded, so the UI around it is given the failure.
func TestARowButtonsWriteAndTheRowItAddsLandTogether(t *testing.T) {
	order := `"samples": [{"product": "Cable", "quantity": 0, "status": "Ordered"}]`
	data := map[string]string{"order": strings.Replace(receiveOrder, `"samples": [{"product": "Cable", "quantity": 20, "status": "Ordered"}, {"product": "Hub", "quantity": 5, "status": "Ordered"}]`, order, 1), "movement": receiveMovement}
	w := tableInApp(t, viewFiles(receiveView, data), "app.view.json")
	var mu sync.Mutex
	var failures []string
	shown := w.host.OnActionError
	w.host.OnActionError = func(failure *fluidui.ActionError) bool {
		mu.Lock()
		failures = append(failures, failure.Err.Error())
		mu.Unlock()
		return shown(failure) // the view's own toaster says it
	}
	w.pressRow("orders_table", 0, "receive")
	w.until("the refusal", func() bool { mu.Lock(); defer mu.Unlock(); return len(failures) > 0 })
	if !strings.Contains(failures[0], "Nothing was saved") {
		t.Errorf("the button said %q, want that nothing was saved, and why", failures[0])
	}
	if got := fmt.Sprint(w.cells("orders_table", 3)); got != "[[Cable 0 Ordered]]" {
		t.Errorf("the order is %s, want it still Ordered", got)
	}
	if got := w.cells("movements_table", 3); len(got) != 0 {
		t.Errorf("the movements are %v, want none", got)
	}
}

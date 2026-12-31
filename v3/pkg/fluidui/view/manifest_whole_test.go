//go:build !production

package view

import (
	"strings"
	"testing"
)

// orderManifest lists an order's fields as views.manifest.json does: each by the kind
// a view binds, a number for both the customer's key and the total, and the order's
// struct by its Go types, an int and a float64.
const orderManifest = `{"version": 1, "properties": [
	{"name": "orders.current", "type": "Order", "fields": [
		{"name": "id", "type": "int", "go": "ID"},
		{"name": "customer", "type": "int"},
		{"name": "total", "type": "float64"}]},
	{"name": "orders.current.customer", "type": "float64"},
	{"name": "orders.current.id", "type": "float64"},
	{"name": "orders.current.total", "type": "float64"},
	{"name": "orders.options.customer", "type": "[]string"}]}`

// What wails3 edit check reads a project with knows a whole number from a decimal: a
// select may choose the customer an order is for, a reference by its whole-number
// key, as the application lets it, but not the order's total, which the application
// refuses to bind to a select. Before, a tool's select took any number.
func TestAToolsSelectChoosesAWholeNumberAndNoOtherNumber(t *testing.T) {
	bindings, err := ManifestBindings([]byte(orderManifest))
	if err != nil {
		t.Fatal(err)
	}
	selectOf := func(field string) string {
		return wrap(`{"id": "s", "type": "select", "props": {"label": "Choose"}, "bindings": {"items": {"source": "orders.options.customer", "mode": "oneWay"}, "value": {"source": "orders.current.` + field + `", "mode": "twoWay"}}}`)
	}
	if _, err := load(t, selectOf("customer"), bindings); err != nil {
		t.Fatalf("a select of the customer is refused: %v", err)
	}
	_, err = load(t, selectOf("total"), bindings)
	if err == nil || !strings.Contains(err.Error(), `"orders.current.total" is a float64, but this property needs a string`) {
		t.Fatalf("a select of the total gave %v, want it refused for needing a string", err)
	}
	if _, err := load(t, wrap(`{"id": "n", "type": "input", "props": {"label": "Total"}, "bindings": {"value": {"source": "orders.current.total", "mode": "twoWay"}}}`), bindings); err != nil {
		t.Fatalf("an input of the total is refused: %v", err)
	}
}

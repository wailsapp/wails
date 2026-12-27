package datasource_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/data"
)

// A stat and a chart of the orders' totals add them up again when a line of an order
// is deleted, though nothing of the orders themselves changes: the total each reads
// is a sum of other records, through the line's reference to its order.
func TestAStatAndAChartOfTotalsFollowTheRecordsTheyRead(t *testing.T) {
	db := database(t, filepath.Join(t.TempDir(), "orders.db"))
	w := ordersWindowWith(t, db, nil,
		`{"id": "takings", "type": "stat", "props": {"label": "Takings", "aggregate": "sum", "column": "total"}, "bindings": {"rows": {"source": "orders.rows", "mode": "oneWay"}}}`,
		`{"id": "by_order", "type": "chart", "props": {"x": "number", "series": ["total"]}, "bindings": {"rows": {"source": "orders.rows", "mode": "oneWay"}}}`)
	w.until("the seeded takings", func() bool { return w.shown("stat", "takings") == "label: Takings\nvalue: 100.97\n" })
	w.until("the seeded chart", func() bool { return w.shown("chart", "by_order") == "Total: A-100=41 A-101=59.97\ntooltip: 41\n" })

	lines, err := data.OpenTable[orderLine](db, "line")
	must(t, err)
	hub, err := lines.Get("l2")
	must(t, err)
	must(t, lines.Delete(hub))
	w.until("the takings without the hub", func() bool { return w.shown("stat", "takings") == "label: Takings\nvalue: 68.97\n" })
	w.until("the chart without the hub", func() bool { return w.shown("chart", "by_order") == "Total: A-100=9 A-101=59.97\ntooltip: 9\n" })
}

// A list of the lines following the order chosen, with a search box, follows both:
// what is typed in the box, and whether an order is chosen. Choosing an order with
// no lines leaves its rows as they were, none, and the list stops saying what to
// choose all the same.
func TestAListFollowsItsSearchAndTheRecordItWaitsFor(t *testing.T) {
	db := database(t, filepath.Join(t.TempDir(), "orders.db"))
	w := ordersWindowWith(t, db, nil,
		`{"id": "find", "type": "input", "props": {"label": "Find a line"}}`,
		`{"id": "products", "type": "list", "props": {"itemColumn": "product", "searchBox": "find", "emptyText": "No lines"}, "bindings": {"rows": {"source": "orderLines.rows", "mode": "oneWay"}}}`)
	w.until("the seeded orders", func() bool { return len(w.ordersRows()) == 2 })
	w.until("the prompt to choose an order", func() bool { return w.shown("list", "products") == "empty: Choose an order\n" })

	orders, err := data.OpenTable[orderOrder](db, "orders")
	must(t, err)
	_, err = orders.Save(orderOrder{ID: "o3", Number: "A-102", Customer: "c1"})
	must(t, err)
	w.until("the order with no lines", func() bool { return len(w.ordersRows()) == 3 })
	w.pressCell("orders_table", 2, 0)
	w.until("A-102 chosen", func() bool { return slices.Equal(w.linesShown(), nil) && w.linesSaid() != "Choose an order" })
	w.until("the list of A-102's lines", func() bool { return w.shown("list", "products") == "empty: No lines\n" })

	w.pressCell("orders_table", 0, 0)
	w.until("A-100's products", func() bool { return w.shown("list", "products") == "Cable\nHub\n" })
	w.typeInto("find", "hu")
	w.until("the products found", func() bool { return w.shown("list", "products") == "Hub\n" })
}

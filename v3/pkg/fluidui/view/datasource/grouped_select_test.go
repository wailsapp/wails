package datasource_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A grouped table's chosen row is the record a form edits and a data-source following
// it shows the records of, as an ungrouped table's is. Its headings are not rows to
// choose.
func TestAGroupedTableChoosesTheRecordAFormAndItsDetailsShow(t *testing.T) {
	db := database(t, filepath.Join(t.TempDir(), "orders.db"))
	w := ordersWindowWith(t, db, map[string]map[string]any{"orders_table": {"groupBy": "tier"}},
		`{"id": "order_number", "type": "input", "props": {"label": "Number"}, "bindings": {"value": {"source": "orders.current.number", "mode": "twoWay"}}}`)
	w.shows("orders_table", "the orders by tier",
		"## Gold · 1 order\nA-100 | Acme | Gold | 2 | 41\n## Silver · 1 order\nA-101 | Globex | Silver | 1 | 59.97\n")
	number := func() string {
		found, _ := w.host.Lookup(viewdoc.WidgetID("order_number") + "::control")
		if found == nil {
			found, _ = w.host.Lookup(viewdoc.WidgetID("order_number"))
		}
		if found == nil {
			return ""
		}
		return found.Text
	}
	w.pressCell("orders_table", 3, 0) // A-101, below the Silver heading
	w.until("A-101's lines", func() bool { return slices.Equal(w.linesShown(), []string{"Mouse"}) })
	w.until("A-101 in the form", func() bool { return number() == "A-101" })
	w.pressCell("orders_table", 1, 0) // A-100, below the Gold heading
	w.until("A-100's lines", func() bool { return slices.Equal(w.linesShown(), []string{"Cable", "Hub"}) })
	w.until("A-100 in the form", func() bool { return number() == "A-100" })
}

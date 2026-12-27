package datasource_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// totalledOrders is the orders app's views with its orders kept by a where over their
// total, so that Go arranges them, as it does the lines that follow the order chosen.
func totalledOrders(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "views")
	must(t, os.CopyFS(dir, os.DirFS(filepath.Join(orders, "views"))))
	path := filepath.Join(dir, "orders.view.json")
	content, err := os.ReadFile(path)
	must(t, err)
	var document map[string]any
	must(t, json.Unmarshal(content, &document))
	root := document["windows"].([]any)[0].(map[string]any)["root"].(map[string]any)
	for _, child := range root["children"].([]any) {
		if node := child.(map[string]any); node["type"] == viewdoc.DataSourceType && node["id"] == "orders" {
			node["props"].(map[string]any)["where"] = "total > 0"
		}
	}
	content, err = json.Marshal(document)
	must(t, err)
	must(t, os.WriteFile(path, content, 0o644))
	return dir
}

// within runs do on another goroutine, as a write from Go is, and fails if it does not
// return: a write that reaches an arrangement while it is telling of the last would
// otherwise hang the test.
func within(t *testing.T, what string, do func() error) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- do() }()
	select {
	case err := <-done:
		must(t, err)
	case <-time.After(10 * time.Second):
		t.Fatalf("%s did not return", what)
	}
}

// Orders that Go arranges, by a where over their total, show a total that changes
// though the orders kept and their order do not: a line deleted leaves its order's
// total and count, which the table's cells follow. The lines following the order
// chosen, which Go arranges too, follow it; and deleting the order chosen leaves
// nothing chosen, so they say what to choose.
func TestArrangedOrdersShowTheirTotalsAsTheirLinesChange(t *testing.T) {
	dir := totalledOrders(t)
	db := database(t, filepath.Join(t.TempDir(), "orders.db"))
	b := view.NewBindings()
	project := datasource.Open(b, "orders", db)
	datasource.Define[orderCustomer](project, "customer", "customer")
	datasource.Define[orderOrder](project, "order", "orders")
	datasource.Define[orderLine](project, "line", "line")
	project.Connect("lines", "line", datasource.Options{Order: []string{"product"}})
	project.Connect("orders", "order", datasource.Options{Order: []string{"number"}, Where: "total > 0"})
	v, err := view.LoadView(os.DirFS(dir), "orders.view.json", b)
	must(t, err)
	w := show(t, v)
	seeded := [][]string{{"A-100", "Acme", "Gold", "2", "41"}, {"A-101", "Globex", "Silver", "1", "59.97"}}
	w.until("the seeded orders", func() bool { return slices.EqualFunc(w.ordersRows(), seeded, slices.Equal) })
	w.pressCell("orders_table", 0, 0)
	w.until("A-100's lines", func() bool { return len(w.linesShown()) == 2 })

	lines, err := data.OpenTable[orderLine](db, "line")
	must(t, err)
	hub, err := lines.Get("l2")
	must(t, err)
	within(t, "deleting a line", func() error { return lines.Delete(hub) })
	after := [][]string{{"A-100", "Acme", "Gold", "1", "9"}, {"A-101", "Globex", "Silver", "1", "59.97"}}
	w.until("A-100's new total", func() bool { return slices.EqualFunc(w.ordersRows(), after, slices.Equal) })
	w.until("A-100's one line", func() bool { return len(w.linesShown()) == 1 })

	ordersStore, err := data.OpenTable[orderOrder](db, "orders")
	must(t, err)
	chosen, err := ordersStore.Get("o1")
	must(t, err)
	within(t, "deleting the order chosen", func() error { return ordersStore.Delete(chosen) })
	w.until("the lines to say what to choose", func() bool { return w.linesSaid() != "" && len(w.linesShown()) == 0 })
	w.until("the orders without A-100", func() bool { return slices.Equal(w.ordersShown(), []string{"A-101"}) })
}

// ordersShown are the numbers of the orders the orders Table shows, top down: the
// rows it has laid out, less any it has hidden as their records went.
func (w *window) ordersShown() []string {
	var numbers []string
	for slot := 0; ; slot++ {
		row, found := w.host.Lookup(fmt.Sprintf("%s::rows:row:%d:row", viewdoc.WidgetID("orders_table"), slot))
		if !found {
			return numbers
		}
		if cell, _ := w.host.Lookup(fmt.Sprintf("%s::rows:row:%d:cell0", viewdoc.WidgetID("orders_table"), slot)); cell != nil && w.host.Visible(row.ID) {
			numbers = append(numbers, cell.Text)
		}
	}
}

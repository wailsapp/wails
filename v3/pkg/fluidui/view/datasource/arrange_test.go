package datasource_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// valuableStock is the stock app's views with its data-source ordered by the computed
// value, most first, and showing only products worth more than 20.
func valuableStock(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "views")
	must(t, os.CopyFS(dir, os.DirFS(filepath.Join(stock, "views"))))
	path := filepath.Join(dir, "stock.view.json")
	content, err := os.ReadFile(path)
	must(t, err)
	var document map[string]any
	must(t, json.Unmarshal(content, &document))
	root := document["windows"].([]any)[0].(map[string]any)["root"].(map[string]any)
	for _, child := range root["children"].([]any) {
		if node := child.(map[string]any); node["type"] == viewdoc.DataSourceType {
			props := node["props"].(map[string]any)
			props["order"], props["where"] = "-value", "value > 20"
		}
	}
	content, err = json.Marshal(document)
	must(t, err)
	must(t, os.WriteFile(path, content, 0o644))
	return dir
}

// A data-source ordered by a computed value, and keeping only the rows a where makes
// true, shows in the app what the canvas shows, on the generated struct and on a type
// made from the file, and keeps doing so as records are added.
func TestADataSourceOrdersAndKeepsByAComputedValue(t *testing.T) {
	dir := valuableStock(t)
	canvas := stockOnCanvas(t, dir)
	if want := [][]string{{"Mouse", "3", "£19.99", "£59.97"}, {"Cable", "12", "£4.50", "£54.00"}}; !slices.EqualFunc(canvas, want, slices.Equal) {
		t.Fatalf("the canvas shows %v, want %v", canvas, want)
	}
	for _, generated := range []bool{true, false} {
		t.Run(map[bool]string{true: "generated struct", false: "type made from the file"}[generated], func(t *testing.T) {
			b := view.NewBindings()
			sources := datasource.Open(b, "stock", database(t, filepath.Join(t.TempDir(), "stock.db")))
			if generated {
				datasource.Define[stockProduct](sources, "product", "product")
			}
			sources.Connect("products", "product", datasource.Options{Order: []string{"-value"}, Where: "value > 20"})
			v, err := view.LoadView(os.DirFS(dir), "stock.view.json", b)
			must(t, err)
			w := show(t, v)
			w.until("the seeded rows", func() bool { return len(w.tableRows()) == 2 })
			if got := w.tableRows(); !slices.EqualFunc(got, canvas, slices.Equal) {
				t.Fatalf("the app shows %v, and the canvas %v", got, canvas)
			}
			// A pen worth 2 is stored, and not shown.
			w.typeInto("name", "Pen")
			w.typeInto("qty", "1")
			w.typeInto("price", "2")
			w.press("add")
			w.until("the rule's toast", func() bool { return len(w.toasts()) == 1 })
			if got := w.tableRows(); !slices.EqualFunc(got, canvas, slices.Equal) {
				t.Fatalf("a product worth 2 changed the rows to %v", got)
			}
			// 150 pens are worth 300, which is shown, first. Clicking into the 1
			// selects it, so the whole number is typed over it.
			w.typeInto("qty", "150")
			w.press("add")
			w.until("the pens to show", func() bool { return len(w.tableRows()) == 3 })
			want := [][]string{{"Pen", "150", "£2.00", "£300.00"}, {"Mouse", "3", "£19.99", "£59.97"}, {"Cable", "12", "£4.50", "£54.00"}}
			if got := w.tableRows(); !slices.EqualFunc(got, want, slices.Equal) {
				t.Fatalf("after the update the app shows %v, want %v", got, want)
			}
		})
	}
}

// A where a data-source cannot read is said when the view loads.
func TestABadWhereIsSaidWhenTheViewLoads(t *testing.T) {
	dir := valuableStock(t)
	b := view.NewBindings()
	sources := datasource.Open(b, "stock", database(t, filepath.Join(t.TempDir(), "stock.db")))
	sources.Connect("products", "product", datasource.Options{Order: []string{"-value"}, Where: "colour > 20"})
	path := filepath.Join(dir, "stock.view.json")
	content, err := os.ReadFile(path)
	must(t, err)
	changed := strings.Replace(string(content), `"value \u003e 20"`, `"colour \u003e 20"`, 1)
	if changed == string(content) {
		t.Fatal("the view has no where to change")
	}
	must(t, os.WriteFile(path, []byte(changed), 0o644))
	_, err = view.LoadView(os.DirFS(dir), "stock.view.json", b)
	if err == nil {
		t.Fatal("a where naming no field loaded")
	}
}

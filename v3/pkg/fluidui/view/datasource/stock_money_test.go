package datasource_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// The stock app's price is money: what is typed into it may carry the pound sign and
// grouping, it is stored to the penny, halves away from zero, and the table shows it,
// and the total worked out from it, as the canvas does, in pounds.
func TestTheStockAppTakesMoneyAsItIsTyped(t *testing.T) {
	for _, generated := range []bool{true, false} {
		t.Run(map[bool]string{true: "generated struct", false: "type made from the file"}[generated], func(t *testing.T) {
			db := database(t, filepath.Join(t.TempDir(), "stock.db"))
			w := stockWindow(t, db, generated)
			w.until("the seeded rows", func() bool { return len(w.tableRows()) == 3 })
			if got := w.value("price"); got != "0.00" {
				t.Errorf("a new record's price shows %q, want 0.00", got)
			}
			w.typeInto("name", "Stand")
			w.typeInto("qty", "2")
			w.typeInto("price", "£1,015.255")
			w.press("add")
			w.until("the added row", func() bool { return len(w.tableRows()) == 4 })
			if got := w.tableRows()[3]; !slices.Equal(got, []string{"Stand", "2", "£1,015.26", "£2,030.52"}) {
				t.Fatalf("the added product shows %v", got)
			}
			if !generated {
				return // the table is open as the type made from the file
			}
			products, err := data.OpenTable[stockProduct](db, "product")
			must(t, err)
			all, err := products.List()
			must(t, err)
			for _, product := range all {
				if product.Name == "Stand" && product.Price != 1015.26 {
					t.Fatalf("the price is stored as %v", product.Price)
				}
			}
		})
	}
}

// A data file in de-DE with its money in euros is shown and typed in German: the
// table reads 15,25 €, and 15,25 typed into the form is fifteen euros and a quarter,
// not 1525.
func TestAStockAppInGermanTakesAndShowsEuros(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "views")
	must(t, os.CopyFS(dir, os.DirFS(filepath.Join(stock, "views"))))
	path := filepath.Join(dir, "data", "product.data.json")
	content, err := os.ReadFile(path)
	must(t, err)
	changed := bytes.Replace(content, []byte(`"type": "money"`), []byte(`"type": "money", "currency": "EUR"`), 1)
	changed = bytes.Replace(changed, []byte(`"table": "product",`), []byte(`"table": "product", "locale": "de-DE",`), 1)
	if bytes.Count(changed, []byte("EUR")) != 1 || !bytes.Contains(changed, []byte("de-DE")) {
		t.Fatal("the stock data file has no money price or no table")
	}
	must(t, os.WriteFile(path, changed, 0o644))
	canvas := stockOnCanvas(t, dir)
	if want := [][]string{{"Cable", "12", "4,50 €", "54,00 €"}, {"Hub", "0", "32,00 €", "0,00 €"}, {"Mouse", "3", "19,99 €", "59,97 €"}}; !slices.EqualFunc(canvas, want, slices.Equal) {
		t.Fatalf("the canvas shows %v, want %v", canvas, want)
	}
	b := view.NewBindings()
	project := datasource.Open(b, "stock", database(t, filepath.Join(t.TempDir(), "stock.db")))
	datasource.Define[stockProduct](project, "product", "product")
	project.Connect("products", "product", datasource.Options{Order: []string{"name"}})
	v, err := view.LoadView(os.DirFS(dir), "stock.view.json", b)
	must(t, err)
	w := show(t, v)
	w.until("the seeded rows", func() bool { return len(w.tableRows()) == 3 })
	if got := w.tableRows(); !slices.EqualFunc(got, canvas, slices.Equal) {
		t.Fatalf("the app shows %v, and the canvas %v", got, canvas)
	}
	if got := w.value("price"); got != "0,00" {
		t.Errorf("a new record's price shows %q, want 0,00", got)
	}
	w.typeInto("name", "Stand")
	w.typeInto("qty", "2")
	w.typeInto("price", "15,25")
	w.press("add")
	w.until("the added row", func() bool { return len(w.tableRows()) == 4 })
	if got := w.tableRows()[3]; !slices.Equal(got, []string{"Stand", "2", "15,25 €", "30,50 €"}) {
		t.Fatalf("the added product shows %v", got)
	}
}

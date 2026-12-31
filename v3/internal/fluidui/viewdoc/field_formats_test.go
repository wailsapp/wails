package viewdoc

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// A currency format names its currency by its ISO code, which gives its symbol and its
// decimals, or by a symbol of its own, and writes the number in a locale's separators:
// EUR is €1,234.50, JPY ¥1,235 with no decimals, and EUR in de-DE 1.234,50 €. Before,
// a currency was a symbol alone, and EUR showed as "EUR1,234.50".
func TestACurrencyIsACodeOrASymbolInALocale(t *testing.T) {
	now := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		format CellFormat
		want   string
	}{
		{CellFormat{Format: FormatCurrency, Decimals: -1}, "£1,234.50"},
		{CellFormat{Format: FormatCurrency, Decimals: -1, Currency: "EUR"}, "€1,234.50"},
		{CellFormat{Format: FormatCurrency, Decimals: -1, Currency: "JPY"}, "¥1,235"},
		{CellFormat{Format: FormatCurrency, Decimals: -1, Currency: "$"}, "$1,234.50"},
		{CellFormat{Format: FormatCurrency, Decimals: 0, Currency: "EUR"}, "€1,235"},
		{CellFormat{Format: FormatCurrency, Decimals: -1, Currency: "EUR", Locale: "de-DE"}, "1.234,50 €"},
		{CellFormat{Format: FormatCurrency, Decimals: -1, Currency: "CHF", Locale: "de-CH"}, "CHF 1'234.50"},
		{CellFormat{Format: FormatNumber, Decimals: -1, Locale: "fr-FR"}, "1 234,5"},
		{CellFormat{Format: FormatPercent, Decimals: -1, Locale: "de-DE"}, "123.450%"},
		{CellFormat{Format: FormatNumber, Decimals: -1}, "1,234.5"},
	} {
		if got := c.format.Show("1234.5", now); got != c.want {
			t.Errorf("%+v shows %q, want %q", c.format, got, c.want)
		}
	}
	formats, err := ParseCellFormats(map[string]any{"price": map[string]any{"format": "currency", "currency": "EUR", "locale": "de_de"}})
	if err != nil || formats["price"].Locale != "de-DE" || formats["price"].Show("82.6", now) != "82,60 €" {
		t.Fatalf("columnFormats read %+v, %v", formats, err)
	}
	for raw, want := range map[string]string{
		`{"due": {"format": "short", "locale": "de-DE"}}`: "locale writes a number's separators",
		`{"price": {"locale": "klingon"}}`:                `locale "klingon" is not a locale`,
	} {
		var value any
		if err := json.Unmarshal([]byte(raw), &value); err != nil {
			t.Fatal(err)
		}
		if _, err := ParseCellFormats(value); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", raw, err, want)
		}
	}
}

// A table, a stat and a chart bound to rows whose data file has money show it as money
// without being told, as the canvas, Preview and the application compile them with
// RenderOptions.BoundFormats: a price column reads £4.50, a stat's sum of prices
// £1,270.99 and a chart of them in pounds too. A count is not money, and a format the
// view gives wins.
func TestABoundViewShowsItsDataFilesMoney(t *testing.T) {
	bound := map[string]map[string]CellFormat{"products.rows": FieldFormats(map[string]string{"price": "GBP"}, []string{"qty", "price"}, "")}
	byID := compileTable(t, `{"columns": ["Name", "Price", "Qty"]}`, RenderOptions{BoundFormats: bound})
	if got, want := strings.Join(cellsOf(byID, 3), "\n"), "Cable | £4.50 | 12\nMouse | £12.00 | 35\nHub | £19.99 | 0\nadapter | £1,234.50 | 4"; got != want {
		t.Errorf("rows:\n%s\nwant:\n%s", got, want)
	}
	byID = compileTable(t, `{"columns": ["Name", "Price"], "columnFormats": {"price": "number"}}`, RenderOptions{BoundFormats: bound})
	if got := cellsOf(byID, 2)[0]; got != "Cable | 4.5" {
		t.Errorf("a column's own format lost to the data file's: %s", got)
	}
	euros := map[string]map[string]CellFormat{"products.rows": FieldFormats(map[string]string{"price": "EUR"}, nil, "de-DE")}
	byID = compileTable(t, `{"columns": ["Name", "Price"], "columnFormats": {"price": {"format": "currency", "decimals": 0}}}`, RenderOptions{BoundFormats: euros})
	if got := cellsOf(byID, 2)[3]; got != "adapter | 1.235 €" {
		t.Errorf("a currency format naming no currency takes the field's: %s", got)
	}

	stat := func(props string) string {
		t.Helper()
		var node Node
		if err := json.Unmarshal([]byte(`{"id": "total", "type": "stat", "props": `+props+`, "bindings": {"rows": {"source": "products.rows"}}}`), &node); err != nil {
			t.Fatal(err)
		}
		window := &Window{Width: 800, Height: 600, Root: &Node{ID: "root", Type: "column", Children: []*Node{&node}}}
		widgets, _, err := BuildWidgetsWithOptions(window, "", RenderOptions{Design: true, BoundFormats: bound,
			BoundRows: map[string][]map[string]string{"products.rows": stockRows}})
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range widgets {
			if w.ID == WidgetID("total")+"::value" {
				return w.Text
			}
		}
		t.Fatal("the stat shows no value")
		return ""
	}
	for props, want := range map[string]string{
		`{"aggregate": "sum", "column": "price"}`:                     "£1,270.99",
		`{"aggregate": "count"}`:                                      "4",
		`{"aggregate": "sum", "column": "qty"}`:                       "51",
		`{"aggregate": "sum", "column": "price", "currency": "EUR"}`:  "€1,270.99",
		`{"aggregate": "max", "column": "price", "format": "number"}`: "1,234.5",
	} {
		if got := stat(props); got != want {
			t.Errorf("a stat %s shows %q, want %q", props, got, want)
		}
	}

	chart := ChartView{Format: CellFormat{Format: FormatNumber, Decimals: -1}, Series: []ChartSeries{{Aggregate: AggregateSum, Column: "price"}}}
	if got := chart.WithDefaults(bound["products.rows"]).Format.Show("12", time.Time{}); got != "£12.00" {
		t.Errorf("a chart of prices shows %q", got)
	}
	chart.Series = append(chart.Series, ChartSeries{Aggregate: AggregateCount})
	if got := chart.WithDefaults(bound["products.rows"]).Format.Show("12", time.Time{}); got != "12" {
		t.Errorf("a chart of prices and a count shows %q as money", got)
	}
}

// The canvas sizes a money column as a number, to the right, as it is shown.
func TestAMoneyColumnIsSizedAsANumber(t *testing.T) {
	bound := FieldFormats(map[string]string{"price": "GBP"}, nil, "")
	specs := tableSizing(tableNode(t, `{"columns": ["Name", "Price"]}`), bound)
	if len(specs) != 2 || !specs[1].Number {
		t.Errorf("the price column is sized %+v", specs)
	}
}

package datalogic_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

const shopFile = `{
  "version": 1, "name": "Product", "table": "product",
  "fields": [
    {"id": "id", "name": "ID", "type": "int", "key": true},
    {"id": "name", "name": "Name", "type": "string"},
    {"id": "qty", "name": "Qty", "type": "int"},
    {"id": "price", "name": "Price", "type": "float64"}
  ],
  "computed": [
    {"id": "value", "name": "StockValue", "expr": "round(qty * price, 2)"},
    {"id": "low", "name": "Low", "expr": "qty < 3"}
  ],
  "samples": [
    {"id": 1, "name": "lamp", "qty": 4, "price": 12.5},
    {"id": 2, "name": "Desk", "qty": 1, "price": 120},
    {"id": 3, "name": "chair", "qty": 10, "price": 4},
    {"id": 4, "name": "Shelf", "qty": 2, "price": 25}
  ]
}`

func products(t testing.TB) (*datalogic.Logic, []map[string]any) {
	t.Helper()
	logic, err := datalogic.Compile(object(t, "product", shopFile))
	if err != nil {
		t.Fatal(err)
	}
	return logic, []map[string]any{
		{"id": 1.0, "name": "lamp", "qty": 4.0, "price": 12.5},
		{"id": 2.0, "name": "Desk", "qty": 1.0, "price": 120.0},
		{"id": 3.0, "name": "chair", "qty": 10.0, "price": 4.0},
		{"id": 4.0, "name": "Shelf", "qty": 2.0, "price": 25.0},
	}
}

func names(records []map[string]any, shown []int) []string {
	listed := []string{}
	for _, index := range shown {
		listed = append(listed, records[index]["name"].(string))
	}
	return listed
}

// A data-source orders and keeps records by a computed value as by a field: by its
// name, ID or view name, reversed with -, ties in the order the records came, and
// text as the database orders it, ignoring case.
func TestRecordsAreOrderedAndKeptByComputedValues(t *testing.T) {
	logic, records := products(t)
	cases := []struct {
		arrangement datalogic.Arrangement
		want        []string
	}{
		{datalogic.Arrangement{Order: []string{"value"}}, []string{"chair", "lamp", "Shelf", "Desk"}},
		{datalogic.Arrangement{Order: []string{"-stockValue"}}, []string{"Desk", "lamp", "Shelf", "chair"}},
		{datalogic.Arrangement{Order: []string{"StockValue"}, Limit: 2}, []string{"chair", "lamp"}},
		{datalogic.Arrangement{Order: []string{"low", "name"}}, []string{"chair", "lamp", "Desk", "Shelf"}},
		{datalogic.Arrangement{Where: "value > 50"}, []string{"Desk"}},
		{datalogic.Arrangement{Where: "low", Order: []string{"-name"}}, []string{"Shelf", "Desk"}},
		{datalogic.Arrangement{Where: "row.qty >= 2 and stockValue < 60", Order: []string{"name"}, Limit: 5}, []string{"chair", "lamp", "Shelf"}},
		{datalogic.Arrangement{Order: []string{"name"}}, []string{"chair", "Desk", "lamp", "Shelf"}},
	}
	for _, c := range cases {
		query, err := logic.Query(c.arrangement)
		if err != nil {
			t.Fatalf("%+v: %v", c.arrangement, err)
		}
		if got := names(records, query.Apply(records)); !slices.Equal(got, c.want) {
			t.Errorf("%+v shows %v, want %v", c.arrangement, got, c.want)
		}
	}
	if !logic.InGo(datalogic.Arrangement{Order: []string{"-value"}}) || !logic.InGo(datalogic.Arrangement{Where: "qty > 1"}) {
		t.Error("a computed order or a where is left to the database")
	}
	if logic.InGo(datalogic.Arrangement{Order: []string{"-name", "qty"}, Limit: 3}) {
		t.Error("an order by fields alone is not left to the database")
	}
}

// Each record's computed values are worked out once each time records are arranged,
// however many times the sort compares it.
func TestAComputedValueIsWorkedOutOnceARecord(t *testing.T) {
	logic, records := products(t)
	for len(records) < 500 {
		next := map[string]any{}
		for key, value := range records[len(records)%4] {
			next[key] = value
		}
		next["qty"] = float64(len(records) % 37)
		records = append(records, next)
	}
	query, err := logic.Query(datalogic.Arrangement{Order: []string{"-value", "low"}, Where: "value >= 0"})
	if err != nil {
		t.Fatal(err)
	}
	query.Apply(records)
	if got, most := query.Evaluations(), int64(2*len(records)); got > most {
		t.Fatalf("%d records took %d evaluations, more than one of each computed value each", len(records), got)
	}
}

// What a data-source cannot order or keep by is said, not shown as nothing.
func TestABadArrangementIsSaid(t *testing.T) {
	logic, _ := products(t)
	if _, err := logic.Query(datalogic.Arrangement{Order: []string{"colour"}}); err == nil || !strings.Contains(err.Error(), "neither a field nor a computed value") {
		t.Errorf("an unknown order gave %v", err)
	}
	if _, err := logic.Query(datalogic.Arrangement{Where: "colour = 'red'"}); err == nil || !strings.Contains(err.Error(), `where "colour = 'red'"`) {
		t.Errorf("an unknown name in where gave %v", err)
	}
	if _, err := logic.Query(datalogic.Arrangement{Where: "qty >"}); err == nil {
		t.Error("a where that does not parse was taken")
	}
}

// The canvas shows the samples as the app will show its rows, through the same query.
func TestTheCanvasOrdersAndKeepsSamplesAsTheAppDoes(t *testing.T) {
	files := fstest.MapFS{"data/product.data.json": {Data: []byte(shopFile)}}
	root := &viewdoc.Node{ID: "root", Type: "page", Children: []*viewdoc.Node{
		{ID: "products", Type: viewdoc.DataSourceType, Props: map[string]any{"object": "product", "order": "-value", "where": "qty > 1", "limit": 2.0}},
	}}
	shown := []string{}
	for _, row := range datalogic.PreviewRows(files, ".", root)["products.rows"] {
		shown = append(shown, fmt.Sprintf("%s %s", row["name"], row["stockValue"]))
	}
	if want := []string{"lamp 50", "Shelf 50"}; !slices.Equal(shown, want) {
		t.Fatalf("the canvas shows %v, want %v", shown, want)
	}
}

// BenchmarkArrange10000 is what ordering by a computed value costs a table of ten
// thousand records, each time its records change.
func BenchmarkArrange10000(b *testing.B) {
	logic, samples := products(b)
	records := make([]map[string]any, 10000)
	for i := range records {
		record := map[string]any{}
		for key, value := range samples[i%4] {
			record[key] = value
		}
		record["qty"] = float64(i % 97)
		records[i] = record
	}
	query, err := logic.Query(datalogic.Arrangement{Order: []string{"-value"}, Where: "value > 10"})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		query.Apply(records)
	}
}

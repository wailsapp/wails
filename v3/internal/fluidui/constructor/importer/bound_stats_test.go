package importer_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
)

// shopTable is a table of orders with money, a time of day and a computed value of
// another table's rows, which a data file cannot work out yet.
const shopTable = `"database": {"tables": [{"id": "orders", "columns": [
	{"name": "item", "type": "text"}, {"name": "status", "type": "text", "choices": ["Open", "Paid"]},
	{"name": "qty", "type": "integer"}, {"name": "price", "type": "real", "format": "money"},
	{"name": "opens_at", "type": "time"}],
	"computedColumns": [{"name": "lines", "computed": "count(order_lines)"}],
	"sampleRows": [{"item": "Tea", "status": "Paid", "qty": 2, "price": 2.5, "opens_at": "9.30am"},
		{"item": "Cake", "status": "Open", "qty": 1, "price": "3.75", "opens_at": "14:00"}]}]}`

// A money column is a money field in the project's currency, which a view shows as
// money without a format, and a time column is a time of day, its samples written
// HH:MM.
func TestMoneyIsAMoneyFieldInTheProjectsCurrencyAndATimeIsATimeOfDay(t *testing.T) {
	result := withData(t, project(``, shopTable, `"config": {"currency": "usd"}`))
	order := object(t, result, "order")
	price, _ := order.Field("price")
	if price.Type != dataobject.TypeMoney || price.Currency != "USD" {
		t.Errorf("price %+v, want money in USD", price)
	}
	opens, _ := order.Field("opens_at")
	if opens.Type != dataobject.TypeTimeOfDay {
		t.Errorf("opens_at %+v, want a time of day", opens)
	}
	encoded, _ := json.Marshal(order.Samples)
	if want := `[{"id":1,"item":"Tea","opens_at":"09:30","price":2.5,"qty":2,"status":"Paid"},{"id":2,"item":"Cake","opens_at":"14:00","price":3.75,"qty":1,"status":"Open"}]`; string(encoded) != want {
		t.Errorf("samples %s, want %s", encoded, want)
	}
	pounds := object(t, withData(t, project(``, shopTable)), "order")
	if price, _ := pounds.Field("price"); price.Type != dataobject.TypeMoney || price.Currency != "" {
		t.Errorf("with no currency configured, price %+v, want money in a data file's own pounds", price)
	}
	other := object(t, withData(t, project(``, shopTable, `"config": {"currency": "XYZ"}`)), "order")
	if price, _ := other.Field("price"); price.Type != "float64" {
		t.Errorf("in a currency no data file has, price %+v, want a number shown in that format", price)
	}
}

// A stat that adds up a table binds its rows to the data-source and keeps what it
// adds up; one that reads what a view cannot work out keeps its dash and says why.
func TestAStatBindsTheRowsItAddsUp(t *testing.T) {
	stats := `{"id": "takings", "type": "stat", "props": {"label": "Takings", "value": "1,284",
			"binding": {"source": "orders", "aggregate": "SUM", "expression": "qty * price", "where": "status = 'Paid' and opens_at < now.time", "format": "currency"}}},
		{"id": "open", "type": "stat", "props": {"label": "Open", "binding": {"source": "orders", "aggregate": "count", "filterBy": "status", "filterValue": "Open"}}},
		{"id": "lines", "type": "stat", "props": {"label": "Lines", "binding": {"source": "orders", "aggregate": "sum", "column": "lines"}}},
		{"id": "chosen", "type": "stat", "props": {"label": "Chosen", "binding": {"source": "orders", "aggregate": "count", "where": "id = node.table_1.value"}}},
		{"id": "both", "type": "stat", "props": {"label": "Both", "binding": {"compute": "node.takings.total - node.open.total"}}}`
	result := withData(t, project(stats, shopTable, `"config": {"currency": "usd"}`))
	takings := node(t, result, "main.view.json", "takings")
	for key, want := range map[string]any{"aggregate": "sum", "expression": "qty * price", "where": "status = 'Paid' and opens_at < now.time", "format": "currency", "currency": "$"} {
		if takings.Props[key] != want {
			t.Errorf("takings %s is %v, want %v", key, takings.Props[key], want)
		}
	}
	for _, key := range []string{"binding", "value"} {
		if _, kept := takings.Props[key]; kept {
			t.Errorf("takings kept %s", key)
		}
	}
	if bindings, _ := takings.Bindings(); bindings["rows"].Source != "orders.rows" {
		t.Errorf("takings is bound to %+v", bindings)
	}
	if open := node(t, result, "main.view.json", "open"); open.Props["filterBy"] != "status" || open.Props["filterValue"] != "Open" {
		t.Errorf("open %v", open.Props)
	}
	for id, says := range map[string]string{"lines": "count(order_lines)", "chosen": "node.table_1.value"} {
		n := node(t, result, "main.view.json", id)
		if n.Props["value"] != "—" || len(n.Extra["bindings"]) > 0 {
			t.Errorf("%s shows %v, bound %s: a stat that cannot add up its rows shows a dash", id, n.Props["value"], n.Extra["bindings"])
		}
		if found := notesAbout(result, "binding"); !hasNoteSaying(found, id, says) {
			t.Errorf("no note on %s says it reads %s: %v", id, says, found)
		}
	}
	if both := node(t, result, "main.view.json", "both"); both.Props["value"] != "—" {
		t.Errorf("a stat worked out from other stats shows %v", both.Props["value"])
	}
}

// A chart over a table binds its rows and keeps its x, buckets, where and series,
// and the catalogue's sample bars go.
func TestAChartBindsTheRowsItDraws(t *testing.T) {
	charts := `{"id": "by-status", "type": "chart", "props": {"kind": "bar", "source": "orders", "x": "status", "where": "qty > 0", "sort": "value",
			"labels": ["Mon", "Tue"], "values": [1, 2], "seriesLabel": "Sales", "order": ["Paid", "Open"],
			"series": [{"label": "Takings", "aggregate": "sum", "expression": "qty * price"}, {"label": "Orders", "aggregate": "count"}]}},
		{"id": "by-invoice", "type": "chart", "props": {"kind": "bar", "source": "orders", "x": "invoice.issued_on"}},
		{"id": "by-line", "type": "chart", "props": {"kind": "bar", "source": "orders", "x": "status",
			"series": [{"label": "Lines", "aggregate": "sum", "expression": "sum(order_lines.amount)"}]}}`
	result := withData(t, project(charts, shopTable))
	chart := node(t, result, "main.view.json", "by-status")
	for _, key := range []string{"x", "where", "sort", "series", "chartType"} {
		if _, kept := chart.Props[key]; !kept {
			t.Errorf("%s did not come across: %v", key, chart.Props)
		}
	}
	for _, key := range []string{"items", "labels", "values", "seriesLabel", "order", "source"} {
		if _, kept := chart.Props[key]; kept {
			t.Errorf("the bound chart kept %s", key)
		}
	}
	if series, _ := chart.Props["series"].([]any); len(series) != 2 {
		t.Errorf("series %v", chart.Props["series"])
	}
	if !hasNoteSaying(notesAbout(result, "order"), "by-status", "its bars went Paid, Open, and a chart's go in the order of status's choices, Open, Paid") {
		t.Errorf("the order's note does not say the choices give it: %v", notesAbout(result, "order"))
	}
	other := node(t, result, "main.view.json", "by-invoice")
	if bindings, _ := other.Bindings(); bindings["rows"].Source != "" || !hasNoteSaying(notesAbout(result, "source"), "by-invoice", "invoice.issued_on") {
		t.Errorf("a chart of another table's field is bound %v, notes %v", bindings, notesAbout(result, "source"))
	}
	lines := node(t, result, "main.view.json", "by-line")
	if bindings, _ := lines.Bindings(); bindings["rows"].Source != "" || !hasNoteSaying(notesAbout(result, "source"), "by-line", "series 1: expression sum(order_lines.amount) totals another table's rows") {
		t.Errorf("a labelled series totalling another table is bound %v, notes %v", bindings, notesAbout(result, "source"))
	}
}

func hasNoteSaying(notes []importer.Note, node, says string) bool {
	for _, note := range notes {
		if note.Node == node && strings.Contains(note.Reason, says) {
			return true
		}
	}
	return false
}

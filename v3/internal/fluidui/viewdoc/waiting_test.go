package viewdoc

import (
	"encoding/json"
	"strings"
	"testing"
)

// Rows that follow a record nothing has chosen are none, and a node bound to them says
// what to choose: a table, a list and a chart in place of their rows, and a stat beneath a dash
// rather than adding them up to 0. Rows that are none for want of records say nothing
// of choosing.
func TestRowsWaitingOnAChoiceSayWhatToChoose(t *testing.T) {
	waiting := map[string]string{"orderLines.rows": "Choose an order"}
	for _, c := range []struct{ node, value, said string }{
		{`{"id": "n", "type": "stat", "props": {"label": "Lines", "aggregate": "count"}, "bindings": {"rows": {"source": "orderLines.rows"}}}`, StatWaiting, "Choose an order"},
		{`{"id": "n", "type": "stat", "props": {"label": "Lines", "aggregate": "count"}, "bindings": {"rows": {"source": "lines.rows"}}}`, "0", ""},
		{`{"id": "n", "type": "table", "props": {"columns": ["Product"]}, "bindings": {"rows": {"source": "orderLines.rows"}}}`, "", "Choose an order"},
		{`{"id": "n", "type": "list", "props": {"itemColumn": "Product"}, "bindings": {"rows": {"source": "orderLines.rows"}}}`, "", "Choose an order"},
		{`{"id": "n", "type": "chart", "props": {"x": "product", "series": [{"aggregate": "count"}], "showTable": true}, "bindings": {"rows": {"source": "orderLines.rows"}}}`, "", "Choose an order"},
	} {
		var node Node
		if err := json.Unmarshal([]byte(c.node), &node); err != nil {
			t.Fatal(err)
		}
		window := &Window{Width: 800, Height: 600, Root: &Node{ID: "root", Type: "column", Children: []*Node{&node}}}
		widgets, _, err := BuildWidgetsWithOptions(window, "", RenderOptions{Design: true, Waiting: waiting,
			BoundRows: map[string][]map[string]string{"orderLines.rows": {}, "lines.rows": {}}})
		if err != nil {
			t.Fatal(err)
		}
		texts := map[string]string{}
		for _, w := range widgets {
			texts[w.ID] = w.Text
		}
		if c.value != "" && texts[WidgetID("n")+"::value"] != c.value {
			t.Errorf("%s shows %q, want %q", c.node, texts[WidgetID("n")+"::value"], c.value)
		}
		said := texts[WidgetID("n")+"::empty"]
		if strings.Contains(c.node, `"chart"`) {
			said = texts[WidgetID("n")+"::table::empty"]
		}
		if said != c.said {
			t.Errorf("%s says %q, want %q", c.node, said, c.said)
		}
	}
}

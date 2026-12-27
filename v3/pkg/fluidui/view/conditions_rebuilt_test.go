package view

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestAConditionFollowsAComponentMadeAgain: a stat compiled again from its rows, and a
// chart and a toggle-group compiled again from their items, keep following their
// visibleWhen afterwards.
func TestAConditionFollowsAComponentMadeAgain(t *testing.T) {
	type line struct{ Qty float64 }
	rows := fluidui.NewProperty([]line{{Qty: 1}})
	points := fluidui.NewProperty([]string{"Jan: 1"})
	tags := fluidui.NewProperty([]string{"a"})
	b := NewBindings()
	BindRows(b, "t.lines", rows)
	BindReadOnly(b, "t.points", points)
	BindReadOnly(b, "t.tags", tags)
	Bind(b, "t.picked", fluidui.NewProperty(""))
	when := `"visibleWhen": {"node": "show", "checked": true}`
	h := mountNodes(t, b,
		`{"id": "show", "type": "checkbox", "props": {"label": "Show"}}`,
		`{"id": "total", "type": "stat", "props": {"label": "Total", "aggregate": "sum", "column": "qty", `+when+`},
		  "bindings": {"rows": {"source": "t.lines", "mode": "oneWay"}}}`,
		`{"id": "trend", "type": "chart", "props": {`+when+`}, "bindings": {"items": {"source": "t.points", "mode": "oneWay"}}}`,
		`{"id": "tags", "type": "toggle-group", "props": {"multiple": true, `+when+`},
		  "bindings": {"items": {"source": "t.tags", "mode": "oneWay"}, "value": {"source": "t.picked", "mode": "twoWay"}}}`)
	nodes := []string{"total", "trend", "tags"}
	shown := func(want bool, when string) {
		t.Helper()
		h.settle()
		for _, node := range nodes {
			if got := h.native.UI.Visible(viewdoc.WidgetID(node)); got != want {
				t.Errorf("%s: %s shown %v, want %v", when, node, got, want)
			}
		}
	}
	shown(false, "to begin with")
	rows.Set([]line{{Qty: 1}, {Qty: 2}})
	points.Set([]string{"Jan: 1", "Feb: 2"})
	tags.Set([]string{"a", "b"})
	shown(false, "once they are made again")
	h.press(h.view.control("show").ID)
	shown(true, "after ticking the box")
	rows.Set([]line{{Qty: 3}})
	points.Set([]string{"Mar: 3"})
	tags.Set([]string{"c"})
	shown(true, "made again while shown")
	h.press(h.view.control("show").ID)
	shown(false, "after unticking the box")
}

package importer_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A visibleWhen or enabledWhen comes across as a view writes it: a count of a table's
// rows counts its data-source's, which the view gets; a control's value or tick and a
// window's being open read what they read in the project. One that reads the row
// chosen in a table stays behind with a note, rather than hiding its component for
// good, and remember stays on a control that keeps its value.
func TestConditionsAndRememberComeAcross(t *testing.T) {
	nodes := `{"id": "none", "type": "empty-state", "props": {"title": "No orders", "visibleWhen": {"source": "orders", "count": "== 0"}}},
		{"id": "paid", "type": "text", "props": {"text": "Paid", "visibleWhen": {"source": "orders", "filterBy": "status", "filterValue": "Paid", "where": "qty > 1", "count": "> 0"}}},
		{"id": "agree", "type": "checkbox", "props": {"label": "Agree"}},
		{"id": "go", "type": "button", "props": {"label": "Go", "enabledWhen": {"node": "agree", "checked": true}}},
		{"id": "table_1", "type": "table", "props": {"source": "orders"}},
		{"id": "chosen", "type": "button", "props": {"label": "Open", "enabledWhen": {"node": "table_1", "value": "!= ''"}}},
		{"id": "away", "type": "text", "props": {"text": "Settings are open", "visibleWhen": {"window": "Settings Window", "open": true}}},
		{"id": "lines", "type": "text", "props": {"text": "Lines", "visibleWhen": {"source": "orders", "where": "count(order_lines) > 0", "count": "> 0"}}},
		{"id": "budget", "type": "slider", "props": {"label": "Budget", "remember": true}}`
	data := []byte(strings.Replace(string(project(nodes, shopTable)), `]}}]`, `]}}, {"id": "Settings Window", "name": "Settings", "title": "Settings", "width": 300, "height": 200, "root": {"id": "p2", "type": "page"}}]`, 1))
	result := withData(t, data)
	main := func(id string) *viewdoc.Node { return node(t, result, "main.view.json", id) }
	for id, want := range map[string]map[string]any{
		"none": {"source": "orders", "count": "== 0"},
		"paid": {"source": "orders", "filterBy": "status", "filterValue": "Paid", "where": "qty > 1", "count": "> 0"},
		"away": {"window": "settings-window", "open": true},
	} {
		if got := main(id).Props[viewdoc.PropVisibleWhen]; !reflect.DeepEqual(got, want) {
			t.Errorf("%s visibleWhen %v, want %v", id, got, want)
		}
	}
	if got := main("go").Props[viewdoc.PropEnabledWhen]; !reflect.DeepEqual(got, map[string]any{"node": "agree", "checked": true}) {
		t.Errorf("go enabledWhen %v", got)
	}
	if main("data-order") == nil {
		t.Error("the view counts orders' rows and has no data-source for them")
	}
	if _, kept := main("chosen").Props[viewdoc.PropEnabledWhen]; kept || !hasNoteSaying(notesAbout(result, viewdoc.PropEnabledWhen), "chosen", "chooses no row") {
		t.Errorf("a condition on a table's chosen row: kept %v, notes %v", kept, notesAbout(result, viewdoc.PropEnabledWhen))
	}
	if _, kept := main("lines").Props[viewdoc.PropVisibleWhen]; kept || !hasNoteSaying(notesAbout(result, viewdoc.PropVisibleWhen), "lines", "totals another table's rows") {
		t.Errorf("a count whose where reads another table: kept %v", kept)
	}
	if main("budget").Props["remember"] != true || hasNote(result, importer.NoEquivalent, "budget", "remember") {
		t.Errorf("the slider did not keep remember: %v", main("budget").Props)
	}
	without, err := importer.Convert(project(`{"id": "none", "type": "text", "props": {"text": "None", "visibleWhen": {"source": "orders", "count": "== 0"}}}`, shopTable), nil, importer.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !hasNote(without, importer.NeedsData, "none", viewdoc.PropVisibleWhen) {
		t.Errorf("with no data converter, a count condition is not noted: %v", without.Notes)
	}
}

package importer_test

import (
	"encoding/json"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// bindingData binds each table with a source to a data-source of that name, as the
// Data converter that makes tables data objects does.
type bindingData struct{}

func (bindingData) Project(map[string]json.RawMessage) (map[string][]byte, []importer.Note, error) {
	return nil, nil, nil
}

func (bindingData) Node(_ string, n *viewdoc.Node) []importer.Note {
	source, _ := n.Props["source"].(string)
	if n.Type != "table" || source == "" {
		return nil
	}
	delete(n.Props, "source")
	if n.Extra == nil {
		n.Extra = map[string]json.RawMessage{}
	}
	n.Extra["bindings"] = json.RawMessage(`{"rows": {"source": "` + source + `.rows", "mode": "oneWay"}}`)
	return []importer.Note{{Kind: importer.Converted, Node: n.ID, Property: "source", Reason: "a data-source"}}
}

// TestABoundTableKeepsItsView: once the Data converter binds a table's rows, the
// table's sorting, filters, grouping, formats, highlights and row buttons come across, and
// only what a view's table has no way to do yet is reported.
func TestABoundTableKeepsItsView(t *testing.T) {
	result, err := importer.Convert(project(`{"id": "tasks", "type": "table", "props": {"source": "tasks", "columns": ["Title", "Due"],
		"sortBy": "due", "sortDesc": true, "where": "done = false", "filterBy": "owner", "filterValueFrom": "who", "filterEmpty": "none",
		"filterEmptyText": "Choose someone", "columnFormats": {"due": "short"}, "highlight": [{"where": "due < now.date", "tone": "danger"}],
		"rowDelete": true, "rowActions": ["done = Done"], "rowActionsSet": {"done": {"done": "true"}}, "rowActionsShowWhen": {"done": "done = false"},
		"groupBy": "owner", "rowActionIcons": {"done": "check"}}}`), nil, importer.Options{Data: bindingData{}})
	if err != nil {
		t.Fatal(err)
	}
	props := node(t, result, "main.view.json", "tasks").Props
	for _, key := range []string{"sortBy", "sortDesc", "where", "filterBy", "filterValueFrom", "filterEmpty", "filterEmptyText", "columnFormats", "highlight", "rowDelete", "rowActions", "rowActionsSet", "rowActionsShowWhen", "groupBy", "rowActionIcons"} {
		if _, kept := props[key]; !kept {
			t.Errorf("%s did not come across", key)
		}
		if hasNote(result, importer.NeedsData, "tasks", key) {
			t.Errorf("%s is reported as needing data", key)
		}
	}
	if rows, ok := props["rows"]; ok {
		t.Errorf("a bound table was given static rows %v", rows)
	}
}

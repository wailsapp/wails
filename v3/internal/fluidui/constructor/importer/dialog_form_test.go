package importer_test

import (
	"encoding/json"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A Database form's title becomes a heading over its fields, which a form in a
// titled dialog repeats: "New customer" in the title bar and again under it. In a
// titled dialog or sheet the form has no heading of its own; elsewhere it keeps it.
func TestAFormInATitledDialogHasNoHeadingOfItsOwn(t *testing.T) {
	var project map[string]any
	if err := json.Unmarshal(corpus(t)["dogfood18-helpdesk"], &project); err != nil {
		t.Fatal(err)
	}
	// Put the Customers form in a dialog titled as it is, and the Tickets form in an
	// untitled one.
	var wrap func(node map[string]any)
	wrap = func(node map[string]any) {
		children, _ := node["children"].([]any)
		for i, child := range children {
			form, _ := child.(map[string]any)
			switch form["id"] {
			case "database-form_2":
				children[i] = map[string]any{"id": "customer-dialog", "type": "dialog", "props": map[string]any{"title": "New customer", "open": true}, "children": []any{form}}
			case "database-form_1":
				children[i] = map[string]any{"id": "ticket-dialog", "type": "dialog", "props": map[string]any{"title": "", "open": true}, "children": []any{form}}
			default:
				wrap(form)
			}
		}
	}
	for _, w := range project["windows"].([]any) {
		wrap(w.(map[string]any)["root"].(map[string]any))
	}
	source, err := json.Marshal(project)
	if err != nil {
		t.Fatal(err)
	}
	result, err := importer.Convert(source, nil, importer.Options{Name: "Helpdesk", Data: importer.NewObjects()})
	if err != nil {
		t.Fatal(err)
	}
	headings := map[string]bool{}
	for _, view := range result.Views {
		var converted viewdoc.Project
		if err := json.Unmarshal(result.Files[view], &converted); err != nil {
			t.Fatal(err)
		}
		for _, w := range converted.Windows {
			w.Root.Walk(func(n *viewdoc.Node) bool {
				if n.Type == "heading" {
					headings[n.ID] = true
				}
				return true
			})
		}
	}
	if headings["database-form_2-heading"] {
		t.Error("the form in the titled dialog repeats its title as a heading")
	}
	if !headings["database-form_1-heading"] || !headings["database-form_3-heading"] {
		t.Errorf("a form outside a titled dialog lost its heading: %v", headings)
	}
}

package datasource_test

import (
	"fmt"
	"testing"
)

// refusingView is a form on a product whose rule refuses a name and says so by the
// name field, and a second rule that refuses with no field, which is the action's.
// The name field has a line for its messages, as a field with any check has.
const refusingView = `{"version": 1, "windows": [{"id": "main", "width": 600, "height": 400, "root": {"id": "root", "type": "page", "children": [
	{"id": "data", "type": "data-source", "props": {"object": "product", "name": "products"}},
	{"id": "form", "type": "form", "events": {"submit": "products.save"}, "children": [
		{"id": "name", "type": "input", "props": {"label": "Name", "maxlength": 40}, "bindings": {"value": {"source": "products.current.name", "mode": "twoWay"}}},
		{"id": "note", "type": "input", "props": {"label": "Note"}, "bindings": {"value": {"source": "products.current.note", "mode": "twoWay"}}},
		{"id": "save", "type": "button", "props": {"label": "Save", "buttonType": "submit"}}
	]},
	{"id": "toasts", "type": "toaster"}
]}}]}`

const refusingProduct = `{"version": 1, "name": "Product", "table": "product", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "name", "name": "Name", "type": "string"},
	{"id": "note", "name": "Note", "type": "string"}
], "rules": [
	{"id": "no-test", "on": ["create", "update"], "conditions": [{"type": "equals", "left": "${event.name}", "right": "Test"}],
	 "actions": [{"type": "record.refuse", "params": {"field": "name", "message": "Pick a real name, not ${event.name}."}}]},
	{"id": "no-x", "on": ["create", "update"], "conditions": [{"type": "equals", "left": "${event.note}", "right": "x"}],
	 "actions": [{"type": "record.refuse", "params": {"message": "Say more than x."}}]}
]}`

// A rule's refusal that names a field shows by that field, as a field's own check
// does, and not as a toast. One that names none is the action's error.
func TestARuleRefusalShowsByItsField(t *testing.T) {
	w := tableInApp(t, viewFiles(refusingView, map[string]string{"product": refusingProduct}), "app.view.json")
	w.typeInto("name", "Test")
	w.press("save")
	w.until("the refusal by the name field", func() bool { return w.fieldMessage("name") != "" })
	if got := w.fieldMessage("name"); got != "Pick a real name, not Test." {
		t.Fatalf("the name field says %q", got)
	}
	if got := w.toasts(); len(got) != 0 {
		t.Fatalf("a refusal shown by its field is toasted as well: %q", got)
	}

	w.retype("name", "Lamp")
	w.typeInto("note", "x")
	w.press("save")
	w.until("the refusal as the action's error", func() bool { return len(w.actionErrors()) > 0 })
	if got := w.actionErrors(); len(got) != 1 || got[0] != "That did not work: Say more than x." {
		t.Fatalf("the action's errors say %q", got)
	}
	if got := w.fieldMessage("name"); got != "" {
		t.Fatalf("the name field still says %q", got)
	}
}

// actionErrors reads the toasts of the UI the view is shown in, which shows an
// embedded view's failed actions, title and description.
func (w *window) actionErrors() []string {
	var shown []string
	for n := 1; ; n++ {
		toast := fmt.Sprintf("wails:action-errors::toast:%d", n)
		title, found := w.host.Lookup(toast + "::title")
		if !found {
			return shown
		}
		description, _ := w.host.Lookup(toast + "::description")
		shown = append(shown, title.Text+": "+description.Text)
	}
}

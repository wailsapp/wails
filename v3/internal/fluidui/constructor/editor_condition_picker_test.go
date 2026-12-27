package constructor

import (
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// pickedCondition is what the note's visibleWhen holds now, as the file keeps it.
func pickedCondition(t *testing.T, e *Editor) any {
	t.Helper()
	n := e.Document.Node("note")
	if n == nil {
		t.Fatal("no note")
	}
	return n.Props[viewdoc.PropVisibleWhen]
}

// asAgentWrites is the condition an agent writes as JSON, as the file keeps it.
func asAgentWrites(t *testing.T, raw string) map[string]any {
	t.Helper()
	c, _, err := viewdoc.ParseCondition(raw)
	if err != nil {
		t.Fatal(err)
	}
	return c.Map()
}

// TestTheInspectorPicksAConditionAsAnAgentWritesIt: Visible when is chosen from what
// the window has, a data-source and its fields, a component, a box or a view, and
// each choice writes the condition an agent writes with wails_view_write.
func TestTheInspectorPicksAConditionAsAnAgentWritesIt(t *testing.T) {
	skipSlow(t)
	e := conditionsEditorWith(t,
		`{"id": "note", "type": "text", "props": {"text": "Note"}}`,
		`{"id": "sure", "type": "checkbox", "props": {"label": "I am sure"}}`,
	)
	selectForBinding(t, e, "note")
	const kind = "property:visibleWhen:kind"
	if !hasWidget(e, kind) || hasWidget(e, "property:visibleWhen:source") {
		t.Fatalf("a component with no condition shows no kind picker, or shows more than it")
	}
	steps := []struct {
		id, value, want string
	}{
		{kind, viewdoc.ConditionChecked, `{"node": "sure", "checked": true}`},
		{"property:visibleWhen:checked", "false", `{"node": "sure", "checked": false}`},
		{kind, viewdoc.ConditionValue, `{"node": "sure", "value": "!= ''"}`},
		{"property:visibleWhen:node", "name", `{"node": "name", "value": "!= ''"}`},
		{"property:visibleWhen:compare", "==", `{"node": "name", "value": "== ''"}`},
		{"property:visibleWhen:compare-value", "Plug", `{"node": "name", "value": "== 'Plug'"}`},
		{kind, viewdoc.ConditionRowCount, `{"source": "products", "count": "> 0"}`},
		{"property:visibleWhen:compare", ">=", `{"source": "products", "count": ">= 0"}`},
		{"property:visibleWhen:compare-value", "3", `{"source": "products", "count": ">= 3"}`},
		{"property:visibleWhen:filter-by", "qty", `{"source": "products", "filterBy": "qty", "filterValue": "", "count": ">= 3"}`},
		{"property:visibleWhen:filter-op", "atMost", `{"source": "products", "filterBy": "qty", "filterOp": "atMost", "filterValue": "", "count": ">= 3"}`},
		{"property:visibleWhen:filter-value", "2", `{"source": "products", "filterBy": "qty", "filterOp": "atMost", "filterValue": "2", "count": ">= 3"}`},
		{"property:visibleWhen:where", "price > 1", `{"source": "products", "filterBy": "qty", "filterOp": "atMost", "filterValue": "2", "where": "price > 1", "count": ">= 3"}`},
		{kind, viewdoc.ConditionWindow, `{"window": "stock", "open": true}`},
		{"property:visibleWhen:open", "false", `{"window": "stock", "open": false}`},
	}
	for _, step := range steps {
		changeSelect(t, e, step.id, step.value)
		if got, want := pickedCondition(t, e), asAgentWrites(t, step.want); !reflect.DeepEqual(got, want) {
			t.Fatalf("after %s = %s the note's visibleWhen is %v, an agent writes %v; status %q", step.id, step.value, got, want, e.Status)
		}
		if step.id == "property:visibleWhen:where" {
			// Every picker a count with a filter shows has a name of its own.
			if err := e.UI.Layout(e.bounds); err != nil {
				t.Fatal(err)
			}
			for _, problem := range inspectorNameProblems(e) {
				t.Errorf("a count condition's pickers: %s", problem)
			}
		}
	}
	if says := widgetText(t, e, "property:visibleWhen:says"); says != "Shown while window stock is closed" {
		t.Errorf("the picker says %q", says)
	}
	// Each choice is one step to undo, and Always takes the condition away.
	undoStep(t, e)
	if got := pickedCondition(t, e); !reflect.DeepEqual(got, asAgentWrites(t, `{"window": "stock", "open": true}`)) {
		t.Errorf("undo leaves %v", got)
	}
	changeSelect(t, e, kind, "")
	if got := pickedCondition(t, e); got != nil {
		t.Errorf("Always leaves %v", got)
	}
}

// TestTheInspectorShowsAConditionAsItIsAndKeepsWhatIsMissing: a condition read from
// the file shows in the pickers, a component it names that is gone stays choosable
// rather than being rewritten, and a box it reads is offered by name.
func TestTheInspectorShowsAConditionAsItIsAndKeepsWhatIsMissing(t *testing.T) {
	e := conditionsEditorWith(t,
		`{"id": "sure", "type": "checkbox", "props": {"label": "I am sure"}}`,
		`{"id": "go", "type": "button", "props": {"label": "Go", "enabledWhen": {"node": "sure", "checked": true}, "visibleWhen": {"node": "gone", "value": "!= ''"}}}`,
	)
	selectForBinding(t, e, "go")
	if says := widgetText(t, e, "property:enabledWhen:says"); says != "Usable while sure is checked" {
		t.Errorf("Enabled when says %q", says)
	}
	w, ok := e.UI.Lookup("property:visibleWhen:node")
	if !ok || w.Choice != "gone" {
		t.Fatalf("the component picker is %v", w)
	}
	labels := map[string]string{}
	for _, option := range w.Options {
		labels[option.Value] = option.Label
	}
	if labels["gone"] != "gone (missing)" || labels["name"] != "name · input" || labels["sure"] != "sure · checkbox" {
		t.Errorf("the component picker offers %v", labels)
	}
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	for _, problem := range inspectorNameProblems(e) {
		t.Errorf("a component's condition pickers: %s", problem)
	}
	if _, ok := labels["go"]; ok {
		t.Errorf("a component's condition is offered the component itself")
	}
	if got := e.Document.Node("go").Props[viewdoc.PropVisibleWhen]; !reflect.DeepEqual(got, map[string]any{"node": "gone", "value": "!= ''"}) {
		t.Errorf("showing the picker rewrote the condition to %v", got)
	}
}

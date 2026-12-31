package viewdoc

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestParseConditionReadsEachKind(t *testing.T) {
	cases := []struct {
		value any
		want  Condition
		words string
	}{
		{map[string]any{"source": "tasks", "count": "== 0"}, Condition{Kind: ConditionRowCount, Source: "tasks", Compare: Comparison{Op: "==", Text: "0", Numeric: true}}, "tasks row count == 0"},
		{`{"source": "tasks", "filterBy": "done", "filterValue": "No", "count": "> 0"}`, Condition{Kind: ConditionRowCount, Source: "tasks", FilterBy: "done", FilterValue: "No", Compare: Comparison{Op: ">", Text: "0", Numeric: true}}, "tasks row count where done is 'No' > 0"},
		{map[string]any{"source": "tasks", "where": "qty < 5", "count": ">= 1"}, Condition{Kind: ConditionRowCount, Source: "tasks", Where: "qty < 5", Compare: Comparison{Op: ">=", Text: "1", Number: 1, Numeric: true}}, "tasks row count where qty < 5 >= 1"},
		{map[string]any{"node": "search", "value": "!= ''"}, Condition{Kind: ConditionValue, Node: "search", Compare: Comparison{Op: "!=", Text: ""}}, "search value != ''"},
		{map[string]any{"node": "agree", "checked": true}, Condition{Kind: ConditionChecked, Node: "agree", Want: true}, "agree is checked"},
		{map[string]any{"window": "settings", "open": false}, Condition{Kind: ConditionWindow, Window: "settings"}, "window settings is closed"},
	}
	for _, c := range cases {
		got, set, err := ParseCondition(c.value)
		if err != nil || !set {
			t.Fatalf("ParseCondition(%v) = %v, %v", c.value, set, err)
		}
		if got != c.want {
			t.Errorf("ParseCondition(%v) = %+v, want %+v", c.value, got, c.want)
		}
		if words := got.Describe(); words != c.words {
			t.Errorf("Describe = %q, want %q", words, c.words)
		}
		again, _, err := ParseCondition(got.Map())
		if err != nil || again != got {
			t.Errorf("Map does not read back: %+v, %v", again, err)
		}
	}
	for _, empty := range []any{nil, "", " ", map[string]any{}} {
		if _, set, err := ParseCondition(empty); set || err != nil {
			t.Errorf("ParseCondition(%#v) = set %v, %v; want unset", empty, set, err)
		}
	}
	for value, want := range map[string]string{
		`{"count": "== 0"}`: "names one of source",
		`{"source": "tasks", "node": "x", "count": "== 0"}`:     "names one of source",
		`{"source": "tasks"}`:                                   "needs count",
		`{"source": "tasks", "count": "== many"}`:               "compares with a number",
		`{"source": "tasks", "count": "== 0", "colour": "red"}`: `unknown field "colour"`,
		`{"source": "tasks", "filterOp": "equals", "count": 1}`: "need filterBy",
		`{"node": "agree"}`:                                     "sets value",
		`{"node": "agree", "value": "=="}`:                      "no value to compare with",
		`not json`:                                              "a condition is an object",
	} {
		if _, _, err := ParseCondition(value); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("ParseCondition(%s) = %v, want an error with %q", value, err, want)
		}
	}
}

func TestComparisonsCompareNumbersAndText(t *testing.T) {
	cases := []struct {
		comparison string
		value      ControlValue
		want       bool
	}{
		{"== 0", ControlValue{Number: 0, Numeric: true}, true},
		{"> 2", ControlValue{Text: "10"}, true}, // text that reads as a number compares as one
		{"< 2", ControlValue{Text: "10"}, false},
		{"!= ''", ControlValue{Text: "  "}, false},
		{"!= ''", ControlValue{Text: "milk"}, true},
		{"== 'done'", ControlValue{Text: "done"}, true},
		{"done", ControlValue{Text: "done"}, true},
		{">= 'b'", ControlValue{Text: "c"}, true},
	}
	for _, c := range cases {
		compare, err := ParseComparison(c.comparison)
		if err != nil {
			t.Fatal(err)
		}
		condition := Condition{Kind: ConditionValue, Node: "n", Compare: compare}
		if got := condition.Holds(0, c.value, false); got != c.want {
			t.Errorf("%q on %+v = %v, want %v", c.comparison, c.value, got, c.want)
		}
		if negated := condition.Negate().Holds(0, c.value, false); negated == c.want {
			t.Errorf("negated %q on %+v = %v, want %v", c.comparison, c.value, negated, !c.want)
		}
	}
}

// conditionWindow has an empty state shown when tasks has no open rows, a list of the
// open ones, a button enabled while a box is ticked and a note shown while a search
// box holds text.
func conditionWindow() *Window {
	return &Window{ID: "main", Width: 640, Height: 480, Root: &Node{ID: "page", Type: "page", Children: []*Node{
		{ID: "empty", Type: "text", Props: map[string]any{"text": "Nothing to do", "visibleWhen": map[string]any{"source": "tasks", "filterBy": "done", "filterValue": "No", "count": "== 0"}}},
		{ID: "agree", Type: "checkbox", Props: map[string]any{"label": "I agree"}},
		{ID: "go", Type: "button", Props: map[string]any{"label": "Go", "enabledWhen": map[string]any{"node": "agree", "checked": true}}},
		{ID: "search", Type: "input", Props: map[string]any{"label": "Search"}},
		{ID: "searching", Type: "text", Props: map[string]any{"text": "Searching", "visibleWhen": `{"node": "search", "value": "!= ''"}`}},
		{ID: "late", Type: "badge", Props: map[string]any{"text": "Late", "visibleWhen": map[string]any{"source": "tasks.rows", "where": "late", "count": "> 0"}}},
	}}}
}

type lateExpressions struct{}

func (lateExpressions) Eval(expression string, field func(string) (string, bool)) (any, error) {
	value, _ := field(expression)
	return value == "yes", nil
}

func TestTheCanvasDimsAndExplainsAComponentItsConditionHides(t *testing.T) {
	theme := fluidui.NeutralLight()
	rows := map[string][]map[string]string{"tasks.rows": {{"title": "Milk", "done": "No", "late": "no"}}}
	widgets, issues, err := BuildWidgetsWithOptions(conditionWindow(), "", RenderOptions{Design: true, Theme: &theme, BoundRows: rows, Expressions: lateExpressions{}})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) > 0 {
		t.Fatalf("issues: %v", issues)
	}
	byID := map[string]*fluidui.Widget{}
	for _, w := range widgets {
		byID[w.ID] = w
	}
	empty := byID[WidgetID("empty")]
	if empty.Hidden || empty.Opacity == nil || *empty.Opacity > .5 {
		t.Errorf("the empty state with an open task is not dimmed: hidden %v, opacity %v", empty.Hidden, empty.Opacity)
	}
	if empty.Tooltip != "Hidden when tasks row count where done is 'No' != 0" {
		t.Errorf("the empty state's note = %q", empty.Tooltip)
	}
	if late := byID[WidgetID("late")]; late.Opacity == nil {
		t.Errorf("the late badge shows on the canvas, though no row is late")
	}
	if searching := byID[WidgetID("searching")]; searching.Opacity == nil {
		t.Errorf("the search note shows on the canvas while the search box is empty")
	}
	for _, w := range widgets {
		if strings.HasPrefix(w.ID, WidgetID("go")) && w.Disabled {
			t.Errorf("the canvas disables %s; its controls are inert and it is drawn as it is", w.ID)
		}
	}

	// Outside the canvas the same conditions hide and disable.
	widgets, _, err = BuildWidgetsWithOptions(conditionWindow(), "", RenderOptions{Theme: &theme, BoundRows: rows, Expressions: lateExpressions{}})
	if err != nil {
		t.Fatal(err)
	}
	byID = map[string]*fluidui.Widget{}
	for _, w := range widgets {
		byID[w.ID] = w
	}
	if !byID[WidgetID("empty")].Hidden || !byID[WidgetID("searching")].Hidden || !byID[WidgetID("late")].Hidden {
		t.Errorf("a condition that does not hold leaves its component shown outside the canvas")
	}
	if !byID[WidgetID("go")].Disabled {
		t.Errorf("Go is enabled though the box is not ticked")
	}
}

func TestConditionsThatDoNotReadAreProblems(t *testing.T) {
	window := &Window{ID: "main", Width: 400, Height: 300, Root: &Node{ID: "page", Type: "page", Children: []*Node{
		{ID: "a", Type: "text", Props: map[string]any{"visibleWhen": `{"source": "tasks"}`}},
		{ID: "b", Type: "text", Props: map[string]any{"visibleWhen": map[string]any{"node": "nowhere", "checked": true}}},
		{ID: "c", Type: "text", Props: map[string]any{"enabledWhen": map[string]any{"node": "c", "value": "x"}}},
	}}}
	theme := fluidui.NeutralLight()
	_, issues, err := BuildWidgetsWithOptions(window, "", RenderOptions{Theme: &theme})
	if err != nil {
		t.Fatal(err)
	}
	window.Root.Walk(func(n *Node) bool { issues = append(issues, ValidateNode(n)...); return true })
	want := map[string]string{"a": "needs count", "c": "cannot read the component itself"}
	for _, issue := range issues {
		if text, ok := want[issue.NodeID]; ok && strings.Contains(issue.Message, text) {
			delete(want, issue.NodeID)
		}
	}
	if len(want) > 0 {
		t.Errorf("no problem reported for %v in %v", want, issues)
	}
	// A component the window does not have is the design check's, which names it.
	found := false
	for _, p := range CheckDesign(&Project{Version: 1, Name: "Tasks", Windows: []*Window{window}}, DesignOptions{Views: true}) {
		found = found || p.Node == "b" && p.Code == CodeConditionComponent && strings.Contains(p.Message, `"nowhere"`)
	}
	if !found {
		t.Errorf("the design check does not say b reads a component there is none of")
	}
}

// TestTheConditionRuntimeFollowsRowsAndControls is Preview's and an application's
// side: the widgets in a UI, rows given as they change, values read as typed.
func TestTheConditionRuntimeFollowsRowsAndControls(t *testing.T) {
	theme := fluidui.NeutralLight()
	ui := fluidui.NewUI()
	window := conditionWindow()
	widgets, _, err := BuildWidgetsWithOptions(window, "", RenderOptions{Theme: &theme, UI: ui})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	runtime := NewConditionRuntime(ui, window, lateExpressions{})
	defer runtime.Close()
	if got := runtime.Sources(); len(got) != 1 || got[0] != "tasks.rows" {
		t.Fatalf("Sources = %v", got)
	}
	shown := func(node string) bool { return ui.Visible(WidgetID(node)) }
	enabled := func(node string) bool {
		return ui.Enabled(WidgetID(node)+"::control") || ui.Enabled(WidgetID(node)) && !hasControl(ui, node)
	}
	settle := func() {
		runtime.Tick()
		ui.Flush()
	}
	settle()
	if !shown("empty") || shown("late") || shown("searching") || enabled("go") {
		t.Fatalf("with no rows: empty %v, late %v, searching %v, go enabled %v", shown("empty"), shown("late"), shown("searching"), enabled("go"))
	}

	runtime.SetRows("tasks.rows", mapRows([]map[string]string{{"done": "No", "late": "yes"}, {"done": "Yes", "late": "no"}}))
	settle()
	if shown("empty") || !shown("late") {
		t.Errorf("with an open late task: empty %v, late %v", shown("empty"), shown("late"))
	}
	runtime.SetRows("tasks.rows", mapRows([]map[string]string{{"done": "Yes", "late": "no"}}))
	settle()
	if !shown("empty") || shown("late") {
		t.Errorf("with every task done: empty %v, late %v", shown("empty"), shown("late"))
	}

	agree, _ := ui.Lookup(WidgetID("agree") + "::control")
	if agree == nil {
		agree, _ = ui.Lookup(WidgetID("agree"))
	}
	agree.Checked = true
	search, _ := ui.Lookup(WidgetID("search") + "::control")
	search.Text = "milk"
	settle()
	if !enabled("go") || !shown("searching") {
		t.Errorf("after ticking and typing: go enabled %v, searching %v", enabled("go"), shown("searching"))
	}
	var heard []string
	runtime.Trace = func(node, result, why string) { heard = append(heard, node+" "+result) }
	search.Text = ""
	settle()
	if shown("searching") || len(heard) != 1 || heard[0] != "searching hidden" {
		t.Errorf("after clearing the search: searching %v, heard %v", shown("searching"), heard)
	}
	if changed := runtime.Tick(); changed {
		t.Errorf("a Tick with nothing changed changed something")
	}
}

func hasControl(ui *fluidui.UI, node string) bool {
	_, ok := ui.Lookup(WidgetID(node) + "::control")
	return ok
}

// TestAComponentEnabledLaterIsUsableThroughout: a group, tabs, a tab, an accordion and
// a labelled field whose enabledWhen does not hold at first are disabled, and once it
// holds every part of each can be used, not only the part the runtime enables.
func TestAComponentEnabledLaterIsUsableThroughout(t *testing.T) {
	when := map[string]any{"node": "agree", "checked": true}
	window := &Window{ID: "main", Width: 640, Height: 480, Root: &Node{ID: "page", Type: "page", Children: []*Node{
		{ID: "agree", Type: "checkbox", Props: map[string]any{"label": "I agree"}},
		{ID: "size", Type: "radio-group", Props: map[string]any{"label": "Size", "options": []any{"S", "M"}, "enabledWhen": when}},
		{ID: "align", Type: "toggle-group", Props: map[string]any{"options": []any{"Left", "Right"}, "enabledWhen": when}},
		{ID: "name", Type: "input", Props: map[string]any{"label": "Name", "enabledWhen": when}},
		{ID: "more", Type: "accordion", Props: map[string]any{"title": "More", "enabledWhen": when},
			Children: []*Node{{ID: "inside", Type: "text", Props: map[string]any{"text": "Inside"}}}},
		{ID: "pages", Type: "tabs", Props: map[string]any{"enabledWhen": when}, Children: []*Node{
			{ID: "one", Type: "tab", Props: map[string]any{"label": "One"}},
			{ID: "two", Type: "tab", Props: map[string]any{"label": "Two"}},
		}},
		// A tab of its own, whose button is in the strip, not in its panel.
		{ID: "more-pages", Type: "tabs", Children: []*Node{
			{ID: "three", Type: "tab", Props: map[string]any{"label": "Three", "enabledWhen": when}},
			{ID: "four", Type: "tab", Props: map[string]any{"label": "Four"}},
		}},
	}}}
	theme := fluidui.NeutralLight()
	ui := fluidui.NewUI()
	widgets, _, err := BuildWidgetsWithOptions(window, "", RenderOptions{Theme: &theme, UI: ui})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	runtime := NewConditionRuntime(ui, window, nil)
	defer runtime.Close()
	settle := func() {
		runtime.Tick()
		ui.Flush()
	}
	// The parts a user acts on: a group's options, a tab's button, an accordion's
	// trigger and a field's control.
	usable := func(w *fluidui.Widget) bool {
		switch w.Kind {
		case fluidui.RadioKind, fluidui.ToggleGroupKind, fluidui.TabKind, fluidui.AccordionKind, fluidui.CollapsibleKind, fluidui.InputKind:
			return true
		}
		return w.Trigger != ""
	}
	parts := func(node string, all bool) []*fluidui.Widget {
		var found []*fluidui.Widget
		root := WidgetID(node)
		for _, w := range ui.Inspect() {
			if w, ok := ui.Lookup(w.ID); ok && (w.ID == root || strings.HasPrefix(w.ID, root+"::")) && (all || usable(w)) {
				found = append(found, w)
			}
		}
		if node == "pages" {
			for _, tab := range []string{"one", "two"} {
				if w, ok := ui.Lookup(WidgetID(tab) + "::tab"); ok {
					found = append(found, w)
				}
			}
		}
		return found
	}
	conditional := []string{"size", "align", "name", "more", "pages", "three"}
	// The first frame, before the runtime has ticked, has every part disabled.
	for _, node := range conditional {
		for _, w := range parts(node, true) {
			if ui.Enabled(w.ID) {
				t.Errorf("as built %s of %s can be used", w.ID, node)
			}
		}
	}
	settle()
	for _, node := range conditional {
		found := parts(node, false)
		if len(found) == 0 {
			t.Fatalf("%s has no part to use", node)
		}
		for _, w := range found {
			if ui.Enabled(w.ID) {
				t.Errorf("before the box is ticked %s of %s can be used", w.ID, node)
			}
		}
	}
	agree, ok := ui.Lookup(WidgetID("agree") + "::control")
	if !ok {
		agree, _ = ui.Lookup(WidgetID("agree"))
	}
	agree.Checked = true
	settle()
	for _, node := range conditional {
		// Every part, a field's label too, as the box being ticked leaves it.
		for _, w := range parts(node, true) {
			if !ui.Enabled(w.ID) {
				t.Errorf("after the box is ticked %s of %s is still disabled", w.ID, node)
			}
		}
	}
	agree.Checked = false
	settle()
	for _, node := range conditional {
		for _, w := range parts(node, false) {
			if ui.Enabled(w.ID) {
				t.Errorf("after the box is unticked again %s of %s can be used", w.ID, node)
			}
		}
	}
}

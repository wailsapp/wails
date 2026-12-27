package constructor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// openRulesTab opens a view in a headless editor, on its Rules tab.
func openRulesTab(t *testing.T, view string) *Editor {
	t.Helper()
	e := openDataTab(t, view)
	if labels := e.inspectorTabLabels(); !slices.Contains(labels, rulesTabLabel) || slices.Contains(labels, "Logic") {
		t.Fatalf("a views project's Inspector has no Rules tab, or the constructor.json Logic one: %v", labels)
	}
	e.inspectorTab = rulesTabLabel
	e.inspectorDirty = true
	e.Tick()
	if _, ok := e.UI.Lookup("rules:subtitle"); !ok {
		t.Fatalf("the Rules tab was not built; status %q", e.Status)
	}
	return e
}

// checkRulesData is checkData with the rules of every object taken together, as
// wails3 edit check reads them.
func checkRulesData(t *testing.T, dir string) {
	t.Helper()
	checkData(t, dir)
	objects, err := viewgen.Objects(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, object := range objects {
		if err := object.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	if err := dataobject.Check(objects); err != nil {
		t.Fatal(err)
	}
	if err := datalogic.CheckRules(objects); err != nil {
		t.Fatal(err)
	}
}

// setRuleAsCommand writes a rule as wails3 edit data's rule command and the
// wails_data_set_rule tool do: the whole rule, its conditions and actions as JSON
// written in the order a person types them.
func setRuleAsCommand(t *testing.T, dir, file, id, name string, on []string, conditions, actions []string) {
	t.Helper()
	rule := dataobject.Rule{ID: id, Name: name, On: on}
	for _, text := range conditions {
		rule.Conditions = append(rule.Conditions, json.RawMessage(text))
	}
	for _, text := range actions {
		rule.Actions = append(rule.Actions, json.RawMessage(text))
	}
	mustChange(t)(viewgen.UpdateObject(dir, file, func(object *dataobject.Object) error {
		return viewgen.ApplyRule(object, rule)
	}))
}

func ruleOrder(t *testing.T, dir, file string) []string {
	t.Helper()
	var ids []string
	for _, rule := range readObject(t, dir, file).Rules {
		ids = append(ids, rule.ID)
	}
	return ids
}

// A person adds a rule that follows a create, sets a field and shows a notification;
// adds one that refuses a change when a condition holds; moves it; turns it off; and
// undoes each step. After every step the data file is what the command writes for the
// same rule, byte for byte, and the project passes wails3 edit check.
func TestTheRulesTabMakesRulesAsTheCommandDoes(t *testing.T) {
	skipSlow(t)
	views := copyFolder(t, stockViews)
	cli := copyFolder(t, stockViews)
	e := openRulesTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	// Every change the person makes, as the folder stands after it, for undo.
	steps := []map[string]string{folderState(t, views)}
	did := func() {
		t.Helper()
		if now := folderState(t, views); !mapsEqual(now, steps[len(steps)-1]) {
			steps = append(steps, now)
		}
	}
	step := func(what string) {
		t.Helper()
		did()
		sameFolders(t, what, views, cli)
		checkRulesData(t, views)
		sameAsWriter(t, views, "product")
	}
	const created = "rules:product:product-created"
	notify := `{"type": "notification.send", "params": {"title": "Product created"}}`

	// A rule on create, which starts by showing a notification.
	chooseOption(t, e, "rules:new:on", "create")
	setRuleAsCommand(t, cli, "product", "product-created", "Product created", []string{"create"}, nil, []string{notify})
	step("new rule")
	if _, ok := e.UI.Lookup(created + ":action:0:title"); !ok {
		t.Fatalf("the new rule is not open; status %q", e.Status)
	}

	// Its notification says what was added, with the value of the name.
	commitText(t, e, created+":action:0:body", "Added")
	did()
	chooseOption(t, e, created+":action:0:body-of", "${event.name}")
	notify = `{"type": "notification.send", "params": {"title": "Product created", "body": "Added ${event.name}"}}`
	setRuleAsCommand(t, cli, "product", "product-created", "Product created", []string{"create"}, nil, []string{notify})
	step("notification body")

	// Then it sets a field.
	chooseOption(t, e, created+":action:add", datalogic.ActionSet)
	did()
	chooseOption(t, e, created+":action:1:field", "qty")
	did()
	commitText(t, e, created+":action:1:value", "1")
	set := `{"type": "record.set", "params": {"field": "qty", "value": "1"}}`
	setRuleAsCommand(t, cli, "product", "product-created", "Product created", []string{"create"}, nil, []string{notify, set})
	step("set a field")
	if w, _ := e.UI.Lookup(created); !strings.Contains(w.Text, "When a Product is created → show “Product created” · set Qty to 1") {
		t.Fatalf("the rule does not read as a sentence: %q", w.Text)
	}

	// A refusal on update, when the name changes.
	const changed = "rules:product:product-changed"
	for _, do := range []func(){
		func() { chooseOption(t, e, "rules:new:on", "update") },
		func() { chooseOption(t, e, changed+":action:0:type", datalogic.ActionRefuse) },
		func() { commitText(t, e, changed+":action:0:message", "A product keeps its name") },
		func() { pressWidget(t, e, changed+":condition:add") },
		func() { chooseOption(t, e, changed+":condition:0:left", "${event.before.name}") },
		func() { chooseOption(t, e, changed+":condition:0:type", "notEquals") },
	} {
		do()
		did()
	}
	chooseOption(t, e, changed+":condition:0:right-of", "${event.name}")
	setRuleAsCommand(t, cli, "product", "product-changed", "Product changed", []string{"update"},
		[]string{`{"type": "notEquals", "left": "${event.before.name}", "right": "${event.name}"}`},
		[]string{`{"type": "record.refuse", "params": {"message": "A product keeps its name"}}`})
	step("refuse on update")
	if w, _ := e.UI.Lookup(changed); !strings.Contains(w.Text, "When a Product is changed and Name before is not Name → refuse with “A product keeps its name”") {
		t.Fatalf("the refusal does not read as a sentence: %q", w.Text)
	}

	// Moved above the rule on create.
	pressWidget(t, e, changed+":tool:up")
	mustChange(t)(viewgen.UpdateObject(cli, "product", func(object *dataobject.Object) error {
		last := object.Rules[len(object.Rules)-1]
		object.Rules = slices.Insert(object.Rules[:len(object.Rules)-1], len(object.Rules)-2, last)
		return nil
	}))
	step("move up")
	if got := ruleOrder(t, views, "product"); !slices.Equal(got, []string{"product-added", "product-changed", "product-created"}) {
		t.Fatalf("the rule did not move: %v", got)
	}

	// Turned off: each action is kept, and skipped.
	pressWidget(t, e, changed+":tool:switch")
	setRuleAsCommand(t, cli, "product", "product-changed", "Product changed", []string{"update"},
		[]string{`{"type": "notEquals", "left": "${event.before.name}", "right": "${event.name}"}`},
		[]string{`{"type": "record.refuse", "params": {"message": "A product keeps its name"}, "disabled": true}`})
	step("turn off")
	if w, _ := e.UI.Lookup(changed); !strings.HasPrefix(w.Text, "Off: ") {
		t.Fatalf("a rule turned off does not say so: %q", w.Text)
	}
	if w, _ := e.UI.Lookup(changed + ":tool:switch"); w.Text != "On" {
		t.Fatalf("a rule turned off offers %q", w.Text)
	}

	// Each step undoes to the one before it, and the project passes the check at each.
	for i := len(steps) - 1; i > 0; i-- {
		undoStep(t, e)
		if !mapsEqual(folderState(t, views), steps[i-1]) {
			t.Fatalf("undo %d of %d does not put back the step before it", len(steps)-i, len(steps)-1)
		}
		checkRulesData(t, views)
	}
}

// Each change in the Rules tab is one step: undo puts back the step before it, file
// for file.
func TestEachRuleChangeIsOneUndoStep(t *testing.T) {
	skipSlow(t)
	views := copyFolder(t, stockViews)
	e := openRulesTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	const created = "rules:product:product-created"
	states := []map[string]string{folderState(t, views)}
	for _, do := range []func(){
		func() { chooseOption(t, e, "rules:new:on", "create") },
		func() { chooseOption(t, e, created+":action:add", datalogic.ActionSet) },
		func() { commitText(t, e, created+":action:1:value", "Untitled") },
		func() { pressWidget(t, e, created+":condition:add") },
		func() { chooseOption(t, e, created+":condition:0:type", "equals") },
		func() { commitText(t, e, created+":condition:0:right", "") }, // refused: nothing written
		func() { commitText(t, e, created+":condition:0:right", "Widget") },
		func() { pressWidget(t, e, created+":tool:up") },
		func() { pressWidget(t, e, created+":tool:switch") },
		func() { pressWidget(t, e, created+":tool:switch") },
		func() { pressWidget(t, e, created+":tool:remove") },
	} {
		do()
		if now := folderState(t, views); !mapsEqual(now, states[len(states)-1]) {
			states = append(states, now)
		}
		checkRulesData(t, views)
	}
	if len(states) != 11 {
		t.Fatalf("%d of the 10 changes that should write did; status %q", len(states)-1, e.Status)
	}
	for i := len(states) - 1; i > 0; i-- {
		undoStep(t, e)
		if !mapsEqual(folderState(t, views), states[i-1]) {
			t.Fatalf("undo %d does not put back the step before it", len(states)-i)
		}
	}
}

// What would not run is refused before anything is written, said as it is typed, and
// left in its field to mend.
func TestTheRulesTabWritesOnlyRulesThatRun(t *testing.T) {
	views := copyFolder(t, stockViews)
	e := openRulesTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	const created = "rules:product:product-created"
	chooseOption(t, e, "rules:new:on", "create")
	chooseOption(t, e, created+":action:add", datalogic.ActionSet)
	chooseOption(t, e, created+":action:1:field", "qty")
	flip(t, e, created+":action:1:worked", true)
	before := folderState(t, views)
	if problem := typeText(t, e, created+":action:1:expr", "qty *"); problem == "" {
		t.Fatal("an expression that does not parse says nothing as it is typed")
	}
	commitText(t, e, created+":action:1:expr", "qty *")
	if !mapsEqual(folderState(t, views), before) {
		t.Fatal("a rule that does not compile was written")
	}
	if !strings.HasPrefix(e.Status, "Not written") {
		t.Fatalf("the status does not say the change was not written: %q", e.Status)
	}
	if w, ok := e.UI.Lookup(created + ":action:1:expr"); !ok || w.Text != "qty *" {
		t.Fatal("what was typed went")
	}
	if w, ok := e.UI.Lookup(created + ":problem"); !ok || !strings.Contains(w.Text, "Not written") {
		t.Fatal("the refusal does not show under the rule")
	}
	commitText(t, e, created+":action:1:expr", "qty * 2")
	if mapsEqual(folderState(t, views), before) {
		t.Fatalf("a rule that compiles was not written; status %q", e.Status)
	}
	checkRulesData(t, views)
	if w, ok := e.UI.Lookup(created + ":problem"); ok && !w.Hidden {
		t.Fatalf("a refusal stays after the rule was mended: %q", w.Text)
	}

	// A set on a delete cannot run, so a rule that sets cannot follow deletes.
	before = folderState(t, views)
	flip(t, e, created+":on:delete", true)
	if !mapsEqual(folderState(t, views), before) || !strings.Contains(e.Status, "delete") {
		t.Fatalf("a set that follows a delete was written; status %q", e.Status)
	}
	// Nor can a rule follow no write at all.
	flip(t, e, created+":on:create", false)
	if !mapsEqual(folderState(t, views), before) {
		t.Fatalf("a rule that follows no write was written; status %q", e.Status)
	}
}

// A rule broken by hand in the file shows what is wrong under its sentence, and does
// not stop another rule being changed.
func TestARuleBrokenByHandShowsItsProblem(t *testing.T) {
	views := copyFolder(t, stockViews)
	mustChange(t)(viewgen.UpdateObject(views, "product", func(object *dataobject.Object) error {
		object.Rules = append(object.Rules, dataobject.Rule{ID: "broken", Name: "Broken", On: []string{"update"},
			Actions: []json.RawMessage{json.RawMessage(`{"type":"record.set","params":{"field":"colour","value":"red"}}`)}})
		return nil
	}))
	e := openRulesTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	w, ok := e.UI.Lookup("rules:product:broken:problem")
	if !ok || !strings.Contains(w.Text, `"colour" is not a field of Product`) {
		t.Fatalf("a broken rule's problem is not under it: %v %+v", ok, w)
	}
	if _, ok := e.UI.Lookup("rules:product:product-added:problem"); ok {
		t.Fatal("a rule that runs shows another's problem")
	}
	before := folderState(t, views)
	pressWidget(t, e, "rules:product:product-added:tool:switch")
	if mapsEqual(folderState(t, views), before) {
		t.Fatalf("a broken rule stopped another being turned off; status %q", e.Status)
	}
}

// A project with no data objects says where rules come from, and goes there.
func TestTheRulesTabOfAProjectWithNoDataSaysWhereToStart(t *testing.T) {
	views := viewsProject(t)
	e := openRulesTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	if _, ok := e.UI.Lookup("rules:empty"); !ok {
		t.Fatal("an empty project's Rules tab does not say what to do")
	}
	pressWidget(t, e, "rules:open-data")
	if e.inspectorTab != dataTabLabel {
		t.Fatalf("the button went to %q", e.inspectorTab)
	}
}

// What a rule can read is listed as the app gives it to a rule, and the
// menus that fill a value offer the same names.
func TestTheRulesTabListsWhatARuleReads(t *testing.T) {
	views := copyFolder(t, stockViews)
	e := openRulesTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	w, ok := e.UI.Lookup("rules:payload")
	if !ok {
		t.Fatal("no list of what a rule reads")
	}
	for _, token := range []string{"${event.name}", "${event.before.qty}", "${event.action}"} {
		if !strings.Contains(w.Text, token) {
			t.Fatalf("%s is not listed: %q", token, w.Text)
		}
	}
	pressWidget(t, e, "rules:product:product-added:tool:edit")
	menu, ok := e.UI.Lookup("rules:product:product-added:action:0:body-of")
	if !ok {
		t.Fatal("a notification's body has no value-of menu")
	}
	var labels []string
	for _, option := range menu.Options {
		labels = append(labels, option.Label)
	}
	// On create there is no record before.
	if !slices.Contains(labels, "Name") || slices.Contains(labels, "Name before") {
		t.Fatalf("a rule on create offers %v", labels)
	}
}

// The rule builder's controls do not overlap, with a rule open and a problem shown, at
// a narrow and a wide window.
func TestTheRulesTabsControlsNeverOverlap(t *testing.T) {
	views := copyFolder(t, stockViews)
	e := openRulesTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	const created = "rules:product:product-created"
	chooseOption(t, e, "rules:new:on", "create")
	chooseOption(t, e, created+":action:add", datalogic.ActionSet)
	pressWidget(t, e, created+":condition:add")
	chooseOption(t, e, created+":condition:0:type", "equals")
	chooseOption(t, e, created+":action:add", datalogic.ActionCreate)
	commitText(t, e, created+":action:0:title", "A long title for a notification that shows when a product is created in the stock app")
	flip(t, e, created+":action:1:worked", true)
	commitText(t, e, created+":action:1:expr", "qty *")
	pressWidget(t, e, "rules:product:product-added:tool:edit")
	for _, window := range []float64{1100, 1700} {
		layoutEditor(t, e, fluidui.Rect{W: window, H: 900})
		e.inspectorDirty = true
		e.Tick()
		// From the top: scrolled, the page runs under the tabs that stay, which the
		// panel clips and the check would not know.
		if body, ok := e.UI.Lookup(inspectorBody); ok {
			body.ScrollY = 0
		}
		if err := e.UI.Layout(e.bounds); err != nil {
			t.Fatal(err)
		}
		if found := inspectorOverlaps(e); len(found) > 0 {
			t.Fatalf("at %v wide:\n%s", window, strings.Join(found, "\n"))
		}
	}
}

// A constructor.json project keeps its Logic tab, and has no Rules tab.
func TestAConstructorProjectKeepsItsLogicTab(t *testing.T) {
	e, err := NewEditor(testDocument(t), fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	labels := e.inspectorTabLabels()
	if !slices.Contains(labels, "Logic") || slices.Contains(labels, rulesTabLabel) {
		t.Fatalf("a constructor.json project's tabs: %v", labels)
	}
}

// A rule reads as a sentence, whatever it was written with.
func TestARuleReadsAsASentence(t *testing.T) {
	object := &dataobject.Object{Name: "Order", File: "order", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "string", Key: true}, {ID: "total", Name: "Total", Type: "float64"}, {ID: "state", Name: "State", Type: "string"},
	}}
	for _, test := range []struct {
		rule dataobject.Rule
		want string
	}{
		{dataobject.Rule{On: []string{"update", "create"}, Conditions: []json.RawMessage{json.RawMessage(`{"type":"truthy","left":"${event.total}"}`)},
			Actions: []json.RawMessage{json.RawMessage(`{"type":"record.set","params":{"field":"state","expr":"total * 2"}}`)}},
			"When an Order is created or changed and Total is set → set State to total * 2"},
		{dataobject.Rule{On: []string{"delete"}, Actions: []json.RawMessage{json.RawMessage(`{"type":"log","params":{"message":"gone"},"disabled":true}`)}},
			"Off: When an Order is deleted → log “gone” (off)"},
		{dataobject.Rule{On: []string{"create"}, Conditions: []json.RawMessage{json.RawMessage(`{"type":"equals","left":"${event.state}","right":"new"}`)},
			Actions: []json.RawMessage{json.RawMessage(`{"type":"record.create","params":{"object":"invoice"}}`), json.RawMessage(`{"type":"notification.send","params":{"body":"Ordered"}}`)}},
			"When an Order is created and State is “new” → create a record of invoice · show “Ordered”"},
	} {
		if got := ruleSentence(object, test.rule); got != test.want {
			t.Errorf("got  %q\nwant %q", got, test.want)
		}
	}
}

// Every control of an open rule has a name of its own, and takes the keyboard, so a
// rule can be made without a pointer (the original's named-and-focusable test).
func TestTheRulesTabsControlsAreNamedAndFocusable(t *testing.T) {
	views := copyFolder(t, stockViews)
	e := openRulesTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	const created = "rules:product:product-created"
	chooseOption(t, e, "rules:new:on", "create")
	if got := e.UI.Focused(); got != created+":name" {
		t.Fatalf("a new rule puts the keyboard on %q, not its name", got)
	}
	pressWidget(t, e, created+":condition:add")
	if got := e.UI.Focused(); got != created+":condition:0:type" {
		t.Fatalf("Add condition puts the keyboard on %q, not the new condition's test", got)
	}
	chooseOption(t, e, created+":condition:0:type", "equals")
	for _, kind := range []string{datalogic.ActionSet, datalogic.ActionRefuse, datalogic.ActionLog} {
		chooseOption(t, e, created+":action:add", kind)
	}
	if got := e.UI.Focused(); got != created+":action:3:type" {
		t.Fatalf("adding an action puts the keyboard on %q, not its type", got)
	}
	pressWidget(t, e, "rules:product:product-added:tool:edit")
	names := map[string]string{}
	checked := 0
	for _, info := range e.UI.Inspect() {
		if !strings.HasPrefix(info.ID, "rules:") {
			continue
		}
		w, _ := e.UI.Lookup(info.ID)
		switch w.Kind {
		case fluidui.SelectKind, fluidui.InputKind, fluidui.SwitchKind, fluidui.ButtonKind:
		default:
			continue
		}
		name := w.Text
		if w.Accessibility != nil && w.Accessibility.Label != nil {
			name = *w.Accessibility.Label
		}
		if strings.TrimSpace(name) == "" {
			t.Errorf("%s (%s) has no accessible name", info.ID, w.Kind)
		}
		if other, taken := names[name]; taken {
			t.Errorf("%s and %s are both named %q", other, info.ID, name)
		}
		names[name] = info.ID
		if !w.Disabled && !e.UI.FocusWidget(info.ID) {
			t.Errorf("%s cannot take keyboard focus", info.ID)
		}
		checked++
	}
	if checked < 30 {
		t.Fatalf("only %d controls checked", checked)
	}
}

// Each action a data rule can take is added with what it needs, writes a rule that
// runs, and reads in the sentence (the original's every-action-kind test, for the
// actions a data file's rule has).
func TestTheRulesTabAddsEveryActionKind(t *testing.T) {
	views := copyFolder(t, stockViews)
	e := openRulesTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	const created = "rules:product:product-created"
	chooseOption(t, e, "rules:new:on", "create")
	want := map[string]string{
		datalogic.ActionSet:    "set Name to “”",
		datalogic.ActionRefuse: "refuse with “This product cannot be saved”",
		datalogic.ActionLog:    "log “Product ${event.action}”",
		datalogic.ActionCreate: "create a record of product",
	}
	for index, kind := range datalogic.Actions {
		if kind == datalogic.ActionNotify {
			continue // the new rule starts with one
		}
		before := len(readObject(t, views, "product").Rules[1].Actions)
		chooseOption(t, e, created+":action:add", kind)
		rule := readObject(t, views, "product").Rules[1]
		if len(rule.Actions) != before+1 {
			t.Fatalf("%s (%d) was not added; status %q", kind, index, e.Status)
		}
		checkRulesData(t, views)
		if w, _ := e.UI.Lookup(created); !strings.Contains(w.Text, want[kind]) {
			t.Fatalf("%s reads as %q", kind, w.Text)
		}
	}
	// Changing an action's kind gives it what the new kind needs.
	chooseOption(t, e, created+":action:0:type", datalogic.ActionLog)
	var action viewdoc.LogicAction
	if err := json.Unmarshal(readObject(t, views, "product").Rules[1].Actions[0], &action); err != nil || action.Type != datalogic.ActionLog || viewdoc.StringParam(action.Params, "message") == "" {
		t.Fatalf("a notification made a log: %+v %v", action, err)
	}
	// Turning one action off keeps the rest running.
	flip(t, e, created+":action:0:on", false)
	rule := readObject(t, views, "product").Rules[1]
	if !viewgen.RuleOn(rule) {
		t.Fatal("one action off turned the whole rule off")
	}
	if w, _ := e.UI.Lookup(created); !strings.Contains(w.Text, "(off)") {
		t.Fatalf("an action turned off does not say so: %q", w.Text)
	}
}

// Each test a condition can make is written, the right side only where it needs one
// (the original's every-condition-kind test, for the tests a data rule has).
func TestTheRulesTabWritesEveryConditionKind(t *testing.T) {
	views := copyFolder(t, stockViews)
	e := openRulesTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	const c = "rules:product:product-added:condition:0"
	pressWidget(t, e, "rules:product:product-added:tool:edit")
	pressWidget(t, e, "rules:product:product-added:condition:add")
	chooseOption(t, e, c+":left", "${event.name}")
	chooseOption(t, e, c+":type", "equals")
	commitText(t, e, c+":right", "Widget")
	read := func() viewdoc.LogicCondition {
		var condition viewdoc.LogicCondition
		if err := json.Unmarshal(readObject(t, views, "product").Rules[0].Conditions[0], &condition); err != nil {
			t.Fatal(err)
		}
		return condition
	}
	for _, kind := range []string{"equals", "notEquals", "contains"} {
		chooseOption(t, e, c+":type", kind)
		if got := read(); got.Type != kind || got.Left != "${event.name}" || got.Right != "Widget" {
			t.Fatalf("%s condition = %+v", kind, got)
		}
		if _, ok := e.UI.Lookup(c + ":right"); !ok {
			t.Fatalf("%s needs its right field", kind)
		}
		checkRulesData(t, views)
	}
	chooseOption(t, e, c+":type", "truthy")
	if got := read(); got.Type != "truthy" || got.Right != "" {
		t.Fatalf("truthy condition = %+v", got)
	}
	if _, ok := e.UI.Lookup(c + ":right"); ok {
		t.Fatal("truthy has no right value")
	}
	if w, _ := e.UI.Lookup("rules:product:product-added"); !strings.Contains(w.Text, "and Name is set") {
		t.Fatalf("sentence = %q", w.Text)
	}
	pressWidget(t, e, c+":remove")
	if len(readObject(t, views, "product").Rules[0].Conditions) != 0 {
		t.Fatal("Remove did not remove the condition")
	}
	checkRulesData(t, views)
}

// A rule says which of the views' controls set it off: the press a constructor.json
// rule would follow is, on wails' data model, the write it makes.
func TestARuleSaysWhichControlsSetItOff(t *testing.T) {
	views := copyFolder(t, "../../../pkg/fluidui/view/datasource/testdata/tasks/views")
	e := openRulesTab(t, filepath.Join(views, "tasks"+viewdoc.ViewFileSuffix))
	chooseOption(t, e, "rules:object", "task")
	w, ok := e.UI.Lookup("rules:task:finish:follows")
	if !ok || !strings.Contains(w.Text, "(submit → tasks.save) in tasks") {
		t.Fatalf("a rule on update does not say the form's submit sets it off: %v %+v", ok, w)
	}
	if _, ok := e.UI.Lookup("rules:task:start:follows"); !ok {
		t.Fatal("a rule on create does not say the form's submit sets it off")
	}
}

// A table's row buttons that write their row set off the rules on update and delete,
// as the original's row button running record.set set off its rule.
func TestARowButtonThatWritesSetsOffRules(t *testing.T) {
	views := copyFolder(t, "../../../pkg/fluidui/view/datasource/testdata/tasks/views")
	path := filepath.Join(views, "tasks"+viewdoc.ViewFileSuffix)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	table := `{"id": "task_table", "type": "table", "props": {"columns": ["Title"], "rowDelete": true, "rowActions": "finish = Finish", "rowActionsSet": {"finish": {"done": "true"}}}, "bindings": {"rows": {"source": "tasks.rows", "mode": "oneWay"}}},
          {
            "id": "edit_task",`
	changed := strings.Replace(string(content), `{
            "id": "edit_task",`, table, 1)
	if changed == string(content) {
		t.Fatal("the fixture changed shape")
	}
	if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	writers := viewWriters(views, "task")
	var said []string
	for _, w := range writers {
		said = append(said, w.label+" "+w.action+" "+strings.Join(w.writes, "/"))
	}
	for _, want := range []string{"Finish tasks.put update", "Delete tasks.remove delete", "Save tasks.save create/update"} {
		if !slices.Contains(said, want) {
			t.Fatalf("%q is not among %v", want, said)
		}
	}
	if got := writersText(writers, []string{"delete"}); !strings.Contains(got, "“Delete” (row button → tasks.remove)") || strings.Contains(got, "Save") {
		t.Fatalf("a rule on delete reads %q", got)
	}
}

// A field fills itself with a default on create and now on every change (the
// source Constructor's column fill), written as wails3 edit data set-field writes it.
func TestAFieldFillsItselfAsTheCommandSetsIt(t *testing.T) {
	views := copyFolder(t, stockViews)
	cli := copyFolder(t, stockViews)
	e := openDataTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	const prefix = "data:object:product:field:name:fill"
	pressWidget(t, e, "data:object:product:field:name")
	commitText(t, e, prefix+":default", "Unnamed")
	unnamed, now := "Unnamed", dataobject.OnUpdateNow
	mustChange(t)(viewgen.UpdateObject(cli, "product", func(object *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(object, "name", viewgen.FieldSettings{Default: &unnamed})
	}))
	sameFolders(t, "default", views, cli)
	flip(t, e, prefix+":on-update", true)
	mustChange(t)(viewgen.UpdateObject(cli, "product", func(object *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(object, "name", viewgen.FieldSettings{OnUpdate: &now})
	}))
	sameFolders(t, "on update", views, cli)
	checkRulesData(t, views)
	if _, ok := e.UI.Lookup("data:object:product:field:qty:fill:on-update"); ok {
		t.Fatal("a number field offers now on every change")
	}
	undoStep(t, e)
	undoStep(t, e)
	if field, _ := readObject(t, views, "product").Field("name"); field.Default != "" || field.OnUpdate != "" {
		t.Fatalf("undo left %+v", field)
	}
}

// A date with no default offers, in one click, to follow another date of the object
// by 14 days, written as wails3 edit data set-field writes "received + 14d".
func TestADateFollowsAnotherInOneClick(t *testing.T) {
	views := copyFolder(t, stockViews)
	cli := copyFolder(t, stockViews)
	dates := func(object *dataobject.Object) error {
		object.Fields = append(object.Fields, dataobject.Field{ID: "received", Name: "Received", Type: "time"}, dataobject.Field{ID: "check_by", Name: "CheckBy", Type: "time"})
		return nil
	}
	for _, folder := range []string{views, cli} {
		mustChange(t)(viewgen.UpdateObject(folder, "product", dates))
	}
	e := openDataTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	const prefix = "data:object:product:field:check_by:fill"
	pressWidget(t, e, "data:object:product:field:check_by")
	button, ok := e.UI.Lookup(prefix + ":follow:received")
	if !ok || button.Text != "Check by 14 days after Received" {
		t.Fatalf("the one-click default is %+v", button)
	}
	if _, offered := e.UI.Lookup(prefix + ":follow:check_by"); offered {
		t.Fatal("a date offers to follow itself")
	}
	pressWidget(t, e, prefix+":follow:received")
	follow := "received + 14d"
	mustChange(t)(viewgen.UpdateObject(cli, "product", func(object *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(object, "check_by", viewgen.FieldSettings{Default: &follow})
	}))
	sameFolders(t, "a following default", views, cli)
	if _, still := e.UI.Lookup(prefix + ":follow:received"); still {
		t.Fatal("a date that follows still offers to")
	}
}

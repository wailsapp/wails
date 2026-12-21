package fluidui

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

// Validation lays new widgets out without their component hooks. Those bounds
// must not become a start to ease from, which hid wrapped text until it settled.
func TestTreeEditNewWidgetsStartAtTheirRealBounds(t *testing.T) {
	text := func() *Widget {
		w := &Widget{ID: "heading", Parent: "root", Kind: CustomKind, Text: "Preferences", Size: 28, Weight: 600}
		w.MeasureWrappedText(28, 600, 42, Edges{})
		return w
	}
	app := NewUI()
	app.Motion = DefaultMotion()
	app.MeasureWidget = func(w *Widget) (float64, float64) { return 200, w.Size * 1.4 }
	if err := app.AddWidgets(&Widget{ID: "root", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Width: Px(400), Height: Px(300)}}); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	check := func(when string) {
		t.Helper()
		w := app.byID["heading"]
		if w.Bounds.H != 42 {
			t.Fatalf("%s: laid out at height %v", when, w.Bounds.H)
		}
		if got := app.presentationBounds(w); got != w.Bounds {
			t.Fatalf("%s: presented %+v, laid out %+v", when, got, w.Bounds)
		}
		app.AnimationTime += .01
		app.StepEffects()
		if got := app.presentationBounds(w); got != w.Bounds {
			t.Fatalf("%s: presented %+v after a step, laid out %+v", when, got, w.Bounds)
		}
	}
	if err := app.AddWidgets(text()); err != nil {
		t.Fatal(err)
	}
	check("added")
	if err := app.Replace("heading", text()); err != nil {
		t.Fatal(err)
	}
	check("replaced")
}

func TestTreeEditRejectsInvalidBatchWithoutMutation(t *testing.T) {
	ui, parent := resizableFixture(t, nil, 2)
	input := ui.byID["a-input"]
	ui.setFocus(input, true)
	ui.PointerDown(40, 60)
	before := ui.Inspect()
	beforeSizes, _ := ui.ResizableLayout(parent.ID)
	focus, capture := ui.focused, ui.captured
	var events int
	ui.OnEvent = func(Event) { events++ }
	definition := &Widget{ID: "c", Parent: parent.ID, Kind: CommandKind, Command: &CommandOptions{}}
	for _, invalid := range []*Widget{
		{ID: "bad", Kind: SliderKind},
		{ID: "c::input", Kind: ButtonKind},
		{ID: "bad", Kind: ButtonKind, Parent: "missing"},
	} {
		if err := ui.AddWidgets(definition, invalid); err == nil {
			t.Fatal("invalid batch succeeded")
		}
		if !reflect.DeepEqual(before, ui.Inspect()) || ui.byID[input.ID] != input {
			t.Fatal("failed addition changed live widgets")
		}
		if focus != ui.focused || capture != ui.captured || events != 0 {
			t.Fatalf("failed addition changed interaction or emitted events: focus=%q capture=%q events=%d", ui.focused, ui.captured, events)
		}
		afterSizes, _ := ui.ResizableLayout(parent.ID)
		if !reflect.DeepEqual(beforeSizes, afterSizes) || definition.Command.Placeholder != "" || definition.parent != nil {
			t.Fatal("failed addition mutated parent configuration or caller definition")
		}
	}
}

func TestReplaceContainerPreservesUnrelatedWidgetsAndGeneratedCallbacks(t *testing.T) {
	ui := NewUI()
	var clicks, changes int
	before := &Widget{ID: "before", Kind: ButtonKind, Bounds: Rect{0, 0, 80, 30}, OnEvent: func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}}
	addWidget(t, ui, before)
	addWidget(t, ui, &Widget{ID: "root", Kind: FlexKind, Bounds: Rect{0, 40, 300, 200}})
	addWidget(t, ui, &Widget{ID: "old", Parent: "root", Kind: DialogKind})
	after := &Widget{ID: "after", Kind: InputKind, Text: "retained", Bounds: Rect{0, 260, 100, 30}}
	addWidget(t, ui, after)
	root := &Widget{Kind: FlexKind, Bounds: Rect{0, 40, 300, 200}}
	command := &Widget{ID: "commands", Parent: "root", Kind: CommandKind, Bounds: Rect{W: 280, H: 180},
		Command: &CommandOptions{Items: []CommandItem{{ID: "alpha", Text: "Alpha"}, {ID: "beta", Text: "Beta"}}},
		OnEvent: func(e Event) {
			if e.Type == Change {
				changes++
			}
		},
	}
	if err := ui.Replace("root", root, command); err != nil {
		t.Fatal(err)
	}
	if root.ID != "" || command.Command.Placeholder != "" {
		t.Fatal("edit changed caller's definitions")
	}
	if ui.byID[before.ID] != before || ui.byID[after.ID] != after || after.Text != "retained" {
		t.Fatal("replacement rebuilt unrelated widgets")
	}
	var ids []string
	for _, w := range ui.Inspect() {
		ids = append(ids, w.ID)
	}
	if !slices.Equal(ids, []string{"before", "root", "commands", "commands::input", "after"}) {
		t.Fatalf("wrong subtree order or stale generated close child: %v", ids)
	}
	ui.setFocus(ui.byID["commands::input"], true)
	ui.TextInput("bet")
	state, err := ui.CommandState("commands")
	if err != nil || state.Query != "bet" || !slices.Equal(state.VisibleIDs, []string{"beta"}) || changes == 0 {
		t.Fatalf("generated callback does not operate on live UI: %+v, %v, changes %d", state, err, changes)
	}
	ui.PointerDown(20, 15)
	ui.PointerUp(20, 15)
	if clicks != 1 {
		t.Fatal("unrelated callback was lost")
	}
}

func TestReplaceRejectsInvalidRootAndUnrelatedDescendants(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "host", Kind: FlexKind})
	addWidget(t, ui, &Widget{ID: "root", Kind: FlexKind, Parent: "host"})
	addWidget(t, ui, &Widget{ID: "old", Kind: ButtonKind, Parent: "root"})
	before := ui.Inspect()
	for _, defs := range [][]*Widget{
		nil,
		{{ID: "other", Kind: FlexKind}},
		{{Parent: "elsewhere", Kind: FlexKind}},
		{{Kind: FlexKind}, {ID: "escaped", Kind: ButtonKind}},
		{{Kind: FlexKind}, {ID: "bad", Kind: ButtonKind, Parent: "old"}},
		{{Kind: FlexKind}, nil},
	} {
		if err := ui.Replace("root", defs...); err == nil {
			t.Fatal("invalid replacement succeeded")
		}
		if !reflect.DeepEqual(before, ui.Inspect()) {
			t.Fatal("invalid replacement changed tree")
		}
	}
	if err := ui.Replace("root", &Widget{Kind: ButtonKind}); err != nil {
		t.Fatal(err)
	}
	if ui.byID["root"].Parent != "host" || ui.byID["old"] != nil {
		t.Fatal("replacement did not inherit parent/remove descendants")
	}
}

func TestRemoveClearsAffectedInteraction(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "root", Kind: FlexKind, Bounds: Rect{W: 300, H: 200}})
	addWidget(t, ui, &Widget{ID: "input", Parent: "root", Kind: InputKind, Text: "old", Bounds: Rect{W: 100, H: 30}})
	addWidget(t, ui, &Widget{ID: "popup", Parent: "root", Kind: DialogKind, Open: true})
	ui.focused, ui.captured, ui.hover, ui.textSelecting = "input", "input", "input", "input"
	ui.pointerPressed, ui.resizing = true, true
	ui.tooltipShown, ui.dismissedTooltip = "input", "input"
	ui.drag = &dragSession{event: DragEvent{Source: "input"}}
	ui.scrollGesture = &scrollGesture{owner: "root"}
	ui.selectMenu = &selectMenu{owner: "input"}
	ui.exiting = []string{"popup"}
	ui.menuExits = []menuExit{{owner: "input"}}
	ui.selections = map[selectionKey]*selectionEffect{{parent: "root"}: {selected: ui.byID["input"]}}
	var events int
	ui.OnEvent = func(Event) { events++ }
	if err := ui.RemoveTree("root"); err != nil {
		t.Fatal(err)
	}
	if len(ui.widgets) != 0 || len(ui.byID) != 0 || len(ui.overlays) != 0 || len(ui.exiting) != 0 || len(ui.menuExits) != 0 || len(ui.selections) != 0 {
		t.Fatal("removed subtree remains in tree or animation registries")
	}
	if ui.focused != "" || ui.captured != "" || ui.hover != "" || ui.textSelecting != "" || ui.pointerPressed || ui.resizing || ui.drag != nil || ui.scrollGesture != nil || ui.selectMenu != nil || ui.tooltipShown != "" {
		t.Fatal("removed subtree retained interaction")
	}
	ui.TextInput("must not reach stale input")
	ui.PointerUp(10, 10)
	ui.StepEffects()
	if events != 0 {
		t.Fatal("remove emitted lifecycle/input events")
	}
}

func TestTreeEditKeepsUnrelatedFocusAndResizesSurvivingPanels(t *testing.T) {
	ui, parent := resizableFixture(t, nil, 2)
	input := ui.byID["a-input"]
	ui.setFocus(input, true)
	ui.hover, ui.captured, ui.pointerPressed = input.ID, input.ID, true
	options := parent.Resizable
	if err := ui.RemoveTree("b"); err != nil {
		t.Fatal(err)
	}
	if ui.focused != input.ID || ui.captured != input.ID || ui.hover != input.ID || !ui.pointerPressed || ui.byID[input.ID] != input || parent.Resizable != options {
		t.Fatal("unrelated focus, capture, pointer or options identity was lost")
	}
	checkPanelShares(t, ui, parent, 100)
	if !ui.byID["split::handle:0"].Hidden {
		t.Fatal("stale separator not hidden")
	}
	ui.TextInput("!")
	if input.Text != "retained!" {
		t.Fatal("surviving input stopped editing")
	}
}

func TestTreeEditRejectsImpossibleLayoutAndGeneratedChildEdits(t *testing.T) {
	ui, parent := resizableFixture(t, &ResizableOptions{Panels: map[string]ResizablePanelOptions{
		"a": {MaxSize: 60}, "b": {MaxSize: 60},
	}}, 2)
	before := ui.Inspect()
	if err := ui.RemoveTree("b"); err == nil {
		t.Fatal("removed required constrained panel")
	}
	if !reflect.DeepEqual(before, ui.Inspect()) {
		t.Fatal("failed layout changed live tree")
	}
	if err := ui.RemoveTree(resizableHandleID(parent, 0)); err == nil {
		t.Fatal("removed generated handle")
	}
	if err := ui.AddWidgets(&Widget{ID: "commands", Kind: CommandKind}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Replace("commands::input", &Widget{Kind: ButtonKind}); err == nil {
		t.Fatal("replaced required generated input")
	}
	if err := ui.RemoveTree("missing"); err == nil {
		t.Fatal("missing removal succeeded")
	}
	if err := ui.Replace("", &Widget{ID: "new", Kind: ButtonKind}); err == nil {
		t.Fatal("empty replacement ID added widget")
	}
}

func TestInspectCopiesValuesAndReportsScreenBounds(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "root", Kind: FlexKind, Bounds: Rect{10, 20, 100, 100}, Disabled: true})
	addWidget(t, ui, &Widget{ID: "input", Parent: "root", Kind: InputKind, Bounds: Rect{2, 3, 80, 30}, Text: "hello"})
	ui.focused, ui.hover = "input", "input"
	snapshot := ui.Inspect()
	bounds, _ := ui.Bounds("input")
	if len(snapshot) != 2 || snapshot[1].Bounds != bounds || !snapshot[1].Disabled || !snapshot[1].Focused || !snapshot[1].Hovered {
		t.Fatalf("incorrect inspection: %+v", snapshot)
	}
	snapshot[1].Text = "mutated"
	if ui.byID["input"].Text != "hello" {
		t.Fatal("snapshot changed live widget")
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var decoded []map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil || decoded[1]["id"] != "input" || decoded[1]["kind"] != "input" {
		t.Fatalf("inspection JSON fields: %s, %v", data, err)
	}
}

func TestTreeEditDoesNotRunApplicationCallbacksBeforeValidation(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 600, H: 400}
	var calls int
	ui.MeasureWidget = func(*Widget) (float64, float64) { calls++; return 100, 30 }
	ui.OnEvent = func(Event) { calls++ }
	definition := &Widget{ID: "command", Kind: CommandKind, Bounds: Rect{W: 200, H: 150},
		OnEvent: func(Event) { calls++ },
		Command: &CommandOptions{Query: "a", Items: []CommandItem{{ID: "alpha", Text: "Alpha"}},
			Filter: func(string, string, []string) float64 { calls++; return 1 },
		},
	}
	if err := ui.AddWidgets(definition, &Widget{ID: "bad", Kind: SliderKind}); err == nil {
		t.Fatal("invalid addition succeeded")
	}
	if calls != 0 || len(ui.widgets) != 0 || definition.Command.Selected != "" {
		t.Fatalf("validation invoked callback or changed definition: calls=%d", calls)
	}
	if err := ui.AddWidgets(definition); err != nil {
		t.Fatal(err)
	}
	if calls == 0 {
		t.Fatal("successful edit lost custom filtering/measurement")
	}
}

func TestTreeEditGeneratedComboboxAndDatePickerCallbacks(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 600, H: 400}
	if err := ui.AddWidgets(
		&Widget{ID: "combo", Kind: ComboboxKind, Bounds: Rect{10, 10, 200, 36}, Combobox: &ComboboxOptions{
			Options: []ComboboxOption{{Value: "one", Text: "One"}, {Value: "two", Text: "Two"}},
		}},
		&Widget{ID: "date", Kind: DatePickerKind, Bounds: Rect{10, 100, 200, 36}},
	); err != nil {
		t.Fatal(err)
	}
	ui.setFocus(ui.byID["combo::input"], true)
	ui.TextInput("Two")
	state, err := ui.ComboboxState("combo")
	if err != nil || state.Query != "Two" || !state.Open || !slices.Equal(state.VisibleValues, []string{"two"}) {
		t.Fatalf("combobox generated callback: %+v, %v", state, err)
	}
	if err := ui.CloseCombobox("combo"); err != nil {
		t.Fatal(err)
	}
	if ui.byID["combo"].Open {
		t.Fatal("combobox popup callback lost owner binding")
	}
	if err := ui.OpenDatePicker("date"); err != nil {
		t.Fatal(err)
	}
	if !ui.byID["date"].Open {
		t.Fatal("date picker popup callback lost owner binding")
	}
	if err := ui.CloseDatePicker("date"); err != nil {
		t.Fatal(err)
	}
	if ui.byID["date"].Open {
		t.Fatal("date picker close callback lost owner binding")
	}
	if err := ui.RemoveTree("combo"); err != nil {
		t.Fatal(err)
	}
	for _, w := range ui.widgets {
		if w.ID == "combo" || w.Parent == "combo" || w.Parent == "combo::group" || w.Parent == "combo::addon" {
			t.Fatalf("generated combobox subtree retained: %s", w.ID)
		}
	}
}

func TestTreeEditInitialPopupKeepsFocusLifecycle(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 600, H: 400}
	input := &Widget{ID: "existing", Kind: InputKind, Text: "retained", Bounds: Rect{0, 0, 100, 30}}
	addWidget(t, ui, input)
	ui.setFocus(input, true)
	if err := ui.AddWidgets(&Widget{ID: "date", Kind: DatePickerKind, Open: true, Bounds: Rect{0, 60, 200, 36}}); err != nil {
		t.Fatal(err)
	}
	if ui.focused != "date::calendar" {
		t.Fatalf("initial popup focus = %q", ui.focused)
	}
	if err := ui.CloseDatePicker("date"); err != nil {
		t.Fatal(err)
	}
	if ui.focused != "date" {
		t.Fatalf("focus did not restore to date picker trigger: %q", ui.focused)
	}
}

func TestTreeEditDoesNotRunLiveControllerHooksDuringValidation(t *testing.T) {
	app := NewUI()
	var layouts int
	root := idFlexRow("live").Fluid().Height(Percent(100))
	root.Widget.component = &componentHooks{beforeLayout: func(*UI, *Widget) { layouts++ }}
	if err := app.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	layouts = 0
	if err := app.AddWidgets(&Widget{ID: "new", Kind: ButtonKind}); err != nil {
		t.Fatal(err)
	}
	if layouts != 1 {
		t.Fatalf("live controller laid out %d times; want commit only", layouts)
	}
}

func TestTreeEditReleasesEmbeddedResourcesAfterDetach(t *testing.T) {
	for _, replace := range []bool{false, true} {
		app := NewUI()
		removed := 0
		var original *Widget
		element := idNewEmbeddedSurface("html", EmbeddedSurfaceProps{Removed: func() {
			removed++
			if w, ok := app.Lookup("html"); ok && w == original {
				t.Error("old surface still mounted at cleanup")
			}
		}})
		original = element.Widget
		if err := app.AddTree(element); err != nil {
			t.Fatal(err)
		}
		var err error
		if replace {
			err = app.Replace("html", &Widget{Kind: ButtonKind})
		} else {
			err = app.RemoveTree("html")
		}
		if err != nil {
			t.Fatal(err)
		}
		if removed != 1 {
			t.Fatalf("resource cleanup called %d times", removed)
		}
	}
}

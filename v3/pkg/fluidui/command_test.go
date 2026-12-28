package fluidui

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

func commandFixture(t *testing.T) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	w := &Widget{ID: "commands", Kind: CommandKind, Bounds: Rect{20, 30, 320, 260}, Command: &CommandOptions{
		Groups: []CommandGroup{{ID: "suggestions", Heading: "Suggestions"}, {ID: "settings", Heading: "Settings", SeparatorBefore: true}},
		Items: []CommandItem{
			{ID: "calendar", Text: "Calendar", Group: "suggestions", Keywords: []string{"schedule"}},
			{ID: "files", Text: "Search files", Group: "suggestions"},
			{ID: "calculator", Text: "Calculator", Group: "suggestions", Disabled: true},
			{ID: "profile", Text: "Profile", Group: "settings", Keywords: []string{"account", "user"}},
			{ID: "billing", Text: "Billing", Group: "settings"},
		},
	}}
	addWidget(t, ui, w)
	return ui, w
}

func commandItemPoint(t *testing.T, ui *UI, w *Widget, id string) (float64, float64) {
	t.Helper()
	for _, row := range w.Command.rows {
		if row.item >= 0 && w.Command.Items[row.item].ID == id {
			b := ui.commandListBounds(w)
			return b.X + 40, b.Y + row.y - w.Command.scrollY + row.height/2
		}
	}
	t.Fatalf("command item %q not visible", id)
	return 0, 0
}

func TestCommandSearchOwnsTextInputAndCommitsExplicitly(t *testing.T) {
	ui, w := commandFixture(t)
	var commits []CommandSelection
	w.OnEvent = func(e Event) {
		if e.Type == Commit {
			commits = append(commits, e.Value.(CommandSelection))
		}
	}
	ui.KeyDown(KeyTab, false)
	if ui.focused != "commands::input" {
		t.Fatalf("command tab focus = %q", ui.focused)
	}
	ui.TextInput("prof")
	state, err := ui.CommandState(w.ID)
	if err != nil || state.Query != "prof" || state.Selected != "profile" || !reflect.DeepEqual(state.VisibleIDs, []string{"profile"}) {
		t.Fatalf("filtered command state = %+v, %v", state, err)
	}
	if len(commits) != 0 {
		t.Fatal("query editing invoked an action")
	}
	ui.KeyDown(KeyEnter, false)
	if len(commits) != 1 || commits[0] != (CommandSelection{ID: "profile", Value: "Profile", Text: "Profile", Query: "prof"}) || ui.focused != "commands::input" {
		t.Fatalf("commit = %+v, focus=%q", commits, ui.focused)
	}
	state.VisibleIDs[0] = "changed"
	state, _ = ui.CommandState(w.ID)
	if state.VisibleIDs[0] != "profile" {
		t.Fatal("caller mutated command state through returned IDs")
	}
}

func TestCommandNavigationSkipsDisabledAndKeepsInputFocus(t *testing.T) {
	ui, w := commandFixture(t)
	ui.KeyDown(KeyTab, false)
	for _, test := range []struct {
		key  Key
		want string
	}{
		{KeyDown, "files"}, {KeyDown, "profile"}, {KeyEnd, "billing"}, {KeyDown, "billing"}, {KeyHome, "calendar"}, {KeyUp, "calendar"},
	} {
		ui.KeyDown(test.key, false)
		if w.Command.Selected != test.want || ui.focused != "commands::input" {
			t.Fatalf("key=%s selected=%s focus=%s", test.key, w.Command.Selected, ui.focused)
		}
	}
	w.Command.Loop = true
	ui.KeyDown(KeyUp, false)
	if w.Command.Selected != "billing" {
		t.Fatal("looping Up did not wrap")
	}
	ui.KeyDown(KeyDown, false)
	if w.Command.Selected != "calendar" {
		t.Fatal("looping Down did not wrap")
	}
	_ = ui.KeyDownWithModifiers(KeyDown, Modifiers{Alt: true})
	if w.Command.Selected != "profile" {
		t.Fatal("Alt+Down did not select the next group's first enabled item")
	}
	_ = ui.KeyDownWithModifiers(KeyDown, Modifiers{Meta: true})
	if w.Command.Selected != "billing" {
		t.Fatal("Meta+Down did not select final item")
	}
	_ = ui.KeyDownWithModifiers(KeyUp, Modifiers{Alt: true})
	if w.Command.Selected != "calendar" {
		t.Fatal("Alt+Up did not select previous group's first enabled item")
	}
	_ = ui.KeyDownWithModifiers(Key("j"), Modifiers{Control: true})
	if w.Command.Selected != "files" {
		t.Fatal("Ctrl+J did not move the active result")
	}
}

func TestCommandPointerSelectionRequiresCompletedClick(t *testing.T) {
	ui, w := commandFixture(t)
	count := 0
	w.OnEvent = func(e Event) {
		if e.Type == Commit {
			count++
		}
	}
	x, y := commandItemPoint(t, ui, w, "files")
	ui.PointerMove(x, y)
	if w.Command.Selected != "files" || count != 0 || ui.focused != "" {
		t.Fatal("hover should select without invoking an action or stealing focus")
	}
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if count != 1 || ui.focused != "commands::input" {
		t.Fatal("pointer click did not invoke action with input focus")
	}
	ui.PointerDown(x, y)
	ui.CancelPointer()
	ui.PointerUp(x, y)
	ui.PointerDown(x, y)
	ui.PointerUp(700, 700)
	if count != 1 {
		t.Fatal("cancelled/outside release activated action")
	}
	x, y = commandItemPoint(t, ui, w, "calculator")
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if count != 1 || w.Command.Selected == "calculator" {
		t.Fatal("disabled command item was selected or invoked")
	}
}

func TestCommandStationaryPointerDoesNotUndoKeyboardNavigation(t *testing.T) {
	ui, w := commandFixture(t)
	x, y := commandItemPoint(t, ui, w, "calendar")
	ui.PointerMove(x, y)
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	ui.KeyDown(KeyDown, false)
	ui.PointerMove(x, y)
	if w.Command.Selected != "files" {
		t.Fatal("stationary pointer undid keyboard selection")
	}
}

func TestCommandPointerRespectsOverlapAndParentClipping(t *testing.T) {
	ui, w := commandFixture(t)
	count := 0
	w.OnEvent = func(e Event) {
		if e.Type == Commit {
			count++
		}
	}
	x, y := commandItemPoint(t, ui, w, "files")
	ui.PointerDown(x, y)
	addWidget(t, ui, &Widget{ID: "overlap", Kind: ButtonKind, Bounds: Rect{x - 10, y - 10, 20, 20}})
	ui.PointerUp(x, y)
	if count != 0 {
		t.Fatal("occluded command retained a click")
	}
	ui.byID["overlap"].Hidden = true
	addWidget(t, ui, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 200, 70}, ContentHeight: 300})
	w.Parent = "scroll"
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if count != 0 {
		t.Fatal("clipped command item accepted pointer input")
	}
}

func TestCommandClipboardUndoAndEmptyResults(t *testing.T) {
	ui, w := commandFixture(t)
	ui.Clipboard = &testTextClipboard{text: "account"}
	ui.KeyDown(KeyTab, false)
	if err := ui.KeyDownWithModifiers(KeyV, Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	if w.Command.Query != "account" || w.Command.Selected != "profile" {
		t.Fatal("pasted keyword did not filter the command menu")
	}
	ui.KeyDownWithModifiers(KeyZ, Modifiers{Control: true})
	if w.Command.Query != "" || len(w.Command.visible) != 5 {
		t.Fatal("undo did not restore query and results")
	}
	if err := ui.SetCommandQuery(w.ID, "unmatchable"); err != nil {
		t.Fatal(err)
	}
	count := 0
	w.OnEvent = func(e Event) {
		if e.Type == Commit {
			count++
		}
	}
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyEnter, false)
	if w.Command.Selected != "" || len(w.Command.visible) != 0 || count != 0 {
		t.Fatal("empty result set retained an active action")
	}
	if ui.Undo("commands::input") {
		t.Fatal("programmatic query replacement retained stale undo history")
	}
}

func TestCommandCustomFilterGroupsAndStableOrder(t *testing.T) {
	ui, w := commandFixture(t)
	w.Command.Filter = func(value, search string, keywords []string) float64 {
		if len(keywords) > 0 {
			keywords[0] = "modified by filter"
		}
		switch value {
		case "Calendar":
			return .3
		case "Search files":
			return .5
		case "Profile":
			return .9
		case "Billing":
			return math.NaN()
		}
		return 0
	}
	ui.SetCommandQuery(w.ID, "query")
	state, _ := ui.CommandState(w.ID)
	if !reflect.DeepEqual(state.VisibleIDs, []string{"profile", "files", "calendar"}) || state.Selected != "profile" {
		t.Fatalf("ranked grouped result = %+v", state)
	}
	if w.Command.Items[0].Keywords[0] != "schedule" {
		t.Fatal("custom filter mutated stored keyword aliases")
	}
	for _, row := range w.Command.rows {
		if row.item == -2 {
			t.Fatal("group separator remained visible during query")
		}
	}
	w.Command.DisableFiltering = true
	state, _ = ui.CommandState(w.ID)
	if !reflect.DeepEqual(state.VisibleIDs, []string{"calendar", "files", "calculator", "profile", "billing"}) {
		t.Fatalf("disabled filtering order = %+v", state)
	}
}

func TestCommandListScrollRevealAndOuterWheelBoundary(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "outer", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 400, 300}, ContentHeight: 1000})
	w := &Widget{ID: "commands", Kind: CommandKind, Parent: "outer", Bounds: Rect{20, 20, 300, 120}, Command: &CommandOptions{}}
	for index := range 20 {
		w.Command.Items = append(w.Command.Items, CommandItem{ID: fmt.Sprint(index), Text: fmt.Sprintf("Action %02d", index)})
	}
	addWidget(t, ui, w)
	ui.setFocus(ui.byID["commands::input"], true)
	ui.KeyDown(KeyEnd, false)
	if w.Command.Selected != "19" || w.Command.scrollY <= 0 {
		t.Fatal("End did not reveal last command")
	}
	ui.Wheel(100, 100, 0, 50)
	ui.StepScroll(1)
	if ui.byID["outer"].ScrollY != 50 {
		t.Fatal("wheel at command's lower boundary did not bubble to outer scroll area")
	}
	ui.ScrollTo("outer", 0, 0)
	ui.Wheel(100, 100, 0, -40)
	ui.StepScroll(1)
	if ui.byID["outer"].ScrollY != 0 || w.Command.scrollY >= w.Command.contentHeight-commandListHeight(w) {
		t.Fatal("command list did not consume upward scrolling")
	}
	ui.KeyDown(KeyHome, false)
	if w.Command.scrollY != 0 || w.Command.Selected != "0" {
		t.Fatal("Home did not reveal first command")
	}
	ui.KeyDown(KeyPageDown, false)
	if w.Command.Selected == "0" {
		t.Fatal("PageDown did not advance command selection")
	}
}

func TestCommandDisabledHiddenAndModalIsolation(t *testing.T) {
	ui, w := commandFixture(t)
	ui.KeyDown(KeyTab, false)
	w.Disabled = true
	ui.TextInput("prof")
	ui.KeyDown(KeyDown, false)
	if w.Command.Query != "" || w.Command.Selected != "calendar" {
		t.Fatal("disabled command remained interactive through generated input")
	}
	w.Disabled = false
	w.Hidden = true
	ui.TextInput("prof")
	if w.Command.Query != "" {
		t.Fatal("hidden command accepted input")
	}
	w.Hidden = false
	addWidget(t, ui, &Widget{ID: "dialog", Kind: DialogKind, HideClose: true, Bounds: Rect{40, 40, 350, 300}})
	addWidget(t, ui, &Widget{ID: "inside", Kind: ButtonKind, Parent: "dialog", Bounds: Rect{20, 20, 80, 36}})
	ui.OpenOverlay("dialog")
	x, y := commandItemPoint(t, ui, w, "calendar")
	ui.PointerMove(x, y)
	ui.TextInput("prof")
	if w.Command.Query != "" || ui.focused != "inside" {
		t.Fatal("background command stole modal focus")
	}
	ui.KeyDown(KeyEscape, false)
	if ui.focused != "commands::input" {
		t.Fatal("dialog did not restore command's input focus")
	}
}

func TestCommandValidationAndGeneratedInputDimensions(t *testing.T) {
	for _, options := range []*CommandOptions{
		{Groups: []CommandGroup{{ID: ""}}},
		{Items: []CommandItem{{ID: ""}}},
		{Items: []CommandItem{{ID: "a"}, {ID: "a"}}},
		{Items: []CommandItem{{ID: "a", Group: "missing"}}},
		{Selected: "missing"},
	} {
		ui := NewUI()
		if err := ui.Add(&Widget{ID: "bad", Kind: CommandKind, Command: options}); err == nil || len(ui.widgets) != 0 {
			t.Fatalf("invalid command was partially registered: %+v", options)
		}
	}
	ui, w := commandFixture(t)
	if err := ui.SetCommandSelected(w.ID, "calculator"); err == nil {
		t.Fatal("selected disabled item")
	}
	if err := ui.SetCommandQuery("missing", "query"); err == nil {
		t.Fatal("accepted missing command")
	}
	w.Bounds.W = 220
	ui.layoutCommands()
	b := ui.byID["commands::input"].Bounds
	if b.X+13 != 36 || b.X+b.W-13 != 208 {
		t.Fatalf("resized command input text bounds = %+v", b)
	}
}

func TestCommandInsideDialogRestoresTriggerAfterAction(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "trigger", Kind: ButtonKind, Bounds: Rect{10, 10, 100, 36}, Trigger: "palette"})
	addWidget(t, ui, &Widget{ID: "palette", Kind: DialogKind, HideClose: true, Bounds: Rect{80, 80, 320, 240}})
	command := &Widget{ID: "commands", Kind: CommandKind, Parent: "palette", Bounds: Rect{0, 0, 318, 238}, Command: &CommandOptions{Items: []CommandItem{{ID: "run", Text: "Run action"}}}}
	addWidget(t, ui, command)
	committed := false
	command.OnEvent = func(e Event) {
		if e.Type == Commit {
			committed = true
			if err := ui.CloseOverlay("palette"); err != nil {
				t.Error(err)
			}
		}
	}
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeyEnter, false)
	if ui.focused != "commands::input" {
		t.Fatalf("palette opening focused %q", ui.focused)
	}
	ui.KeyDown(KeyTab, false)
	if ui.focused != "commands::input" {
		t.Fatal("palette focus escaped its input")
	}
	ui.KeyDown(KeyEnter, false)
	if !committed || ui.byID["palette"].Open || ui.focused != "trigger" {
		t.Fatal("selected command did not close palette and restore trigger focus")
	}
	ui.KeyDown(KeyEnter, false)
	ui.KeyDown(KeyEscape, false)
	if ui.byID["palette"].Open || ui.focused != "trigger" {
		t.Fatal("Escape did not close command palette")
	}
}

func TestCommandUngroupedResultsDoNotAcquireGroupPadding(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "commands", Kind: CommandKind, Bounds: Rect{0, 0, 320, 200}, Command: &CommandOptions{Items: []CommandItem{{ID: "first", Text: "First"}, {ID: "second", Text: "Second"}}}}
	addWidget(t, ui, w)
	if w.Command.rows[0].y != 0 || w.Command.contentHeight != 64 {
		t.Fatal("ungrouped results inherited nonexistent group padding")
	}
	var selection string
	w.OnEvent = func(e Event) {
		if e.Type == Commit {
			selection = e.Value.(CommandSelection).ID
		}
	}
	ui.PointerDown(40, 37)
	ui.PointerUp(40, 37)
	if selection != "first" {
		t.Fatal("top pixel of ungrouped item did not activate it")
	}
}

func TestCommandFuzzyScoreMatchesPinnedCmdk(t *testing.T) {
	// Expected scores measured from cmdk@1.1.1/dist/command-score.mjs.
	for _, test := range []struct {
		value, query string
		aliases      []string
		want         float64
	}{
		{"Calendar", "cal", nil, .989901},
		{"Search files", "sf", nil, .8909109000000001},
		{"Calendar", "clan", nil, .016811488683},
		{"Settings", "sttng", nil, .0285509512303389},
		{"Open file", "file", nil, .9},
		{"Open_file", "of", nil, .7919208000000001},
		{"Open-file", "of", nil, .8909109000000001},
		{"Open file", "oepn", nil, .09899010000000001},
		{"Résumé", "rs", nil, .16811488683},
		{"😀 command", "😀c", nil, .891},
		{"Profile", "account", []string{"account", "user"}, .891},
		{"café", "CAF", nil, .98970302969901},
		{"aa", "aaa", nil, .1},
		{"aa", "a", nil, .99},
		{"İstanbul", "i", nil, .989901},
		{"ΟΣ", "ος", nil, .9998000100000001},
		{"ΟΣ", "οσ", nil, 0},
		{"ΣΑΣ", "σας", nil, .9997000299990001},
		{"Calendar", "Calendar", nil, 1},
		{"Calendar", "zz", nil, 0},
	} {
		if got := commandScore(test.value, test.query, test.aliases); math.Abs(got-test.want) > 1e-12 {
			t.Errorf("score(%q,%q,%v)=%g want %g", test.value, test.query, test.aliases, got, test.want)
		}
	}
}

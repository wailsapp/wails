package constructor

import (
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func commandByID(t *testing.T, e *Editor, id string) EditorCommand {
	t.Helper()
	commands := e.Commands()
	index := slices.IndexFunc(commands, func(c EditorCommand) bool { return c.ID == id })
	if index < 0 {
		t.Fatalf("no command %q", id)
	}
	return commands[index]
}

// The commands are the menu's, the toolbar's, the Library's, the window picker's and
// Layers', each once and in the palette's order of groups.
func TestCommandsAreEverythingTheEditorOffers(t *testing.T) {
	e := editorFixture(t)
	commands := e.Commands()
	seen := map[string]bool{}
	lastGroup := -1
	for _, c := range commands {
		if seen[c.ID] {
			t.Fatalf("%s is listed twice", c.ID)
		}
		seen[c.ID] = true
		group := slices.Index(commandGroups, c.Group)
		if group < lastGroup {
			t.Fatalf("%s (%s) comes after a later group", c.ID, c.Group)
		}
		lastGroup = group
		if c.Disabled && c.DisabledReason == "" {
			t.Errorf("%s is disabled without saying why", c.ID)
		}
	}
	for _, id := range []string{"save", "undo", "redo", "copy", "select-all", "stage-design", "zoom-fit", "preview", "theme-dark", "build-app", "run-app", "stop-app", "insert:button", "window:main", "layer:page", "layer:heading", "layer:save"} {
		if !seen[id] {
			t.Errorf("no %s among %d commands", id, len(commands))
		}
	}
	for _, menu := range AppMenus() {
		for _, command := range menu.Commands {
			if command.ID != "" && !seen[command.ID] {
				t.Errorf("the menu's %s is not a command", command.ID)
			}
		}
	}
	if save := commandByID(t, e, "save"); save.Shortcut == "" || save.Group != CommandGroupActions {
		t.Fatalf("save: %+v", save)
	}
	if palette := commandByID(t, e, commandPaletteID); !palette.Hidden || palette.Interactive == "" {
		t.Fatalf("the palette does not list itself, and an agent lists commands instead: %+v", palette)
	}
	if stop := commandByID(t, e, "stop-app"); !stop.Disabled || stop.DisabledReason == "" {
		t.Fatalf("with nothing running, stop-app is disabled: %+v", stop)
	}
}

// With nothing changed since the project opened, Undo says why it would do nothing.
func TestUndoWithNothingToUndoSaysWhy(t *testing.T) {
	e := editorFixture(t)
	undo := commandByID(t, e, "undo")
	if !undo.Disabled || !strings.Contains(undo.DisabledReason, "nothing to undo") || !strings.Contains(undo.DisabledReason, "since the project opened") {
		t.Fatalf("undo: %+v", undo)
	}
	err := e.RunCommand("undo")
	if err == nil || !strings.Contains(err.Error(), "nothing to undo") {
		t.Fatalf("running it: %v", err)
	}
	if err := e.RunCommand("insert:button"); err != nil {
		t.Fatal(err)
	}
	if err := e.RunCommand("undo"); err != nil {
		t.Fatal(err)
	}
	if redo := commandByID(t, e, "redo"); redo.Disabled {
		t.Fatalf("after an undo, redo runs: %+v", redo)
	}
	if undo := commandByID(t, e, "undo"); !undo.Disabled || !strings.Contains(undo.DisabledReason, "redo brings them back") {
		t.Fatalf("with everything undone, undo points at redo: %+v", undo)
	}
}

// Running a command does what choosing it in the Library, Layers or the picker does.
func TestRunCommandActsAsTheEditorDoes(t *testing.T) {
	e := editorFixture(t)
	if err := e.RunCommand("layer:save"); err != nil {
		t.Fatal(err)
	}
	if e.Document.Selected != "save" {
		t.Fatalf("layer:save selected %q", e.Document.Selected)
	}
	if err := e.RunCommand("layer:preferences"); err != nil {
		t.Fatal(err)
	}
	before := len(e.Document.Node("preferences").Children)
	if err := e.RunCommand("insert:button"); err != nil {
		t.Fatal(err)
	}
	if got := len(e.Document.Node("preferences").Children); got != before+1 {
		t.Fatalf("insert:button put %d controls in the card, not %d", got, before+1)
	}
	if !e.Document.CanUndo() {
		t.Fatal("an insert is a step to undo")
	}
}

func TestUnknownCommandNamesOnesLikeIt(t *testing.T) {
	e := editorFixture(t)
	err := e.RunCommand("layer:head")
	if err == nil || !strings.Contains(err.Error(), "layer:heading") {
		t.Fatalf("got %v", err)
	}
	err = e.RunCommand("zzz")
	if err == nil || !strings.Contains(err.Error(), toolListCommands) {
		t.Fatalf("got %v", err)
	}
}

// In Preview nothing edits the design, and the commands that would say so.
func TestPreviewDisablesWhatEditsTheDesign(t *testing.T) {
	e := editorFixture(t)
	e.Preview = true
	for _, id := range []string{"insert:button", "layer:heading"} {
		c := commandByID(t, e, id)
		if !c.Disabled || !strings.Contains(c.DisabledReason, "Preview") {
			t.Errorf("%s in Preview: %+v", id, c)
		}
	}
	if err := e.RunCommand("layer:heading"); err == nil {
		t.Fatal("a disabled command ran")
	}
}

func TestTheStartScreenHasNoCommands(t *testing.T) {
	e := editorFixture(t)
	e.start = &startState{}
	if commands := e.Commands(); len(commands) != 0 {
		t.Fatalf("%d commands on the Start screen", len(commands))
	}
	if e.commandPaletteKey(fluidui.KeyK, primaryModifier()) {
		t.Fatal("the palette opened over the Start screen")
	}
}

// A feature adds its own commands from its own file.
func TestAFeatureRegistersItsOwnCommands(t *testing.T) {
	ran := false
	saved := slices.Clone(commandSources)
	t.Cleanup(func() { commandSources = saved })
	registerEditorCommands(func(*Editor) []EditorCommand {
		return []EditorCommand{{ID: "test:own", Title: "Own command", Group: "elsewhere", Run: func() { ran = true }}, {ID: "test:none", Title: "Does nothing"}}
	})
	e := editorFixture(t)
	own := commandByID(t, e, "test:own")
	if own.Group != CommandGroupActions {
		t.Fatalf("a group the palette does not have is the actions: %q", own.Group)
	}
	if none := commandByID(t, e, "test:none"); !none.Disabled || none.DisabledReason == "" {
		t.Fatalf("a command with nothing to run is disabled: %+v", none)
	}
	if err := e.RunCommand("test:own"); err != nil || !ran {
		t.Fatalf("ran %v: %v", ran, err)
	}
}

func paletteEditor(t *testing.T) *Editor {
	t.Helper()
	e := editorFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	return e
}

// Cmd+K opens the palette, Enter runs what is chosen, and the palette goes.
func TestThePaletteRunsTheChosenCommand(t *testing.T) {
	e := paletteEditor(t)
	primaryKey(t, e, fluidui.KeyK, false)
	if !e.CommandPaletteOpen() {
		t.Fatalf("Cmd+K did not open the palette: %s", e.Status)
	}
	if focus := e.UI.Focused(); focus != commandPaletteList+"::input" {
		t.Fatalf("the search has focus, not %q", focus)
	}
	list := e.widgets[commandPaletteList].Command
	if len(list.Items) == 0 || slices.ContainsFunc(list.Items, func(item fluidui.CommandItem) bool { return item.ID == commandPaletteID }) {
		t.Fatalf("%d items, the palette among them or none", len(list.Items))
	}
	if list.Selected == "" || slices.ContainsFunc(list.Items, func(item fluidui.CommandItem) bool { return item.ID == list.Selected && item.Disabled }) {
		t.Fatalf("the first command that can run is chosen, not %q", list.Selected)
	}
	if undo := list.Items[slices.IndexFunc(list.Items, func(item fluidui.CommandItem) bool { return item.ID == "undo" })]; !undo.Disabled || !strings.HasPrefix(undo.Shortcut, "There is nothing to undo") {
		t.Fatalf("a disabled command shows why in place of its keys: %+v", undo)
	}
	e.UI.TextInput("select save")
	e.Tick()
	if err := e.UI.SetCommandSelected(commandPaletteList, "layer:save"); err != nil {
		t.Fatal(err)
	}
	pressKey(t, e, fluidui.KeyEnter, fluidui.Modifiers{})
	if e.CommandPaletteOpen() {
		t.Fatal("the palette stayed open")
	}
	if e.Document.Selected != "save" {
		t.Fatalf("Enter ran nothing: %q is selected", e.Document.Selected)
	}
}

// The palette's keys work from a field, and Cmd+K again or Cmd+Shift+P toggle it.
func TestThePaletteOpensFromAFieldAndCloses(t *testing.T) {
	e := paletteEditor(t)
	if !e.UI.FocusWidget("editor:search") {
		t.Fatal("no Library search")
	}
	primaryKey(t, e, fluidui.KeyP, true)
	if !e.CommandPaletteOpen() {
		t.Fatal("Cmd+Shift+P did not open the palette from a field")
	}
	primaryKey(t, e, fluidui.KeyK, false)
	if e.CommandPaletteOpen() {
		t.Fatal("Cmd+K did not close it")
	}
	e.RunMenuCommand(commandPaletteID)
	e.Tick()
	if !e.CommandPaletteOpen() {
		t.Fatal("the View menu's Command Palette did not open it")
	}
	pressKey(t, e, fluidui.KeyEscape, fluidui.Modifiers{})
	if e.CommandPaletteOpen() {
		t.Fatal("Escape did not close it")
	}
}

func TestPaletteReasonIsItsFirstClause(t *testing.T) {
	for reason, want := range map[string]string{
		"there is nothing to undo: nothing has changed": "There is nothing to undo",
		"one command runs at a time; wait":              "One command runs at a time",
		"select a container first (or a row)":           "Select a container first",
		"":                                              "",
	} {
		if got := paletteReason(reason); got != want {
			t.Errorf("%q: %q", reason, got)
		}
	}
}

// No two menu commands share keys, and none takes the palette's second shortcut or F2,
// which the canvas uses. The debugger's function keys are F5, F6, F9, F10 and F11.
func TestShortcutsDoNotClash(t *testing.T) {
	type keys struct {
		key  fluidui.Key
		mods fluidui.Modifiers
	}
	seen := map[keys]string{}
	for _, menu := range AppMenus() {
		for _, command := range menu.Commands {
			if command.Key == "" {
				continue
			}
			k := keys{command.Key, command.modifiers()}
			if other, taken := seen[k]; taken {
				t.Errorf("%s and %s share %s", other, command.ID, command.shortcutText())
			}
			seen[k] = command.ID
		}
	}
	palette := primaryModifier()
	palette.Shift = true
	for _, k := range []keys{{fluidui.KeyP, palette}, {fluidui.KeyF2, fluidui.Modifiers{}}, {fluidui.KeyA, primaryModifier()}} {
		if id, taken := seen[k]; taken && id != "select-all" {
			t.Errorf("%s has %s's keys", id, k.key)
		}
	}
	if seen[keys{fluidui.KeyK, primaryModifier()}] != commandPaletteID {
		t.Fatal("Cmd+K is not the palette's in the menu")
	}
	// F8 steps through Problems; the debugger keeps F5, F6, F9, F10 and F11.
	plain, shift := fluidui.Modifiers{}, fluidui.Modifiers{Shift: true}
	if seen[keys{fluidui.KeyF8, plain}] != problemNextID || seen[keys{fluidui.KeyF8, shift}] != problemPreviousID {
		t.Fatalf("F8 is %q and Shift+F8 %q", seen[keys{fluidui.KeyF8, plain}], seen[keys{fluidui.KeyF8, shift}])
	}
	for _, key := range []fluidui.Key{fluidui.KeyF5, fluidui.KeyF6, fluidui.KeyF9, fluidui.KeyF10, fluidui.KeyF11} {
		for _, mods := range []fluidui.Modifiers{plain, shift} {
			// Full Screen's F11 is Step into while the debugger is paused (RunMenuCommand).
			if id, taken := seen[keys{key, mods}]; taken && id != menuFullScreen {
				t.Errorf("%s has the debugger's %s", id, key)
			}
		}
	}
}

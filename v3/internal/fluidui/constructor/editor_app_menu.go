package constructor

import (
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	chromeSurface    = "editor:chrome"
	topBarStrip      = "editor:topbar"
	navLogo          = "editor:logo"
	menuFullScreen   = "full-screen"
	menuQuit         = "quit"
	menuReleaseNotes = "release-notes"
)

// AppCommand is one entry of the application menu, which the host shows natively and
// runs through RunMenuCommand.
type AppCommand struct {
	ID, Label string
	// Key with the platform's primary modifier, and Shift. Without Key the command has
	// no shortcut.
	Key     fluidui.Key
	Shift   bool
	Control bool // on macOS, the Control key as well as Command
	Plain   bool // the key alone, with no primary modifier
	// Separator draws a line before the command, and is all that an empty ID is.
	Separator bool
}

// AppMenu is one menu of the application menu.
type AppMenu struct {
	Label    string
	Commands []AppCommand
}

// CommandState is what changes about a command as the editor does.
type CommandState struct {
	Label    string
	Disabled bool
}

// AppMenus is the application menu. A shortcut here runs what the same keys run
// without the menu, so the two cannot disagree.
func AppMenus() []AppMenu {
	problems := problemsMenuCommands()
	fullScreen := AppCommand{ID: menuFullScreen, Label: "Enter Full Screen", Key: fluidui.KeyF, Control: true, Separator: true}
	if runtime.GOOS != "darwin" {
		fullScreen.Key, fullScreen.Control, fullScreen.Plain = fluidui.KeyF11, false, true
	}
	file := []AppCommand{
		{ID: "project", Label: "Project…", Key: fluidui.KeyO},
		{ID: "start", Label: "Start Screen…"},
		{ID: "save", Label: "Save All", Key: fluidui.KeyS, Separator: true},
		{ID: "settings", Label: "Settings…", Key: fluidui.KeyComma, Separator: true},
	}
	if runtime.GOOS != "darwin" { // macOS has Quit in the application's own menu
		file = append(file, AppCommand{ID: menuQuit, Label: "Quit", Key: fluidui.KeyQ, Separator: true})
	}
	return []AppMenu{
		{"File", file},
		{"Edit", []AppCommand{
			{ID: "undo", Label: "Undo", Key: fluidui.KeyZ},
			{ID: "redo", Label: "Redo", Key: fluidui.KeyZ, Shift: true},
			{ID: "cut", Label: "Cut", Key: fluidui.KeyX, Separator: true},
			{ID: "copy", Label: "Copy", Key: fluidui.KeyC},
			{ID: "paste", Label: "Paste", Key: fluidui.KeyV},
			{ID: "select-all", Label: "Select All", Key: fluidui.KeyA},
			{ID: menuFind, Label: "Find…", Key: fluidui.KeyF, Separator: true},
		}},
		{"View", []AppCommand{
			{ID: commandPaletteID, Label: "Command Palette…", Key: fluidui.KeyK},
			{ID: stageCommand(stageDesign), Label: "Design", Key: fluidui.Key1, Separator: true},
			{ID: stageCommand(stageCode), Label: "Code", Key: fluidui.Key2},
			{ID: stageCommand(stageTest), Label: "Test", Key: fluidui.Key3},
			{ID: stageCommand(stageDeploy), Label: "Deploy", Key: fluidui.Key4},
			{ID: "zoom-fit", Label: "Zoom to Fit", Key: fluidui.Key0, Separator: true},
			{ID: "zoom-actual", Label: "Actual Size", Key: fluidui.Key0, Shift: true},
			{ID: "zoom-in", Label: "Zoom In", Key: fluidui.KeyEqual},
			{ID: "zoom-out", Label: "Zoom Out", Key: fluidui.KeyMinus},
			problems[0], problems[1], problems[2], // editor_problems_steps.go
			{ID: "preview", Label: "Preview", Separator: true},
			{ID: "theme-system", Label: "Use System Appearance", Separator: true},
			{ID: "theme-light", Label: "Use Light Appearance"},
			{ID: "theme-dark", Label: "Use Dark Appearance"},
			{ID: "reset", Label: "Reset Layout"},
			fullScreen,
		}},
		{"Help", helpCommands()},
	}
}

// primaryModifier is the key commands are made with here.
func primaryModifier() fluidui.Modifiers {
	if runtime.GOOS == "darwin" {
		return fluidui.Modifiers{Meta: true}
	}
	return fluidui.Modifiers{Control: true}
}

func (c AppCommand) modifiers() fluidui.Modifiers {
	if c.Plain {
		return fluidui.Modifiers{Shift: c.Shift}
	}
	mods := primaryModifier()
	mods.Shift, mods.Control = c.Shift, mods.Control || c.Control
	return mods
}

// shortcutText is how a tooltip shows the keys.
func (c AppCommand) shortcutText() string {
	if c.Key == "" {
		return ""
	}
	var parts []string
	mods := c.modifiers()
	if mods.Control {
		parts = append(parts, "Ctrl")
	}
	if mods.Meta {
		parts = append(parts, "Cmd")
	}
	if mods.Shift {
		parts = append(parts, "Shift")
	}
	name := strings.ToUpper(string(c.Key))
	switch c.Key {
	case fluidui.KeyEqual:
		name = "="
	case fluidui.KeyMinus:
		name = "-"
	}
	return strings.Join(append(parts, name), "+")
}

// Accelerator is the command's keys as application.MenuItem spells them.
func (c AppCommand) Accelerator() string {
	if c.Key == "" {
		return ""
	}
	var parts []string
	if !c.Plain {
		parts = append(parts, "CmdOrCtrl")
	}
	if c.Control {
		parts = append(parts, "Ctrl")
	}
	if c.Shift {
		parts = append(parts, "Shift")
	}
	name := string(c.Key)
	switch c.Key {
	case fluidui.KeyEqual:
		name = "="
	case fluidui.KeyMinus:
		name = "-"
	}
	return strings.Join(append(parts, name), "+")
}

// MenuStates says how each command reads now. A focused control answers for what it
// edits, and the document for the rest.
func (e *Editor) MenuStates() map[string]CommandState {
	target := e.UI.CurrentEditTarget()
	document := e.start == nil
	canUndo, canRedo := document && e.canUndo(), document && e.canRedo()
	undo, redo := "Undo", "Redo"
	if e.Preview && e.previewRun.running() {
		undo, redo = "Undo in Preview", "Redo in Preview" // Preview's data, not the design
	}
	components := e.componentKeys() // with no text to edit, Cut, Copy and Paste are about components
	preview, fullScreen := "Preview", "Enter Full Screen"
	if e.Preview {
		preview = "Edit Design"
	}
	chosen := e.appearanceChoice()
	if e.FullScreen {
		fullScreen = "Exit Full Screen"
	}
	states := map[string]CommandState{
		"project":        {"Project…", !document},
		"start":          {"Start Screen…", !document || !e.OnStartScreen},
		"tour":           {tutorialsLabel(e.tour.resumable()), e.OnTourProject == nil},
		menuReleaseNotes: {"What's New in FluidUI", false},
		"save":           {"Save All", !document},
		"settings":       {"Settings…", false},
		"undo":           {undo, !canUndo && !target.Supports(fluidui.EditUndo)},
		"redo":           {redo, !canRedo && !target.Supports(fluidui.EditRedo)},
		"cut":            {"Cut", !target.Supports(fluidui.EditCut) && !(components && e.canCut())},
		"copy":           {"Copy", !target.Supports(fluidui.EditCopy) && !(components && e.canCopy())},
		"paste":          {"Paste", !target.Supports(fluidui.EditPaste) && !(components && e.canPaste())},
		"select-all":     {"Select All", !target.Supports(fluidui.EditSelectAll) && !e.canSelectSiblings()},
		commandPaletteID: {"Command Palette…", !document},
		menuFind:         {"Find…", !e.canFind()},
		"preview":        {preview, !document || !e.onCanvas()},
		"theme-system":   {"Use System Appearance", chosen == "system"},
		"theme-light":    {"Use Light Appearance", chosen == "light"},
		"theme-dark":     {"Use Dark Appearance", chosen == "dark"},
		"reset":          {"Reset Layout", !document},
		menuFullScreen:   {fullScreen, e.OnFullScreen == nil},
		menuQuit:         {"Quit", false},
	}
	offCanvas := !document || !e.onCanvas() || e.Preview
	states["zoom-fit"] = CommandState{"Zoom to Fit", offCanvas}
	states["zoom-actual"] = CommandState{"Actual Size", offCanvas}
	states["zoom-in"] = CommandState{"Zoom In", offCanvas}
	states["zoom-out"] = CommandState{"Zoom Out", offCanvas}
	for _, s := range stages {
		states[stageCommand(s.id)] = CommandState{s.label, !document || !e.stagesAvailable() && s.id != stageDesign}
	}
	for _, u := range tutorials {
		states[tutorialCommand+u.id] = CommandState{"Tutorial: " + u.title, e.OnTourProject == nil}
	}
	e.problemsMenuStates(states)
	return states
}

func tutorialsLabel(resumable bool) string {
	if resumable {
		return "Continue the Tutorial"
	}
	return "Tutorials…"
}

// tutorialCommand starts the commands that start one tutorial each.
const tutorialCommand = "tutorial-"

// helpCommands are the tutorials, each by name, then what is new.
func helpCommands() []AppCommand {
	commands := []AppCommand{{ID: "tour", Label: tutorialsLabel(false)}}
	for i, u := range tutorials {
		commands = append(commands, AppCommand{ID: tutorialCommand + u.id, Label: "Tutorial: " + u.title, Separator: i == 0})
	}
	return append(commands, AppCommand{ID: menuReleaseNotes, Label: "What's New in FluidUI", Separator: true})
}

func stageCommand(s stage) string { return "stage-" + string(s) }

// menuEdits are the commands a focused control answers for itself.
var menuEdits = map[string]fluidui.EditCommand{
	"undo": fluidui.EditUndo, "redo": fluidui.EditRedo, "cut": fluidui.EditCut, "copy": fluidui.EditCopy,
	"paste": fluidui.EditPaste, "select-all": fluidui.EditSelectAll,
}

// RunMenuCommand runs a command on the UI goroutine, once, whatever chose it. A focused
// control has its say, as it does at the keyboard. The keys go to the editor and not back
// through the UI, where one nothing takes would come to the menu as its accelerator.
func (e *Editor) RunMenuCommand(id string) {
	if state, known := e.MenuStates()[id]; !known || state.Disabled {
		return
	}
	switch id {
	case "theme-system", "theme-light", "theme-dark":
		e.chooseTheme(strings.TrimPrefix(id, "theme-"))
		return
	case "preview", "reset":
		e.pressButton("editor:" + id)
		return
	case problemsToggleID:
		e.ToggleProblems()
		return
	case "tour":
		// Picking one up where it was left, or choosing one on the Start screen.
		if e.tour.resumable() {
			e.tour.queued = e.StartTour
		} else {
			if e.settings.HideTutorials {
				e.changeSettings(func(s *Settings) { s.HideTutorials = false }) // asked for, so shown again
			}
			e.GoToStart(false)
		}
		return
	}
	if id, ok := strings.CutPrefix(id, tutorialCommand); ok {
		e.tour.queued = func() { e.StartTutorial(id) }
		return
	}
	switch id {
	case menuReleaseNotes:
		e.ShowReleaseNotes()
		return
	case "start":
		e.GoToStart(false)
		return
	case "settings":
		e.showSettings()
		return
	case menuFullScreen:
		// F11 is Step into while the debugger is paused, as in other editors: the menu's
		// key comes here before the editor sees it.
		if e.DebugPaused() && runtime.GOOS != "darwin" {
			e.debug.step("stepIn")
			return
		}
		e.OnFullScreen()
		return
	case menuQuit:
		e.AskToClose()
		return
	}
	if s, ok := strings.CutPrefix(id, "stage-"); ok {
		e.ShowStage(stage(s))
		return
	}
	if edit, ok := menuEdits[id]; ok {
		if target := e.UI.CurrentEditTarget(); target.Supports(edit) {
			if _, err := e.UI.DispatchEditCommand(target, edit); err != nil {
				e.report(err)
			}
			return
		}
	}
	for _, menu := range AppMenus() {
		for _, command := range menu.Commands {
			if command.ID == id {
				e.key(command.Key, command.modifiers())
				return
			}
		}
	}
}

func (e *Editor) pressButton(id string) {
	if w := e.widgets[id]; w != nil && w.OnEvent != nil {
		w.OnEvent(fluidui.Event{Type: fluidui.Click, ID: id})
	}
}

package constructor

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// EditorCommand is one thing the editor can do, as the command palette lists it and as
// an agent runs it. The application menu's commands are among them under the menu's own
// IDs, so Undo is "undo" wherever it is chosen; the others are "build-app" and the
// toolbar's other commands, "insert:<type>" for each component, "window:<id>" and
// "view:<file>" for what the window picker offers, and "layer:<id>" for each control of
// the window on the canvas. A disabled command stays listed, to show that it exists,
// and says why it cannot run.
type EditorCommand struct {
	ID, Title, Group, Shortcut string
	Keywords                   []string
	Disabled                   bool
	// DisabledReason says why a disabled command cannot run now.
	DisabledReason string
	// Interactive says why a command is a person's to run: it opens something for them
	// to type in or choose from, or it acts on their window rather than the design. An
	// agent is refused it, with this reason.
	Interactive string
	// Hidden keeps a command out of the palette. It still runs by ID.
	Hidden bool
	Run    func()
}

// The palette's groups, in the order it shows them.
const (
	CommandGroupActions = "actions"
	CommandGroupInsert  = "insert"
	CommandGroupWindows = "windows"
	CommandGroupLayers  = "layers"
)

var commandGroups = []string{CommandGroupActions, CommandGroupInsert, CommandGroupWindows, CommandGroupLayers}

var commandSources []func(*Editor) []EditorCommand

// registerEditorCommands adds a source of commands. A feature adds its own with one
// line in its own file, and needs no change here:
//
//	func init() { registerEditorCommands((*Editor).inspectorCommands) }
//
// A source is asked each time the commands are listed, so it can read the selection
// and what is running.
func registerEditorCommands(source func(*Editor) []EditorCommand) {
	commandSources = append(commandSources, source)
}

func init() {
	registerEditorCommands((*Editor).menuCommands)
	registerEditorCommands((*Editor).runCommands)
	registerEditorCommands((*Editor).componentCommands)
	registerEditorCommands((*Editor).windowCommands)
	registerEditorCommands((*Editor).layerCommands)
}

// Commands is every command for the editor as it is now, grouped in the palette's order
// and with no ID twice. With the Start screen showing there is no document, so none.
func (e *Editor) Commands() []EditorCommand {
	if e.start != nil {
		return nil
	}
	seen := map[string]bool{}
	byGroup := map[string][]EditorCommand{}
	for _, source := range commandSources {
		for _, command := range source(e) {
			if command.ID == "" || seen[command.ID] {
				continue
			}
			seen[command.ID] = true
			if !slices.Contains(commandGroups, command.Group) {
				command.Group = CommandGroupActions
			}
			if command.Run == nil && !command.Disabled {
				command.Disabled, command.DisabledReason = true, "it has nothing to do in this editor"
			}
			byGroup[command.Group] = append(byGroup[command.Group], command)
		}
	}
	var commands []EditorCommand
	for _, group := range commandGroups {
		commands = append(commands, byGroup[group]...)
	}
	return commands
}

// RunCommand runs a command by ID, as choosing it in the palette does.
func (e *Editor) RunCommand(id string) error {
	commands := e.Commands()
	index := slices.IndexFunc(commands, func(c EditorCommand) bool { return c.ID == id })
	if index < 0 {
		return unknownCommandError(id, commands)
	}
	command := commands[index]
	if command.Disabled {
		return fmt.Errorf("%s is not available: %s", command.Title, command.DisabledReason)
	}
	command.Run()
	return nil
}

// unknownCommandError names IDs like the one asked for, so that a near miss is easy to
// put right.
func unknownCommandError(id string, commands []EditorCommand) error {
	needle := strings.ToLower(id)
	if _, after, ok := strings.Cut(needle, ":"); ok && after != "" {
		needle = after
	}
	var near []string
	for _, command := range commands {
		if needle != "" && strings.Contains(strings.ToLower(command.ID), needle) {
			near = append(near, command.ID)
			if len(near) == 5 {
				break
			}
		}
	}
	if len(near) > 0 {
		return fmt.Errorf("no command is called %q; like it: %s", id, strings.Join(near, ", "))
	}
	return fmt.Errorf("no command is called %q; %s lists them", id, toolListCommands)
}

// commandInteractive is why each menu command is a person's to run.
var commandInteractive = map[string]string{
	"project":        "it opens the Project dialog for a person to choose a file",
	"start":          "it leaves the project for the Start screen",
	"settings":       "it opens Settings for a person",
	"tour":           "it starts a tutorial, which a person follows",
	menuReleaseNotes: "it shows the release notes to a person",
	menuFind:         "it opens the find bar for a person to type in",
	menuQuit:         "it closes Constructor",
	menuFullScreen:   "it changes the person's window",
	commandPaletteID: "it opens the palette for a person; " + toolListCommands + " lists the same commands",
}

// menuKeywords are words a search finds a menu command by, beyond its label.
var menuKeywords = map[string][]string{
	"save":         {"write", "file"},
	"undo":         {"history", "back"},
	"redo":         {"history", "again"},
	"cut":          {"clipboard", "component"},
	"copy":         {"clipboard", "component"},
	"paste":        {"clipboard", "component"},
	"select-all":   {"siblings", "selection"},
	"preview":      {"run", "interact", "edit"},
	"reset":        {"workspace", "panels", "dock"},
	"theme-system": {"appearance", "dark", "light"},
	"theme-light":  {"appearance"},
	"theme-dark":   {"appearance"},
	"zoom-fit":     {"canvas"},
	"zoom-actual":  {"canvas", "100%"},
	"zoom-in":      {"canvas", "bigger"},
	"zoom-out":     {"canvas", "smaller"},
	// editor_problems_steps.go
	problemsToggleID:  {"diagnostics", "errors", "warnings", "accessibility", "panel"},
	problemNextID:     {"diagnostics", "errors", "warnings", "f8"},
	problemPreviousID: {"diagnostics", "errors", "warnings", "f8"},
}

// menuCommands are the application menu's commands, named and enabled as the menu shows
// them now, and run as choosing them there runs them.
func (e *Editor) menuCommands() []EditorCommand {
	states := e.MenuStates()
	var commands []EditorCommand
	for _, menu := range AppMenus() {
		for _, command := range menu.Commands {
			if command.ID == "" {
				continue
			}
			state, known := states[command.ID]
			if !known {
				continue
			}
			id := command.ID
			interactive := commandInteractive[id]
			if strings.HasPrefix(id, tutorialCommand) {
				interactive = commandInteractive["tour"]
			}
			c := EditorCommand{ID: id, Title: state.Label, Group: CommandGroupActions, Shortcut: command.shortcutText(), Keywords: append([]string{strings.ToLower(menu.Label)}, menuKeywords[id]...), Disabled: state.Disabled, Interactive: interactive, Hidden: id == commandPaletteID, Run: func() { e.RunMenuCommand(id) }}
			if c.Disabled {
				c.DisabledReason = e.menuDisabledReason(id)
			}
			commands = append(commands, c)
		}
	}
	return commands
}

// menuDisabledReason says why a menu command cannot run now.
func (e *Editor) menuDisabledReason(id string) string {
	switch id {
	case "undo":
		return historyNote(true, e.Document)
	case "redo":
		return historyNote(false, e.Document)
	case "cut", "copy":
		return "select a control other than the window itself first"
	case "paste":
		return "nothing has been copied or cut yet"
	case "theme-system", "theme-light", "theme-dark":
		return "it is the appearance already"
	case "zoom-fit", "zoom-actual", "zoom-in", "zoom-out", "preview":
		if e.Preview {
			return "Preview is on: run preview to go back to the design"
		}
		return "the design is not showing: run stage-design first"
	}
	if strings.HasPrefix(id, "stage-") {
		return "this project has only the design to show"
	}
	return "it does not apply now"
}

// historyNote says why an Undo or Redo would do nothing. The history starts when the
// project is opened, so what an earlier session saved is not in it.
func historyNote(undo bool, d *Document) string {
	if undo {
		if d != nil && d.CanRedo() {
			return "there is nothing to undo: every change since the project opened is undone already (redo brings them back), and what was saved before it opened is not in the history"
		}
		return "there is nothing to undo: nothing has changed since the project opened, and what was saved before that is not in the history"
	}
	if d != nil && d.CanUndo() {
		return "there is nothing to redo: a change after an undo clears what could be redone"
	}
	return "there is nothing to redo"
}

// runCommands are the toolbar's commands that start and stop the app, enabled as the
// toolbar has them.
func (e *Editor) runCommands() []EditorCommand {
	busy := e.console.job != nil
	building := busy && (e.console.kind != RunJob || e.console.stopping)
	oneAtATime := "one command runs at a time: wait for this one, or run stop-app"
	button := func(id, title string, missing bool, disabled bool, reason string, keywords ...string) EditorCommand {
		if missing {
			disabled, reason = true, "Constructor was opened without a way to "+strings.ToLower(strings.TrimSuffix(title, " app"))
		}
		return EditorCommand{ID: id, Title: title, Group: CommandGroupActions, Keywords: keywords, Disabled: disabled, DisabledReason: reason, Run: func() { e.pressButton("editor:" + id) }}
	}
	running := "the app is already running: run stop-app first"
	if building {
		running = oneAtATime
	}
	return []EditorCommand{
		button("build-app", "Build app", e.OnBuild == nil, building, oneAtATime, "compile", "wails3"),
		button("run-app", "Run app", e.OnRun == nil, busy, running, "launch", "start", "dev"),
		button("debug-app", "Debug app", e.OnDebug == nil, busy, running, "breakpoint", "delve"),
		button("stop-app", "Stop app", e.OnStop == nil, !busy || e.console.stopping, "nothing is running", "kill", "end"),
	}
}

// componentCommands insert each component the Library offers, where clicking it there
// would.
func (e *Editor) componentCommands() []EditorCommand {
	var commands []EditorCommand
	for _, spec := range viewdoc.Components() {
		if spec.RootOnly || viewdoc.IsViewFile(e.Path) && !spec.Runtime || e.editingComponent(spec.Type) {
			continue
		}
		typeName := spec.Type
		c := EditorCommand{ID: "insert:" + typeName, Title: "Insert " + spec.Label, Group: CommandGroupInsert, Keywords: []string{typeName, spec.Category}, Run: func() { e.insert(typeName) }}
		switch {
		case e.Preview:
			c.Disabled, c.DisabledReason = true, "Preview is on: run preview to go back to the design"
		case !e.onCanvas():
			c.Disabled, c.DisabledReason = true, "the design is not showing: run stage-design first"
		case e.insertTarget(typeName) == nil:
			c.Disabled, c.DisabledReason = true, "neither the selection nor anything around it can hold one: select a container first"
		}
		commands = append(commands, c)
	}
	return commands
}

// insertTarget is the container insert puts a component of a type in: the selection, or
// the nearest one around it that can hold it.
func (e *Editor) insertTarget(typeName string) *viewdoc.Node {
	target := e.Document.Node(e.Document.Selected)
	for target != nil && !canHold(target, typeName) {
		target = e.Document.Parent(target.ID)
	}
	return target
}

// windowCommands go to what the window picker offers: each window of the open file, then
// each view file beside it.
func (e *Editor) windowCommands() []EditorCommand {
	if e.stage == stageComponent {
		return nil
	}
	var commands []EditorCommand
	for _, w := range e.Document.Project.Windows {
		id, title := w.ID, cmpOr(e.windowLabel(w), w.Name, w.ID)
		c := EditorCommand{ID: "window:" + id, Title: "Go to " + title, Group: CommandGroupWindows, Keywords: []string{w.Name, id, "window", "switch"}, Run: func() { e.pick(id) }}
		if id == e.Document.WindowID {
			c.Title += " (showing)"
		}
		commands = append(commands, c)
	}
	for _, path := range e.otherViews() {
		choice, name := viewChoice+path, filepath.Base(path)
		commands = append(commands, EditorCommand{ID: viewChoice + name, Title: "Open " + name, Group: CommandGroupWindows, Keywords: []string{"view", "file", "switch"}, Run: func() { e.pick(choice) }})
	}
	return commands
}

// layerCommands select each control of the window on the canvas.
func (e *Editor) layerCommands() []EditorCommand {
	window := e.Document.CurrentWindow()
	if window == nil || window.Root == nil {
		return nil
	}
	var commands []EditorCommand
	window.Root.Walk(func(n *viewdoc.Node) bool {
		id := n.ID
		keywords := []string{n.Type, id}
		if spec, ok := viewdoc.Component(n.Type); ok {
			keywords = append(keywords, spec.Label)
		}
		c := EditorCommand{ID: "layer:" + id, Title: "Select " + cmpOr(n.Name, n.Type), Group: CommandGroupLayers, Keywords: keywords, Run: func() { e.selectNode(id) }}
		if e.Preview {
			c.Disabled, c.DisabledReason = true, "Preview is on: run preview to go back to the design"
		}
		commands = append(commands, c)
		return true
	})
	return commands
}

// commandMatches reports that every word appears in a command's title, ID or keywords.
func commandMatches(command EditorCommand, words []string) bool {
	text := strings.ToLower(command.Title + " " + command.ID + " " + strings.Join(command.Keywords, " "))
	for _, word := range words {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

package constructor

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
)

// An agent reaches the editor's commands as a person reaches them in the palette: the
// same list, enabled and named the same way, run the same way.
const (
	toolListCommands = "editor_list_commands"
	toolRunCommand   = "editor_run_command"
	toolPreviewLog   = "editor_preview_log"
	toolPreviewClock = "editor_preview_clock"
)

// CommandTools describes the command tools for the MCP server.
func CommandTools() []automation.ToolDefinition {
	return []automation.ToolDefinition{
		{Name: toolListCommands, ReadOnly: true, Description: "List what the editor can do now, as its command palette lists it: the menu's commands (save, undo, redo, cut, copy, paste, select-all, the stages, zoom, preview, appearance, reset), build-app, run-app, debug-app and stop-app, insert:<type> for each component the Library offers, window:<id> and view:<file> to go to a window or view, and layer:<id> to select each control of the window showing. Each has id, title, group, shortcut and enabled. A disabled one says why in disabledReason, and one that is a person's to run says why in interactive. filter keeps those whose title, id or keywords hold every word; group keeps one group. Run one with " + toolRunCommand + ".",
			Schema: json.RawMessage(`{"type":"object","properties":{"filter":{"type":"string","description":"Words that must all appear, in any case"},"group":{"type":"string","enum":["actions","insert","windows","layers"]}},"additionalProperties":false}`)},
		{Name: toolRunCommand, Description: "Run one of the editor's commands by its id from " + toolListCommands + ", as choosing it in the palette does, and say what it changed: the window, the selection, whether there is anything to undo or redo, unsaved changes, Preview, the stage and the status line, which carries what the command said, an error included. An id that does not exist, a disabled command and one that is a person's to run are refused, saying why.",
			Schema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string","minLength":1}},"required":["id"],"additionalProperties":false}`)},
		{Name: toolPreviewLog, ReadOnly: true, Description: "Say what Preview's data has done since Preview started, as a person sees it in the running view: whether Preview runs the view's data-sources (from the data files' samples, in memory, through their checks and rules; nothing is written to a file), each write done in it with the rules that ran, what they set, the notices they showed, their log lines, the records they created and any refusal, and the rows each data-source holds now, by the name its rows bind (tasks.rows). Turn Preview on with " + toolRunCommand + " preview; undo and redo step through Preview's changes while it runs. For a write tried without a window, use wails3 edit data simulate.",
			Schema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`)},
		{Name: toolPreviewClock, Description: "Stand Preview's clock at a time, to try the view on another day than today: what its writes' defaults and onUpdate stamps are made at, and what its rules, computed values and tables' where and highlights read as now, as a built app would on that day. now is a day (2027-01-15) or a day and a minute (2027-01-15 09:30); empty puts the clock back to the time of day. The records Preview holds stay as they are. It answers as " + toolPreviewLog + " does, with now. Preview must be running a view's data. wails3 edit data simulate --now does the same for a write tried without a window.",
			Schema: json.RawMessage(`{"type":"object","properties":{"now":{"type":"string","description":"2027-01-15, or 2027-01-15 09:30; empty for the time of day"}},"required":["now"],"additionalProperties":false}`)},
	}
}

// IsCommandTool reports whether a method is one of CommandTools.
func IsCommandTool(method string) bool {
	return method == toolListCommands || method == toolRunCommand || method == toolPreviewLog || method == toolPreviewClock
}

// CommandInfo is one command as an agent sees it.
type CommandInfo struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	Group          string `json:"group"`
	Shortcut       string `json:"shortcut,omitempty"`
	Enabled        bool   `json:"enabled"`
	DisabledReason string `json:"disabledReason,omitempty"`
	Interactive    string `json:"interactive,omitempty"`
}

// CommandList is what editor_list_commands answers.
type CommandList struct {
	Commands []CommandInfo `json:"commands"`
	Groups   []string      `json:"groups"`
}

// CommandResult is what editor_run_command answers: the editor after the command.
type CommandResult struct {
	Command  string   `json:"command"`
	Title    string   `json:"title"`
	Changed  bool     `json:"changed"`
	Window   string   `json:"window"`
	Selected []string `json:"selected"`
	CanUndo  bool     `json:"canUndo"`
	CanRedo  bool     `json:"canRedo"`
	Unsaved  bool     `json:"unsaved"`
	Preview  bool     `json:"preview"`
	Stage    string   `json:"stage"`
	Status   string   `json:"status,omitempty"`
}

// InvokeCommandTool runs a tool. It belongs on the UI goroutine.
func (e *Editor) InvokeCommandTool(method string, args json.RawMessage) (automation.Reply, error) {
	if e.start != nil {
		return automation.Reply{}, errors.New("the Start screen is showing, so there are no commands: open a project first")
	}
	switch method {
	case toolListCommands:
		var in struct {
			Filter string `json:"filter"`
			Group  string `json:"group"`
		}
		if err := decodeTool(args, &in); err != nil {
			return automation.Reply{}, err
		}
		list, err := e.listCommands(in.Filter, in.Group)
		return automation.Reply{Data: list}, err
	case toolRunCommand:
		var in struct {
			ID string `json:"id"`
		}
		if err := decodeTool(args, &in); err != nil {
			return automation.Reply{}, err
		}
		result, err := e.agentRunCommand(in.ID)
		if err != nil {
			return automation.Reply{}, err
		}
		return automation.Reply{Data: result}, nil
	case toolPreviewLog:
		if err := decodeTool(args, &struct{}{}); err != nil {
			return automation.Reply{}, err
		}
		return automation.Reply{Data: e.PreviewLog()}, nil
	case toolPreviewClock:
		var in struct {
			Now string `json:"now"`
		}
		if err := decodeTool(args, &in); err != nil {
			return automation.Reply{}, err
		}
		var at time.Time
		if strings.TrimSpace(in.Now) != "" {
			var ok bool
			if at, ok = dataobject.ParseTime(in.Now); !ok {
				return automation.Reply{}, fmt.Errorf("%q is not a time: give a day, 2027-01-15, or a day and a minute, 2027-01-15 09:30", in.Now)
			}
		}
		if err := e.SetPreviewClock(at); err != nil {
			return automation.Reply{}, err
		}
		return automation.Reply{Data: e.PreviewLog()}, nil
	}
	return automation.Reply{}, fmt.Errorf("unknown tool %q", method)
}

func (e *Editor) listCommands(filter, group string) (*CommandList, error) {
	if group != "" && !slices.Contains(commandGroups, group) {
		return nil, fmt.Errorf("there is no group %q: the groups are %s", group, strings.Join(commandGroups, ", "))
	}
	words := strings.Fields(strings.ToLower(filter))
	list := &CommandList{Commands: []CommandInfo{}, Groups: commandGroups}
	for _, c := range e.Commands() {
		if group != "" && c.Group != group || !commandMatches(c, words) {
			continue
		}
		info := CommandInfo{ID: c.ID, Title: c.Title, Group: c.Group, Shortcut: c.Shortcut, Enabled: !c.Disabled && c.Interactive == "", Interactive: c.Interactive}
		if c.Disabled {
			info.DisabledReason = c.DisabledReason
		}
		list.Commands = append(list.Commands, info)
	}
	return list, nil
}

// commandSnapshot is what a command can change that an agent cares about.
type commandSnapshot struct {
	revision         uint64
	window, selected string
	preview          bool
	stage            stage
}

func (e *Editor) commandSnapshot() commandSnapshot {
	return commandSnapshot{revision: e.Document.Revision, window: e.Document.WindowID, selected: strings.Join(e.Document.SelectedIDs(), "\x00"), preview: e.Preview, stage: e.stage}
}

func (e *Editor) agentRunCommand(id string) (*CommandResult, error) {
	commands := e.Commands()
	index := slices.IndexFunc(commands, func(c EditorCommand) bool { return c.ID == id })
	if index < 0 {
		return nil, unknownCommandError(id, commands)
	}
	c := commands[index]
	switch {
	case c.Interactive != "":
		return nil, fmt.Errorf("%s (%s) is a person's to run: %s", c.ID, c.Title, c.Interactive)
	case c.Disabled:
		return nil, fmt.Errorf("%s (%s) cannot run now: %s", c.ID, c.Title, c.DisabledReason)
	}
	before, status := e.commandSnapshot(), e.Status
	c.Run()
	e.refresh()
	result := &CommandResult{Command: c.ID, Title: c.Title, Changed: e.commandSnapshot() != before, Window: e.Document.WindowID, Selected: e.Document.SelectedIDs(), CanUndo: e.Document.CanUndo(), CanRedo: e.Document.CanRedo(), Unsaved: e.Document.Dirty(), Preview: e.Preview, Stage: string(e.stage)}
	if result.Selected == nil {
		result.Selected = []string{}
	}
	if e.Status != status {
		result.Status = e.Status
	}
	return result, nil
}

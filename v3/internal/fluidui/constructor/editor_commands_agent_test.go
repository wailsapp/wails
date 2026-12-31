package constructor

import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"
)

func TestCommandToolsDescribeThemselves(t *testing.T) {
	tools := CommandTools()
	if len(tools) != 4 || tools[0].Name != toolListCommands || !tools[0].ReadOnly || tools[1].Name != toolRunCommand || tools[1].ReadOnly ||
		tools[2].Name != toolPreviewLog || !tools[2].ReadOnly || tools[3].Name != toolPreviewClock || tools[3].ReadOnly {
		t.Fatalf("tools: %+v", tools)
	}
	for _, tool := range tools {
		var schema struct {
			Type                 string         `json:"type"`
			Properties           map[string]any `json:"properties"`
			Required             []string       `json:"required"`
			AdditionalProperties bool           `json:"additionalProperties"`
		}
		if err := json.Unmarshal(tool.Schema, &schema); err != nil || schema.Type != "object" || schema.AdditionalProperties {
			t.Errorf("%s schema: %v %+v", tool.Name, err, schema)
		}
		if !IsCommandTool(tool.Name) || IsComponentTool(tool.Name) || IsTourTool(tool.Name) {
			t.Errorf("%s is not told apart", tool.Name)
		}
	}
	if IsCommandTool("component_get") {
		t.Fatal("a component tool is not a command tool")
	}
}

func invokeCommand(t *testing.T, e *Editor, method, args string) (any, error) {
	t.Helper()
	reply, err := e.InvokeCommandTool(method, json.RawMessage(args))
	return reply.Data, err
}

func TestListCommandsFiltersByWordsAndGroup(t *testing.T) {
	e := editorFixture(t)
	data, err := invokeCommand(t, e, toolListCommands, `{"filter":"insert BUTTON"}`)
	if err != nil {
		t.Fatal(err)
	}
	list := data.(*CommandList)
	if len(list.Commands) == 0 || list.Commands[0].ID != "insert:button" || !list.Commands[0].Enabled {
		t.Fatalf("filter: %+v", list.Commands)
	}
	data, err = invokeCommand(t, e, toolListCommands, `{"group":"layers"}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range data.(*CommandList).Commands {
		if c.Group != CommandGroupLayers {
			t.Fatalf("group layers listed %+v", c)
		}
	}
	data, _ = invokeCommand(t, e, toolListCommands, `{}`)
	for _, c := range data.(*CommandList).Commands {
		switch c.ID {
		case "undo":
			if c.Enabled || !strings.Contains(c.DisabledReason, "nothing to undo") {
				t.Errorf("undo: %+v", c)
			}
		case menuQuit, "project":
			if c.Enabled || c.Interactive == "" {
				t.Errorf("%s is a person's: %+v", c.ID, c)
			}
		}
	}
}

func TestListCommandsRefusesWhatItCannotRead(t *testing.T) {
	e := editorFixture(t)
	if _, err := invokeCommand(t, e, toolListCommands, `{"group":"menus"}`); err == nil || !strings.Contains(err.Error(), "actions, insert, windows, layers") {
		t.Fatalf("unknown group: %v", err)
	}
	if _, err := invokeCommand(t, e, toolListCommands, `{"filters":"x"}`); err == nil {
		t.Fatal("an argument the tool does not take was accepted")
	}
	e.start = &startState{}
	if _, err := invokeCommand(t, e, toolListCommands, `{}`); err == nil || !strings.Contains(err.Error(), "Start screen") {
		t.Fatalf("on the Start screen: %v", err)
	}
}

func TestRunCommandSaysWhatChanged(t *testing.T) {
	e := editorFixture(t)
	data, err := invokeCommand(t, e, toolRunCommand, `{"id":"layer:save"}`)
	if err != nil {
		t.Fatal(err)
	}
	result := data.(*CommandResult)
	if !result.Changed || len(result.Selected) != 1 || result.Selected[0] != "save" || result.Window != "main" || result.CanUndo || result.Stage != string(stageDesign) {
		t.Fatalf("layer:save: %+v", result)
	}
	data, err = invokeCommand(t, e, toolRunCommand, `{"id":"insert:button"}`)
	if err != nil {
		t.Fatal(err)
	}
	if result := data.(*CommandResult); !result.Changed || !result.CanUndo || !result.Unsaved {
		t.Fatalf("insert:button: %+v", result)
	}
	data, err = invokeCommand(t, e, toolRunCommand, `{"id":"undo"}`)
	if err != nil {
		t.Fatal(err)
	}
	if result := data.(*CommandResult); !result.Changed || result.CanUndo || !result.CanRedo || !strings.HasPrefix(result.Status, "Undid") {
		t.Fatalf("undo: %+v", result)
	}
}

func TestRunCommandRefusesWithTheReason(t *testing.T) {
	e := editorFixture(t)
	refusals := map[string]string{
		`{"id":"undo"}`:       "nothing to undo",
		`{"id":"quit"}`:       "a person's to run",
		`{"id":"settings"}`:   "a person's to run",
		`{"id":"project"}`:    "Project dialog",
		`{"id":"layer:head"}`: "layer:heading",
		`{"id":""}`:           toolListCommands,
		`{"id":"x","more":1}`: "unknown field",
		`{"id":"stop-app"}`:   "without a way to stop",
		`{"id":"run-app"}`:    "without a way to run",
	}
	if runtime.GOOS == "darwin" { // macOS has Quit in the application's own menu
		refusals[`{"id":"quit"}`] = `no command is called "quit"`
	}
	for args, want := range refusals {
		_, err := invokeCommand(t, e, toolRunCommand, args)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", args, err)
		}
	}
	if _, err := e.InvokeCommandTool("editor_nothing", nil); err == nil {
		t.Fatal("an unknown tool ran")
	}
}

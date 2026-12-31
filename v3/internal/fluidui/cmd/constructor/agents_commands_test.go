package main

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// invokeOnUI calls a tool as a client does, while the window's loop runs what is queued.
func invokeOnUI(t *testing.T, a *agentAutomation, method, args string) (automation.Reply, error) {
	t.Helper()
	type answer struct {
		reply automation.Reply
		err   error
	}
	done := make(chan answer, 1)
	go func() {
		reply, err := a.Invoke(context.Background(), method, json.RawMessage(args))
		done <- answer{reply, err}
	}()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case got := <-done:
			return got.reply, got.err
		case <-deadline:
			t.Fatalf("%s did not answer", method)
		default:
			a.Update(a.editor.UI)
			time.Sleep(time.Millisecond)
		}
	}
}

// An agent beside a person runs the editor's commands, on the UI goroutine, and a
// command that is the person's own is refused.
func TestAnAgentRunsTheEditorsCommands(t *testing.T) {
	doc, err := constructor.NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	editor, err := constructor.NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	session, err := automation.NewSession(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	a := newAgentAutomation(session, editor, true)
	var names []string
	for _, tool := range a.AutomationTools() {
		names = append(names, tool.Name)
	}
	if !slices.Contains(names, "editor_list_commands") || !slices.Contains(names, "editor_run_command") {
		t.Fatalf("the command tools are not offered: %v", names)
	}
	reply, err := invokeOnUI(t, a, "editor_list_commands", `{"filter":"select save"}`)
	if err != nil {
		t.Fatal(err)
	}
	list, ok := reply.Data.(*constructor.CommandList)
	if !ok || len(list.Commands) != 1 || list.Commands[0].ID != "layer:save" {
		t.Fatalf("list: %+v", reply.Data)
	}
	reply, err = invokeOnUI(t, a, "editor_run_command", `{"id":"layer:save"}`)
	if err != nil {
		t.Fatal(err)
	}
	if result := reply.Data.(*constructor.CommandResult); !result.Changed || editor.Document.Selected != "save" {
		t.Fatalf("run: %+v", result)
	}
	if _, err := invokeOnUI(t, a, "editor_run_command", `{"id":"quit"}`); err == nil || !strings.Contains(err.Error(), "person's") {
		t.Fatalf("an agent ran Quit: %v", err)
	}
}

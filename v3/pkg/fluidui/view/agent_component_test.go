package view

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// agentCall is one tool call waiting for the test's goroutine, which is the editor's.
type agentCall struct {
	method string
	args   json.RawMessage
	done   chan agentDone
}

type agentDone struct {
	reply automation.Reply
	err   error
}

// agentBridge stands where the host does: it hands calls to the UI goroutine.
type agentBridge struct {
	calls   chan agentCall
	clients chan string
}

func (b *agentBridge) AutomationTools() []automation.ToolDefinition {
	return constructor.ComponentTools()
}
func (b *agentBridge) OnlyOwnTools() bool { return true }
func (b *agentBridge) ClientConnected(name string) {
	b.clients <- name
}
func (b *agentBridge) ClientDisconnected(string) {}
func (b *agentBridge) ReadResource(context.Context, string) (automation.Resource, error) {
	return automation.Resource{}, os.ErrNotExist
}
func (b *agentBridge) Invoke(ctx context.Context, method string, args json.RawMessage) (automation.Reply, error) {
	call := agentCall{method, args, make(chan agentDone, 1)}
	select {
	case b.calls <- call:
	case <-ctx.Done():
		return automation.Reply{}, ctx.Err()
	}
	select {
	case done := <-call.done:
		return done.reply, done.err
	case <-ctx.Done():
		return automation.Reply{}, ctx.Err()
	}
}

// TestAnAgentBuildsAComponentARunningViewThenUses drives the whole thing with no window:
// an MCP client over real HTTP, the tools on an editor, and a view that is already running
// and is never compiled again, as under wails3 dev.
func TestAnAgentBuildsAComponentARunningViewThenUses(t *testing.T) {
	dir, bindings, _ := liveProject(t)
	running, err := LoadView(fstest.MapFS{}, "main.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, running)

	path := filepath.Join(dir, "main.view.json")
	doc, err := constructor.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	editor, err := constructor.NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	editor.SetPath(path)
	viewdoc.UseProjectComponents(viewdoc.ProjectComponents{})
	t.Cleanup(func() { viewdoc.UseProjectComponents(nil) })

	bridge := &agentBridge{calls: make(chan agentCall), clients: make(chan string, 1)}
	server := httptest.NewServer(automation.HTTPHandler(bridge))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-agent", Version: "1"}, nil)
	connected := make(chan *mcp.ClientSession, 1)
	go func() {
		session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp"}, nil)
		if err != nil {
			t.Error(err)
		}
		connected <- session
	}()
	session := <-connected
	if session == nil {
		t.Fatal("no session")
	}
	defer session.Close()
	if got := <-bridge.clients; got != "test-agent" {
		t.Fatalf("client %q", got)
	}

	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
	}
	for _, kept := range []string{"input", "close_window", "add_components"} {
		if slices.Contains(names, kept) {
			t.Fatalf("an agent was given %s: %v", kept, names)
		}
	}

	call := func(name string, args map[string]any) map[string]any {
		t.Helper()
		answer := make(chan *mcp.CallToolResult, 1)
		go func() {
			result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
			if err != nil {
				t.Error(err)
			}
			answer <- result
		}()
		for {
			select {
			case work := <-bridge.calls:
				reply, err := editor.InvokeComponentTool(work.method, work.args)
				reply.Crop = nil // the host takes the picture
				work.done <- agentDone{reply, err}
				editor.Tick()
			case result := <-answer:
				if result == nil {
					t.Fatalf("%s failed", name)
				}
				if result.IsError {
					t.Fatalf("%s: %v", name, result.Content[0].(*mcp.TextContent).Text)
				}
				state := map[string]any{}
				if text, ok := result.Content[0].(*mcp.TextContent); ok {
					if err := json.Unmarshal([]byte(text.Text), &state); err != nil {
						t.Fatal(err)
					}
				}
				return state
			}
		}
	}

	catalog := call("component_catalog", map[string]any{})
	if entries, _ := catalog["components"].([]any); len(entries) == 0 {
		t.Fatalf("catalogue %v", catalog)
	}
	state := call("component_create", map[string]any{"name": "stat-tile", "label": "Stat tile", "description": "One number", "category": "display"})
	if state["saved"] != false || state["name"] != "stat-tile" {
		t.Fatalf("state %v", state)
	}
	call("component_set_tree", map[string]any{"root": map[string]any{"id": "box", "type": "card", "children": []any{
		map[string]any{"id": "caption", "type": "text", "props": map[string]any{"text": "Total"}},
		map[string]any{"id": "open", "type": "button", "props": map[string]any{"label": "Open"}},
	}}})
	call("component_set_node", map[string]any{"id": "caption", "props": map[string]any{"muted": true}, "style": map[string]any{"font-size": "13px"}})
	call("component_expose", map[string]any{"node": "caption", "property": "text", "name": "caption"})
	state = call("component_expose", map[string]any{"node": "open", "event": "click", "name": "press"})
	if state["ok"] != true {
		t.Fatalf("problems %v", state["problems"])
	}

	// The person undoes what the agent did last, and takes it back again.
	if !editor.Document.Undo() {
		t.Fatal("nothing to undo")
	}
	state = call("component_get", nil)
	if events, _ := state["events"].([]any); len(events) != 0 {
		t.Fatalf("undo left %v", events)
	}
	editor.Document.Redo()
	editor.Tick()

	call("component_preview", nil)
	if state = call("component_save", nil); state["saved"] != true {
		t.Fatalf("state %v", state)
	}

	file, err := os.ReadFile(filepath.Join(dir, "components", "stat-tile.component.json"))
	if err != nil {
		t.Fatal(err)
	}
	component, err := viewdoc.ParseProjectComponent("stat-tile", file)
	if err != nil {
		t.Fatalf("%v\n%s", err, file)
	}
	if component.Category != "display" || !strings.Contains(string(file), "{caption}") {
		t.Fatalf("%s", file)
	}
	if _, known := viewdoc.Component("stat-tile"); !known {
		t.Fatal("not in the Library")
	}

	// The view that has been running all this time starts using it, with no build.
	write(t, path, strings.Replace(strings.ReplaceAll(liveView, "TITLE", "x"),
		`{"id": "name",`, `{"id": "t", "type": "stat-tile", "props": {"caption": "Users"}}, {"id": "name",`, 1))
	waitFor(t, native, func() bool { _, ok := native.UI.Lookup(viewdoc.WidgetID("t/caption")); return ok })
	if got := controlText(t, running, native, "t/caption"); got != "Users" {
		t.Fatalf("caption %q", got)
	}
}

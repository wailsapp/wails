package automation

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type standaloneHandler struct{ extendedProtocolHandler }

func (standaloneHandler) OnlyOwnTools() bool         { return true }
func (standaloneHandler) ServerName() string         { return "tape" }
func (standaloneHandler) ServerInstructions() string { return "Only tapes." }
func (standaloneHandler) UnavailableTools() map[string]string {
	return map[string]string{"terminal_paint": "terminal_paint needs a screen"}
}

func TestOwnToolsHandlerNamesItselfAndExplainsUnavailableTools(t *testing.T) {
	calls := 0
	h := standaloneHandler{extendedProtocolHandler{protocolHandler{invoke: func(_ context.Context, name string, _ json.RawMessage) (Reply, error) {
		calls++
		return Reply{Data: map[string]any{"tool": name}}, nil
	}}}}
	ctx, client := protocolClient(t, h)
	if info := client.InitializeResult(); info.ServerInfo.Name != "tape" || info.Instructions != "Only tapes." {
		t.Fatalf("server info %+v, instructions %q", info.ServerInfo, info.Instructions)
	}
	tools, err := client.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools.Tools) != 1 || tools.Tools[0].Name != "terminal_tape" {
		t.Fatalf("tools %+v", tools.Tools)
	}
	if _, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "terminal_tape", Arguments: map[string]any{}}); err != nil || calls != 1 {
		t.Fatalf("call: %v, %d calls", err, calls)
	}
	result, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "terminal_paint", Arguments: map[string]any{}})
	if err != nil || !result.IsError || len(result.Content) != 1 || result.Content[0].(*mcp.TextContent).Text != "terminal_paint needs a screen" || calls != 1 {
		t.Fatalf("unavailable tool: %v %+v, %d calls", err, result, calls)
	}
	if _, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "terminal_other", Arguments: map[string]any{}}); err == nil || !strings.Contains(err.Error(), "unknown tool") {
		t.Fatalf("unknown tool: %v", err)
	}
}

func TestHandlerWithoutExtensionsKeepsStandardTools(t *testing.T) {
	ctx, client := protocolClient(t, extendedProtocolHandler{})
	if name := client.InitializeResult().ServerInfo.Name; name != "fluidui" {
		t.Fatalf("server name %q", name)
	}
	tools, err := client.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, tool := range tools.Tools {
		names[tool.Name] = true
	}
	if !names["inspect"] || !names["screenshot"] || !names["terminal_tape"] {
		t.Fatalf("tools %v", names)
	}
	templates, err := client.ListResourceTemplates(ctx, nil)
	if err != nil || len(templates.ResourceTemplates) == 0 {
		t.Fatalf("capture resources missing: %v", err)
	}
}

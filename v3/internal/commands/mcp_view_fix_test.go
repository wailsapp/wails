package commands

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

func fixProject(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(root, "views"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "views", "a.view.json"), []byte("{}"), 0o644))
	return root
}

func TestMCPApplyFixRunsEditFixAndReturnsItsResult(t *testing.T) {
	root := fixProject(t)
	var ran []string
	server := &mcpServer{root: root, token: "secret", run: func(_ context.Context, dir string, args ...string) (string, error) {
		require.Equal(t, root, dir)
		ran = args
		return `{"problem":"p1","fix":"set-alt","title":"Set its alternative text","applied":1,"file":"a.view.json","problems":[]}`, nil
	}}
	input := mcpViewFixInput{mcpAuthInput: mcpAuthInput{Token: "secret"}, File: "views/a.view.json", Fix: "set-alt", Node: "photo", Value: "A dog asleep"}
	_, result, err := server.viewApplyFix(t.Context(), nil, input)
	require.NoError(t, err)
	require.Equal(t, []string{"edit", "fix", "--view", "a.view.json", "--fix", "set-alt", "--node", "photo", "--value", "A dog asleep"}, ran)
	require.Equal(t, float64(1), result["applied"])
	require.Equal(t, []any{}, result["problems"])

	input = mcpViewFixInput{mcpAuthInput: mcpAuthInput{Token: "secret"}, File: "views/a.view.json", Fix: "set-heading-level", Problem: "accessibility.headings:main:a:1", All: true}
	_, _, err = server.viewApplyFix(t.Context(), nil, input)
	require.NoError(t, err)
	require.Equal(t, []string{"edit", "fix", "--view", "a.view.json", "--fix", "set-heading-level", "--problem", "accessibility.headings:main:a:1", "--all"}, ran)
}

func TestMCPApplyFixRefusesWhatItCannotDo(t *testing.T) {
	root := fixProject(t)
	ran := false
	server := &mcpServer{root: root, token: "secret", run: func(context.Context, string, ...string) (string, error) {
		ran = true
		return "fix \"set-alt\" needs a value: What the image shows", errors.New("exit status 1")
	}}
	auth := mcpAuthInput{Token: "secret"}
	for name, input := range map[string]mcpViewFixInput{
		"no token":    {File: "views/a.view.json", Fix: "set-alt", Node: "photo", Value: "x"},
		"no fix":      {mcpAuthInput: auth, File: "views/a.view.json", Node: "photo"},
		"a component": {mcpAuthInput: auth, File: "views/components/tile.component.json", Fix: "set-alt"},
		"outside":     {mcpAuthInput: auth, File: "../a.view.json", Fix: "set-alt"},
	} {
		_, _, err := server.viewApplyFix(t.Context(), nil, input)
		require.Error(t, err, name)
	}
	require.False(t, ran, "nothing runs for a refused request")
	_, _, err := server.viewApplyFix(t.Context(), nil, mcpViewFixInput{mcpAuthInput: auth, File: "views/a.view.json", Fix: "set-alt", Node: "photo"})
	require.ErrorContains(t, err, "needs a value", "the fix's own refusal reaches the agent")

	server.run = func(context.Context, string, ...string) (string, error) { return "", context.DeadlineExceeded }
	_, _, err = server.viewApplyFix(t.Context(), nil, mcpViewFixInput{mcpAuthInput: auth, File: "views/a.view.json", Fix: "set-label", Node: "name"})
	require.ErrorIs(t, err, context.DeadlineExceeded, "a run that says nothing still says why")
	server.run = func(context.Context, string, ...string) (string, error) { return "not json", nil }
	_, _, err = server.viewApplyFix(t.Context(), nil, mcpViewFixInput{mcpAuthInput: auth, File: "views/a.view.json", Fix: "set-label", Node: "name"})
	require.ErrorContains(t, err, "not json")
	_, _, err = server.viewApplyFix(t.Context(), nil, mcpViewFixInput{mcpAuthInput: auth, Path: "elsewhere", File: "views/a.view.json", Fix: "set-label"})
	require.Error(t, err, "a project folder that is not there")
}

// The tool's schema asks for what a fix needs, and its call needs the session token.
func TestMCPApplyFixSchema(t *testing.T) {
	root := fixProject(t)
	serverSide, clientSide := mcp.NewInMemoryTransports()
	server := (&mcpServer{root: root, token: "secret", run: func(context.Context, string, ...string) (string, error) {
		return `{"applied":1,"problems":[]}`, nil
	}}).protocolServer()
	serving, err := server.Connect(t.Context(), serverSide, nil)
	require.NoError(t, err)
	defer serving.Close()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), clientSide, nil)
	require.NoError(t, err)
	defer client.Close()
	tools, err := client.ListTools(t.Context(), nil)
	require.NoError(t, err)
	var tool *mcp.Tool
	for _, candidate := range tools.Tools {
		if candidate.Name == "wails_view_apply_fix" {
			tool = candidate
		}
	}
	require.NotNil(t, tool, "wails3 mcp has no wails_view_apply_fix")
	require.False(t, tool.Annotations.ReadOnlyHint)
	schema, err := json.Marshal(tool.InputSchema)
	require.NoError(t, err)
	var shape struct {
		Required   []string                   `json:"required"`
		Properties map[string]json.RawMessage `json:"properties"`
	}
	require.NoError(t, json.Unmarshal(schema, &shape))
	require.ElementsMatch(t, []string{"token", "file", "fix"}, shape.Required)
	for _, key := range []string{"path", "problem", "node", "window", "value", "all"} {
		require.Contains(t, shape.Properties, key)
	}

	call := func(token string) *mcp.CallToolResult {
		result, err := client.CallTool(t.Context(), &mcp.CallToolParams{Name: "wails_view_apply_fix", Arguments: map[string]any{"token": token, "file": "views/a.view.json", "fix": "set-label", "node": "name", "value": "Name"}})
		require.NoError(t, err)
		return result
	}
	require.True(t, call("wrong").IsError, "a wrong token is refused")
	result := call("secret")
	require.False(t, result.IsError)
	require.Equal(t, float64(1), result.StructuredContent.(map[string]any)["applied"])
}

func TestEditFixPassesOnlyWhatWasChosen(t *testing.T) {
	require.Equal(t, []string{"-fix", "set-label", "-view", "a.view.json", "-dir", viewsDirectory, "-window", "main"},
		editFixArgs(&EditFixOptions{Fix: "set-label", Window: "main"}, "a.view.json"))
	require.Equal(t, []string{"-fix", "set-text-colour", "-view", "a.view.json", "-dir", viewsDirectory, "-problem", "p", "-all"},
		editFixArgs(&EditFixOptions{Fix: "set-text-colour", Problem: "p", All: true}, "a.view.json"))
	require.ErrorContains(t, EditFix(&EditFixOptions{}), "--fix")
}

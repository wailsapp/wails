//go:build linux

package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/features"
)

// The MCP server re-executes its own binary for jobs. Intercept that here so
// the test binary behaves like a tiny fake CLI instead of running the tests.
func init() {
	if os.Getenv("CHAR_MCP_CHILD") != "1" || os.Getenv("WAILS_MCP_CHILD") != "1" {
		return
	}
	args := os.Args[1:]
	joined := strings.Join(args, " ")
	if strings.Contains(joined, "char-fail") || (len(args) > 0 && args[0] == os.Getenv("CHAR_MCP_FAIL")) {
		fmt.Println("boom " + joined)
		os.Exit(3)
	}
	if strings.Contains(joined, "char-sleep") {
		time.Sleep(30 * time.Second)
	}
	switch joined {
	case "doctor --json":
		fmt.Print(`{"ok":true}`)
	case "task --list --json":
		fmt.Print("not json")
	default:
		fmt.Printf("ran %s NO_COLOR=%s", joined, os.Getenv("NO_COLOR"))
	}
	os.Exit(0)
}

func charMCPSession(t *testing.T, root string) (*mcpServer, *mcp.ClientSession) {
	t.Helper()
	t.Setenv("CHAR_MCP_CHILD", "1")
	t.Setenv(features.FluidUIEnv, "0")
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	server := &mcpServer{root: root, token: "secret", jobs: newMCPJobs(), ctx: ctx}
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.protocolServer().Connect(ctx, serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = serverSession.Close() })
	client, err := mcp.NewClient(&mcp.Implementation{Name: "char", Version: "1"}, nil).Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	return server, client
}

// charMCPCall returns the structured result, or "error: ..." for tool errors.
func charMCPCall(t *testing.T, session *mcp.ClientSession, tool string, args map[string]any) string {
	t.Helper()
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
	require.NoError(t, err)
	if result.IsError {
		return "error: " + result.Content[0].(*mcp.TextContent).Text
	}
	data, err := json.Marshal(result.StructuredContent)
	require.NoError(t, err)
	return string(data)
}

func TestCharMCPToolCatalogue(t *testing.T) {
	root := t.TempDir()
	_, session := charMCPSession(t, root)
	tools, err := session.ListTools(context.Background(), nil)
	require.NoError(t, err)
	data, err := json.MarshalIndent(tools.Tools, "", "  ")
	require.NoError(t, err)
	charSnapshot(t, "mcp_tools.json", string(data)+"\n")
	charSnapshot(t, "mcp_instructions.txt", session.InitializeResult().Instructions+"\n", root, "<root>")
}

func TestCharMCPSynchronousTools(t *testing.T) {
	base := t.TempDir()
	root, err := filepath.EvalSymlinks(base)
	require.NoError(t, err)
	for _, name := range []string{"app/go.mod", "app/Taskfile.yml", "app/build/config.yml", "app/frontend/package.json", "app/node_modules/x/y", "app/bin/z"} {
		charWrite(t, filepath.Join(root, filepath.FromSlash(name)), "x")
	}
	_, session := charMCPSession(t, root)

	var transcript strings.Builder
	call := func(label, tool string, args map[string]any) {
		fmt.Fprintf(&transcript, "## %s\n%s\n", label, charMCPCall(t, session, tool, args))
	}
	call("inspect project", "wails_project_inspect", map[string]any{"path": "app"})
	call("inspect missing", "wails_project_inspect", map[string]any{"path": "nope"})
	call("inspect file", "wails_project_inspect", map[string]any{"path": "app/go.mod"})
	call("inspect outside", "wails_project_inspect", map[string]any{"path": "../x"})
	call("doctor", "wails_project_doctor", map[string]any{})
	call("tasks", "wails_project_task_list", map[string]any{"path": "app"})
	call("tasks outside", "wails_project_task_list", map[string]any{"path": "/"})
	call("init bad token", "wails_project_init", map[string]any{"token": "no", "name": "x"})
	call("init no name", "wails_project_init", map[string]any{"token": "secret", "name": " "})
	call("init remote", "wails_project_init", map[string]any{"token": "secret", "name": "x", "git": "https://example.invalid/r"})
	call("init remote template", "wails_project_init", map[string]any{"token": "secret", "name": "x", "template": "https://example.invalid/t"})
	call("init outside", "wails_project_init", map[string]any{"token": "secret", "name": "x", "directory": ".."})
	call("init ok", "wails_project_init", map[string]any{"token": "secret", "name": "x", "directory": "new", "template": "vanilla", "module": "example/x", "git": "g", "allowExternal": true})
	call("init failure", "wails_project_init", map[string]any{"token": "secret", "name": "char-fail"})
	call("build bad token", "wails_project_build", map[string]any{"token": "no"})
	call("build outside", "wails_project_build", map[string]any{"token": "secret", "path": ".."})
	call("build bad arg", "wails_project_build", map[string]any{"token": "secret", "args": []string{"-config"}})
	call("task empty", "wails_project_task_run", map[string]any{"token": "secret", "task": " "})
	call("status unknown", "wails_job_status", map[string]any{"jobId": "nope"})
	call("stop bad token", "wails_job_stop", map[string]any{"token": "no", "jobId": "nope"})
	call("stop unknown", "wails_job_stop", map[string]any{"token": "secret", "jobId": "nope"})
	t.Setenv("CHAR_MCP_FAIL", "doctor")
	call("doctor failure", "wails_project_doctor", map[string]any{})
	t.Setenv("CHAR_MCP_FAIL", "task")
	call("tasks failure", "wails_project_task_list", map[string]any{})
	charSnapshot(t, "mcp_sync.txt", transcript.String(), root, "<root>")
}

func TestCharMCPJobs(t *testing.T) {
	root := t.TempDir()
	server, session := charMCPSession(t, root)

	start := func(tool string, args map[string]any) string {
		args["token"] = "secret"
		var out mcpJobOutput
		require.NoError(t, json.Unmarshal([]byte(charMCPCall(t, session, tool, args)), &out))
		require.Equal(t, root, out.Path)
		return out.JobID
	}
	wait := func(id string) mcpJobOutput {
		var out mcpJobOutput
		require.Eventually(t, func() bool {
			out = mcpJobOutput{}
			require.NoError(t, json.Unmarshal([]byte(charMCPCall(t, session, "wails_job_status", map[string]any{"jobId": id})), &out))
			job, _ := server.jobs.get(id)
			_, finished := job.finishedAtValue()
			return finished && out.State != "running" && out.State != "stopping"
		}, 20*time.Second, 20*time.Millisecond)
		return out
	}
	for _, c := range []struct {
		tool   string
		args   map[string]any
		state  string
		output string
	}{
		{"wails_project_build", map[string]any{"args": []string{"-clean"}}, "completed", "ran build -clean NO_COLOR=1"},
		{"wails_project_dev_start", map[string]any{}, "completed", "ran dev NO_COLOR=1"},
		{"wails_project_generate_bindings", map[string]any{}, "completed", "ran generate bindings NO_COLOR=1"},
		{"wails_project_task_run", map[string]any{"task": "lint"}, "completed", "ran task lint NO_COLOR=1"},
		{"wails_project_build", map[string]any{"args": []string{"char-fail"}}, "failed", "boom build char-fail\n"},
	} {
		got := wait(start(c.tool, c.args))
		assert.Equal(t, c.state, got.State, c.tool)
		assert.Equal(t, c.output, got.Output, c.tool)
	}
	id := start("wails_project_build", map[string]any{"args": []string{"char-sleep"}})
	stopping := charMCPCall(t, session, "wails_job_stop", map[string]any{"token": "secret", "jobId": id})
	assert.Contains(t, stopping, `"state":"stop`)
	assert.Equal(t, "stopped", wait(id).State)

	for range maxMCPJobs {
		job, err := newMCPJob(root, func() {})
		require.NoError(t, err)
		require.True(t, server.jobs.add(job))
	}
	assert.Equal(t, "error: too many active or retained MCP jobs",
		charMCPCall(t, session, "wails_project_build", map[string]any{"token": "secret"}))
}

func TestCharMCPBuffersAreCapped(t *testing.T) {
	var buffer cappedBuffer
	job := &mcpJob{}
	chunk := []byte(strings.Repeat("a", maxMCPOutput-1))
	for _, w := range []io.Writer{&buffer, job} {
		for _, part := range [][]byte{chunk, []byte("bcd"), []byte("e")} {
			n, err := w.Write(part)
			require.NoError(t, err)
			require.Equal(t, len(part), n)
		}
	}
	assert.Len(t, buffer.String(), maxMCPOutput)
	assert.Len(t, job.output, maxMCPOutput)
	assert.Equal(t, "ab", buffer.String()[maxMCPOutput-2:])
}

func TestCharMCPEntryPoint(t *testing.T) {
	previousFooter := DisableFooter
	t.Cleanup(func() { DisableFooter = previousFooter })
	assert.EqualError(t, MCP(&MCPOptions{HTTP: true, Stdio: true}), "choose at most one of --http and --stdio")
	assert.ErrorContains(t, MCP(&MCPOptions{Root: filepath.Join(t.TempDir(), "absent")}), "resolve MCP root")
	file := charWrite(t, filepath.Join(t.TempDir(), "f"), "")
	assert.ErrorContains(t, MCP(&MCPOptions{Root: file}), "not a directory")
	assert.ErrorContains(t, MCP(&MCPOptions{HTTP: true, Port: 70000, Root: t.TempDir()}), "invalid HTTP port 70000")

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	assert.ErrorContains(t, MCP(&MCPOptions{HTTP: true, Port: port, Root: t.TempDir(), Token: "x"}), "listen for MCP HTTP")

	// stdio mode returns cleanly when the client closes its input.
	t.Chdir(t.TempDir())
	t.Setenv(mcpTokenEnv, "")
	previousStdin, previousStdout, previousStderr := os.Stdin, os.Stdout, os.Stderr
	defer func() { os.Stdin, os.Stdout, os.Stderr = previousStdin, previousStdout, previousStderr }()
	input, inputWriter, err := os.Pipe()
	require.NoError(t, err)
	require.NoError(t, inputWriter.Close())
	logFile, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
	require.NoError(t, err)
	_, sink, err := os.Pipe()
	require.NoError(t, err)
	os.Stdin, os.Stdout, os.Stderr = input, sink, logFile
	require.NoError(t, MCP(nil))
	os.Stdin, os.Stdout, os.Stderr = previousStdin, previousStdout, previousStderr
	assert.Regexp(t, `^wails3 MCP server ready over stdio; root=\S+ token=[A-Za-z0-9_-]{43}\n$`, charRead(t, logFile.Name()))
}

func TestCharMCPHTTPRequiresLoopbackAndBearer(t *testing.T) {
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := probe.Addr().(*net.TCPAddr).Port
	require.NoError(t, probe.Close())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := &mcpServer{root: t.TempDir(), token: "secret", jobs: newMCPJobs(), ctx: ctx}
	done := make(chan error, 1)
	go func() { done <- server.runHTTP(ctx, "secret", port) }()
	url := "http://127.0.0.1:" + strconv.Itoa(port) + "/mcp"
	status := func(token, origin string) int {
		request, err := http.NewRequest(http.MethodPost, url, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`))
		require.NoError(t, err)
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Accept", "application/json, text/event-stream")
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		if origin != "" {
			request.Header.Set("Origin", origin)
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return 0
		}
		defer response.Body.Close()
		return response.StatusCode
	}
	require.Eventually(t, func() bool { return status("secret", "") != 0 }, 5*time.Second, 20*time.Millisecond)
	assert.Equal(t, http.StatusOK, status("secret", ""))
	assert.Equal(t, http.StatusUnauthorized, status("wrong", ""))
	assert.Equal(t, http.StatusUnauthorized, status("", ""))
	assert.Equal(t, http.StatusForbidden, status("secret", "http://example.invalid"))
	cancel()
	select {
	case err := <-done:
		assert.True(t, err == nil || errors.Is(err, http.ErrServerClosed), err)
	case <-time.After(10 * time.Second):
		t.Fatal("HTTP server did not stop")
	}
}

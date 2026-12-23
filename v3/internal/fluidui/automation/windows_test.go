package automation

import (
	"context"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func attach(t *testing.T, windows *Windows, title string, closed func()) (*Window, func()) {
	t.Helper()
	window, stop, err := windows.Attach("127.0.0.1:0", title, closed)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return window, stop
}

func windowsClient(t *testing.T, windows *Windows) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	client, err := mcp.NewClient(&mcp.Implementation{Name: "windows-test", Version: "1"}, nil).Connect(ctx,
		&mcp.StreamableClientTransport{Endpoint: "http://" + windows.Address().String() + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func callTool(t *testing.T, client *mcp.ClientSession, name string, arguments map[string]any, into any) {
	t.Helper()
	if arguments == nil {
		arguments = map[string]any{}
	}
	result, err := client.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil || result.IsError {
		t.Fatalf("%s: %+v, %v", name, result, err)
	}
	if err := json.Unmarshal([]byte(result.Content[0].(*mcp.TextContent).Text), into); err != nil {
		t.Fatal(err)
	}
}

func listTools(t *testing.T, client *mcp.ClientSession) map[string]*mcp.Tool {
	t.Helper()
	tools, err := client.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]*mcp.Tool{}
	for _, tool := range tools.Tools {
		names[tool.Name] = tool
	}
	return names
}

// pump is a window's render loop, as far as a Session can tell.
func pump(t *testing.T, window *Window, view *fluidui.UI) {
	t.Helper()
	view.Viewport = fluidui.Rect{W: 300, H: 200}
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			case <-time.After(time.Millisecond):
				window.Update(view)
			}
		}
	}()
	t.Cleanup(func() { close(stop); <-done })
}

func TestViewTraceTool(t *testing.T) {
	session := viewtrace.NewSession(viewtrace.SessionCapacity)
	t.Cleanup(viewtrace.Use(session))
	status := fluidui.NewProperty("idle").Named("t.status")
	status.Set("working")
	status.Set("done")
	windows := &Windows{}
	attach(t, windows, "Main", nil)
	client := windowsClient(t, windows)
	read := func(arguments map[string]any) viewtrace.Page {
		t.Helper()
		var page viewtrace.Page
		callTool(t, client, traceTool, arguments, &page)
		return page
	}
	all := read(nil)
	if len(all.Records) != 3 || all.Next != 3 || all.Capacity != viewtrace.SessionCapacity {
		t.Fatalf("%+v", all)
	}
	first := read(map[string]any{"since": 1, "limit": 1})
	if len(first.Records) != 1 || first.Records[0].After.Data != "working" || first.Next != 2 {
		t.Fatalf("%+v", first)
	}
	if rest := read(map[string]any{"since": first.Next}); len(rest.Records) != 1 || rest.Records[0].After.Data != "done" {
		t.Fatalf("%+v", rest)
	}
	tools := listTools(t, client)
	if tools[traceTool] == nil || tools["input"] == nil {
		t.Fatalf("tools %v", tools)
	}
	if !tools[traceTool].Annotations.ReadOnlyHint {
		t.Fatal("view_trace changes nothing, and should say so")
	}
}

func TestViewTraceIsAbsentWithoutARecording(t *testing.T) {
	t.Cleanup(viewtrace.Use(nil))
	windows := &Windows{}
	attach(t, windows, "Main", nil)
	if listTools(t, windowsClient(t, windows))[traceTool] != nil {
		t.Fatal("offered a tool with nothing to read")
	}
}

func TestAttachRefusesAnythingButLoopback(t *testing.T) {
	for _, address := range []string{"0.0.0.0:8765", ":8765", "192.168.1.2:8765", "localhost:8765", "nonsense"} {
		windows := &Windows{}
		if _, _, err := windows.Attach(address, "Main", nil); err == nil || !strings.Contains(err.Error(), "loopback") {
			t.Errorf("%q: %v", address, err)
		}
		if windows.Address() != nil {
			t.Errorf("%q: serving", address)
		}
	}
}

func TestOneAddressServesEveryWindow(t *testing.T) {
	windows := &Windows{}
	firstClosed := make(chan struct{}, 1)
	first, stopFirst := attach(t, windows, "Main", func() { firstClosed <- struct{}{} })
	second, stopSecond := attach(t, windows, "Settings", nil)
	address := windows.Address().String()
	firstView, secondView := fluidui.NewUI(), fluidui.NewUI()
	if err := firstView.AddTree(fluidui.Button("Main").ID("main-button")); err != nil {
		t.Fatal(err)
	}
	if err := secondView.AddTree(fluidui.Button("Settings").ID("settings-button")); err != nil {
		t.Fatal(err)
	}
	pump(t, first, firstView)
	pump(t, second, secondView)
	client := windowsClient(t, windows)

	shows := func(id string) bool {
		t.Helper()
		var seen struct {
			Widgets []fluidui.WidgetInfo `json:"widgets"`
		}
		callTool(t, client, "inspect", nil, &seen)
		for _, widget := range seen.Widgets {
			if widget.ID == id {
				return true
			}
		}
		return false
	}
	type listed struct {
		Windows []windowInfo `json:"windows"`
	}
	var open listed
	callTool(t, client, windowsTool, nil, &open)
	if len(open.Windows) != 2 || !open.Windows[0].Selected || open.Windows[1].Selected || open.Windows[1].Title != "Settings" {
		t.Fatalf("%+v", open)
	}
	if !shows("main-button") {
		t.Fatal("the tools should start on the first window")
	}
	callTool(t, client, selectWindowTool, map[string]any{"id": open.Windows[1].ID}, &open)
	if !open.Windows[1].Selected || !shows("settings-button") || shows("main-button") {
		t.Fatalf("select_window did not move the tools: %+v", open)
	}
	if result, err := client.CallTool(t.Context(), &mcp.CallToolParams{Name: selectWindowTool, Arguments: map[string]any{"id": "99"}}); err != nil || !result.IsError {
		t.Fatalf("selecting nothing: %+v, %v", result, err)
	}

	callTool(t, client, selectWindowTool, map[string]any{"id": open.Windows[0].ID}, &open)
	if _, err := client.CallTool(t.Context(), &mcp.CallToolParams{Name: "close_window", Arguments: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-firstClosed:
	case <-time.After(5 * time.Second):
		t.Fatal("close_window did not reach the window")
	}

	stopFirst()
	if !shows("settings-button") {
		t.Fatal("the tools should move to a window still open")
	}
	if windows.Address().String() != address {
		t.Fatal("the address should last as long as a window does")
	}
	stopSecond()
	if windows.Address() != nil {
		t.Fatal("the server should end with the last window")
	}
}

// A restarted run is given the address its last run is still letting go of.
func TestAttachWaitsForAnAddressBeingLeft(t *testing.T) {
	last, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := last.Addr().String()
	go func() {
		time.Sleep(300 * time.Millisecond)
		last.Close()
	}()
	windows := &Windows{}
	_, stop, err := windows.Attach(address, "Main", nil)
	if err != nil {
		t.Fatalf("a held address stopped the window: %v", err)
	}
	defer stop()
	if windows.Address() != nil {
		t.Fatal("serving at an address something else holds")
	}
	for deadline := time.Now().Add(5 * time.Second); windows.Address() == nil; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the address was not taken once it was left")
		}
	}
	if got := windows.Address().String(); got != address {
		t.Fatalf("serving at %s, not %s", got, address)
	}
}

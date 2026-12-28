package automation

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type protocolHandler struct {
	invoke   func(context.Context, string, json.RawMessage) (Reply, error)
	resource func(context.Context, string) (Resource, error)
}

type extendedProtocolHandler struct{ protocolHandler }

func (extendedProtocolHandler) AutomationTools() []ToolDefinition {
	return []ToolDefinition{{Name: "terminal_tape", Description: "Record and replay terminal sessions.", Schema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`)}}
}

func (h protocolHandler) Invoke(ctx context.Context, name string, args json.RawMessage) (Reply, error) {
	return h.invoke(ctx, name, args)
}

func (h protocolHandler) ReadResource(ctx context.Context, uri string) (Resource, error) {
	return h.resource(ctx, uri)
}

func protocolClient(t *testing.T, h Handler) (context.Context, *mcp.ClientSession) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	server, err := NewServer(h).Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Close() })
	client, err := mcp.NewClient(&mcp.Implementation{Name: "automation-test", Version: "1"}, nil).Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return ctx, client
}

func TestMCPTools(t *testing.T) {
	ctx, client := protocolClient(t, protocolHandler{invoke: func(_ context.Context, name string, args json.RawMessage) (Reply, error) {
		return Reply{Data: map[string]any{"operation": name, "arguments": args}}, nil
	}})
	tools, err := client.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"add_components", "close_window", "frame_timing", "get_property", "input", "inspect", "list_properties", "raise_window", "replace_components", "screenshot", "set_property", "show_input", "start_video", "stop_video"}
	names := make([]string, 0, len(tools.Tools))
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
	}
	slices.Sort(names)
	if !slices.Equal(names, want) {
		t.Fatalf("tools = %v, want %v", names, want)
	}
	for _, tc := range []struct {
		name string
		args string
	}{
		{"inspect", `{}`},
		{"screenshot", `{}`},
		{"input", `{"events":[{"type":"click","x":12,"y":32,"button":"left"},{"type":"text","text":"Café 😀"}]}`},
		{"add_components", `{"widgets":[{"id":"button-1","kind":"button","text":"Press","bounds":{"x":10,"y":10,"w":80,"h":32}}]}`},
		{"replace_components", `{"id":"button-1","widgets":[{"id":"replacement","kind":"label","text":"Replaced"}]}`},
		{"start_video", `{}`},
		{"stop_video", `{}`},
		{"close_window", `{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := client.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: json.RawMessage(tc.args)})
			if err != nil || result.IsError {
				t.Fatalf("CallTool = %+v, %v", result, err)
			}
			var got struct {
				Operation string         `json:"operation"`
				Arguments map[string]any `json:"arguments"`
			}
			data, err := json.Marshal(result.StructuredContent)
			if err != nil || json.Unmarshal(data, &got) != nil || got.Operation != tc.name {
				t.Fatalf("structured reply = %s, err = %v", data, err)
			}
			if tc.name == "start_video" && (got.Arguments["fps"] != float64(10) || got.Arguments["max_seconds"] != float64(10)) {
				t.Fatalf("recording defaults = %v", got.Arguments)
			}
		})
	}
}

func TestMCPAppSpecificTools(t *testing.T) {
	ctx, client := protocolClient(t, extendedProtocolHandler{protocolHandler{invoke: func(_ context.Context, name string, _ json.RawMessage) (Reply, error) {
		return Reply{Data: map[string]string{"operation": name}}, nil
	}}})
	tools, err := client.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(tools.Tools, func(tool *mcp.Tool) bool { return tool.Name == "terminal_tape" }) {
		t.Fatalf("app-specific MCP tool missing: %+v", tools.Tools)
	}
	result, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "terminal_tape", Arguments: map[string]any{}})
	if err != nil || result.IsError {
		t.Fatalf("app-specific MCP tool call = %+v, %v", result, err)
	}
}

func TestMCPRejectsInvalidArguments(t *testing.T) {
	var invocations atomic.Int32
	ctx, client := protocolClient(t, protocolHandler{invoke: func(context.Context, string, json.RawMessage) (Reply, error) {
		invocations.Add(1)
		return Reply{}, nil
	}})
	for _, tc := range []struct{ name, args string }{
		{"input", `{}`},
		{"input", `{"events":[]}`},
		{"input", `{"events":[{"type":"hold"}]}`},
		{"input", `{"events":[{"type":"click","button":"middle"}]}`},
		{"input", `{"events":[{"type":"text","text":5}]}`},
		{"add_components", `{"widgets":[{"kind":"button"}]}`},
		{"replace_components", `{"widgets":[]}`},
		{"screenshot", `{"path":"/tmp/private"}`},
		{"start_video", `{"fps":31}`},
		{"start_video", `{"max_seconds":0}`},
	} {
		result, err := client.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: json.RawMessage(tc.args)})
		if err != nil || !result.IsError {
			t.Fatalf("%s %s: expected tool error, got %+v, %v", tc.name, tc.args, result, err)
		}
	}
	if got := invocations.Load(); got != 0 {
		t.Fatalf("invalid requests invoked app %d times", got)
	}
}

func TestMCPScreenshot(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 4, 3))); err != nil {
		t.Fatal(err)
	}
	ctx, client := protocolClient(t, protocolHandler{invoke: func(context.Context, string, json.RawMessage) (Reply, error) {
		return Reply{Data: map[string]any{"width": 4, "height": 3}, PNG: encoded.Bytes()}, nil
	}})
	shot, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "screenshot", Arguments: map[string]any{}})
	if err != nil || shot.IsError || len(shot.Content) != 2 {
		t.Fatalf("screenshot = %+v, %v", shot, err)
	}
	img, ok := shot.Content[1].(*mcp.ImageContent)
	if !ok || img.MIMEType != "image/png" || !bytes.Equal(img.Data, encoded.Bytes()) {
		t.Fatalf("PNG content = %+v", shot.Content)
	}
	decoded, err := png.Decode(bytes.NewReader(img.Data))
	if err != nil || decoded.Bounds() != image.Rect(0, 0, 4, 3) {
		t.Fatalf("decoded screenshot = %v, %v", decoded, err)
	}
}

func TestMCPVideoResource(t *testing.T) {
	video := Resource{URI: "fluidui://captures/video-1", Name: "capture.avi", MIMEType: "video/x-msvideo", Data: []byte("RIFF video payload")}
	ctx, client := protocolClient(t, protocolHandler{
		invoke: func(context.Context, string, json.RawMessage) (Reply, error) {
			return Reply{Data: map[string]any{"frames": 2}, Resource: &video}, nil
		},
		resource: func(_ context.Context, uri string) (Resource, error) {
			if uri != video.URI {
				return Resource{}, errors.New("capture not found")
			}
			return video, nil
		},
	})
	stop, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "stop_video", Arguments: map[string]any{}})
	if err != nil || stop.IsError || len(stop.Content) != 2 {
		t.Fatalf("stop_video = %+v, %v", stop, err)
	}
	link, ok := stop.Content[1].(*mcp.ResourceLink)
	if !ok || link.URI != video.URI || link.MIMEType != video.MIMEType || link.Size == nil || *link.Size != int64(len(video.Data)) {
		t.Fatalf("video resource link = %+v", stop.Content)
	}
	templates, err := client.ListResourceTemplates(ctx, nil)
	if err != nil || len(templates.ResourceTemplates) != 1 || templates.ResourceTemplates[0].URITemplate != "fluidui://captures/{id}" {
		t.Fatalf("resource templates = %+v, %v", templates, err)
	}
	resource, err := client.ReadResource(ctx, &mcp.ReadResourceParams{URI: link.URI})
	if err != nil || len(resource.Contents) != 1 || !bytes.Equal(resource.Contents[0].Blob, video.Data) {
		t.Fatalf("video resource bytes = %+v, %v", resource, err)
	}
	if _, err := client.ReadResource(ctx, &mcp.ReadResourceParams{URI: "fluidui://captures/missing"}); err == nil {
		t.Fatal("missing capture unexpectedly succeeded")
	}
}

func TestMCPMetadataOnlyResourceSize(t *testing.T) {
	result, err := toolReply(Reply{Resource: &Resource{URI: "fluidui://captures/video-1", Name: "capture.avi", MIMEType: "video/x-msvideo"}})
	if err != nil || len(result.Content) != 1 {
		t.Fatalf("resource reply = %+v, %v", result, err)
	}
	if link, ok := result.Content[0].(*mcp.ResourceLink); !ok || link.Size != nil {
		t.Fatalf("metadata-only link must omit unknown size: %+v", result.Content[0])
	}
}

func TestMCPAppErrorsAreToolErrors(t *testing.T) {
	ctx, client := protocolClient(t, protocolHandler{invoke: func(context.Context, string, json.RawMessage) (Reply, error) {
		return Reply{}, errors.New("app is closed")
	}})
	result, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "inspect", Arguments: map[string]any{}})
	if err != nil || !result.IsError || len(result.Content) != 1 {
		t.Fatalf("app error = %+v, %v", result, err)
	}
	if content, ok := result.Content[0].(*mcp.TextContent); !ok || content.Text != "app is closed" {
		t.Fatalf("error content = %+v", result.Content)
	}
}

func TestMCPCancellationReachesApp(t *testing.T) {
	started, canceled := make(chan struct{}), make(chan struct{})
	ctx, client := protocolClient(t, protocolHandler{invoke: func(ctx context.Context, _ string, _ json.RawMessage) (Reply, error) {
		close(started)
		<-ctx.Done()
		close(canceled)
		return Reply{}, ctx.Err()
	}})
	callCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := client.CallTool(callCtx, &mcp.CallToolParams{Name: "inspect", Arguments: map[string]any{}})
		done <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("request never reached app")
	}
	cancel()
	select {
	case <-canceled:
	case <-ctx.Done():
		t.Fatal("request cancellation never reached app")
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled request error = %v", err)
	}
}

func TestMCPLoopbackGuard(t *testing.T) {
	for _, tc := range []struct {
		name, peer, host, origin string
		tls, allowed             bool
	}{
		{"loopback", "127.0.0.1:55", "127.0.0.1:8080", "", false, true},
		{"localhost", "127.0.0.1:55", "localhost:8080", "http://localhost:8080", false, true},
		{"ipv6", "[::1]:55", "[::1]:8080", "http://[::1]:8080", false, true},
		{"tls", "127.0.0.1:55", "localhost:8080", "https://localhost:8080", true, true},
		{"remote client", "192.0.2.1:55", "localhost:8080", "", false, false},
		{"rebinding host", "127.0.0.1:55", "evil.test:8080", "", false, false},
		{"remote origin", "127.0.0.1:55", "localhost:8080", "https://evil.test", false, false},
		{"different local origin", "127.0.0.1:55", "localhost:8080", "http://localhost:9000", false, false},
		{"opaque origin", "127.0.0.1:55", "localhost:8080", "null", false, false},
		{"origin credentials", "127.0.0.1:55", "localhost:8080", "http://user@localhost:8080", false, false},
		{"origin path", "127.0.0.1:55", "localhost:8080", "http://localhost:8080/evil", false, false},
		{"scheme mismatch", "127.0.0.1:55", "localhost:8080", "https://localhost:8080", false, false},
		{"host path", "127.0.0.1:55", "localhost:8080/evil", "", false, false},
		{"missing peer port", "127.0.0.1", "localhost:8080", "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "http://localhost:8080/mcp", nil)
			r.RemoteAddr, r.Host = tc.peer, tc.host
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			if tc.tls {
				r.TLS = &tls.ConnectionState{}
			}
			if localRequest(r) != tc.allowed {
				t.Fatalf("localRequest = %v, want %v", !tc.allowed, tc.allowed)
			}
			if !tc.allowed {
				w := httptest.NewRecorder()
				HTTPHandler(nil).ServeHTTP(w, r)
				if w.Code != http.StatusForbidden {
					t.Fatalf("blocked response status = %d", w.Code)
				}
			}
		})
	}
	r := httptest.NewRequest(http.MethodPost, "http://localhost:8080/mcp", nil)
	r.RemoteAddr = "127.0.0.1:55"
	r.Header.Add("Origin", "http://localhost:8080")
	r.Header.Add("Origin", "http://localhost:8080")
	if localRequest(r) {
		t.Fatal("multiple Origins accepted")
	}
}

func TestMCPStreamableHTTP(t *testing.T) {
	h := protocolHandler{invoke: func(context.Context, string, json.RawMessage) (Reply, error) {
		return Reply{Data: map[string]any{"status": "running"}}, nil
	}}
	server := httptest.NewServer(HTTPHandler(h))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "http-test", Version: "1"}, nil).Connect(ctx,
		&mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	result, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "inspect", Arguments: map[string]any{}})
	if err != nil || result.IsError {
		t.Fatalf("HTTP tool call = %+v, %v", result, err)
	}
}

func TestMCPHTTPPath(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "http://localhost:8080/", nil)
	r.RemoteAddr = "127.0.0.1:55"
	w := httptest.NewRecorder()
	HTTPHandler(nil).ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("non-MCP path returned %d", w.Code)
	}
}

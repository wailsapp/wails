package automation

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Handler is the boundary between MCP requests and the app's update loop.
// Implementations must serialise app access and respect context cancellation.
type Handler interface {
	Invoke(context.Context, string, json.RawMessage) (Reply, error)
	ReadResource(context.Context, string) (Resource, error)
}

// Reply combines structured tool output with optional screenshot or capture data.
type Reply struct {
	Data     any
	PNG      []byte
	Resource *Resource
	// Crop asks for a picture of this part of the window, in logical pixels. A host that
	// takes the picture acts on it, and it is never sent to the client.
	Crop *fluidui.Rect
}

// Resource is an in-memory capture. Tool calls return its metadata as a link;
// clients request the bytes separately with resources/read.
type Resource struct {
	URI      string
	Name     string
	MIMEType string
	Data     []byte
}

// ToolDefinition lets an app add domain-specific controls to the shared MCP
// server while retaining the standard inspection, input and capture tools.
type ToolDefinition struct {
	Name        string
	Description string
	Schema      json.RawMessage
	ReadOnly    bool
}

// ToolProvider is an optional extension implemented by app-specific handlers.
type ToolProvider interface {
	AutomationTools() []ToolDefinition
}

// ToolLimiter is an optional extension for a handler that offers only its own tools, for
// a client that has no business driving the app.
type ToolLimiter interface {
	OnlyOwnTools() bool
}

// ClientObserver is an optional extension told as clients come and go, by the name
// each gave.
type ClientObserver interface {
	ClientConnected(name string)
	ClientDisconnected(name string)
}

// ServerInfo is an optional extension that names the server and replaces the
// instructions MCP clients receive.
type ServerInfo interface {
	ServerName() string
	ServerInstructions() string
}

// UnavailableTools is an optional extension naming tools the handler knows
// but does not serve, each with the reason. They are not listed; a call to
// one returns the reason as a tool error instead of "unknown tool".
type UnavailableTools interface {
	UnavailableTools() map[string]string
}

// StandardToolNamer is an optional extension for handlers that publish the
// standard inspection, input and capture tools under other names and
// descriptions, for example to tell them apart from the app's own tools.
// StandardToolName receives each standard tool's name and description and
// returns the ones to publish; Invoke then receives the published name.
type StandardToolNamer interface {
	StandardToolName(name, description string) (string, string)
}

// NewServer exposes inspection, capture, synthetic input and live component
// editing through the standard Model Context Protocol.
func NewServer(h Handler) *mcp.Server {
	name := "fluidui"
	instructions := "Control this fluidui app only. Inspect first to find component IDs and logical coordinates. Input is synthetic and does not move the system pointer or type into other apps. Screenshots show the rendered app; videos are returned as capture resources. Component changes are applied to the running app."
	if info, ok := h.(ServerInfo); ok {
		name, instructions = info.ServerName(), info.ServerInstructions()
	}
	options := &mcp.ServerOptions{Instructions: instructions}
	if observer, ok := h.(ClientObserver); ok {
		options.InitializedHandler = func(_ context.Context, request *mcp.InitializedRequest) {
			name := "an agent"
			if params := request.Session.InitializeParams(); params != nil && params.ClientInfo != nil && params.ClientInfo.Name != "" {
				name = params.ClientInfo.Name
			}
			observer.ClientConnected(name)
			go func() {
				_ = request.Session.Wait()
				observer.ClientDisconnected(name)
			}()
		}
	}
	s := mcp.NewServer(&mcp.Implementation{Name: name, Version: "1.0.0"}, options)
	specs := automationTools()
	if limiter, ok := h.(ToolLimiter); ok && limiter.OnlyOwnTools() {
		specs = nil
	}
	if namer, ok := h.(StandardToolNamer); ok {
		for i := range specs {
			specs[i].name, specs[i].description = namer.StandardToolName(specs[i].name, specs[i].description)
		}
	}
	if extension, ok := h.(ToolProvider); ok {
		for _, tool := range extension.AutomationTools() {
			specs = append(specs, automationTool{tool.Name, tool.Description, tool.Schema, tool.ReadOnly})
		}
	}
	checkers := map[string]*argumentChecker{}
	for _, spec := range specs {
		// A schema the checker can't resolve is left to the SDK, which
		// refuses it in AddTool.
		if checker, err := newArgumentChecker(spec.name, spec.schema); err == nil {
			checkers[spec.name] = checker
		}
	}
	s.AddReceivingMiddleware(argumentErrorsMiddleware(checkers))
	for _, spec := range specs {
		mcp.AddTool(s, &mcp.Tool{
			Name: spec.name, Description: spec.description, InputSchema: spec.schema,
			Annotations: &mcp.ToolAnnotations{ReadOnlyHint: spec.readOnly},
		}, func(ctx context.Context, _ *mcp.CallToolRequest, args map[string]any) (*mcp.CallToolResult, any, error) {
			raw, err := json.Marshal(args)
			if err != nil {
				return nil, nil, err
			}
			reply, err := h.Invoke(ctx, spec.name, raw)
			if err != nil {
				return nil, nil, err
			}
			result, err := toolReply(reply)
			return result, reply.Data, err
		})
	}
	if extension, ok := h.(UnavailableTools); ok {
		s.AddReceivingMiddleware(unavailableToolsMiddleware(extension.UnavailableTools()))
	}
	s.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "fluidui://captures/{id}", Name: "App captures",
		Description: "Screenshots and videos captured by this app session.",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		r, err := h.ReadResource(ctx, req.Params.URI)
		if err != nil {
			return nil, err
		}
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{
			URI: r.URI, MIMEType: r.MIMEType, Blob: r.Data,
		}}}, nil
	})
	return s
}

func unavailableToolsMiddleware(reasons map[string]string) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if call, ok := req.(*mcp.CallToolRequest); ok && call.Params != nil {
				if reason, ok := reasons[call.Params.Name]; ok {
					return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: reason}}}, nil
				}
			}
			return next(ctx, method, req)
		}
	}
}

func toolReply(reply Reply) (*mcp.CallToolResult, error) {
	result := &mcp.CallToolResult{}
	if reply.Data != nil {
		data, err := json.Marshal(reply.Data)
		if err != nil {
			return nil, fmt.Errorf("encode tool result: %w", err)
		}
		result.Content = append(result.Content, &mcp.TextContent{Text: string(data)})
	}
	if len(reply.PNG) != 0 {
		result.Content = append(result.Content, &mcp.ImageContent{MIMEType: "image/png", Data: reply.PNG})
	}
	if r := reply.Resource; r != nil {
		link := &mcp.ResourceLink{URI: r.URI, Name: r.Name, MIMEType: r.MIMEType}
		if len(r.Data) > 0 {
			size := int64(len(r.Data))
			link.Size = &size
		}
		result.Content = append(result.Content, link)
	}
	if len(result.Content) == 0 {
		result.Content = []mcp.Content{&mcp.TextContent{Text: "OK"}}
	}
	return result, nil
}

// ServeStdio serves one MCP client on stdin/stdout until it disconnects or ctx
// is cancelled. App logs must go to stderr when this transport is active.
func ServeStdio(ctx context.Context, h Handler) error {
	return NewServer(h).Run(ctx, &mcp.StdioTransport{})
}

// HTTPHandler serves Streamable HTTP at /mcp with loopback and same-origin checks.
// Bind the owning HTTP server to 127.0.0.1 or [::1], never a wildcard address.
// This opt-in development endpoint gives local processes control of the app.
func HTTPHandler(h Handler) http.Handler {
	s := NewServer(h)
	transport := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, &mcp.StreamableHTTPOptions{
		JSONResponse: true, SessionTimeout: 5 * time.Minute,
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !localRequest(r) {
			http.Error(w, "MCP endpoint requires a loopback client and same-origin request", http.StatusForbidden)
			return
		}
		if r.URL.Path != "/mcp" {
			http.NotFound(w, r)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
		transport.ServeHTTP(w, r)
	})
}

// maxRequestBytes bounds one MCP request body.
const maxRequestBytes = 1 << 20

func localRequest(r *http.Request) bool {
	peer, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || !net.ParseIP(peer).IsLoopback() || !loopbackHost(r.Host) {
		return false
	}
	origins := r.Header.Values("Origin")
	if len(origins) == 0 {
		return true
	}
	if len(origins) != 1 {
		return false
	}
	origin, err := url.Parse(origins[0])
	if err != nil || origin.User != nil || origin.Path != "" || origin.RawQuery != "" || origin.Fragment != "" {
		return false
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return origin.Scheme == scheme && strings.EqualFold(origin.Host, r.Host)
}

func loopbackHost(authority string) bool {
	u, err := url.Parse("http://" + authority)
	if err != nil || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	return strings.EqualFold(u.Hostname(), "localhost") || net.ParseIP(u.Hostname()).IsLoopback()
}

type automationTool struct {
	name        string
	description string
	schema      json.RawMessage
	readOnly    bool
}

// StandardToolDefinitions returns the standard inspection, input and capture
// tools an automation server publishes, before any StandardToolNamer renames
// them.
func StandardToolDefinitions() []ToolDefinition {
	tools := automationTools()
	out := make([]ToolDefinition, len(tools))
	for i, tool := range tools {
		out[i] = ToolDefinition{Name: tool.name, Description: tool.description, Schema: tool.schema, ReadOnly: tool.readOnly}
	}
	return out
}

func automationTools() []automationTool {
	empty := json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`)
	widgetArray, err := json.Marshal(map[string]any{"type": "array", "minItems": 1, "maxItems": 256, "items": componentSchema()})
	if err != nil {
		panic(fmt.Sprintf("component schema: %v", err))
	}
	widgets := string(widgetArray)
	editInspect := `"inspect":{"type":"string","enum":["none","changed","full"],"default":"changed","description":"How much of the tree to reply with: none, changed (widgets that differ from the last inspect or changed/full reply, and removed ids) or full."}`
	return []automationTool{
		{"inspect", "Inspect the live component tree, state and logical bounds, and discover supported component kinds. Each widget's hit_point is where a press on it lands; press there, or give its ID as an input event's target. Scroll areas also give scroll_x, scroll_y and scrolling (smooth scrolling still moving, so bounds are not final); settled is false while any is. If the window is covered or minimised it stops drawing: this then answers from the last drawn frame with stale: true and last_frame_age_ms.", empty, true},
		{"screenshot", "Capture the app's next rendered frame as a PNG image and a downloadable capture resource.", empty, true},
		{"input", "Send ordered synthetic mouse and keyboard events to this app. Types: move, down, up, click, scroll, key, key_up, text, reset. A key is held until its key_up. Keys use the app key names; text inserts Unicode at focus. Buttons: left (default), right. Pointer coordinates are logical app pixels; instead of x and y a pointer event may give target, a widget ID from inspect, to press that widget at its hit_point, found when the event runs. Events pass through the app's normal hit testing, focus and handlers. Set duration_ms on move for visible eased movement; calls finish after their sequence, and a batch that scrolls also waits (up to 3 seconds) for smooth scrolling to stop, so settled in the reply is normally true. Batches may span at most 15 seconds. The reply is small: ok, focused (the focused widget's id), viewport and settled. Set inspect to \"changed\" for the widgets whose state or bounds differ from the last inspect or changed/full reply (and removed IDs), or \"full\" for the whole tree; call inspect for the rest. If the window is covered or minimised it is not drawing, and this fails at once.", json.RawMessage(`{"type":"object","properties":{"events":{"type":"array","minItems":1,"maxItems":256,"items":{"type":"object","properties":{"type":{"type":"string","enum":["move","down","up","click","scroll","key","key_up","text","reset"]},"x":{"type":"number"},"y":{"type":"number"},"button":{"type":"string","enum":["left","right"]},"key":{"type":"string"},"text":{"type":"string"},"target":{"type":"string","description":"Pointer events only, instead of x and y: the ID of the widget to press, at its hit_point as inspect reports it."},"duration_ms":{"type":"integer","minimum":0,"maximum":3000,"description":"Move only: ease the actual pointer over this many milliseconds; later events wait. Zero is immediate."},"delta_x":{"type":"number"},"delta_y":{"type":"number"},"wheel":{"type":"boolean","description":"A scroll from a mouse wheel rather than a trackpad."},"shift":{"type":"boolean"},"control":{"type":"boolean"},"alt":{"type":"boolean"},"meta":{"type":"boolean"}},"required":["type"],"additionalProperties":false}},"inspect":{"type":"string","enum":["none","changed","full"],"default":"none","description":"How much of the tree to reply with: none (default), changed (widgets that differ from the last inspect or changed/full reply, and removed ids) or full."}},"required":["events"],"additionalProperties":false}`), false},
		{"add_components", "Add component specifications to the live app. IDs must be unique. Specify parent to add into an existing container. The reply lists the widgets that changed; set inspect to none or full to change that.", json.RawMessage(`{"type":"object","properties":{"widgets":` + widgets + `,` + editInspect + `},"required":["widgets"],"additionalProperties":false}`), false},
		{"replace_components", "Replace the component identified by id and its descendants with new component specifications. The update is validated before the live tree changes. The reply lists the widgets that changed; set inspect to none or full to change that.", json.RawMessage(`{"type":"object","properties":{"id":{"type":"string","minLength":1},"widgets":` + widgets + `,` + editInspect + `},"required":["id","widgets"],"additionalProperties":false}`), false},
		{"start_video", "Start recording the app's rendered frames. Stop with stop_video to retrieve the playable video resource.", json.RawMessage(`{"type":"object","properties":{"fps":{"type":"integer","minimum":1,"maximum":30,"default":10},"max_seconds":{"type":"integer","minimum":1,"maximum":60,"default":10}},"additionalProperties":false}`), false},
		{"stop_video", "Stop recording and return video metadata and a capture resource link. Read that resource to retrieve the video bytes.", empty, false},
		{"show_input", "Show or hide what automation does, drawn into the app so that screenshots and recordings show it: a pointer that moves as move events do (with duration_ms, it glides), a press and a ring for each click, and the keys and text typed. The app's own hover and pressed states follow the pointer as they would a mouse's. Off unless asked for.", json.RawMessage(`{"type":"object","properties":{"enabled":{"type":"boolean"}},"required":["enabled"],"additionalProperties":false}`), false},
		{"close_window", "Ask the window to close, as its close button does. The app may ask about unsaved work first.", empty, false},
		{"raise_window", "Ask the window system to bring the window to the front and give it focus. It may be ignored: GNOME on Wayland refuses a program's request for focus, and the reply says OK either way, so check with a screenshot. A window that is covered or minimised stops drawing, and most tools then fail at once.", empty, false},
		{"list_properties", "List the app's named properties: each one bound to a control (named after it, such as title.value) or named in Go with Named, with its Go type and current value as JSON. A secret's value is not shown.", empty, true},
		{"get_property", "Read one named property: its Go type and current value as JSON.", json.RawMessage(`{"type":"object","properties":{"name":{"type":"string","minLength":1}},"required":["name"],"additionalProperties":false}`), true},
		frameTimingDefinition(),
		{"set_property", "Change a named property while the app runs. value is JSON of the property's Go type (for a fluidui.Nav, a place or {\"entries\": [...], \"at\": n}). It goes through the property's own Set, so bindings, watchers and the window follow, as they do when a control changes it. A secret cannot be changed.", json.RawMessage(`{"type":"object","properties":{"name":{"type":"string","minLength":1},"value":{}},"required":["name","value"],"additionalProperties":false}`), false},
	}
}

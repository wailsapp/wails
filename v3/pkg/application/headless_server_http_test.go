//go:build server && !ios && !android

package application

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/coder/websocket"
)

func TestHeadlessServerRoutes(t *testing.T) {
	h := newServerHarness(t)
	h.app.HandleStream("known", func(*StreamConn) {})
	srv := h.serve()

	var results []serverHTTPResult
	get := func(method, path string, headers map[string]string) {
		label := method + " " + path
		if host := headers["Host"]; host != "" {
			label += " (Host " + host + ")"
		}
		result := serverDoRequest(t, label, method, srv.URL+path, "", headers)
		switch {
		case path == "/wails/custom.js", path == "/wails/transport.js", path == "/wails/runtime.js":
			// Scripts are checked separately; only the headers matter here.
			result.Body = ""
		case result.Status == http.StatusUpgradeRequired:
			// The wording belongs to the websocket library.
			result.Body = ""
		}
		results = append(results, result)
	}
	get("GET", "/health", nil)
	get("POST", "/health", nil)
	get("GET", "/health", map[string]string{"Host": "rebound.example"})
	get("GET", "/", nil)
	get("GET", "/some/page", nil)
	get("GET", "/wails/custom.js", nil)
	get("GET", "/wails/runtime.js", nil)
	get("GET", "/wails/transport.js", nil)
	get("GET", "/wails/runtime", nil)
	get("GET", "/wails/events", nil)
	get("GET", "/wails/stream/ws", nil)
	get("GET", "/wails/stream/ws?name=unknown", nil)
	get("GET", "/wails/stream/ws?name=known", nil)
	h.snapshot("server/http_routes", results)
}

func TestHeadlessServerScripts(t *testing.T) {
	h := newServerHarness(t)
	srv := h.serve()

	custom := serverDoRequest(t, "custom.js", "GET", srv.URL+"/wails/custom.js", "", nil)
	if custom.Body != strings.TrimSpace(customJS) {
		t.Error("/wails/custom.js does not serve customJS")
	}
	h.snapshot("server/custom_js", strings.Split(customJS, "\n"))

	prelude := string(streamPrelude())
	h.snapshot("server/stream_prelude_js", strings.Split(prelude, "\n"))
	runtimeJS := serverDoRequest(t, "runtime.js", "GET", srv.URL+"/wails/runtime.js", "", nil)
	if !strings.HasPrefix(runtimeJS.Body, strings.TrimSpace(prelude)) {
		t.Error("/wails/runtime.js does not start with the stream prelude")
	}
}

func serverRuntimeBody(object, method int, args string) string {
	return fmt.Sprintf(`{"object":%d,"method":%d,"args":%s}`, object, method, args)
}

type headlessServerGreeter struct{}

func (*headlessServerGreeter) Caller(ctx context.Context) string {
	window, ok := ctx.Value(WindowKey).(Window)
	if !ok {
		return "no window"
	}
	return fmt.Sprintf("%T %s", window, window.Name())
}

// A runtime request carrying the client ID of a connected event socket targets
// that client's BrowserWindow.
func TestHeadlessServerRuntimeTargetsBrowserWindow(t *testing.T) {
	h := newServerHarness(t)
	if err := h.app.bindings.Add(NewService(&headlessServerGreeter{})); err != nil {
		t.Fatal(err)
	}
	srv := h.serve()

	if GetBrowserWindow("alpha") != nil {
		t.Fatal("browser window exists before any client connected")
	}
	h.dialEvents(srv.URL, "alpha")
	h.dialEvents(srv.URL, "")
	beta := h.dialEvents(srv.URL, "beta")

	describe := func(id string) string {
		w := GetBrowserWindow(id)
		if w == nil {
			return "nil"
		}
		return fmt.Sprintf("id=%d name=%s clientID=%s", w.ID(), w.Name(), w.ClientID())
	}
	lookups := map[string]string{"alpha": describe("alpha"), "beta": describe("beta"), "missing": describe("missing")}

	var results []serverHTTPResult
	post := func(label, clientID, body string) {
		headers := map[string]string{}
		if clientID != "" {
			headers["x-wails-client-id"] = clientID
		}
		results = append(results, serverDoRequest(t, label, "POST", srv.URL+"/wails/runtime", body, headers))
	}
	call := `{"call-id":"c1","methodName":"github.com/wailsapp/wails/v3/pkg/application.headlessServerGreeter.Caller","args":[]}`
	post("bound method from a browser client", "beta", serverRuntimeBody(callRequest, CallBinding, call))
	post("bound method without a client id", "", serverRuntimeBody(callRequest, CallBinding, call))
	post("Window.Width", "alpha", serverRuntimeBody(windowRequest, WindowWidth, `{}`))
	post("Window.GetZoom", "alpha", serverRuntimeBody(windowRequest, WindowGetZoom, `{}`))
	post("Window.IsFocused", "alpha", serverRuntimeBody(windowRequest, WindowIsFocused, `{}`))
	post("Window.GetScreen", "alpha", serverRuntimeBody(windowRequest, WindowGetScreen, `{}`))
	post("Window.Width, unknown client", "missing", serverRuntimeBody(windowRequest, WindowWidth, `{}`))

	// Disconnecting forgets the client.
	if err := beta.CloseNow(); err != nil {
		t.Fatal(err)
	}
	serverWaitFor(t, "beta to be removed", func() bool { return GetBrowserWindow("beta") == nil })
	lookups["beta after disconnect"] = describe("beta")

	h.snapshot("server/runtime_browser_window", map[string]any{"lookups": lookups, "responses": results})
}

// Events emitted in Go and by a browser client reach every connected client.
func TestHeadlessServerEventBroadcast(t *testing.T) {
	h := newServerHarness(t)
	srv := h.serve()
	first := h.dialEvents(srv.URL, "alpha")
	second := h.dialEvents(srv.URL, "beta")

	read := func() []json.RawMessage {
		var messages []json.RawMessage
		for _, conn := range []interface {
			Read(context.Context) (websocket.MessageType, []byte, error)
		}{first, second} {
			_, data, err := conn.Read(serverTestContext(t))
			if err != nil {
				t.Fatal(err)
			}
			messages = append(messages, json.RawMessage(strings.TrimSpace(string(data))))
		}
		return messages
	}

	received := map[string]any{}
	h.app.Event.Emit("from-go", map[string]int{"n": 1})
	received["emitted in Go"] = read()

	emit := func(label, clientID, name string) {
		body := serverRuntimeBody(eventsRequest, EventsEmit, `{"name":"`+name+`","data":"hello"}`)
		response := serverDoRequest(t, label, "POST", srv.URL+"/wails/runtime", body,
			map[string]string{"x-wails-client-id": clientID})
		if response.Status != http.StatusOK {
			t.Fatalf("%s: %+v", label, response)
		}
		received[label] = read()
	}
	emit("emitted by a connected client", "beta", "from-beta")
	emit("emitted by an unknown client", "gone", "from-unknown")

	h.snapshot("server/event_broadcast", received)
}

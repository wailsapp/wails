//go:build server && !ios && !android

package application

// Server-mode variant of the headless harness. newHarness installs recording
// mocks for every platform object; server builds have real (inert)
// implementations of their own, so these helpers put those back and add the
// pieces needed to talk to the server over HTTP and WebSockets.

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// serverLogSink collects what the application reports to its error and warning
// handlers.
type serverLogSink struct {
	mu       sync.Mutex
	messages []string
}

func (s *serverLogSink) add(message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messages = append(s.messages, message)
}

func (s *serverLogSink) all() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.messages...)
}

type serverHarness struct {
	*harness
	server *serverApp
	logs   *serverLogSink
}

// newServerHarness returns a harness whose application uses the server-mode
// platform implementations and the real HTTP transport. Nothing listens until a
// test asks for it.
func newServerHarness(t *testing.T, opts ...func(*Options)) *serverHarness {
	t.Helper()
	// The server reads these, so the developer's environment must not leak in.
	t.Setenv("WAILS_SERVER_HOST", "")
	t.Setenv("WAILS_SERVER_PORT", "")

	logs := &serverLogSink{}
	base := func(o *Options) {
		o.Transport = NewHTTPTransport()
		o.ErrorHandler = func(err error) { logs.add("error: " + err.Error()) }
		o.WarningHandler = func(message string) { logs.add("warning: " + message) }
		o.Assets.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain")
			_, _ = io.WriteString(w, "asset "+r.URL.Path)
		})
	}
	h := newHarness(t, append([]func(*Options){base}, opts...)...)

	previousBroadcaster := globalBroadcaster
	globalBroadcaster = nil
	t.Cleanup(func() { globalBroadcaster = previousBroadcaster })

	// The harness restores the overrides it found when the test ends.
	platformOverrides.app = nil
	platformOverrides.window = nil
	platformOverrides.menu = nil
	platformOverrides.systemTray = nil
	platformOverrides.messageDialog = nil
	platformOverrides.openFileDialog = nil
	platformOverrides.saveFileDialog = nil

	server := newPlatformApp(h.app)
	h.app.impl = server
	h.app.Clipboard.clipboard = nil
	h.app.Autostart.impl = newAutostartImpl(h.app)
	h.app.GlobalShortcut.impl = newGlobalShortcutImpl(h.app.GlobalShortcut)

	return &serverHarness{harness: h, server: server, logs: logs}
}

// serve exposes the server-mode handler on an ephemeral loopback port, wired up
// the way serverApp.run does it.
func (h *serverHarness) serve() *httptest.Server {
	h.t.Helper()
	h.server.broadcaster = NewWebSocketBroadcaster(h.app)
	globalBroadcaster = h.server.broadcaster
	h.app.wailsEventListeners = append(h.app.wailsEventListeners, h.server.broadcaster)
	h.server.bindHost = "127.0.0.1"
	srv := httptest.NewServer(h.server.createHandler())
	h.t.Cleanup(srv.Close)
	return srv
}

func serverTestContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func serverWaitFor(t *testing.T, what string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func (h *serverHarness) clientCount() int {
	h.server.broadcaster.mu.RLock()
	defer h.server.broadcaster.mu.RUnlock()
	return len(h.server.broadcaster.clients)
}

// dialEvents connects an event client and waits until the server has registered
// it, so that browser window numbering follows the order of the calls.
func (h *serverHarness) dialEvents(serverURL, clientID string) *websocket.Conn {
	h.t.Helper()
	before := h.clientCount()
	url := wsURL(serverURL) + "/wails/events"
	if clientID != "" {
		url += "?clientId=" + clientID
	}
	conn, _, err := websocket.Dial(serverTestContext(h.t), url, nil)
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(func() { _ = conn.CloseNow() })
	serverWaitFor(h.t, "the event client to register", func() bool { return h.clientCount() == before+1 })
	return conn
}

type serverHTTPResult struct {
	Request     string `json:"request"`
	Status      int    `json:"status"`
	Allow       string `json:"allow,omitempty"`
	ContentType string `json:"contentType,omitempty"`
	Body        string `json:"body,omitempty"`
}

func serverDoRequest(t *testing.T, label, method, url, body string, headers map[string]string) serverHTTPResult {
	t.Helper()
	req, err := http.NewRequestWithContext(serverTestContext(t), method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range headers {
		if key == "Host" {
			req.Host = value
			continue
		}
		req.Header.Set(key, value)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return serverHTTPResult{
		Request:     label,
		Status:      resp.StatusCode,
		Allow:       resp.Header.Get("Allow"),
		ContentType: resp.Header.Get("Content-Type"),
		Body:        strings.TrimSpace(string(data)),
	}
}

func serverNewContext() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

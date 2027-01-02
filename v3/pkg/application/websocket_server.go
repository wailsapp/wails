//go:build server

package application

import (
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/coder/websocket"
	"github.com/wailsapp/wails/v3/internal/mailbox"
)

// globalBroadcaster holds a reference to the WebSocket broadcaster for server mode.
// Used by HTTP handler to look up BrowserWindows from runtime client IDs.
var globalBroadcaster *WebSocketBroadcaster

// GetBrowserWindow returns the BrowserWindow for a given runtime clientId.
// Only available in server mode. Returns nil if not found.
func GetBrowserWindow(clientId string) *BrowserWindow {
	if globalBroadcaster == nil {
		return nil
	}
	return globalBroadcaster.GetBrowserWindow(clientId)
}

// clientInfo holds information about a connected WebSocket client.
type clientInfo struct {
	conn   *websocket.Conn
	window *BrowserWindow
	events *mailbox.Mailbox[*CustomEvent]
}

// WebSocketBroadcaster manages WebSocket connections and broadcasts events to all connected clients.
// It implements WailsEventListener to receive events from the application.
type WebSocketBroadcaster struct {
	clients map[*websocket.Conn]*clientInfo
	windows map[string]*BrowserWindow // maps runtime clientId (nanoid) to BrowserWindow
	mu      sync.RWMutex
	app     *App
	nextID  atomic.Uint64
}

// NewWebSocketBroadcaster creates a new WebSocket broadcaster.
func NewWebSocketBroadcaster(app *App) *WebSocketBroadcaster {
	return &WebSocketBroadcaster{
		clients: make(map[*websocket.Conn]*clientInfo),
		windows: make(map[string]*BrowserWindow),
		app:     app,
	}
}

// websocketAcceptOptions applies one origin policy to every server-mode
// WebSocket endpoint. coder/websocket always permits the request host; the
// configured patterns add deliberate cross-origin clients, while allowing all
// origins requires an explicit opt-in because it exposes handlers to CSRF.
func (a *App) websocketAcceptOptions() *websocket.AcceptOptions {
	server := a.options.Server
	return &websocket.AcceptOptions{
		OriginPatterns:     append([]string(nil), server.WebSocketOriginPatterns...),
		InsecureSkipVerify: server.WebSocketAllowAllOrigins,
	}
}

// GetBrowserWindow returns the BrowserWindow for a given runtime clientId.
// Returns nil if not found.
func (b *WebSocketBroadcaster) GetBrowserWindow(clientId string) *BrowserWindow {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.windows[clientId]
}

// ServeHTTP handles WebSocket upgrade requests.
func (b *WebSocketBroadcaster) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, b.app.websocketAcceptOptions())
	if err != nil {
		b.app.error("WebSocket accept error: %v", err)
		return
	}

	// Get runtime's clientId from query parameter
	runtimeClientID := r.URL.Query().Get("clientId")

	// Create BrowserWindow for this connection
	browserWindow := NewBrowserWindow(uint(b.nextID.Add(1)), runtimeClientID)

	// Store mapping if runtime clientId was provided
	if runtimeClientID != "" {
		b.mu.Lock()
		b.windows[runtimeClientID] = browserWindow
		b.mu.Unlock()
	}

	b.register(conn, browserWindow)
	defer b.unregister(conn, runtimeClientID)

	// Keep connection alive - read loop for ping/pong and detecting disconnects
	// Events from client to server are sent via HTTP, not WebSocket
	for {
		_, _, err := conn.Read(r.Context())
		if err != nil {
			break
		}
	}
}

// register adds a client connection with its BrowserWindow.
func (b *WebSocketBroadcaster) register(conn *websocket.Conn, window *BrowserWindow) {
	client := &clientInfo{
		conn:   conn,
		window: window,
	}
	client.events = mailbox.New(func(event *CustomEvent) {
		payload := event.ToJSON()
		if payload == "" {
			// The event could not be encoded, and ToJSON has reported why.
			return
		}
		if err := client.conn.Write(b.app.ctx, websocket.MessageText, []byte(payload)); err != nil {
			b.app.debug("WebSocket write error", "error", err, "client", client.window.Name())
		}
	})

	b.mu.Lock()
	b.clients[conn] = client
	clientCount := len(b.clients)
	b.mu.Unlock()
	b.app.info("WebSocket client connected", "id", window.Name(), "clients", clientCount)
}

// unregister removes a client connection and its BrowserWindow.
func (b *WebSocketBroadcaster) unregister(conn *websocket.Conn, runtimeClientID string) {
	client, clientCount := b.removeClient(conn, runtimeClientID)
	conn.Close(websocket.StatusNormalClosure, "")
	if client != nil {
		b.app.info("WebSocket client disconnected", "id", client.window.Name(), "clients", clientCount)
	}
}

func (b *WebSocketBroadcaster) removeClient(conn *websocket.Conn, runtimeClientID string) (*clientInfo, int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	client := b.clients[conn]
	delete(b.clients, conn)
	if runtimeClientID != "" && client != nil && b.windows[runtimeClientID] == client.window {
		delete(b.windows, runtimeClientID)
	}

	return client, len(b.clients)
}

// DispatchWailsEvent implements WailsEventListener interface.
// It broadcasts the event to all connected WebSocket clients, or only to the
// client of the event's target window when one is set.
func (b *WebSocketBroadcaster) DispatchWailsEvent(event *CustomEvent) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	target := event.Target()
	for _, client := range b.clients {
		if target != nil && !isEventTarget(client.window, target) {
			continue
		}
		client.events.Send(event)
	}
}

// isEventTarget reports whether events addressed to target belong to the
// browser client represented by window. Clients are matched by their runtime
// clientId, which stays the same when a tab's event WebSocket reconnects even
// though the reconnect creates a new BrowserWindow. Without a clientId the
// window instance itself is the only identity available.
func isEventTarget(window *BrowserWindow, target Window) bool {
	if t, ok := target.(*BrowserWindow); ok && t.clientID != "" {
		return t.clientID == window.clientID
	}
	return Window(window) == target
}

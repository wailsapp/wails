package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed websocket-transport.js
var jsClient []byte

// WebSocketTransport is an example implementation of a WebSocket-based transport.
// This demonstrates how to create a custom transport that can replace the default
// HTTP fetch-based IPC while retaining all Wails bindings and event communication.
//
// This implementation is provided as an example and is not production-ready.
// You may need to add error handling, reconnection logic, authentication, etc.
type WebSocketTransport struct {
	addr    string
	server  *http.Server
	clients map[*websocket.Conn]chan *WebSocketMessage
	mu      sync.RWMutex
	handler *application.MessageProcessor
}

// WebSocketTransportOption is a functional option for configuring WebSocketTransport
type WebSocketTransportOption func(*WebSocketTransport)

// wsResponse represents the response to a runtime call.
type wsResponse struct {
	// StatusCode is the HTTP status code equivalent (200 for success, 422 for error, etc.)
	StatusCode int `json:"statusCode"`

	// Data contains the response body (can be struct, string)
	Data any `json:"data"`
}

// WebSocketMessage represents a message sent over the WebSocket transport
type WebSocketMessage struct {
	ID       string                      `json:"id"`   // Unique message ID for request/response matching
	Type     string                      `json:"type"` // "request" or "response"
	Request  *application.RuntimeRequest `json:"request,omitempty"`
	Response *wsResponse                 `json:"response,omitempty"`
	Event    *application.CustomEvent    `json:"event,omitempty"`
}

// NewWebSocketTransport creates a new WebSocket transport listening on the specified address.
// Example: NewWebSocketTransport(":9099")
func NewWebSocketTransport(addr string, opts ...WebSocketTransportOption) *WebSocketTransport {
	t := &WebSocketTransport{
		addr:    addr,
		clients: make(map[*websocket.Conn]chan *WebSocketMessage),
	}

	// Apply options
	for _, opt := range opts {
		opt(t)
	}

	return t
}

// Start initializes and starts the WebSocket server
func (w *WebSocketTransport) Start(ctx context.Context, handler *application.MessageProcessor) error {
	w.handler = handler

	// Create HTTP server but don't start it yet
	// We'll set up the handler in ServeAssets() if it's called
	w.server = &http.Server{
		Addr: w.addr,
	}

	// Handle context cancellation
	go func() {
		<-ctx.Done()
		w.Stop()
	}()

	return nil
}

func (w *WebSocketTransport) JSClient() []byte {
	return jsClient
}

// ServeAssets configures the transport to serve assets alongside WebSocket IPC.
// This implements the AssetServerTransport interface for browser-based deployments.
func (w *WebSocketTransport) ServeAssets(assetHandler http.Handler) error {
	mux := http.NewServeMux()

	// Mount WebSocket endpoint for IPC
	mux.HandleFunc("/wails/ws", w.handleWebSocket)

	// Mount asset server for all other requests
	mux.Handle("/", assetHandler)

	// Set the handler and start the server
	w.server.Handler = mux

	// Start server in background
	go func() {
		log.Printf("WebSocket transport serving assets and IPC on %s", w.addr)
		log.Printf("  - Assets: http://%s/", w.addr)
		log.Printf("  - WebSocket IPC: ws://%s/wails/ws", w.addr)
		if err := w.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("WebSocket server error: %v", err)
		}
	}()

	return nil
}

// Stop gracefully shuts down the WebSocket server
func (w *WebSocketTransport) Stop() error {
	if w.server == nil {
		return nil
	}

	w.mu.Lock()
	for conn := range w.clients {
		conn.CloseNow()
	}
	w.mu.Unlock()

	return w.server.Shutdown(context.Background())
}

// handleWebSocket handles WebSocket connections
func (w *WebSocketTransport) handleWebSocket(rw http.ResponseWriter, r *http.Request) {
	// This example accepts all origins; production applications should restrict them.
	conn, err := websocket.Accept(rw, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	// Preserve the previous transport's unlimited message size.
	conn.SetReadLimit(-1)

	w.mu.Lock()
	messageChan := make(chan *WebSocketMessage, 100)
	w.clients[conn] = messageChan
	w.mu.Unlock()

	ctx, cancel := context.WithCancel(r.Context())

	defer func() {
		w.mu.Lock()
		cancel()
		close(messageChan)
		if _, ok := w.clients[conn]; ok {
			delete(w.clients, conn)
		}
		w.mu.Unlock()
		conn.CloseNow()
	}()

	// Keep queued responses and events in order.
	go func() {
		for {
			select {
			case msg, ok := <-messageChan:
				if !ok {
					return
				}

				w.mu.RLock()
				if err := wsjson.Write(ctx, conn, msg); err != nil {
					log.Printf("[WebSocket] Failed to send message: %v", err)
				} else {
					if msg.Type == "response" {
						log.Printf("[WebSocket] Successfully sent response for msgID=%s", msg.ID)
					}
				}
				w.mu.RUnlock()
			}
		}
	}()

	// Read messages from client
	for {
		var msg WebSocketMessage
		err := wsjson.Read(ctx, conn, &msg)
		if err != nil {
			status := websocket.CloseStatus(err)
			if status != websocket.StatusGoingAway && status != websocket.StatusAbnormalClosure {
				log.Printf("WebSocket read error: %v", err)
			}
			break
		}

		// Process request
		if msg.Type == "request" && msg.Request != nil {
			if msg.Request.Args == nil {
				msg.Request.Args = &application.Args{}
			}
			go w.handleRequest(ctx, messageChan, msg.ID, msg.Request)
		}
	}
}

// handleRequest processes a runtime call request and sends the response
func (w *WebSocketTransport) handleRequest(ctx context.Context, messageChan chan *WebSocketMessage, msgID string, req *application.RuntimeRequest) {
	log.Printf("[WebSocket] Received request: msgID=%s, object=%d, method=%d, args=%s", msgID, req.Object, req.Method, req.Args.String())

	// Call the Wails runtime handler
	response, err := w.handler.HandleRuntimeCallWithIDs(ctx, req)

	w.sendResponse(ctx, messageChan, msgID, response, err)
}

// encodeJSON encodes a call result or event data. Encoding can panic, for example
// when another goroutine changes the value at the same time. Nothing else
// recovers that in the writer goroutine, so it would end the application.
func encodeJSON(value any) (data json.RawMessage, err error) {
	defer func() {
		if e := recover(); e != nil {
			data, err = nil, fmt.Errorf("panic while encoding %T as JSON: %v", value, e)
		}
	}()
	return json.Marshal(value)
}

// sendResponse sends a response message to the client
func (w *WebSocketTransport) sendResponse(ctx context.Context, messageChan chan *WebSocketMessage, msgID string, resp any, err error) {
	// Encode here rather than in the writer goroutine, so that a value that
	// cannot be encoded rejects only this call.
	response := &wsResponse{StatusCode: 200}
	if err == nil {
		response.Data, err = encodeJSON(resp)
	}
	if err != nil {
		log.Printf("[WebSocket] Call failed: msgID=%s: %v", msgID, err)
		response.StatusCode = 422
		response.Data = err.Error()
	}

	responseMsg := &WebSocketMessage{
		ID:       msgID,
		Type:     "response",
		Response: response,
	}

	w.mu.RLock()
	defer w.mu.RUnlock()

	select {
	case <-ctx.Done():
		log.Println("[WebSocket] Context cancelled before sending response.")
	default:
		messageChan <- responseMsg
	}
}

// BroadcastEvent sends an event to all connected clients
// This can be used for server-pushed events
func (w *WebSocketTransport) DispatchWailsEvent(event *application.CustomEvent) {
	data, err := encodeJSON(event.Data)
	if err != nil {
		log.Printf("[WebSocket] Dropped event %q: %v", event.Name, err)
		return
	}
	msg := &WebSocketMessage{
		Type:  "event",
		Event: &application.CustomEvent{Name: event.Name, Data: data, Sender: event.Sender},
	}

	w.mu.RLock()
	defer w.mu.RUnlock()

	for _, channel := range w.clients {
		channel <- msg
	}
}

//go:build server && !ios && !android

package application

// Error and shutdown paths of server-mode streams; the ordinary ones are in
// stream_server_test.go.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func serverReceive[T any](t *testing.T, what string, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(20 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
		panic("unreachable")
	}
}

func (h *serverHarness) dialStream(serverURL, name string) *websocket.Conn {
	h.t.Helper()
	conn, _, err := websocket.Dial(serverTestContext(h.t), wsURL(serverURL)+"/wails/stream/ws?name="+name, nil)
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(func() { _ = conn.CloseNow() })
	return conn
}

// read describes what the client sees next on a stream socket.
func serverReadFrame(t *testing.T, conn *websocket.Conn) string {
	t.Helper()
	kind, data, err := conn.Read(serverTestContext(t))
	var closed websocket.CloseError
	switch {
	case errors.As(err, &closed):
		return "close " + closed.Code.String() + " " + closed.Reason
	case err != nil:
		t.Fatal(err)
	}
	return kind.String() + " " + string(data)
}

func TestHeadlessServerStreamUnavailable(t *testing.T) {
	recorder := httptest.NewRecorder()
	(&App{}).serveStreamWS(recorder, httptest.NewRequest(http.MethodGet, "/wails/stream/ws?name=x", nil))
	assertSnapshot(t, "server/stream_unavailable", map[string]any{
		"status": recorder.Code,
		"body":   strings.TrimSpace(recorder.Body.String()),
	})
}

func TestHeadlessServerStreamFailedUpgradeIsReported(t *testing.T) {
	h := newServerHarness(t)
	h.app.HandleStream("known", func(*StreamConn) { t.Error("handler ran without a socket") })
	srv := h.serve()

	response := serverDoRequest(t, "plain GET", "GET", srv.URL+"/wails/stream/ws?name=known", "", nil)
	if response.Status != http.StatusUpgradeRequired {
		t.Fatalf("status = %d", response.Status)
	}
	logs := h.logs.all()
	if len(logs) != 1 || !strings.HasPrefix(logs[0], "error: stream websocket accept failed: ") {
		t.Errorf("logs = %q", logs)
	}
}

// A panicking handler is reported, and its stream is closed like any other.
func TestHeadlessServerStreamHandlerPanic(t *testing.T) {
	panics := make(chan string, 1)
	h := newServerHarness(t, func(o *Options) {
		o.PanicHandler = func(details *PanicDetails) { panics <- details.Error.Error() }
	})
	h.app.HandleStream("panics", func(c *StreamConn) {
		if err := c.Send([]byte("before")); err != nil {
			t.Error(err)
		}
		panic("handler failed")
	})
	srv := h.serve()
	conn := h.dialStream(srv.URL, "panics")

	frames := []string{serverReadFrame(t, conn), serverReadFrame(t, conn)}
	h.snapshot("server/stream_handler_panic", map[string]any{
		"client": frames,
		"panic":  serverReceive(t, "the panic handler", panics),
	})
}

func TestHeadlessServerStreamAfterClose(t *testing.T) {
	h := newServerHarness(t)
	results := make(chan map[string]any, 1)
	h.app.HandleStream("closes", func(c *StreamConn) {
		window := c.Window()
		first := c.Close()
		_, receiveErr := c.Receive()
		results <- map[string]any{
			"name":        c.Name(),
			"hasWindow":   window != nil,
			"close":       serverErrorText(first),
			"closeAgain":  serverErrorText(c.Close()),
			"send":        serverErrorText(c.Send([]byte("late"))),
			"trySend":     serverErrorText(c.TrySend([]byte("late"))),
			"receive":     serverErrorText(receiveErr),
			"contextDone": c.Context().Err() != nil,
		}
	})
	srv := h.serve()
	conn := h.dialStream(srv.URL, "closes")

	frame := serverReadFrame(t, conn)
	result := serverReceive(t, "the handler", results)
	result["client"] = frame
	h.snapshot("server/stream_after_close", result)
}

// The socket sink has no caller for error frames today; this pins what the
// client would see if one were queued.
func TestHeadlessServerStreamErrorFrame(t *testing.T) {
	h := newServerHarness(t)
	h.app.HandleStream("errors", func(c *StreamConn) {
		if err := c.sink.enqueue(c, c.id, frameOpen, nil, false); err != nil {
			t.Error(err)
		}
		if err := c.sink.enqueue(c, c.id, frameError, []byte("refused"), false); err != nil {
			t.Error(err)
		}
		<-c.Context().Done()
	})
	srv := h.serve()
	conn := h.dialStream(srv.URL, "errors")
	h.snapshot("server/stream_error_frame", serverReadFrame(t, conn))
}

// A peer that stops reading cannot hold a finished handler's connection open:
// after five seconds the socket is torn down and the queued bytes released.
func TestHeadlessServerStreamAbortsStalledPeer(t *testing.T) {
	if testing.Short() {
		t.Skip("waits for the five second drain timeout")
	}
	h := newServerHarness(t)
	returned := make(chan time.Time, 1)
	h.app.HandleStream("stalls", func(c *StreamConn) {
		// Far more than loopback socket buffers hold.
		chunk := make([]byte, 16<<20)
		for range 4 {
			if err := c.TrySend(chunk); err != nil && !errors.Is(err, ErrStreamFull) {
				t.Error(err)
			}
		}
		returned <- time.Now()
	})
	finished := make(chan struct{})
	h.server.broadcaster = NewWebSocketBroadcaster(h.app)
	handler := h.server.createHandler()
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		defer close(finished)
		handler.ServeHTTP(rw, r)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, wsURL(srv.URL)+"/wails/stream/ws?name=stalls", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()

	start := serverReceive(t, "the handler to return", returned)
	serverReceive(t, "the request to finish", finished)
	if waited := time.Since(start); waited < 4*time.Second {
		t.Errorf("connection dropped after %v, before the drain timeout", waited)
	}
}

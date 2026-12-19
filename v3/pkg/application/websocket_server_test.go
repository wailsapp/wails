//go:build server

package application

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/wailsapp/wails/v3/internal/mailbox"
)

func TestWebSocketBroadcasterRejectsCrossOriginByDefault(t *testing.T) {
	a := newServerTestApp(t)
	srv := httptest.NewServer(NewWebSocketBroadcaster(a))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, resp, err := websocket.Dial(ctx, wsURL(srv.URL), &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{"https://untrusted.example"}},
	})
	if err == nil {
		conn.CloseNow()
		t.Fatal("cross-origin event WebSocket unexpectedly connected")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("rejected response = %#v, want HTTP %d", resp, http.StatusForbidden)
	}
}

func TestWebSocketBroadcasterPreservesOrderPerClient(t *testing.T) {
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	firstClientEvents := make(chan int, 2)
	secondClientEvents := make(chan int, 2)

	firstClient := &clientInfo{
		events: mailbox.New(func(event *CustomEvent) {
			value := event.Data.(int)
			if value == 1 {
				close(firstStarted)
				<-releaseFirst
			}
			firstClientEvents <- value
		}),
	}
	secondClient := &clientInfo{
		events: mailbox.New(func(event *CustomEvent) {
			secondClientEvents <- event.Data.(int)
		}),
	}

	broadcaster := &WebSocketBroadcaster{
		clients: map[*websocket.Conn]*clientInfo{
			new(websocket.Conn): firstClient,
			new(websocket.Conn): secondClient,
		},
	}

	broadcaster.DispatchWailsEvent(&CustomEvent{Data: 1})
	<-firstStarted
	broadcaster.DispatchWailsEvent(&CustomEvent{Data: 2})

	if got := <-secondClientEvents; got != 1 {
		t.Fatalf("second client received %d first, want 1", got)
	}
	if got := <-secondClientEvents; got != 2 {
		t.Fatalf("second client received %d second, want 2", got)
	}

	select {
	case got := <-firstClientEvents:
		t.Fatalf("first client received %d while its first event was blocked", got)
	case <-time.After(100 * time.Millisecond):
	}

	close(releaseFirst)
	if got := <-firstClientEvents; got != 1 {
		t.Fatalf("first client received %d first, want 1", got)
	}
	if got := <-firstClientEvents; got != 2 {
		t.Fatalf("first client received %d second, want 2", got)
	}
}

func TestWebSocketBroadcasterPreservesBurstOrder(t *testing.T) {
	const eventCount = 1000

	events := make(chan int, eventCount)
	client := &clientInfo{
		events: mailbox.New(func(event *CustomEvent) {
			events <- event.Data.(int)
		}),
	}
	broadcaster := &WebSocketBroadcaster{
		clients: map[*websocket.Conn]*clientInfo{new(websocket.Conn): client},
	}

	for value := range eventCount {
		broadcaster.DispatchWailsEvent(&CustomEvent{Data: value})
	}
	for want := range eventCount {
		if got := <-events; got != want {
			t.Fatalf("event %d received as %d", want, got)
		}
	}
}

func TestWebSocketBroadcasterDoesNotDispatchAfterClientRemoval(t *testing.T) {
	conn := new(websocket.Conn)
	events := make(chan *CustomEvent, 1)
	window := NewBrowserWindow(1, "client")
	client := &clientInfo{
		window: window,
		events: mailbox.New(func(event *CustomEvent) {
			events <- event
		}),
	}
	broadcaster := &WebSocketBroadcaster{
		clients: map[*websocket.Conn]*clientInfo{conn: client},
		windows: map[string]*BrowserWindow{"client": window},
	}

	removed, remaining := broadcaster.removeClient(conn, "client")
	if removed != client {
		t.Fatal("removeClient returned the wrong client")
	}
	if remaining != 0 {
		t.Fatalf("%d clients remain, want 0", remaining)
	}
	if broadcaster.GetBrowserWindow("client") != nil {
		t.Fatal("browser window was not removed")
	}

	broadcaster.DispatchWailsEvent(&CustomEvent{Name: "test"})
	select {
	case <-events:
		t.Fatal("removed client received an event")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestWebSocketBroadcasterKeepsReplacementWindowOnStaleClientRemoval(t *testing.T) {
	conn := new(websocket.Conn)
	staleWindow := NewBrowserWindow(1, "client")
	replacementWindow := NewBrowserWindow(2, "client")
	broadcaster := &WebSocketBroadcaster{
		clients: map[*websocket.Conn]*clientInfo{
			conn: {window: staleWindow},
		},
		windows: map[string]*BrowserWindow{"client": replacementWindow},
	}

	broadcaster.removeClient(conn, "client")

	if got := broadcaster.GetBrowserWindow("client"); got != replacementWindow {
		t.Fatal("stale client removal removed the replacement browser window")
	}
}

func TestWebSocketBroadcasterDeliversTargetedEventOnlyToTargetClient(t *testing.T) {
	newClient := func(window *BrowserWindow) (*clientInfo, chan *CustomEvent) {
		events := make(chan *CustomEvent, 2)
		return &clientInfo{
			window: window,
			events: mailbox.New(func(event *CustomEvent) { events <- event }),
		}, events
	}
	firstWindow := NewBrowserWindow(1, "first")
	secondWindow := NewBrowserWindow(2, "second")
	first, firstEvents := newClient(firstWindow)
	second, secondEvents := newClient(secondWindow)
	broadcaster := &WebSocketBroadcaster{
		clients: map[*websocket.Conn]*clientInfo{
			new(websocket.Conn): first,
			new(websocket.Conn): second,
		},
	}

	broadcaster.DispatchWailsEvent(&CustomEvent{Name: "targeted", target: secondWindow})
	broadcaster.DispatchWailsEvent(&CustomEvent{Name: "broadcast"})

	expect := func(name string, events chan *CustomEvent, want ...string) {
		t.Helper()
		for _, w := range want {
			select {
			case event := <-events:
				if event.Name != w {
					t.Fatalf("%s received %q, want %q", name, event.Name, w)
				}
			case <-time.After(time.Second):
				t.Fatalf("%s did not receive %q", name, w)
			}
		}
		select {
		case event := <-events:
			t.Fatalf("%s received unexpected event %q", name, event.Name)
		case <-time.After(50 * time.Millisecond):
		}
	}
	expect("first client", firstEvents, "broadcast")
	expect("second client", secondEvents, "targeted", "broadcast")
}

// TestWebSocketBroadcasterTargetsClientAcrossReconnect covers Go code holding
// the BrowserWindow from before a tab's event WebSocket reconnected: the
// reconnect creates a new BrowserWindow for the same runtime clientId, and
// events addressed to the old one must still reach that tab, and only it.
func TestWebSocketBroadcasterTargetsClientAcrossReconnect(t *testing.T) {
	newClient := func(window *BrowserWindow) (*clientInfo, chan *CustomEvent) {
		events := make(chan *CustomEvent, 1)
		return &clientInfo{
			window: window,
			events: mailbox.New(func(event *CustomEvent) { events <- event }),
		}, events
	}
	beforeReconnect := NewBrowserWindow(1, "tab")
	reconnected, reconnectedEvents := newClient(NewBrowserWindow(2, "tab"))
	other, otherEvents := newClient(NewBrowserWindow(3, "other-tab"))
	broadcaster := &WebSocketBroadcaster{
		clients: map[*websocket.Conn]*clientInfo{
			new(websocket.Conn): reconnected,
			new(websocket.Conn): other,
		},
	}

	broadcaster.DispatchWailsEvent(&CustomEvent{Name: "targeted", target: beforeReconnect})

	select {
	case event := <-reconnectedEvents:
		if event.Name != "targeted" {
			t.Fatalf("reconnected client received %q, want %q", event.Name, "targeted")
		}
	case <-time.After(time.Second):
		t.Fatal("reconnected client did not receive the event addressed to its earlier window")
	}
	select {
	case event := <-otherEvents:
		t.Fatalf("other client received %q", event.Name)
	case <-time.After(50 * time.Millisecond):
	}
}

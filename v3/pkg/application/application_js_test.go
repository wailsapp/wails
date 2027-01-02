//go:build js && !server

package application

import (
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/events"
)

// fakePage gives Node what a browser's page has, as far as the platform asks. The
// renderer needs a real one.
func fakePage(t *testing.T) (window, document js.Value) {
	t.Helper()
	js.Global().Call("eval", `(() => {
		globalThis.window = Object.assign(new EventTarget(), {innerWidth: 800, innerHeight: 600});
		globalThis.document = Object.assign(new EventTarget(), {title: "", visibilityState: "visible", hasFocus: () => true});
	})()`)
	t.Cleanup(func() {
		js.Global().Delete("window")
		js.Global().Delete("document")
	})
	return js.Global().Get("window"), js.Global().Get("document")
}

func soon[T any](t *testing.T, what string, from <-chan T) T {
	t.Helper()
	select {
	case got := <-from:
		return got
	case <-time.After(5 * time.Second):
		t.Fatalf("no %s", what)
		panic("unreachable")
	}
}

// One application goes through its life in the page, as a process has only one.
func TestAnApplicationInAPage(t *testing.T) {
	window, document := fakePage(t)
	problems := make(chan error, 10)
	app := New(Options{Name: "Notes", ErrorHandler: func(err error) { problems <- err }})

	started, attached := make(chan struct{}, 1), make(chan string, 2)
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*ApplicationEvent) { started <- struct{}{} })
	var order []string
	content := func(name string) *NativeContentOptions {
		return &NativeContentOptions{
			Attach: func(*WebviewWindow) error { attached <- name; return nil },
			Close:  func(done func()) { order = append(order, name+" stopped"); go done() },
		}
	}
	page := app.Window.NewWithOptions(WebviewWindowOptions{Title: "Notes", NativeContent: content("first")})
	app.Window.NewWithOptions(WebviewWindowOptions{Title: "More", NativeContent: content("second")})
	app.OnShutdown(func() { order = append(order, "shut down") })
	seen := make(chan string, 10)
	for name, event := range map[string]events.WindowEventType{
		"hidden": events.Common.WindowHide, "shown": events.Common.WindowShow, "resized": events.Common.WindowDidResize,
	} {
		page.OnWindowEvent(event, func(*WindowEvent) { seen <- name })
	}

	ended := make(chan error, 1)
	go func() { ended <- app.Run() }()
	soon(t, "start", started)
	if got := soon(t, "window", attached); got != "first" {
		t.Fatalf("the %s window has the page", got)
	}
	if err := soon(t, "word of the second window", problems); !strings.Contains(err.Error(), errOnePage.Error()) {
		t.Fatalf("the second window failed with %v", err)
	}
	if got := document.Get("title").String(); got != "Notes" {
		t.Errorf("the page is called %q", got)
	}
	if width, height := page.Size(); width != 800 || height != 600 {
		t.Errorf("the window is %d by %d", width, height)
	}
	if got := app.impl.getCurrentWindowID(); got != page.ID() {
		t.Errorf("window %d is current", got)
	}

	tell := func(target js.Value, event, want string) {
		t.Helper()
		target.Call("dispatchEvent", js.Global().Get("Event").New(event))
		if got := soon(t, want, seen); got != want {
			t.Errorf("%s was heard as %s", event, got)
		}
	}
	document.Set("visibilityState", "hidden")
	tell(document, "visibilitychange", "hidden")
	document.Set("visibilityState", "visible")
	tell(document, "visibilitychange", "shown")
	tell(window, "resize", "resized")

	// Closing its one window ends the application, once the window has stopped drawing.
	page.Close()
	if err := soon(t, "end", ended); err != nil {
		t.Errorf("Run returned %v", err)
	}
	// The second was closed as it was refused.
	if got := strings.Join(order, ", "); got != "second stopped, first stopped, shut down" {
		t.Errorf("ended with %s", got)
	}
	window.Call("dispatchEvent", js.Global().Get("Event").New("resize"))
	select {
	case got := <-seen:
		t.Errorf("%s after the end", got)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestAwaitReportsWhyAPromiseFailed(t *testing.T) {
	promise := js.Global().Get("Promise")
	if value, err := await(promise.Call("resolve", "yes")); err != nil || value.String() != "yes" {
		t.Errorf("got %v, %v", value, err)
	}
	if _, err := await(promise.Call("reject", "not allowed")); err == nil || err.Error() != "not allowed" {
		t.Errorf("got %v", err)
	}
}

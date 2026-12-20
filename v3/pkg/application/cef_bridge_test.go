//go:build cef && !server

package application

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// servedPage runs an HTML body through a response, and returns the response and
// what the browser gets.
func servedPage(body string) (*cefResponseWriter, string) {
	rw := newCefResponseWriter(http.MethodGet, nil)
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	rw.Header().Set("Content-Length", strconv.Itoa(len(body)))
	_, _ = rw.Write([]byte(body))
	rw.finish()
	return rw, string(rw.body)
}

// The bridge has to be running before the page's own JavaScript is evaluated,
// because the Wails runtime picks its transport once, at module scope, and
// keeps whatever it found. Inside <head> is early enough; anywhere after the
// application's own script tag is not.
func TestBridgeIsInjectedAtTheTopOfTheHead(t *testing.T) {
	rw, out := servedPage(`<!DOCTYPE html><html><head><title>x</title></head><body><script type="module" src="/main.js"></script></body></html>`)
	at := strings.Index(out, cefBridgeTag)
	if at < 0 {
		t.Fatalf("the bridge was not injected: %s", out)
	}
	if before := out[:at]; !strings.HasSuffix(before, "<head>") {
		t.Errorf("the bridge was not injected at the top of the head, but after %q", before)
	}
	if at > strings.Index(out, "/main.js") {
		t.Error("the bridge was injected after the page's own script, so the runtime will have chosen its transport already")
	}
	if got := rw.sent.Get("Content-Length"); got != strconv.Itoa(len(out)) {
		t.Errorf("Content-Length is %s, but the body is %d bytes long", got, len(out))
	}
}

// A deferred or module script would not run until parsing had finished, which
// is also when the application's own bundle runs - and the order between them
// is then no longer guaranteed.
func TestBridgeTagBlocksParsing(t *testing.T) {
	for _, attr := range []string{"defer", "async", "type=\"module\""} {
		if strings.Contains(cefBridgeTag, attr) {
			t.Errorf("the bridge tag is marked %s, so it is no longer guaranteed to run before the page's own scripts", attr)
		}
	}
}

func TestBridgeIsInjectedWithoutAHead(t *testing.T) {
	for body, want := range map[string]string{
		`<html><body>hello</body></html>`:       `<html>` + cefBridgeTag,
		`hello`:                                 cefBridgeTag,
		`<html><header class="x">a</header>`:    `<html>` + cefBridgeTag,
		"<!doctype html>\n<title>x</title><p>a": `<!doctype html>` + cefBridgeTag,
	} {
		if _, out := servedPage(body); !strings.HasPrefix(out, want) {
			t.Errorf("%s: the page starts %s, not %s", body, out, want)
		}
	}
}

func TestBridgeIsNotInjectedIntoOtherContent(t *testing.T) {
	rw := newCefResponseWriter(http.MethodGet, nil)
	rw.Header().Set("Content-Type", "application/javascript")
	_, _ = rw.Write([]byte(`const head = "<head>";`))
	rw.finish()
	if strings.Contains(string(rw.body), cefBridgePath) {
		t.Error("the bridge was injected into a script, which would break it")
	}
}

// Splicing a string into a compressed body corrupts it, and the page then
// fails to load at all rather than merely missing the bridge.
func TestBridgeIsNotInjectedIntoAnEncodedBody(t *testing.T) {
	rw := newCefResponseWriter(http.MethodGet, nil)
	rw.Header().Set("Content-Type", "text/html")
	rw.Header().Set("Content-Encoding", "gzip")
	const body = `<html><head></head></html>`
	_, _ = rw.Write([]byte(body))
	rw.finish()
	if string(rw.body) != body {
		t.Error("an encoded body was rewritten, which corrupts it")
	}
}

func TestBridgeScriptIsServed(t *testing.T) {
	rw := newCefResponseWriter(http.MethodGet, nil)
	if !serveCefBridge(rw, httptest.NewRequest(http.MethodGet, cefBridgePath, nil)) {
		t.Fatal("the bridge script was not served, so the tag injected into every page 404s")
	}
	body := string(rw.body)
	if !strings.Contains(body, cefInvokePath) || !strings.Contains(body, cefWindowIDHeader) {
		t.Error("the bridge script does not post to the invoke endpoint")
	}
	if !strings.Contains(body, "messageHandlers") {
		t.Error("the bridge script does not install the transport the runtime looks for")
	}
}

// A message from the page has to reach the window that sent it, not merely
// some window: an application with two windows would otherwise drag the wrong
// one.
func TestInvokeIsRoutedToTheWindowThatSentIt(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, cefInvokePath, strings.NewReader("wails:drag"))
	req.Header.Set(cefWindowIDHeader, "7")

	rw := newCefResponseWriter(http.MethodGet, nil)
	if !serveCefBridge(rw, req) {
		t.Fatal("the invoke endpoint was not handled, so it fell through to the asset server")
	}

	select {
	case msg := <-windowMessageBuffer:
		if msg.windowId != 7 {
			t.Errorf("the message was delivered to window %d, not window 7", msg.windowId)
		}
		if msg.message != "wails:drag" {
			t.Errorf("the message was %q, not %q", msg.message, "wails:drag")
		}
	case <-time.After(time.Second):
		t.Fatal("no message was delivered")
	}
}

func TestInvokeWithoutAWindowIsRejected(t *testing.T) {
	for _, id := range []string{"", "0", "not-a-number"} {
		req := httptest.NewRequest(http.MethodPost, cefInvokePath, strings.NewReader("wails:drag"))
		if id != "" {
			req.Header.Set(cefWindowIDHeader, id)
		}
		rw := newCefResponseWriter(http.MethodGet, nil)
		serveCefBridge(rw, req)
		if rw.status != http.StatusBadRequest {
			t.Errorf("a message from window id %q was accepted with status %d", id, rw.status)
		}
		select {
		case msg := <-windowMessageBuffer:
			t.Errorf("a message from window id %q was delivered to window %d", id, msg.windowId)
		default:
		}
	}
}

// Chromium withholds the bytes of a Blob, File or stream body. The page script
// must be on every page to send them another way.
func TestBridgeScriptSendsBlobBodiesAsBytes(t *testing.T) {
	rw := newCefResponseWriter(http.MethodGet, nil)
	serveCefBridge(rw, httptest.NewRequest(http.MethodGet, cefBridgePath, nil))
	if !strings.HasPrefix(string(rw.body), cefBodyJS) {
		t.Error("the script that converts request bodies is not served to the page")
	}
}

func TestIncompleteBodyIsRefused(t *testing.T) {
	rw := newCefResponseWriter(http.MethodGet, nil)
	refuseIncompleteCefBody(rw)
	if rw.status != http.StatusNotImplemented {
		t.Errorf("a body that did not arrive was answered with status %d, so the page cannot tell that it was lost", rw.status)
	}
}

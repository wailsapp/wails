//go:build cef

package application

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// The Wails JavaScript runtime sends messages to the host with invoke(), and
// it chooses how to send them once, when the module is first evaluated, by
// looking for WebView2's chrome.webview or WKWebView's
// webkit.messageHandlers. CEF publishes neither, so invoke() is a no-op there
// and everything that travels that way is lost - window dragging above all,
// which is the only way a frameless window can be moved.
//
// The runtime cannot be fixed at source for this: applications bundle it from
// npm into their own JavaScript, so whichever version was published is the
// version that runs. The host provides the surface the runtime looks for
// instead. A small script is injected into every HTML document served over
// wails://, early enough to have run before the bundle is evaluated, and it
// posts messages back through the same in-process channel that serves the
// assets. Nothing is bound to a socket.
const (
	cefBridgePath     = "/wails/cef/bridge.js"
	cefInvokePath     = "/wails/cef/invoke"
	cefWindowIDHeader = "x-wails-cef-window"
)

// cefBridgeJS installs the transport. It reads the window id when a message is
// sent rather than when it loads, because the id is published once the document
// has finished loading - long before anything can be dragged. A message sent
// before then, which in practice means from an inline script while the document
// is still parsing, has no window to be delivered to and is refused.
var cefBridgeJS = fmt.Sprintf(`(function () {
    var w = window;
    if (w.chrome && w.chrome.webview && w.chrome.webview.postMessage) { return; }
    if (w.webkit && w.webkit.messageHandlers && w.webkit.messageHandlers.external) { return; }
    function post(message) {
        var headers = {};
        headers[%q] = String((w._wails && w._wails.cefWindowID) || 0);
        fetch(%q, {
            method: "POST",
            headers: headers,
            body: typeof message === "string" ? message : JSON.stringify(message)
        }).catch(function () {});
    }
%s
})();
`, cefWindowIDHeader, cefInvokePath, cefBridgeInstall)

// cefBridgeTag is a classic script, so the browser fetches and runs it while
// the document is still being parsed. Module scripts - which is what a bundled
// frontend is - are deferred until parsing has finished, so this has always
// run by the time the runtime picks its transport.
const cefBridgeTag = `<script src="` + cefBridgePath + `"></script>`

var (
	cefHeadOpen = regexp.MustCompile(`(?i)<head[^>]*>`)
	cefHTMLOpen = regexp.MustCompile(`(?i)<html[^>]*>`)
)

// serveCefBridge answers the two requests the bridge makes for itself,
// reporting whether it handled the request. Neither reaches the asset server.
func serveCefBridge(rw *cefResponseWriter, req *http.Request) bool {
	switch req.URL.Path {
	case cefBridgePath:
		rw.header.Set("Content-Type", "text/javascript")
		rw.header.Set("Content-Length", strconv.Itoa(len(cefBridgeJS)))
		rw.WriteHeader(http.StatusOK)
		_, _ = rw.Write([]byte(cefBridgeJS))
		return true
	case cefInvokePath:
		handleCefInvoke(rw, req)
		return true
	}
	return false
}

// handleCefInvoke forwards a message from the page to the window that sent it,
// on the same channel every other backend uses.
func handleCefInvoke(rw *cefResponseWriter, req *http.Request) {
	body, err := io.ReadAll(req.Body)
	if err != nil || len(body) == 0 {
		rw.WriteHeader(http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseUint(req.Header.Get(cefWindowIDHeader), 10, 64)
	if err != nil || id == 0 {
		// The document has not been told its window id yet, which only
		// happens before it has finished loading.
		rw.WriteHeader(http.StatusBadRequest)
		return
	}
	windowMessageBuffer <- &windowMessage{windowId: uint(id), message: string(body)}
	rw.WriteHeader(http.StatusNoContent)
}

// injectCefBridge adds the bridge script to an HTML response.
func injectCefBridge(rw *cefResponseWriter) {
	if !strings.Contains(strings.ToLower(rw.header.Get("Content-Type")), "text/html") {
		return
	}
	// Inserting into an encoded body would corrupt it.
	if rw.header.Get("Content-Encoding") != "" {
		return
	}

	body := rw.body.Bytes()
	at := 0
	if m := cefHeadOpen.FindIndex(body); m != nil {
		at = m[1]
	} else if m := cefHTMLOpen.FindIndex(body); m != nil {
		at = m[1]
	}

	out := make([]byte, 0, len(body)+len(cefBridgeTag))
	out = append(out, body[:at]...)
	out = append(out, cefBridgeTag...)
	out = append(out, body[at:]...)

	rw.body.Reset()
	rw.body.Write(out)
	if rw.header.Get("Content-Length") != "" {
		rw.header.Set("Content-Length", strconv.Itoa(len(out)))
	}
}

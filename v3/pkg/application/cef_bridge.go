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

// cefBodyJS makes Blob, File, FormData and stream request bodies reach the
// application.
//
// Chromium keeps those bodies outside the browser process and sends only a
// reference to them, so the resource handler that serves wails:// gets a body
// with nothing in it. Plain bytes do arrive. The script reads such a body in
// the page and sends the bytes instead, with the Content-Type that the browser
// would have set. Requests to other origins are not touched.
//
// XMLHttpRequest.send has to return at once, so there the request starts a
// moment later, when the bytes are ready. A synchronous XMLHttpRequest, a
// worker and a plain HTML form with a file cannot be handled here.
// refuseIncompleteCefBody answers those. Chromium itself refuses
// navigator.sendBeacon on a wails:// page.
const cefBodyJS = `(function () {
    var w = window;
    var nativeFetch = w.fetch;
    function tag(value) { return Object.prototype.toString.call(value).slice(8, -1); }
    function needsBytes(body) {
        var t = tag(body);
        return t === "Blob" || t === "File" || t === "FormData" || t === "ReadableStream";
    }
    function isOurs(url) {
        try {
            var u = new URL(url, document.baseURI);
            return u.protocol === w.location.protocol && u.host === w.location.host;
        } catch (e) { return false; }
    }
    // source is a Response or a Request. Aborting the signal stops the read, so
    // a stream that never ends can still be cancelled.
    function read(source, signal) {
        return new Promise(function (resolve, reject) {
            if (signal && signal.aborted) { reject(signal.reason); return; }
            var reader = source.body.getReader(), chunks = [];
            function stop() { reject(signal.reason); reader.cancel(signal.reason).catch(function () {}); }
            function done() { if (signal) { signal.removeEventListener("abort", stop); } }
            if (signal) { signal.addEventListener("abort", stop); }
            (function next() {
                reader.read().then(function (part) {
                    if (!part.done) { chunks.push(part.value); next(); return; }
                    done();
                    new Blob(chunks).arrayBuffer().then(resolve, reject);
                }).catch(function (e) { done(); reject(e); });
            })();
        });
    }
    function toBytes(body, signal) {
        var r = new Response(body);
        return read(r, signal).then(function (bytes) {
            return { bytes: bytes, type: r.headers.get("content-type") };
        });
    }

    w.fetch = function (input, init) {
        var isRequest = tag(input) === "Request";
        if (!isOurs(isRequest ? input.url : input)) { return nativeFetch.apply(w, arguments); }
        var body = init && init.body;
        var signal = init && "signal" in init ? init.signal : (isRequest ? input.signal : null);
        if (body != null) {
            if (!needsBytes(body)) { return nativeFetch.apply(w, arguments); }
            return toBytes(body, signal).then(function (r) {
                var headers = new Headers(init.headers || (isRequest ? input.headers : undefined));
                if (r.type && !headers.has("content-type")) { headers.set("content-type", r.type); }
                return nativeFetch.call(w, input, Object.assign({}, init, { body: r.bytes, headers: headers }));
            });
        }
        if (isRequest && input.body && !input.bodyUsed) {
            return read(input, signal).then(function (bytes) {
                // Any option makes the browser drop the referrer settings of the Request.
                var kept = init || { referrer: input.referrer, referrerPolicy: input.referrerPolicy };
                return nativeFetch.call(w, input, Object.assign({}, kept, { body: bytes }));
            });
        }
        return nativeFetch.apply(w, arguments);
    };

    var xhr = w.XMLHttpRequest.prototype;
    var open = xhr.open, send = xhr.send, setHeader = xhr.setRequestHeader, abort = xhr.abort;
    var requests = new WeakMap();
    // Ends a request that was never passed to the browser, with the states and
    // events the browser would have produced. The real readyState cannot be set,
    // so it is covered until the next open.
    function finish(self, request, type, state) {
        function cover(value) {
            Object.defineProperty(self, "readyState", { value: value, configurable: true });
        }
        request.pending = false;
        request.ended = true;
        cover(4);
        self.dispatchEvent(new Event("readystatechange"));
        [self.upload, self].forEach(function (target) {
            target.dispatchEvent(new ProgressEvent(type));
            target.dispatchEvent(new ProgressEvent("loadend"));
        });
        // A listener may have opened the object again.
        if (requests.get(self) === request) { cover(state); }
    }
    xhr.open = function (method, url, async) {
        delete this.readyState;
        var result = open.apply(this, arguments);
        requests.set(this, { url: url, sync: arguments.length > 2 && !async });
        return result;
    };
    xhr.setRequestHeader = function (name) {
        var result = setHeader.apply(this, arguments);
        var request = requests.get(this);
        if (request && String(name).toLowerCase() === "content-type") { request.typed = true; }
        return result;
    };
    xhr.send = function (body) {
        var self = this, request = requests.get(self);
        if (request && (request.pending || request.ended)) {
            throw new DOMException("The object's state must be OPENED.", "InvalidStateError");
        }
        // XMLHttpRequest does not take a stream. It sends the text of the object.
        if (!request || request.sync || !needsBytes(body) || tag(body) === "ReadableStream" || !isOurs(request.url)) {
            return send.apply(self, arguments);
        }
        request.pending = true;
        toBytes(body).then(function (r) {
            // open or abort was called while the body was being read.
            if (requests.get(self) !== request || !request.pending) { return; }
            request.pending = false;
            if (r.type && !request.typed) { setHeader.call(self, "content-type", r.type); }
            send.call(self, r.bytes);
        }, function () {
            if (requests.get(self) !== request || !request.pending) { return; }
            finish(self, request, "error", 4);
        });
    };
    xhr.abort = function () {
        var request = requests.get(this);
        if (request && request.pending) { finish(this, request, "abort", 0); return; }
        return abort.apply(this, arguments);
    };
})();
`

// refuseIncompleteCefBody answers a request whose body Chromium did not pass
// on. The handler is not called: it would see an empty or partial upload and
// could store it as if it were complete.
func refuseIncompleteCefBody(rw *cefResponseWriter) {
	rw.header.Set("Content-Type", "text/plain; charset=utf-8")
	rw.WriteHeader(http.StatusNotImplemented)
	_, _ = io.WriteString(rw, "A CEF build cannot read this request body. Send the data as an ArrayBuffer or a string.\n")
}

// cefBridgeJS installs the transport. It reads the window id when a message is
// sent rather than when it loads, because the id is published once the document
// has finished loading - long before anything can be dragged. A message sent
// before then, which in practice means from an inline script while the document
// is still parsing, has no window to be delivered to and is refused.
var cefBridgeJS = cefBodyJS + fmt.Sprintf(`(function () {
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

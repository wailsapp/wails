//go:build !ios && !android

package application

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
	"github.com/wailsapp/wails/v3/internal/assetserver/webview"
)

type ipcZeros struct{}

func (ipcZeros) Read(p []byte) (int, error) { clear(p); return len(p), nil }

type ipcBrokenReader struct{}

func (ipcBrokenReader) Read([]byte) (int, error) { return 0, errors.New("broken pipe") }

func TestHeadlessIPCTransportRequests(t *testing.T) {
	c, _ := newIPC(t)
	named := []string{webViewRequestHeaderWindowName, "main"}
	post := func(body string, headers ...string) ipcReply { return c.do(ipcRequest(body, headers...)) }
	query := func(q string) ipcReply {
		req := httptest.NewRequest(http.MethodPost, "/wails/runtime?"+q, nil)
		req.Header.Set(named[0], named[1])
		return c.do(req)
	}
	broken := httptest.NewRequest(http.MethodPost, "/wails/runtime", ipcBrokenReader{})
	huge := httptest.NewRequest(http.MethodPost, "/wails/runtime", io.LimitReader(ipcZeros{}, int64(maxRuntimeBodyBytes)+1))
	passthrough := c.do(httptest.NewRequest(http.MethodGet, "/wails/runtime/x", nil))

	c.h.snapshot("ipc/transport_requests", map[string]ipcReply{
		"not json":          post(`{`, named...),
		"missing object":    post(`{"method":0}`, named...),
		"missing method":    post(`{"object":8}`, named...),
		"null object":       post(`{"object":null,"method":0}`, named...),
		"string object":     post(`{"object":"8","method":0}`, named...),
		"empty body":        post(``, named...),
		"bad window id":     post(ipcBody(systemRequest, SystemIsDarkMode, ""), webViewRequestHeaderWindowId, "x"),
		"window id too big": post(ipcBody(systemRequest, SystemIsDarkMode, ""), webViewRequestHeaderWindowId, "4294967296"),
		"query":             query(`object=1&method=0&args=%7B%22text%22%3A%22q%22%7D`),
		"query bad numbers": query(`object=a&method=b`),
		"query bad method":  query(`object=1&method=b`),
		"query bad args":    query(`object=1&method=0&args=%7B`),
		"read error":        c.do(broken),
		"too large":         c.do(huge),
		"other path":        passthrough,
	})

	if got := c.transport.JSClient(); got != nil {
		t.Errorf("JSClient = %q", got)
	}
}

func TestHeadlessIPCTransportChunks(t *testing.T) {
	c, _ := newIPC(t)
	body := ipcBody(clipboardRequest, ClipboardSetText, `{"text":"chunked"}`)
	chunk := func(id, index, total string, data io.Reader) ipcReply {
		req := httptest.NewRequest(http.MethodPost, "/wails/runtime", data)
		req.Header.Set(webViewRequestHeaderWindowName, "main")
		req.Header.Set(chunkIDHeader, id)
		req.Header.Set(chunkIndexHeader, index)
		req.Header.Set(chunkTotalHeader, total)
		return c.do(req)
	}
	part := func(s string) io.Reader { return strings.NewReader(s) }

	replies := []ipcReply{
		chunk("a", "2", "3", part(body[20:])),
		chunk("a", "0", "3", part(body[:10])),
		chunk("a", "0", "3", part(body[:10])), // a repeated chunk replaces the first
		chunk("a", "1", "3", part(body[10:20])),
		chunk("b", "0", "0", part("")),
		chunk("b", "0", "x", part("")),
		chunk("b", "0", strconv.Itoa(maxChunkTotal+1), part("")),
		chunk("b", "-1", "2", part("")),
		chunk("b", "2", "2", part("")),
		chunk("b", "x", "2", part("")),
		chunk("c", "0", "2", part("x")),
		chunk("c", "1", "3", part("y")),
		chunk("d", "0", "2", io.LimitReader(ipcZeros{}, maxChunkBodyBytes+1)),
		chunk("e", "0", "2", ipcBrokenReader{}),
	}
	c.h.snapshot("ipc/transport_chunks", replies)

	// Every chunk is within its own limit but the assembled body is not. The
	// size counts repeated deliveries of one index too.
	oneMiB := bytes.Repeat([]byte("a"), maxChunkBodyBytes)
	var last ipcReply
	sent := 0
	for ; sent <= maxAssembledBytes/maxChunkBodyBytes; sent++ {
		last = chunk("big", "0", "2", bytes.NewReader(oneMiB))
		if last.Status != http.StatusOK {
			break
		}
	}
	if sent != maxAssembledBytes/maxChunkBodyBytes || last.Body != "Invalid runtime call: assembled body too large" {
		t.Errorf("after %d chunks: %+v", sent, last)
	}
	leftover := []string{}
	c.transport.chunkStore.Range(func(k, _ any) bool {
		leftover = append(leftover, k.(string))
		return true
	})
	if len(leftover) != 0 {
		t.Errorf("chunk sets retained: %v", leftover)
	}
}

func TestHeadlessIPCTransportChunkExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		transport := NewHTTPTransport()
		for range 2 { // a second Start reuses the running janitor
			if err := transport.Start(context.Background(), NewMessageProcessor(nil)); err != nil {
				t.Fatal(err)
			}
		}
		transport.chunkStore.Store("old", &pendingChunks{createdAt: time.Now()})
		present := func() bool { _, ok := transport.chunkStore.Load("old"); return ok }

		time.Sleep(chunkTTL)
		synctest.Wait()
		if !present() {
			t.Error("expired too early")
		}
		time.Sleep(10 * time.Second)
		synctest.Wait()
		if present() {
			t.Error("not expired")
		}
		for range 2 {
			if err := transport.Stop(); err != nil {
				t.Fatal(err)
			}
		}
	})
}

type ipcFailingWriter struct{ header http.Header }

func (w ipcFailingWriter) Header() http.Header     { return w.header }
func (ipcFailingWriter) Write([]byte) (int, error) { return 0, errors.New("gone") }
func (ipcFailingWriter) WriteHeader(int)           {}

func TestHeadlessIPCTransportResponses(t *testing.T) {
	newIPC(t)
	var transport *HTTPTransport
	var log bytes.Buffer
	transport = NewHTTPTransport(HTTPTransportWithLogger(slog.New(slog.NewTextHandler(&log, nil))))

	record := func(write func(assethttp.ResponseWriter)) ipcReply {
		rw := httptest.NewRecorder()
		write(testAssetRW(rw))
		return ipcDecode(rw)
	}
	assertSnapshot(t, "ipc/transport_responses", map[string]ipcReply{
		"nil":                record(func(w assethttp.ResponseWriter) { transport.json(w, nil) }),
		"unmarshalable":      record(func(w assethttp.ResponseWriter) { transport.json(w, make(chan int)) }),
		"plain error":        record(func(w assethttp.ResponseWriter) { transport.httpError(w, errors.New("plain")) }),
		"call error":         record(func(w assethttp.ResponseWriter) { transport.httpError(w, &CallError{Message: "m", Kind: RuntimeError}) }),
		"unmarshalable call": record(func(w assethttp.ResponseWriter) { transport.httpError(w, &CallError{Message: "m", Cause: make(chan int)}) }),
	})

	log.Reset()
	failing := testAssetRW(ipcFailingWriter{http.Header{}})
	transport.text(failing, "x")
	transport.json(failing, 1)
	transport.httpError(failing, errors.New("e"))
	for _, want := range []string{"Unable to write json payload", "Unable to write error response"} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("log is missing %q: %s", want, log.String())
		}
	}
}

// ipcJSTransport is a transport that provides a client script, receives the
// asset handler and takes event delivery over.
type ipcJSTransport struct {
	nullTransport
	assets http.Handler
	events []string
}

func (t *ipcJSTransport) JSClient() []byte                 { return []byte("// client") }
func (t *ipcJSTransport) ServeAssets(h http.Handler) error { t.assets = h; return nil }
func (t *ipcJSTransport) DispatchWailsEvent(event *CustomEvent) {
	t.events = append(t.events, event.Name)
}

func ipcGet(h http.Handler, method, path string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	return rw
}

func TestHeadlessIPCAssetRoutes(t *testing.T) {
	transport := &ipcJSTransport{}
	h := newHarness(t, func(o *Options) {
		o.Transport = transport
		o.Assets.Handler = http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			_, _ = rw.Write([]byte("user " + req.URL.Path))
		})
		o.Assets.Middleware = func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
				rw.Header().Set("X-Middleware", "yes")
				next.ServeHTTP(rw, req)
			})
		}
	})
	if transport.assets == nil {
		t.Fatal("ServeAssets was not called")
	}
	if len(h.app.wailsEventListeners) != 1 || h.app.wailsEventListeners[0] != WailsEventListener(transport) {
		t.Errorf("event transport not wired: %T", h.app.wailsEventListeners)
	}

	routes := map[string]any{}
	for _, path := range []string{"/wails/transport.js", "/wails/custom.js", "/wails/eventpayload/x", "/wails/stream/x", "/app.js", "/wails/runtime"} {
		rw := ipcGet(transport.assets, http.MethodGet, path)
		routes[path] = map[string]any{
			"status": rw.Code, "body": rw.Body.String(),
			"contentType": rw.Header().Get("Content-Type"), "middleware": rw.Header().Get("X-Middleware"),
		}
	}
	h.snapshot("ipc/asset_routes", routes)

	runtimeJS := ipcGet(transport.assets, http.MethodGet, "/wails/runtime.js")
	if runtimeJS.Code != 200 || !bytes.Equal(runtimeJS.Body.Bytes(), runtimeJSWithPrelude()) {
		t.Errorf("runtime.js: %d, %d bytes", runtimeJS.Code, runtimeJS.Body.Len())
	}
}

// The default transport mounts the runtime endpoint on the asset server.
func TestHeadlessIPCDefaultTransport(t *testing.T) {
	h := newHarness(t, func(o *Options) { o.Transport = nil })
	h.app.wailsEventListeners = nil
	h.window(WebviewWindowOptions{Name: "main"})
	h.plat.DarkMode = true
	rw := httptest.NewRecorder()
	h.app.assets.ServeHTTP(rw, ipcRequest(ipcBody(systemRequest, SystemIsDarkMode, ""), webViewRequestHeaderWindowName, "main"))
	if rw.Code != 200 || rw.Body.String() != "true" {
		t.Errorf("%d %q", rw.Code, rw.Body.String())
	}
}

type ipcAssetRequest struct {
	url, method string
	body        string
	headerErr   error
	response    *ipcResponseWriter
	closed      chan struct{}
}

func (r *ipcAssetRequest) URL() (string, error)    { return r.url, nil }
func (r *ipcAssetRequest) Method() (string, error) { return r.method, nil }
func (r *ipcAssetRequest) Header() (assethttp.Header, error) {
	if r.headerErr != nil {
		return nil, r.headerErr
	}
	return assethttp.Header{"X-Test": {"1"}}, nil
}
func (r *ipcAssetRequest) Body() (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader(r.body)), nil
}
func (r *ipcAssetRequest) Response() webview.ResponseWriter { return r.response }
func (r *ipcAssetRequest) Close() error                     { close(r.closed); return nil }

type ipcResponseWriter struct {
	*testRecorderWebViewResponse
}

func newIPCResponseWriter() *ipcResponseWriter {
	return &ipcResponseWriter{newTestRecorderWebViewResponse()}
}

func TestHeadlessIPCWebViewRequest(t *testing.T) {
	h := newHarness(t, func(o *Options) { o.Transport = nil })
	h.app.wailsEventListeners = nil
	h.window(WebviewWindowOptions{Name: "main"})
	second := h.window(WebviewWindowOptions{Name: "second"})

	request := &ipcAssetRequest{
		url: "wails://localhost/wails/runtime", method: http.MethodPost,
		body:     ipcBody(windowRequest, WindowName, ""),
		response: newIPCResponseWriter(),
		closed:   make(chan struct{}),
	}
	wrapped := &webViewAssetRequest{Request: request, windowId: second.ID(), windowName: "second"}

	headers, err := wrapped.Header()
	if err != nil {
		t.Fatal(err)
	}
	url, _ := wrapped.URL()
	method, _ := wrapped.Method()
	body, _ := wrapped.Body()
	h.snapshot("ipc/webview_request", map[string]any{
		"url": url, "method": method, "headers": headers, "body": ipcRead(t, body),
		"response is passed through": wrapped.Response() == request.Response(),
	})
	if wrapped.Context() != nil {
		t.Error("unexpected context")
	}

	h.app.handleWebViewRequest(wrapped)
	ipcWait(t, request.closed)
	if got := request.response.rec.Body.String(); got != "second" {
		t.Errorf("routed to %q (status %d)", got, request.response.rec.Code)
	}

	unnamed := &webViewAssetRequest{Request: request, windowId: 3}
	headers, _ = unnamed.Header()
	if _, ok := headers["X-Wails-Window-Name"]; ok || headers.Get(webViewRequestHeaderWindowId) != "3" {
		t.Errorf("headers = %v", headers)
	}
	request.headerErr = errors.New("no headers")
	if _, err := unnamed.Header(); err == nil {
		t.Error("header error lost")
	}
	request.closed = make(chan struct{})
	if err := unnamed.Close(); err != nil {
		t.Error(err)
	}
}

var ipcPayloadID = regexp.MustCompile(`/wails/eventpayload/[0-9a-f]{32}`)

func ipcMaskIDs(calls []string) []string {
	for i := range calls {
		calls[i] = ipcPayloadID.ReplaceAllString(calls[i], "/wails/eventpayload/<id>")
	}
	return calls
}

// The JavaScript evaluated to deliver events, and the endpoint serving the
// payloads that are too large to be inlined.
func TestHeadlessIPCEventDelivery(t *testing.T) {
	h := newHarness(t)
	w := h.window(WebviewWindowOptions{Name: "main"})
	transport := &EventIPCTransport{app: h.app}

	// Until the page's runtime has loaded, the script is only queued.
	transport.DispatchWailsEvent(&CustomEvent{Name: "early"})
	if calls := h.rec.Take(); len(calls) != 0 || len(w.pendingJS) != 1 {
		t.Errorf("before load: calls %v, pending %v", calls, w.pendingJS)
	}
	loaded := func(window *WebviewWindow) {
		window.pendingJSMutex.Lock()
		defer window.pendingJSMutex.Unlock()
		window.runtimeLoaded = true
		window.pendingJS = nil
	}
	loaded(w)

	transport.DispatchWailsEvent(&CustomEvent{Name: "small", Data: map[string]any{"a": "</script>\u2028"}, Sender: "main"})
	small := h.rec.Take()

	large := &CustomEvent{Name: "large", Data: strings.Repeat("x", maxInlineEventPayload)}
	transport.DispatchWailsEvent(large)
	calls := h.rec.Take()
	if len(calls) != 1 {
		t.Fatalf("calls: %v", calls)
	}
	path := ipcPayloadID.FindString(calls[0])
	if path == "" {
		t.Fatalf("no payload path in %s", calls[0])
	}
	h.snapshot("ipc/event_delivery", map[string]any{"small": small, "large": ipcMaskIDs(calls)})

	other := strconv.Itoa(int(w.ID()) + 1)
	own := strconv.Itoa(int(w.ID()))
	statuses := map[string]any{}
	get := func(name, method, path string, headers ...string) *httptest.ResponseRecorder {
		rw := ipcGet(h.app.assets, method, path, headers...)
		statuses[name] = map[string]any{"status": rw.Code, "headers": rw.Header()}
		return rw
	}
	get("post", http.MethodPost, path)
	get("short id", http.MethodGet, eventPayloadPath+"abc")
	get("non-hex id", http.MethodGet, eventPayloadPath+strings.Repeat("g", eventPayloadIDLen))
	get("unknown id", http.MethodGet, eventPayloadPath+strings.Repeat("0", eventPayloadIDLen))
	get("other window", http.MethodGet, path, webViewRequestHeaderWindowId, other)
	served := get("owner", http.MethodGet, path, webViewRequestHeaderWindowId, own)
	get("second fetch", http.MethodGet, path, webViewRequestHeaderWindowId, own)
	if served.Body.String() != large.ToJSON() {
		t.Errorf("served %d bytes", served.Body.Len())
	}

	// A request without a usable window id is not bound to a window.
	transport.DispatchWailsEvent(large)
	path = ipcPayloadID.FindString(h.rec.Take()[0])
	get("head with bad window id", http.MethodHead, path, webViewRequestHeaderWindowId, "junk")
	get("head consumed it", http.MethodGet, path)

	rw := httptest.NewRecorder()
	(&App{}).serveEventPayload(testAssetRW(rw), testAssetReq(httptest.NewRequest(http.MethodGet, path, nil)))
	statuses["no store"] = rw.Code
	h.snapshot("ipc/event_payload_http", statuses)

	// A full or closed store falls back to inlining.
	h.app.eventPayloads.bytes = eventPayloadStoreMaxBytes
	transport.DispatchWailsEvent(large)
	if calls := h.rec.Take(); len(calls) != 1 || ipcPayloadID.MatchString(calls[0]) {
		t.Error("full store: expected inline delivery")
	}
	h.app.eventPayloads.bytes = 0

	// A closed window queue reclaims the parked payload.
	w.eventQueueMu.Lock()
	w.eventQueueClosed = true
	w.eventQueueMu.Unlock()
	transport.DispatchWailsEvent(large)
	if n := len(h.app.eventPayloads.items); n != 0 || len(h.rec.Take()) != 0 {
		t.Errorf("%d payloads left", n)
	}
	w.eventQueueMu.Lock()
	w.eventQueueClosed = false
	w.eventQueueMu.Unlock()

	second := h.window(WebviewWindowOptions{Name: "second"})
	loaded(second)
	transport.DispatchWailsEvent(&CustomEvent{Name: "both"})
	all := h.rec.Take()
	slices.Sort(all)
	cancelled := &CustomEvent{Name: "cancelled"}
	cancelled.Cancel()
	transport.DispatchWailsEvent(cancelled)
	all = append(all, h.rec.Take()...)
	second.markAsDestroyed()
	transport.DispatchWailsEvent(&CustomEvent{Name: "after destroy"})
	all = append(all, h.rec.Take()...)
	h.snapshot("ipc/event_fanout", all)
}

func TestHeadlessIPCEventPayloadStore(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newEventPayloadStore()
		defer store.close()
		id, ok := store.put(1, []byte("abc"))
		if !ok || len(id) != eventPayloadIDLen || !isHexString(id) || isHexString("ABC") {
			t.Fatalf("put = %q %v", id, ok)
		}
		keep, _ := store.put(2, []byte("de"))
		if _, ok := store.put(1, make([]byte, eventPayloadStoreMaxBytes)); ok {
			t.Error("store accepted more than its cap")
		}
		held := func() (int, int) {
			store.mu.Lock()
			defer store.mu.Unlock()
			return len(store.items), store.bytes
		}
		store.dropWindow(1)
		if _, ok := store.take(id, 1); ok {
			t.Error("dropWindow left the payload")
		}
		if _, size := held(); size != 2 {
			t.Errorf("dropWindow: bytes=%d", size)
		}

		// A slow page can take any length of time to get to a payload (#6619).
		time.Sleep(24 * time.Hour)
		synctest.Wait()
		if data, ok := store.take(keep, 0); !ok || string(data) != "de" {
			t.Errorf("payload lost while waiting: %q %v", data, ok)
		}
		if n, size := held(); n != 0 || size != 0 || len(store.order) != 0 {
			t.Errorf("after take: %d items, %d bytes, %d windows", n, size, len(store.order))
		}

		// Fetching one discards the older ones a reloaded page left behind, for
		// that window only. A fetch that is refused discards nothing.
		stale, _ := store.put(1, []byte("a"))
		current, _ := store.put(1, []byte("bb"))
		next, _ := store.put(1, []byte("ccc"))
		elsewhere, _ := store.put(2, []byte("dddd"))
		if _, ok := store.take(current, 2); ok {
			t.Error("took another window's payload")
		}
		if n, _ := held(); n != 4 {
			t.Errorf("a refused fetch left %d payloads, want 4", n)
		}
		if _, ok := store.take(current, 1); !ok {
			t.Error("current payload missing")
		}
		if _, ok := store.take(stale, 1); ok {
			t.Error("stale payload kept")
		}
		if n, size := held(); n != 2 || size != 7 {
			t.Errorf("%d payloads, %d bytes left, want 2 and 7", n, size)
		}
		for id, window := range map[string]uint{next: 1, elsewhere: 2} {
			if _, ok := store.take(id, window); !ok {
				t.Error("a payload that was still wanted is gone")
			}
		}

		store.close()
		store.close()
		if _, ok := store.put(1, []byte("late")); ok {
			t.Error("closed store accepted a payload")
		}
	})
}

//go:build !ios && !android

package application

// Helpers for the IPC characterisation tests. Requests go through the real HTTP
// transport handler, so the snapshots record the bytes the frontend sees.

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

type ipcReply struct {
	Status      int      `json:"status"`
	ContentType string   `json:"contentType,omitempty"`
	Body        any      `json:"body"`
	Calls       []string `json:"calls,omitempty"`
}

type ipcClient struct {
	h         *harness
	transport *HTTPTransport
	handler   http.Handler
}

// newIPC builds a harness with one window named "main" and an HTTP transport
// handler wired to the application's message processor. Frontend event delivery
// is switched off: it is asynchronous and would make recorded calls racy.
func newIPC(t *testing.T, opts ...func(*Options)) (*ipcClient, *WebviewWindow) {
	t.Helper()
	h := newHarness(t, opts...)
	h.app.wailsEventListeners = nil
	w := h.window(WebviewWindowOptions{Name: "main"})
	return ipcClientFor(t, h), w
}

func ipcClientFor(t *testing.T, h *harness) *ipcClient {
	t.Helper()
	transport := NewHTTPTransport(HTTPTransportWithLogger(h.app.Logger))
	if err := transport.Start(h.app.ctx, h.app.messageProcessor); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = transport.Stop() })
	return &ipcClient{h: h, transport: transport, handler: transport.Handler()(http.NotFoundHandler())}
}

func (c *ipcClient) do(req *http.Request) ipcReply {
	rw := httptest.NewRecorder()
	c.handler.ServeHTTP(rw, req)
	reply := ipcDecode(rw)
	reply.Calls = c.h.rec.Take()
	return reply
}

func ipcDecode(rw *httptest.ResponseRecorder) ipcReply {
	reply := ipcReply{Status: rw.Code, ContentType: rw.Header().Get("Content-Type")}
	body := rw.Body.Bytes()
	var decoded any
	// Numbers are kept as written: as float64, large integers would be rounded.
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	isJSON := reply.ContentType == "application/json" && json.Valid(body) && decoder.Decode(&decoded) == nil
	// Only diagnostics are masked; a successful reply is recorded verbatim.
	failed := rw.Code != http.StatusOK
	switch {
	case isJSON && failed:
		reply.Body = ipcNormalise(decoded)
	case isJSON:
		reply.Body = decoded
	case failed:
		reply.Body = ipcNormaliseText(string(body))
	default:
		reply.Body = string(body)
	}
	return reply
}

// The text of encoding/json errors changes between Go releases, so it is not
// part of what these snapshots pin.
var ipcJSONError = regexp.MustCompile(`(invalid character|json: |unexpected end of JSON input|cannot unmarshal)(?s).*`)

func ipcNormaliseText(s string) string {
	return ipcJSONError.ReplaceAllString(s, "<json error>")
}

func ipcNormalise(v any) any {
	switch value := v.(type) {
	case string:
		return ipcNormaliseText(value)
	case []any:
		for i := range value {
			value[i] = ipcNormalise(value[i])
		}
	case map[string]any:
		if message, ok := value["message"].(string); ok && strings.Contains(message, "could not parse argument") {
			if _, ok := value["cause"]; ok {
				value["cause"] = "<json error cause>"
			}
		}
		for key := range value {
			value[key] = ipcNormalise(value[key])
		}
	}
	return v
}

func ipcRequest(body string, headers ...string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/wails/runtime", strings.NewReader(body))
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	return req
}

func ipcBody(object, method int, args string) string {
	body := `{"object":` + strconv.Itoa(object) + `,"method":` + strconv.Itoa(method)
	if args != "" {
		body += `,"args":` + args
	}
	return body + `}`
}

// call sends one runtime call from the window named "main".
func (c *ipcClient) call(object, method int, args string) ipcReply {
	return c.do(ipcRequest(ipcBody(object, method, args), webViewRequestHeaderWindowName, "main"))
}

type ipcCase struct {
	Name   string   `json:"name"`
	Method int      `json:"method"`
	Args   string   `json:"args,omitempty"`
	Reply  ipcReply `json:"reply"`
}

func (c *ipcClient) table(object int, cases []ipcCase) []ipcCase {
	for i := range cases {
		cases[i].Reply = c.call(object, cases[i].Method, cases[i].Args)
	}
	return cases
}

func ipcRead(t *testing.T, r io.Reader) string {
	t.Helper()
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

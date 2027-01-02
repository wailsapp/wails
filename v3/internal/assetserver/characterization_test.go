package assetserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
	"github.com/wailsapp/wails/v3/internal/assetserver/webview"
)

// scriptedRequest is a webview.Request whose accessors can each be made to fail.
type scriptedRequest struct {
	uri, method string
	header      assethttp.Header
	body        io.ReadCloser
	fail        string
	response    *scriptedResponse
	closed      chan struct{}
}

type scriptedResponse struct {
	assethttp.ResponseWriter
	rec       *httptest.ResponseRecorder
	finishErr error
}

func (r *scriptedResponse) Finish() error { return r.finishErr }
func (r *scriptedResponse) Code() int     { return r.rec.Code }
func (r *scriptedResponse) Flush()        { r.rec.Flush() }

func (r *scriptedRequest) err(name string) error {
	if r.fail == name {
		return errors.New(name + " failed")
	}
	return nil
}
func (r *scriptedRequest) URL() (string, error)               { return r.uri, r.err("url") }
func (r *scriptedRequest) Method() (string, error)            { return r.method, r.err("method") }
func (r *scriptedRequest) Header() (assethttp.Header, error)  { return r.header, r.err("header") }
func (r *scriptedRequest) Body() (io.ReadCloser, error)       { return r.body, r.err("body") }
func (r *scriptedRequest) Response() webview.ResponseWriter   { return r.response }
func (r *scriptedRequest) Close() error {
	defer close(r.closed)
	return r.err("close")
}

func scripted(uri string) *scriptedRequest {
	rec := httptest.NewRecorder()
	return &scriptedRequest{uri: uri, method: http.MethodGet, header: assethttp.Header{}, closed: make(chan struct{}),
		response: &scriptedResponse{ResponseWriter: wrapHTTPResponseWriter(rec), rec: rec}}
}

func TestWebViewRequestTranslationSnapshot(t *testing.T) {
	var logs strings.Builder
	server, err := NewAssetServer(&Options{
		Logger: slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelError, ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		}})),
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/silent" {
				return
			}
			body, _ := io.ReadAll(r.Body)
			fmt.Fprintf(w, "%s uri=%s host=%s remote=%s length=%d header=%q body=%q", r.Method, r.RequestURI, r.Host, r.RemoteAddr, r.ContentLength, r.Header.Get("Content-Length"), body)
		}),
	})
	require.NoError(t, err)
	server.ExpectedWebViewHost = "app.local"

	var out strings.Builder
	for _, tc := range []struct {
		name  string
		alter func(*scriptedRequest)
	}{
		{"plain", func(*scriptedRequest) {}},
		{"query and fragment", func(r *scriptedRequest) { r.uri = "http://app.local/a?b=1#c" }},
		{"unknown length body", func(r *scriptedRequest) { r.body = io.NopCloser(strings.NewReader("data")) }},
		{"declared length", func(r *scriptedRequest) {
			r.body = io.NopCloser(strings.NewReader("data"))
			r.header.Set("Content-Length", "4")
		}},
		{"host header", func(r *scriptedRequest) { r.header.Set("Host", "evil") }},
		{"wrong host", func(r *scriptedRequest) { r.uri = "http://other/a" }},
		{"wails scheme skips host check", func(r *scriptedRequest) { r.uri = "wails://localhost/a" }},
		{"silent handler", func(r *scriptedRequest) { r.uri = "http://app.local/silent" }},
		{"bad url", func(r *scriptedRequest) { r.uri = "http://[::1" }},
		{"bad method", func(r *scriptedRequest) { r.method = "a b" }},
		{"url error", func(r *scriptedRequest) { r.fail = "url" }},
		{"method error", func(r *scriptedRequest) { r.fail = "method" }},
		{"header error", func(r *scriptedRequest) { r.fail = "header" }},
		{"body error", func(r *scriptedRequest) { r.fail = "body" }},
		{"close error", func(r *scriptedRequest) { r.fail = "close" }},
		{"finish error", func(r *scriptedRequest) { r.response.finishErr = errors.New("finish failed") }},
	} {
		logs.Reset()
		request := scripted("http://app.local/a")
		tc.alter(request)
		server.processWebViewRequest(request)
		<-request.closed
		body := request.response.rec.Body.String()
		if strings.Contains(body, "parse ") {
			body = body[:strings.Index(body, "parse ")] + "parse ...\n"
		}
		fmt.Fprintf(&out, "== %s\nstatus=%d body=%s\n%s", tc.name, request.response.Code(), strings.TrimSpace(body), stableLog(logs.String()))
	}
	assertGolden(t, "webview-requests.txt", out.String())

	// ServeWebViewRequest is the asynchronous entry point, pooled or not.
	for _, workers := range []int{0, 2} {
		pooled, err := NewAssetServer(&Options{Handler: http.NotFoundHandler()})
		require.NoError(t, err)
		pooled.dispatchWorkers = workers
		var requests []*scriptedRequest
		for range 8 {
			request := scripted("wails://localhost/x")
			requests = append(requests, request)
			pooled.ServeWebViewRequest(request)
		}
		for _, request := range requests {
			<-request.closed
			assert.Equal(t, http.StatusNotFound, request.response.Code())
		}
	}
}

// stableLog drops the wording of net/url errors, which belongs to the Go release.
func stableLog(log string) string {
	lines := strings.SplitAfter(log, "\n")
	for i, line := range lines {
		if at := strings.Index(line, "parse "); at >= 0 {
			lines[i] = line[:at] + "parse ...\n"
		}
	}
	return strings.Join(lines, "")
}

func TestCancelledResponseWriterDiscards(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	rec := httptest.NewRecorder()
	response := &scriptedResponse{ResponseWriter: wrapHTTPResponseWriter(rec), rec: rec, finishErr: errors.New("x")}
	writer := &requestContextResponseWriter{ResponseWriter: response, ctx: ctx}
	writer.Flush()
	assert.True(t, rec.Flushed)
	assert.Error(t, writer.Finish())
	cancel()
	rec.Flushed = false
	writer.WriteHeader(418)
	n, err := writer.Write([]byte("abc"))
	writer.Flush()
	assert.Equal(t, 3, n)
	assert.NoError(t, err)
	assert.NoError(t, writer.Finish())
	assert.False(t, rec.Flushed)
	assert.Zero(t, rec.Body.Len())
	assert.Equal(t, 200, response.Code())
}

func TestFileServerSnapshot(t *testing.T) {
	assets := fstest.MapFS{
		"dist/index.html":     {Data: []byte("<html>root</html>")},
		"dist/page.html":      {Data: []byte("<p>page</p>")},
		"dist/sub/index.html": {Data: []byte("sub")},
		"dist/empty/a.txt":    {Data: []byte("a")},
		"dist/blob":           {Data: []byte("\x89PNG\r\n\x1a\n")},
		"dist/unknown.zzz":    {Data: []byte("plain words")},
	}
	handler := ToHTTPHandler(newAssetFileServerFS(assets))
	var out strings.Builder
	for _, path := range []string{"/", "/index.html", "/page", "/page.html", "/sub/", "/sub", "/empty/", "/page.html/", "/blob", "/unknown.zzz", "/missing", "/missing.js"} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
			fmt.Fprintf(&out, "%s %s => %d %s %q\n", method, path, rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
		}
	}
	rec := httptest.NewRecorder()
	ToHTTPHandler(newAssetFileServerFS(fstest.MapFS{})).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	fmt.Fprintf(&out, "no index => %d %q\n", rec.Code, rec.Body.String())
	assertGolden(t, "file-server.txt", out.String())
}

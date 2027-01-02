//go:build !wails_no_nethttp

package application

import (
	"net/http"
	"net/http/httptest"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

type testHTTPAsAssetRW struct {
	rw http.ResponseWriter
}

func (w *testHTTPAsAssetRW) Header() assethttp.Header    { return assethttp.Header(w.rw.Header()) }
func (w *testHTTPAsAssetRW) Write(p []byte) (int, error) { return w.rw.Write(p) }
func (w *testHTTPAsAssetRW) WriteHeader(code int)        { w.rw.WriteHeader(code) }

func testAssetRW(rw http.ResponseWriter) assethttp.ResponseWriter {
	return &testHTTPAsAssetRW{rw: rw}
}

func testAssetReq(r *http.Request) *assethttp.Request {
	body := r.Body
	if body == nil || body == http.NoBody {
		body = assethttp.NoBody
	}
	return (&assethttp.Request{
		Method:        r.Method,
		URL:           r.URL,
		Header:        assethttp.Header(r.Header),
		Body:          body,
		ContentLength: r.ContentLength,
		Host:          r.Host,
		RemoteAddr:    r.RemoteAddr,
		RequestURI:    r.RequestURI,
	}).WithContext(r.Context())
}

type testRecorderWebViewResponse struct {
	*testHTTPAsAssetRW
	rec *httptest.ResponseRecorder
}

func newTestRecorderWebViewResponse() *testRecorderWebViewResponse {
	rec := httptest.NewRecorder()
	return &testRecorderWebViewResponse{
		testHTTPAsAssetRW: &testHTTPAsAssetRW{rw: rec},
		rec:               rec,
	}
}

func (*testRecorderWebViewResponse) Finish() error { return nil }
func (r *testRecorderWebViewResponse) Code() int   { return r.rec.Code }

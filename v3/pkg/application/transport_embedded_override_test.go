//go:build !wails_no_nethttp

package application

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wailsapp/wails/v3/internal/assetserver"
	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

type embeddedHTTPTransport struct {
	*HTTPTransport
	called bool
}

func (t *embeddedHTTPTransport) Handler() func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.called = true
			w.Header().Set("X-Custom-Transport", "yes")
			next.ServeHTTP(w, r)
		})
	}
}

func TestEmbeddedHTTPTransportHandlerOverride(t *testing.T) {
	tr := &embeddedHTTPTransport{HTTPTransport: NewHTTPTransport()}
	mw := transportAssetMiddleware(tr)
	if mw == nil {
		t.Fatal("transportAssetMiddleware returned nil")
	}

	h := assetserver.ToHTTPHandler(mw(assethttp.HandlerFunc(func(w assethttp.ResponseWriter, r *assethttp.Request) {
		w.WriteHeader(http.StatusOK)
	})))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))

	if !tr.called {
		t.Fatal("embedded *HTTPTransport Handler() override was not called")
	}
	if rec.Header().Get("X-Custom-Transport") != "yes" {
		t.Fatalf("missing X-Custom-Transport header")
	}
}

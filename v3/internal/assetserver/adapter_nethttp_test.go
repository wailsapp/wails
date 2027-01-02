//go:build !no_nethttp

package assetserver

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

type nonFlushingAssetRW struct {
	header assethttp.Header
	code   int
	body   []byte
}

func (w *nonFlushingAssetRW) Header() assethttp.Header {
	if w.header == nil {
		w.header = make(assethttp.Header)
	}
	return w.header
}

func (w *nonFlushingAssetRW) WriteHeader(code int) { w.code = code }

func (w *nonFlushingAssetRW) Write(p []byte) (int, error) {
	w.body = append(w.body, p...)
	return len(p), nil
}

type flushingAssetRW struct {
	nonFlushingAssetRW
	flushed bool
}

func (w *flushingAssetRW) Flush() { w.flushed = true }

func TestNetHTTPAdapterFlusherPreservation(t *testing.T) {
	t.Run("non-flusher returns ErrNotSupported", func(t *testing.T) {
		var flushErr error
		h := FromHTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			flushErr = http.NewResponseController(w).Flush()
			w.WriteHeader(http.StatusOK)
		}))
		rw := &nonFlushingAssetRW{}
		req, _ := assethttp.NewRequest(assethttp.MethodGet, "/", nil)
		h.ServeAsset(rw, req)
		if !errors.Is(flushErr, http.ErrNotSupported) {
			t.Fatalf("ResponseController.Flush() = %v, want http.ErrNotSupported", flushErr)
		}
	})

	t.Run("flusher forwards Flush", func(t *testing.T) {
		var flushErr error
		h := FromHTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("chunk"))
			flushErr = http.NewResponseController(w).Flush()
		}))
		rw := &flushingAssetRW{}
		req, _ := assethttp.NewRequest(assethttp.MethodGet, "/", nil)
		h.ServeAsset(rw, req)
		if flushErr != nil {
			t.Fatalf("ResponseController.Flush() = %v, want nil", flushErr)
		}
		if !rw.flushed {
			t.Fatal("Flush was not forwarded to underlying assethttp.Flusher")
		}
	})
}

func TestNetHTTPMiddlewareRoundTrip(t *testing.T) {
	mw := FromHTTPMiddleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Wrapped", "yes")
			next.ServeHTTP(w, r)
		})
	})
	base := assethttp.HandlerFunc(func(w assethttp.ResponseWriter, r *assethttp.Request) {
		w.WriteHeader(assethttp.StatusCreated)
		_, _ = w.Write([]byte("ok:" + r.URL.Path))
	})

	rec := httptest.NewRecorder()
	ToHTTPHandler(mw(base)).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/hello", nil))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	if rec.Header().Get("X-Wrapped") != "yes" {
		t.Fatalf("missing X-Wrapped header")
	}
	if rec.Body.String() != "ok:/hello" {
		t.Fatalf("body = %q, want ok:/hello", rec.Body.String())
	}
}

//go:build !wails_no_nethttp

package assetserver

import (
	"bufio"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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

type hijackDeadlineRecorder struct {
	*httptest.ResponseRecorder
	hijacked        bool
	writeDeadlineAt time.Time
}

func (r *hijackDeadlineRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	r.hijacked = true
	return nil, nil, nil
}

func (r *hijackDeadlineRecorder) SetWriteDeadline(t time.Time) error {
	r.writeDeadlineAt = t
	return nil
}

func TestNetHTTPAdapterPreservesCloseNotifyAndUnwrap(t *testing.T) {
	var (
		hasCloseNotify bool
		deadlineErr    error
		hijackErr      error
	)
	srv, err := NewAssetServer(&Options{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, hasCloseNotify = w.(http.CloseNotifier) //nolint:staticcheck // Gin relies on http.CloseNotifier
			rc := http.NewResponseController(w)
			deadlineErr = rc.SetWriteDeadline(time.Now().Add(time.Second))
			_, _, hijackErr = rc.Hijack()
			w.WriteHeader(http.StatusOK)
		}),
	})
	if err != nil {
		t.Fatal(err)
	}

	rec := &hijackDeadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stream", nil))

	if !hasCloseNotify {
		t.Error("handler did not receive http.CloseNotifier")
	}
	if deadlineErr != nil {
		t.Errorf("ResponseController.SetWriteDeadline = %v, want nil", deadlineErr)
	}
	if rec.writeDeadlineAt.IsZero() {
		t.Error("SetWriteDeadline did not reach underlying ResponseWriter")
	}
	if hijackErr != nil {
		t.Errorf("ResponseController.Hijack = %v, want nil", hijackErr)
	}
	if !rec.hijacked {
		t.Error("Hijack did not reach underlying ResponseWriter")
	}
}

func TestNetHTTPAdapterPreservesRequestState(t *testing.T) {
	var (
		gotTLS       bool
		gotFormValue string
		gotPathValue string
	)
	srv, err := NewAssetServer(&Options{
		Middleware: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("ParseForm: %v", err)
				}
				r.SetPathValue("id", "42")
				next.ServeHTTP(w, r)
			})
		},
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotTLS = r.TLS != nil
			gotFormValue = r.FormValue("a")
			gotPathValue = r.PathValue("id")
			w.WriteHeader(http.StatusOK)
		}),
	})
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader("a=1"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.TLS = &tls.ConnectionState{Version: tls.VersionTLS13}

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if !gotTLS {
		t.Error("r.TLS was lost across adapter")
	}
	if gotFormValue != "1" {
		t.Errorf("r.FormValue(\"a\") = %q, want \"1\"", gotFormValue)
	}
	if gotPathValue != "42" {
		t.Errorf("r.PathValue(\"id\") = %q, want \"42\"", gotPathValue)
	}
}

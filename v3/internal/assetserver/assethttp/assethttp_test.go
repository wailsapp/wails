package assethttp

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type testResponseWriter struct {
	header Header
	code   int
	body   bytes.Buffer
}

func newTestResponseWriter() *testResponseWriter {
	return &testResponseWriter{header: make(Header)}
}

func (w *testResponseWriter) Header() Header              { return w.header }
func (w *testResponseWriter) WriteHeader(statusCode int)  { w.code = statusCode }
func (w *testResponseWriter) Write(p []byte) (int, error) { return w.body.Write(p) }

func TestHeaderOperations(t *testing.T) {
	h := make(Header)
	h.Set("content-type", "text/html")
	if got := h.Get("Content-Type"); got != "text/html" {
		t.Fatalf("Get(Content-Type) = %q, want text/html", got)
	}
	h.Add("x-custom-header", "one")
	h.Add("X-CUSTOM-HEADER", "two")
	vals := h.Values("x-custom-header")
	if len(vals) != 2 || vals[0] != "one" || vals[1] != "two" {
		t.Fatalf("Values = %v, want [one two]", vals)
	}

	cloned := h.Clone()
	cloned.Set("X-Custom-Header", "mutated")
	if h.Get("X-Custom-Header") != "one" {
		t.Fatalf("Clone mutated original header")
	}

	h.Del("content-type")
	if h.Get("Content-Type") != "" {
		t.Fatalf("Del failed")
	}
}

func TestCanonicalHeaderKeyParity(t *testing.T) {
	cases := []string{
		"content-type",
		"Content-Type",
		"X-WAILS-WINDOW-ID",
		"x-wails-chunk-index",
		"accept-language",
		"invalid header",
		"",
	}
	for _, tc := range cases {
		if got, want := CanonicalHeaderKey(tc), http.CanonicalHeaderKey(tc); got != want {
			t.Errorf("CanonicalHeaderKey(%q) = %q, want %q", tc, got, want)
		}
	}
}

func TestStatusTextParity(t *testing.T) {
	codes := []int{
		StatusOK, StatusAccepted, StatusNoContent, StatusPartialContent,
		StatusNotModified, StatusTemporaryRedirect, StatusBadRequest,
		StatusUnauthorized, StatusForbidden, StatusNotFound,
		StatusMethodNotAllowed, StatusConflict, StatusGone,
		StatusRequestEntityTooLarge, StatusRequestedRangeNotSatisfiable,
		StatusUnprocessableEntity, StatusTooManyRequests,
		StatusInternalServerError, StatusNotImplemented,
		StatusBadGateway, StatusServiceUnavailable, 999,
	}
	for _, code := range codes {
		if got, want := StatusText(code), http.StatusText(code); got != want {
			t.Errorf("StatusText(%d) = %q, want %q", code, got, want)
		}
	}
}

func TestDetectContentTypeParity(t *testing.T) {
	cases := [][]byte{
		[]byte("<!DOCTYPE html><html><body>hi</body></html>"),
		[]byte("   <html><body>hi</body></html>"),
		[]byte("<?xml version=\"1.0\"?><root/>"),
		[]byte("hello plain text"),
		[]byte("\x89PNG\r\n\x1a\nrest"),
		[]byte("\xff\xd8\xff\xe0rest"),
		[]byte("GIF89arest"),
		[]byte("\x00asm\x01\x00\x00\x00"),
		[]byte{0x00, 0x01, 0x02, 0x03, 0x04},
		nil,
	}
	for _, data := range cases {
		if got, want := DetectContentType(data), http.DetectContentType(data); got != want {
			t.Errorf("DetectContentType(%x) = %q, want %q", data, got, want)
		}
	}
}

func TestMaxBytesReader(t *testing.T) {
	r := MaxBytesReader(io.NopCloser(strings.NewReader("0123456789")), 5)
	buf, err := io.ReadAll(r)
	var maxErr *MaxBytesError
	if !errors.As(err, &maxErr) {
		t.Fatalf("expected MaxBytesError, got %v", err)
	}
	if maxErr.Limit != 5 {
		t.Fatalf("Limit = %d, want 5", maxErr.Limit)
	}
	if string(buf) != "01234" {
		t.Fatalf("read = %q, want 01234", string(buf))
	}
}

func TestServeContent(t *testing.T) {
	payload := []byte("0123456789abcdef")
	mod := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)

	t.Run("GET full", func(t *testing.T) {
		req, _ := NewRequestWithContext(context.Background(), MethodGet, "/file.txt", nil)
		rw := newTestResponseWriter()
		ServeContent(rw, req, "file.txt", mod, bytes.NewReader(payload))
		if rw.code != StatusOK {
			t.Fatalf("code = %d, want 200", rw.code)
		}
		if rw.body.String() != string(payload) {
			t.Fatalf("body = %q, want %q", rw.body.String(), string(payload))
		}
		if rw.Header().Get("Accept-Ranges") != "bytes" {
			t.Fatalf("missing Accept-Ranges")
		}
	})

	t.Run("HEAD", func(t *testing.T) {
		req, _ := NewRequestWithContext(context.Background(), MethodHead, "/file.txt", nil)
		rw := newTestResponseWriter()
		ServeContent(rw, req, "file.txt", mod, bytes.NewReader(payload))
		if rw.code != StatusOK {
			t.Fatalf("code = %d, want 200", rw.code)
		}
		if rw.body.Len() != 0 {
			t.Fatalf("expected empty body for HEAD, got %d bytes", rw.body.Len())
		}
		if rw.Header().Get("Content-Length") != "16" {
			t.Fatalf("Content-Length = %q, want 16", rw.Header().Get("Content-Length"))
		}
	})

	t.Run("If-Modified-Since 304", func(t *testing.T) {
		req, _ := NewRequestWithContext(context.Background(), MethodGet, "/file.txt", nil)
		req.Header.Set("If-Modified-Since", mod.Format(TimeFormat))
		rw := newTestResponseWriter()
		ServeContent(rw, req, "file.txt", mod, bytes.NewReader(payload))
		if rw.code != StatusNotModified {
			t.Fatalf("code = %d, want 304", rw.code)
		}
		if rw.body.Len() != 0 {
			t.Fatalf("expected empty body for 304")
		}
	})

	t.Run("Range 206", func(t *testing.T) {
		req, _ := NewRequestWithContext(context.Background(), MethodGet, "/file.txt", nil)
		req.Header.Set("Range", "bytes=4-7")
		rw := newTestResponseWriter()
		ServeContent(rw, req, "file.txt", mod, bytes.NewReader(payload))
		if rw.code != StatusPartialContent {
			t.Fatalf("code = %d, want 206", rw.code)
		}
		if rw.body.String() != "4567" {
			t.Fatalf("body = %q, want 4567", rw.body.String())
		}
		if got := rw.Header().Get("Content-Range"); got != "bytes 4-7/16" {
			t.Fatalf("Content-Range = %q, want bytes 4-7/16", got)
		}
	})

	t.Run("Range 416", func(t *testing.T) {
		req, _ := NewRequestWithContext(context.Background(), MethodGet, "/file.txt", nil)
		req.Header.Set("Range", "bytes=100-200")
		rw := newTestResponseWriter()
		ServeContent(rw, req, "file.txt", mod, bytes.NewReader(payload))
		if rw.code != StatusRequestedRangeNotSatisfiable {
			t.Fatalf("code = %d, want 416", rw.code)
		}
	})
}

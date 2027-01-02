package assetserver

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

func TestFallbackResponseWriterFlushCommitsHeaders(t *testing.T) {
	recorder := httptest.NewRecorder()
	fallbackCalled := false
	writer := &fallbackResponseWriter{
		rw:  wrapHTTPResponseWriter(recorder),
		req: fromHTTPRequest(httptest.NewRequest(http.MethodGet, "/", nil)),
		fallback: assethttp.HandlerFunc(func(w assethttp.ResponseWriter, r *assethttp.Request) {
			fallbackCalled = true
		}),
	}
	writer.Header().Set("X-Stream", "ready")
	writer.Flush()
	response := recorder.Result()
	if !recorder.Flushed || response.StatusCode != http.StatusOK || response.Header.Get("X-Stream") != "ready" {
		t.Errorf("flush response: flushed=%v, status=%d, headers=%v", recorder.Flushed, response.StatusCode, response.Header)
	}
	writer.WriteHeader(http.StatusNotFound)
	if fallbackCalled {
		t.Error("fallback ran after the response was flushed")
	}
}

func TestFallbackResponseWriterFlushPreservesFallback(t *testing.T) {
	recorder := httptest.NewRecorder()
	writer := &fallbackResponseWriter{
		rw:  wrapHTTPResponseWriter(recorder),
		req: fromHTTPRequest(httptest.NewRequest(http.MethodGet, "/", nil)),
		fallback: assethttp.HandlerFunc(func(w assethttp.ResponseWriter, r *assethttp.Request) {
			w.Header().Set("X-Source", "fallback")
			w.WriteHeader(assethttp.StatusAccepted)
		}),
	}
	writer.Header().Set("X-Source", "main")
	writer.WriteHeader(http.StatusNotFound)
	writer.Flush()
	response := recorder.Result()
	if !recorder.Flushed || response.StatusCode != http.StatusAccepted || response.Header.Get("X-Source") != "fallback" {
		t.Errorf("flush response: flushed=%v, status=%d, headers=%v", recorder.Flushed, response.StatusCode, response.Header)
	}
}

func TestFallbackResponseWriterHeaderDeletions(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusNotFound} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			recorder := httptest.NewRecorder()
			recorder.Header().Set("X-Remove", "original")
			recorder.Header().Set("X-Keep", "preserved")
			fallbackCalled := false
			writer := &fallbackResponseWriter{
				rw:  wrapHTTPResponseWriter(recorder),
				req: fromHTTPRequest(httptest.NewRequest(http.MethodGet, "/", nil)),
				fallback: assethttp.HandlerFunc(func(w assethttp.ResponseWriter, r *assethttp.Request) {
					fallbackCalled = true
					w.WriteHeader(assethttp.StatusOK)
				}),
			}
			writer.Header().Del("X-Remove")
			writer.Header().Set("X-New", "added")
			writer.WriteHeader(status)

			header := recorder.Result().Header
			wantRemoved, wantNew := "", "added"
			if status == http.StatusNotFound {
				wantRemoved, wantNew = "original", ""
			}
			if header.Get("X-Remove") != wantRemoved || header.Get("X-New") != wantNew || header.Get("X-Keep") != "preserved" {
				t.Errorf("unexpected response headers: %v", header)
			}
			if fallbackCalled != (status == http.StatusNotFound) {
				t.Errorf("fallbackCalled = %v for status %d", fallbackCalled, status)
			}
		})
	}
}

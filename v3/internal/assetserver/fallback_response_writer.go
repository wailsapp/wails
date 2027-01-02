package assetserver

import (
	"maps"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

// fallbackResponseWriter wraps a [http.ResponseWriter].
// If the main handler returns status code 404,
// its response is discarded
// and the request is forwarded to the fallback handler.
type fallbackResponseWriter struct {
	rw       assethttp.ResponseWriter
	req      *assethttp.Request
	fallback assethttp.Handler

	header        assethttp.Header
	headerWritten bool
	complete      bool
}

// Unwrap returns the wrapped [assethttp.ResponseWriter].
func (fw *fallbackResponseWriter) Unwrap() assethttp.ResponseWriter {
	return fw.rw
}

func (fw *fallbackResponseWriter) Header() assethttp.Header {
	if fw.header == nil {
		// Preserve original header in case we get a 404 response.
		fw.header = fw.rw.Header().Clone()
	}
	return fw.header
}

func (fw *fallbackResponseWriter) Write(chunk []byte) (int, error) {
	if fw.complete {
		// Fallback triggered, discard further writes.
		return len(chunk), nil
	}

	if !fw.headerWritten {
		fw.WriteHeader(assethttp.StatusOK)
	}

	return fw.rw.Write(chunk)
}

func (fw *fallbackResponseWriter) WriteHeader(statusCode int) {
	if fw.headerWritten {
		return
	}
	fw.headerWritten = true

	if statusCode == assethttp.StatusNotFound {
		// Protect fallback header from external modifications.
		if fw.header == nil {
			fw.header = fw.rw.Header().Clone()
		}

		// Invoke fallback handler.
		fw.complete = true
		fw.fallback.ServeAsset(fw.rw, fw.req)
		return
	}

	if fw.header != nil {
		// Apply headers and forward original map to the main handler.
		header := fw.rw.Header()
		clear(header)
		maps.Copy(header, fw.header)
		fw.header = header
	}

	fw.rw.WriteHeader(statusCode)
}

// Flush implements the http.Flusher interface.
func (rw *fallbackResponseWriter) Flush() {
	rw.WriteHeader(assethttp.StatusOK)
	if f, ok := rw.rw.(assethttp.Flusher); ok {
		f.Flush()
	}
}

//go:build cef

package application

import (
	"bytes"
	"net/http"
)

// cefResponseWriter captures a handler's output in memory, so a request the
// browser made can be answered from inside this process rather than over a
// socket. Deliberately kept out of the file that talks to C: that one cannot
// compile without cgo, and the bridge needs this type on every platform.
type cefResponseWriter struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func (w *cefResponseWriter) Header() http.Header { return w.header }

func (w *cefResponseWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.body.Write(p)
}

func (w *cefResponseWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
}

func newCefResponseWriter() *cefResponseWriter {
	return &cefResponseWriter{header: http.Header{}}
}

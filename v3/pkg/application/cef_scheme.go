//go:build cef && !server && (darwin || windows || linux)

package application

/*
#include <stdint.h>
#include <stdlib.h>
#include "cef_shim_scheme.h"
*/
import "C"

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"unsafe"
)

// Assets are served over the wails:// scheme, handled inside this process by
// the CEF resource handler in cef_shim_scheme.c. Nothing is bound to a socket:
// the asset server, and every bound Go method reachable through
// /wails/runtime, stays unreachable from any other process on the machine.

// cefRequests holds the requests the browser has not finished with.
var cefRequests = struct {
	sync.Mutex
	next   int
	live   map[int]*cefResponseWriter // nil until the request has started
	closed bool
}{live: map[int]*cefResponseWriter{}}

// cefCalls keeps CEF loaded while a request calls it. Such a call holds it for
// reading. Once closed is set CEF is shutting down and must not be called.
var cefCalls struct {
	sync.RWMutex
	closed bool
}

func callCef(call func()) {
	cefCalls.RLock()
	defer cefCalls.RUnlock()
	if !cefCalls.closed {
		call()
	}
}

// stopCefRequests cancels every request and refuses new ones. It is called
// before CEF is shut down: a handler can still be running then, and must not
// answer to a library that has gone.
func stopCefRequests() {
	cefRequests.Lock()
	cefRequests.closed = true
	live := cefRequests.live
	cefRequests.live = map[int]*cefResponseWriter{}
	cefRequests.Unlock()
	for _, rw := range live {
		if rw != nil {
			rw.abandon()
		}
	}
	cefCalls.Lock()
	cefCalls.closed = true
	cefCalls.Unlock()
}

// cefOpenCallback and cefReadCallback are the CEF callbacks behind cefCallback.
type cefOpenCallback struct{ ptr unsafe.Pointer }

func (c cefOpenCallback) done(int) { callCef(func() { C.wails_cef_open_continue(c.ptr) }) }
func (c cefOpenCallback) drop()    { callCef(func() { C.wails_cef_open_drop(c.ptr) }) }

type cefReadCallback struct{ ptr unsafe.Pointer }

func (c cefReadCallback) done(n int) {
	callCef(func() { C.wails_cef_read_continue(c.ptr, C.int(n)) })
}
func (c cefReadCallback) drop() { callCef(func() { C.wails_cef_read_drop(c.ptr) }) }

// cefHeaderSeparator joins header names and values into the flat
// "name\nvalue\n" list the C side uses.
const cefHeaderSeparator = "\n"

func cefResponseByID(id C.int) *cefResponseWriter {
	cefRequests.Lock()
	defer cefRequests.Unlock()
	return cefRequests.live[int(id)]
}

// goCefRequestNew reserves an id. The request has one before it starts, so that
// a cancel that overtakes the start is not lost.
//
//export goCefRequestNew
func goCefRequestNew() C.int {
	cefRequests.Lock()
	defer cefRequests.Unlock()
	cefRequests.next++
	if !cefRequests.closed {
		cefRequests.live[cefRequests.next] = nil
	}
	return C.int(cefRequests.next)
}

// goCefRequestStart serves a request on a goroutine of its own, and returns 1.
// It owns the callback from then on. It returns 0 if the request cannot be
// served or was cancelled already.
//
//export goCefRequestStart
func goCefRequestStart(id C.int, cURL, cMethod, cHeaders *C.char, body unsafe.Pointer, bodyLen C.size_t, bodyIncomplete C.int, callback unsafe.Pointer) C.int {
	app := globalApplication
	if app == nil || app.assets == nil {
		return 0
	}

	var payload []byte
	if body != nil && bodyLen > 0 {
		payload = append(payload, unsafe.Slice((*byte)(body), int(bodyLen))...)
	}
	ctx, cancel := context.WithCancel(context.Background())
	req, err := newCefRequest(ctx, C.GoString(cMethod), C.GoString(cURL), C.GoString(cHeaders), payload)
	if err != nil {
		cancel()
		app.error("cef: cannot serve a request: %w", err)
		return 0
	}

	rw := newCefResponseWriter(req.Method, cefOpenCallback{callback})
	rw.cancel = cancel

	cefRequests.Lock()
	_, wanted := cefRequests.live[int(id)]
	if wanted {
		cefRequests.live[int(id)] = rw
	}
	cefRequests.Unlock()
	if !wanted {
		cancel()
		return 0
	}

	go func() {
		defer cancel()
		defer rw.finish()
		switch {
		case bodyIncomplete != 0:
			app.error("cef: refused %s %s: Chromium does not give the application the contents of this request body", req.Method, req.RequestURI)
			refuseIncompleteCefBody(rw)
		case serveCefBridge(rw, req), serveCefHTML(rw, req):
		default:
			app.assets.ServeHTTP(rw, req)
		}
	}()
	return 1
}

// newCefRequest makes the request the asset server sees. It works in paths, not
// absolute wails:// URLs.
func newCefRequest(ctx context.Context, method, rawURL, headers string, body []byte) (*http.Request, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	var reader io.Reader = http.NoBody
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, reader)
	if err != nil {
		return nil, err
	}
	// The path keeps the escapes it arrived with, as it does in net/http. An
	// escaped "?" or "%" in it is part of a file name.
	req.URL = &url.URL{Path: parsed.Path, RawPath: parsed.RawPath, RawQuery: parsed.RawQuery}
	if req.URL.Path == "" {
		req.URL.Path = "/"
	}
	req.RequestURI = req.URL.RequestURI()
	req.Host = parsed.Host

	// Forward request headers: the runtime identifies itself and its window
	// with x-wails-client-id and x-wails-window-name.
	fields := strings.Split(headers, cefHeaderSeparator)
	for i := 0; i+1 < len(fields); i += 2 {
		if fields[i] != "" {
			req.Header.Add(fields[i], fields[i+1])
		}
	}
	return req, nil
}

//export goCefResponseStatus
func goCefResponseStatus(id C.int) C.int {
	if rw := cefResponseByID(id); rw != nil {
		status, _, _ := rw.response()
		return C.int(status)
	}
	return C.int(http.StatusInternalServerError)
}

//export goCefResponseLength
func goCefResponseLength(id C.int) C.int64_t {
	if rw := cefResponseByID(id); rw != nil {
		_, _, length := rw.response()
		return C.int64_t(length)
	}
	return 0
}

// goCefResponseHeaders returns a copy the caller frees.
//
//export goCefResponseHeaders
func goCefResponseHeaders(id C.int) *C.char {
	rw := cefResponseByID(id)
	if rw == nil {
		return nil
	}
	_, header, _ := rw.response()
	return C.CString(flattenCefHeaders(header))
}

func flattenCefHeaders(header http.Header) string {
	var flat strings.Builder
	for name, values := range header {
		for _, value := range values {
			// These would corrupt the flat encoding.
			if name == "" || strings.ContainsAny(name, "\n\x00") || strings.ContainsAny(value, "\n\x00") {
				continue
			}
			flat.WriteString(name)
			flat.WriteString(cefHeaderSeparator)
			flat.WriteString(value)
			flat.WriteString(cefHeaderSeparator)
		}
	}
	return flat.String()
}

//export goCefResponseRead
func goCefResponseRead(id C.int, data unsafe.Pointer, length C.int, callback unsafe.Pointer) C.int {
	rw := cefResponseByID(id)
	if rw == nil || data == nil || length <= 0 {
		return cefReadFailed
	}
	return C.int(rw.readInto(unsafe.Slice((*byte)(data), int(length)), cefReadCallback{callback}))
}

// goCefRequestCancel ends a request. CEF calls it for every request, also after
// a complete response, and it can be called more than once.
//
//export goCefRequestCancel
func goCefRequestCancel(id C.int) {
	cefRequests.Lock()
	rw := cefRequests.live[int(id)]
	delete(cefRequests.live, int(id))
	cefRequests.Unlock()
	if rw != nil {
		rw.abandon()
	}
}

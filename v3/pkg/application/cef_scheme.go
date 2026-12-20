//go:build cef && (darwin || windows || linux)

package application

/*
#include <stdlib.h>
*/
import "C"

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"unsafe"
)

// Assets are served over the wails:// scheme, handled inside this process by
// the CEF resource handler in cef_shim_darwin.m. Nothing is bound to a socket:
// the asset server, and every bound Go method reachable through
// /wails/runtime, stays unreachable from any other process on the machine.

// cefResponse is a buffered response waiting to be read back by CEF.
type cefResponse struct {
	status  int
	headers *C.char
	body    unsafe.Pointer
	length  C.int
}

var (
	cefResponsesLock sync.Mutex
	cefResponses     = map[int]*cefResponse{}
	cefResponseNext  int
)

// cefHeaderSeparator joins header names and values into the flat
// "name\nvalue\n" list the C side parses.
const cefHeaderSeparator = "\n"

//export goCefServeRequest
func goCefServeRequest(cURL, cMethod *C.char, cHeaders *C.char, body unsafe.Pointer, bodyLen, bodyIncomplete C.int) C.int {
	app := globalApplication
	if app == nil || app.assets == nil {
		return -1
	}

	rawURL := C.GoString(cURL)
	method := C.GoString(cMethod)
	if method == "" {
		method = http.MethodGet
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return -1
	}
	// The asset server works in paths, not absolute wails:// URLs.
	target := parsed.Path
	if target == "" {
		target = "/"
	}
	if parsed.RawQuery != "" {
		target += "?" + parsed.RawQuery
	}

	var reader io.Reader = http.NoBody
	if body != nil && bodyLen > 0 {
		reader = bytes.NewReader(C.GoBytes(body, bodyLen))
	}

	req, err := http.NewRequest(method, target, reader)
	if err != nil {
		return -1
	}
	req.RequestURI = target
	if bodyLen > 0 {
		req.ContentLength = int64(bodyLen)
	}

	// Forward request headers: the runtime identifies itself and its window
	// with x-wails-client-id and x-wails-window-name.
	if cHeaders != nil {
		fields := strings.Split(C.GoString(cHeaders), cefHeaderSeparator)
		for i := 0; i+1 < len(fields); i += 2 {
			if fields[i] != "" {
				req.Header.Add(fields[i], fields[i+1])
			}
		}
	}

	rw := newCefResponseWriter()
	if bodyIncomplete != 0 {
		app.error("cef: refused %s %s: Chromium does not give the application the contents of this request body", method, target)
		refuseIncompleteCefBody(rw)
	} else if !serveCefBridge(rw, req) {
		app.assets.ServeHTTP(rw, req)
		injectCefBridge(rw)
	}
	if rw.status == 0 {
		rw.status = http.StatusOK
	}

	var headers strings.Builder
	for name, values := range rw.header {
		for _, value := range values {
			// A newline in a header value would corrupt the flat encoding.
			if strings.ContainsAny(name, cefHeaderSeparator) || strings.ContainsAny(value, cefHeaderSeparator) {
				continue
			}
			headers.WriteString(name)
			headers.WriteString(cefHeaderSeparator)
			headers.WriteString(value)
			headers.WriteString(cefHeaderSeparator)
		}
	}

	resp := &cefResponse{
		status:  rw.status,
		headers: C.CString(headers.String()),
		length:  C.int(rw.body.Len()),
	}
	if rw.body.Len() > 0 {
		resp.body = C.CBytes(rw.body.Bytes())
	}

	cefResponsesLock.Lock()
	cefResponseNext++
	id := cefResponseNext
	cefResponses[id] = resp
	cefResponsesLock.Unlock()

	return C.int(id)
}

func cefResponseByID(id C.int) *cefResponse {
	cefResponsesLock.Lock()
	defer cefResponsesLock.Unlock()
	return cefResponses[int(id)]
}

//export goCefResponseStatus
func goCefResponseStatus(id C.int) C.int {
	if resp := cefResponseByID(id); resp != nil {
		return C.int(resp.status)
	}
	return C.int(http.StatusInternalServerError)
}

//export goCefResponseHeaders
func goCefResponseHeaders(id C.int) *C.char {
	if resp := cefResponseByID(id); resp != nil {
		return resp.headers
	}
	return nil
}

//export goCefResponseBody
func goCefResponseBody(id C.int, length *C.int) unsafe.Pointer {
	resp := cefResponseByID(id)
	if resp == nil {
		*length = 0
		return nil
	}
	*length = resp.length
	return resp.body
}

//export goCefReleaseResponse
func goCefReleaseResponse(id C.int) {
	cefResponsesLock.Lock()
	resp := cefResponses[int(id)]
	delete(cefResponses, int(id))
	cefResponsesLock.Unlock()

	if resp == nil {
		return
	}
	if resp.headers != nil {
		C.free(unsafe.Pointer(resp.headers))
	}
	if resp.body != nil {
		C.free(resp.body)
	}
}

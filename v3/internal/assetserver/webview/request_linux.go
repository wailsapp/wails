//go:build linux && cgo && !gtk3 && !android && !purego && !fluidui

package webview

/*
#cgo linux pkg-config: gtk4 webkitgtk-6.0 gio-unix-2.0

#include <gtk/gtk.h>
#include <webkit/webkit.h>
*/
import "C"

import (
	"io"
	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
	"unsafe"
)

func NewRequest(webKitURISchemeRequest unsafe.Pointer) Request {
	webkitReq := (*C.WebKitURISchemeRequest)(webKitURISchemeRequest)
	lifetime := retainRequest(webKitURISchemeRequest)

	req := &request{req: webkitReq, lifetime: lifetime}
	return newRequestFinalizer(req)
}

var _ Request = &request{}

type request struct {
	lifetime *requestLifetime
	req      *C.WebKitURISchemeRequest

	header assethttp.Header
	body   io.ReadCloser
	rw     *responseWriter
}

func (r *request) URL() (string, error) {
	// Reading the URI touches the WebKit-owned request on the GTK main loop;
	// this runs on a worker goroutine, so it must hop to the main thread.
	// See mainthread_linux.go and issue #5631.
	var uri string
	invokeOnMainSync(func() {
		uri = C.GoString(C.webkit_uri_scheme_request_get_uri(r.req))
	})
	return uri, nil
}

func (r *request) Method() (string, error) {
	return webkit_uri_scheme_request_get_http_method(r.req), nil
}

func (r *request) Header() (assethttp.Header, error) {
	if r.header != nil {
		return r.header, nil
	}

	r.header = webkit_uri_scheme_request_get_http_headers(r.req)
	return r.header, nil
}

func (r *request) Body() (io.ReadCloser, error) {
	if r.body != nil {
		return r.body, nil
	}

	r.body = webkit_uri_scheme_request_get_http_body(r.req)

	return r.body, nil
}

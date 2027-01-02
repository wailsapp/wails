//go:build !wails_no_nethttp

package assetserver

import (
	"io"
	"io/fs"
	"net/http"
	"time"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

// serveContent delegates to stdlib http.ServeContent in default builds so
// AssetFileServerFS preserves exact net/http behavior (including multi-range
// 206 multipart/byteranges).
func serveContent(rw assethttp.ResponseWriter, req *assethttp.Request, name string, modtime time.Time, content io.ReadSeeker) {
	http.ServeContent(wrapAssetResponseWriter(rw), toHTTPRequest(req), name, modtime, content)
}

// Middleware defines an HTTP middleware that can be applied to the AssetServer.
type Middleware func(next http.Handler) http.Handler

// ChainMiddleware allows chaining multiple middlewares to one middleware.
func ChainMiddleware(middleware ...Middleware) Middleware {
	return func(h http.Handler) http.Handler {
		for i := len(middleware) - 1; i >= 0; i-- {
			h = middleware[i](h)
		}
		return h
	}
}

// ServeHTTP implements http.Handler for server mode and net/http callers.
func (a *AssetServer) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	ToHTTPHandler(assethttp.HandlerFunc(a.ServeAsset)).ServeHTTP(rw, req)
}

// AttachServiceHandler mounts an http.Handler under route on the AssetServer.
func (a *AssetServer) AttachServiceHandler(route string, handler http.Handler) {
	a.AttachAssetServiceHandler(route, FromHTTPHandler(handler))
}

// NewAssetFileServer returns an http.Handler serving assets from vfs (or dev server).
func NewAssetFileServer(vfs fs.FS) http.Handler {
	return ToHTTPHandler(NewAssetFileServerHandler(vfs))
}

// NewBundledAssetFileServer returns an http.Handler serving assets and /wails/runtime.js.
func NewBundledAssetFileServer(vfs fs.FS) http.Handler {
	return ToHTTPHandler(NewBundledAssetFileServerHandler(vfs))
}

// ServeHTTP allows *assetFileServer to satisfy http.Handler in !wails_no_nethttp builds.
func (d *assetFileServer) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	ToHTTPHandler(d).ServeHTTP(rw, req)
}

// ServeHTTP allows *BundledAssetServer to satisfy http.Handler in !wails_no_nethttp builds.
func (b *BundledAssetServer) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	ToHTTPHandler(b).ServeHTTP(rw, req)
}

// FromHTTPHandler adapts a standard http.Handler into an assethttp.Handler.
func FromHTTPHandler(h http.Handler) assethttp.Handler {
	if h == nil {
		return nil
	}
	if wrapped, ok := h.(*assetToHTTPHandler); ok {
		return wrapped.h
	}
	return &httpToAssetHandler{h: h}
}

// ToHTTPHandler adapts an assethttp.Handler into a standard http.Handler.
func ToHTTPHandler(h assethttp.Handler) http.Handler {
	if h == nil {
		return nil
	}
	if wrapped, ok := h.(*httpToAssetHandler); ok {
		return wrapped.h
	}
	return &assetToHTTPHandler{h: h}
}

// FromHTTPMiddleware adapts a standard HTTP Middleware into an AssetMiddleware.
func FromHTTPMiddleware(m Middleware) AssetMiddleware {
	if m == nil {
		return nil
	}
	return func(next assethttp.Handler) assethttp.Handler {
		return FromHTTPHandler(m(ToHTTPHandler(next)))
	}
}

type httpToAssetHandler struct {
	h http.Handler
}

func (a *httpToAssetHandler) ServeAsset(rw assethttp.ResponseWriter, req *assethttp.Request) {
	httpReq := toHTTPRequest(req)
	httpRW := wrapAssetResponseWriter(rw)
	a.h.ServeHTTP(httpRW, httpReq)
}

type assetToHTTPHandler struct {
	h assethttp.Handler
}

func (a *assetToHTTPHandler) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	assetReq := fromHTTPRequest(req)
	assetRW := wrapHTTPResponseWriter(rw)
	a.h.ServeAsset(assetRW, assetReq)
}

func toHTTPRequest(r *assethttp.Request) *http.Request {
	body := r.Body
	if body == nil || body == assethttp.NoBody {
		body = http.NoBody
	}
	if orig, ok := r.Original().(*http.Request); ok && orig != nil {
		clone := new(http.Request)
		*clone = *orig
		clone.Method = r.Method
		clone.URL = r.URL
		clone.Header = http.Header(r.Header)
		clone.Body = body
		clone.ContentLength = r.ContentLength
		clone.Host = r.Host
		clone.RemoteAddr = r.RemoteAddr
		clone.RequestURI = r.RequestURI
		return clone.WithContext(r.Context())
	}
	return (&http.Request{
		Method:        r.Method,
		URL:           r.URL,
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        http.Header(r.Header),
		Body:          body,
		ContentLength: r.ContentLength,
		Host:          r.Host,
		RemoteAddr:    r.RemoteAddr,
		RequestURI:    r.RequestURI,
	}).WithContext(r.Context())
}

func fromHTTPRequest(r *http.Request) *assethttp.Request {
	body := r.Body
	if body == nil || body == http.NoBody {
		body = assethttp.NoBody
	}
	req := (&assethttp.Request{
		Method:        r.Method,
		URL:           r.URL,
		Header:        assethttp.Header(r.Header),
		Body:          body,
		ContentLength: r.ContentLength,
		Host:          r.Host,
		RemoteAddr:    r.RemoteAddr,
		RequestURI:    r.RequestURI,
	}).WithContext(r.Context())
	req.SetOriginal(r)
	return req
}

type assetUnwrapper interface {
	Unwrap() assethttp.ResponseWriter
}

type assetCloseNotifier interface {
	CloseNotify() <-chan bool
}

// unwrapUnderlyingHTTP walks an assethttp.ResponseWriter chain to find the
// original http.ResponseWriter, if any. This lets http.ResponseController
// reach Hijack, SetWriteDeadline, SetReadDeadline, etc. on the underlying
// server ResponseWriter without bypassing outer Flush() hooks.
func unwrapUnderlyingHTTP(rw assethttp.ResponseWriter) http.ResponseWriter {
	cur := rw
	for cur != nil {
		switch w := cur.(type) {
		case *httpRWAsAsset:
			return w.rw
		case *httpRWAsAssetFlusher:
			return w.rw
		}
		u, ok := cur.(assetUnwrapper)
		if !ok {
			return nil
		}
		next := u.Unwrap()
		if next == cur {
			return nil
		}
		cur = next
	}
	return nil
}

// findCloseNotifier walks an assethttp.ResponseWriter chain for a CloseNotify
// implementation (such as contentTypeSniffer or an underlying http.CloseNotifier).
func findCloseNotifier(rw assethttp.ResponseWriter) assetCloseNotifier {
	cur := rw
	for cur != nil {
		if cn, ok := cur.(assetCloseNotifier); ok {
			return cn
		}
		switch w := cur.(type) {
		case *httpRWAsAsset:
			if cn, ok := w.rw.(assetCloseNotifier); ok {
				return cn
			}
			return nil
		case *httpRWAsAssetFlusher:
			if cn, ok := w.rw.(assetCloseNotifier); ok {
				return cn
			}
			return nil
		}
		u, ok := cur.(assetUnwrapper)
		if !ok {
			return nil
		}
		next := u.Unwrap()
		if next == cur {
			return nil
		}
		cur = next
	}
	return nil
}

// assetRWAsHTTP adapts an assethttp.ResponseWriter to http.ResponseWriter.
type assetRWAsHTTP struct {
	rw         assethttp.ResponseWriter
	underlying http.ResponseWriter
}

func (w *assetRWAsHTTP) Header() http.Header         { return http.Header(w.rw.Header()) }
func (w *assetRWAsHTTP) Write(p []byte) (int, error) { return w.rw.Write(p) }
func (w *assetRWAsHTTP) WriteHeader(code int)        { w.rw.WriteHeader(code) }
func (w *assetRWAsHTTP) Unwrap() http.ResponseWriter { return w.underlying }

type assetRWAsHTTPFlusher struct {
	assetRWAsHTTP
	f assethttp.Flusher
}

func (w *assetRWAsHTTPFlusher) Flush() { w.f.Flush() }

type assetRWAsHTTPCloseNotifier struct {
	assetRWAsHTTP
	cn assetCloseNotifier
}

func (w *assetRWAsHTTPCloseNotifier) CloseNotify() <-chan bool { return w.cn.CloseNotify() }

type assetRWAsHTTPFlusherCloseNotifier struct {
	assetRWAsHTTP
	f  assethttp.Flusher
	cn assetCloseNotifier
}

func (w *assetRWAsHTTPFlusherCloseNotifier) Flush()                   { w.f.Flush() }
func (w *assetRWAsHTTPFlusherCloseNotifier) CloseNotify() <-chan bool { return w.cn.CloseNotify() }

func wrapAssetResponseWriter(rw assethttp.ResponseWriter) http.ResponseWriter {
	if wrapped, ok := rw.(*httpRWAsAsset); ok {
		return wrapped.rw
	}
	if wrapped, ok := rw.(*httpRWAsAssetFlusher); ok {
		return wrapped.rw
	}
	base := assetRWAsHTTP{
		rw:         rw,
		underlying: unwrapUnderlyingHTTP(rw),
	}
	f, hasFlush := rw.(assethttp.Flusher)
	cn := findCloseNotifier(rw)
	switch {
	case hasFlush && cn != nil:
		return &assetRWAsHTTPFlusherCloseNotifier{assetRWAsHTTP: base, f: f, cn: cn}
	case hasFlush:
		return &assetRWAsHTTPFlusher{assetRWAsHTTP: base, f: f}
	case cn != nil:
		return &assetRWAsHTTPCloseNotifier{assetRWAsHTTP: base, cn: cn}
	default:
		return &base
	}
}

// httpRWAsAsset adapts an http.ResponseWriter to assethttp.ResponseWriter.
type httpRWAsAsset struct {
	rw http.ResponseWriter
}

func (w *httpRWAsAsset) Header() assethttp.Header    { return assethttp.Header(w.rw.Header()) }
func (w *httpRWAsAsset) Write(p []byte) (int, error) { return w.rw.Write(p) }
func (w *httpRWAsAsset) WriteHeader(code int)        { w.rw.WriteHeader(code) }

type httpRWAsAssetFlusher struct {
	httpRWAsAsset
	f http.Flusher
}

func (w *httpRWAsAssetFlusher) Flush() { w.f.Flush() }

func wrapHTTPResponseWriter(rw http.ResponseWriter) assethttp.ResponseWriter {
	switch wrapped := rw.(type) {
	case *assetRWAsHTTP:
		return wrapped.rw
	case *assetRWAsHTTPFlusher:
		return wrapped.rw
	case *assetRWAsHTTPCloseNotifier:
		return wrapped.rw
	case *assetRWAsHTTPFlusherCloseNotifier:
		return wrapped.rw
	}
	base := httpRWAsAsset{rw: rw}
	if f, ok := rw.(http.Flusher); ok {
		return &httpRWAsAssetFlusher{httpRWAsAsset: base, f: f}
	}
	return &base
}

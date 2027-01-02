package assethttp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
)

// NoBody is an io.ReadCloser with no bytes. Read always returns EOF
// and Close always returns nil.
var NoBody = noBody{}

type noBody struct{}

func (noBody) Read([]byte) (int, error)         { return 0, io.EOF }
func (noBody) Close() error                     { return nil }
func (noBody) WriteTo(io.Writer) (int64, error) { return 0, nil }

// Request represents an in-process HTTP-like request dispatched by the WebView
// asset server pipeline.
type Request struct {
	Method        string
	URL           *url.URL
	Header        Header
	Body          io.ReadCloser
	ContentLength int64
	Host          string
	RequestURI    string
	RemoteAddr    string

	ctx  context.Context
	orig any // opaque original request (e.g. *http.Request) preserved across adapters
}

// Original returns the opaque original request attached via WithOriginal, if any.
func (r *Request) Original() any {
	return r.orig
}

// SetOriginal attaches an opaque original request (such as *http.Request)
// so adapters can preserve protocol-specific fields (TLS, Form, PathValue, etc.).
func (r *Request) SetOriginal(orig any) {
	r.orig = orig
}

func validMethod(method string) bool {
	if len(method) == 0 {
		return false
	}
	for i := 0; i < len(method); i++ {
		if !validHeaderFieldByte(method[i]) {
			return false
		}
	}
	return true
}

// NewRequestWithContext returns a new Request given a context, method, URL, and
// optional body.
func NewRequestWithContext(ctx context.Context, method, rawURL string, body io.ReadCloser) (*Request, error) {
	if ctx == nil {
		return nil, errors.New("assethttp: nil Context")
	}
	if method == "" {
		method = MethodGet
	}
	if !validMethod(method) {
		return nil, fmt.Errorf("net/http: invalid method %q", method)
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if body == nil {
		body = NoBody
	}
	return &Request{
		Method: method,
		URL:    u,
		Header: make(Header),
		Body:   body,
		Host:   u.Host,
		ctx:    ctx,
	}, nil
}

// NewRequest wraps NewRequestWithContext using context.Background().
func NewRequest(method, rawURL string, body io.ReadCloser) (*Request, error) {
	return NewRequestWithContext(context.Background(), method, rawURL, body)
}

// Context returns the request's context. If unset, it returns context.Background().
func (r *Request) Context() context.Context {
	if r.ctx != nil {
		return r.ctx
	}
	return context.Background()
}

// WithContext returns a shallow copy of r with its context changed to ctx.
// The provided ctx must be non-nil.
func (r *Request) WithContext(ctx context.Context) *Request {
	if ctx == nil {
		panic("nil context")
	}
	r2 := new(Request)
	*r2 = *r
	r2.ctx = ctx
	return r2
}

// ResponseWriter is used by an asset Handler to construct a response for the WebView.
type ResponseWriter interface {
	Header() Header
	Write([]byte) (int, error)
	WriteHeader(statusCode int)
}

// Flusher is optionally implemented by ResponseWriters that allow a handler to
// flush buffered data to the WebView mid-response.
type Flusher interface {
	Flush()
}

// Handler responds to an in-process asset request.
type Handler interface {
	ServeAsset(ResponseWriter, *Request)
}

// HandlerFunc adapts an ordinary function to a Handler.
type HandlerFunc func(ResponseWriter, *Request)

// ServeAsset calls f(w, r).
func (f HandlerFunc) ServeAsset(w ResponseWriter, r *Request) {
	f(w, r)
}

// Error replies to the request with the specified error message and HTTP code.
func Error(w ResponseWriter, errorMsg string, code int) {
	h := w.Header()
	h.Del("Content-Length")
	h.Set("Content-Type", "text/plain; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	fmt.Fprintln(w, errorMsg)
}

// NotFound replies to the request with an HTTP 404 not found error.
func NotFound(w ResponseWriter, r *Request) {
	Error(w, "404 page not found", StatusNotFound)
}

// NotFoundHandler returns a simple request handler that replies to each request
// with a "404 page not found" reply.
func NotFoundHandler() Handler {
	return HandlerFunc(NotFound)
}

// StripPrefix returns a handler that serves requests by removing the given
// prefix from the request URL's Path (and RawPath if set) and invoking h.
func StripPrefix(prefix string, h Handler) Handler {
	if prefix == "" {
		return h
	}
	return HandlerFunc(func(w ResponseWriter, r *Request) {
		p := r.URL.Path
		if len(p) < len(prefix) || p[:len(prefix)] != prefix {
			NotFound(w, r)
			return
		}
		p = p[len(prefix):]
		rp := r.URL.RawPath
		if rp != "" {
			if len(rp) < len(prefix) || rp[:len(prefix)] != prefix {
				NotFound(w, r)
				return
			}
			rp = rp[len(prefix):]
		}
		r2 := new(Request)
		*r2 = *r
		u2 := new(url.URL)
		*u2 = *r.URL
		u2.Path = p
		u2.RawPath = rp
		r2.URL = u2
		h.ServeAsset(w, r2)
	})
}

// MaxBytesError is returned by MaxBytesReader when its read limit is exceeded.
type MaxBytesError struct {
	Limit int64
}

func (e *MaxBytesError) Error() string {
	return "http: request body too large"
}

// MaxBytesReader limits the size of incoming request bodies, matching
// net/http.MaxBytesReader behavior for in-process requests.
func MaxBytesReader(r io.ReadCloser, n int64) io.ReadCloser {
	if n < 0 {
		n = 0
	}
	return &maxBytesReader{
		r: r,
		i: n,
		n: n,
	}
}

type maxBytesReader struct {
	r   io.ReadCloser
	i   int64 // max bytes remaining
	n   int64 // original limit
	err error
}

func (l *maxBytesReader) Read(p []byte) (n int, err error) {
	if l.err != nil {
		return 0, l.err
	}
	if len(p) == 0 {
		return 0, nil
	}
	if int64(len(p)) > l.i+1 {
		p = p[:l.i+1]
	}
	n, err = l.r.Read(p)
	if int64(n) <= l.i {
		l.i -= int64(n)
		l.err = err
		return n, err
	}
	n = int(l.i)
	l.i = 0
	l.err = &MaxBytesError{Limit: l.n}
	return n, l.err
}

func (l *maxBytesReader) Close() error {
	return l.r.Close()
}

package assetserver

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/internal/assetserver/webview"
)

type requestContextResponseWriter struct {
	webview.ResponseWriter
	ctx context.Context
}

func (rw *requestContextResponseWriter) Write(buf []byte) (int, error) {
	if rw.ctx.Err() != nil {
		return len(buf), nil //nolint:nilerr // Response writes are intentionally discarded after cancellation.
	}
	return rw.ResponseWriter.Write(buf)
}

func (rw *requestContextResponseWriter) WriteHeader(code int) {
	if rw.ctx.Err() == nil {
		rw.ResponseWriter.WriteHeader(code)
	}
}

func (rw *requestContextResponseWriter) Finish() error {
	if rw.ctx.Err() != nil {
		return nil //nolint:nilerr // Finishing a cancelled response is intentionally a no-op.
	}
	return rw.ResponseWriter.Finish()
}

func (rw *requestContextResponseWriter) Flush() {
	if rw.ctx.Err() != nil {
		return
	}
	if flusher, ok := rw.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

type assetServerWebView struct {
	// ExpectedWebViewHost is checked against the Request Host of every WebViewRequest, other hosts won't be processed.
	ExpectedWebViewHost string

	dispatchInit sync.Once
	dispatchReqC chan<- webview.Request

	// dispatchWorkers must stay 0, which is why nothing assigns it.
	//
	// At 0 every request gets its own goroutine. Any positive value switches
	// ServeWebViewRequest to a fixed worker pool, and a request that is
	// long-lived by design - a streaming response, or anything that blocks
	// waiting on the frontend - occupies its worker for its whole lifetime.
	// Enough of those and the pool is starved: later requests, including the
	// page's own assets, queue behind them and the app appears to hang during
	// startup with no error anywhere.
	//
	// The field is kept because the pooled path is still useful for a
	// request-heavy workload known to be short-lived, but it needs a bound on
	// request lifetime before it can be turned on.
	dispatchWorkers int
}

// ServeWebViewRequest processes the HTTP Request asynchronously by faking a golang HTTP Server.
// The request will be finished with a StatusNotImplemented code if no handler has written to the response.
// The AssetServer takes ownership of the request and the caller mustn't close it or access it in any other way.
func (a *AssetServer) ServeWebViewRequest(req webview.Request) {
	a.dispatchInit.Do(func() {
		workers := a.dispatchWorkers
		if workers <= 0 {
			return
		}

		workerC := make(chan webview.Request, workers*2)
		for i := 0; i < workers; i++ {
			go func() {
				for req := range workerC {
					a.processWebViewRequest(req)
				}
			}()
		}

		dispatchC := make(chan webview.Request)
		go queueingDispatcher(50, dispatchC, workerC)

		a.dispatchReqC = dispatchC
	})

	if a.dispatchReqC == nil {
		go a.processWebViewRequest(req)
	} else {
		a.dispatchReqC <- req
	}
}

func (a *AssetServer) processWebViewRequest(r webview.Request) {
	uri, _ := r.URL()
	a.processWebViewRequestInternal(r)
	if err := r.Close(); err != nil {
		a.options.Logger.Error("Unable to call close for request for uri.", "uri", uri)
	}
}

// processHTTPRequest processes the HTTP Request by faking a golang HTTP Server.
// The request will be finished with a StatusNotImplemented code if no handler has written to the response.
func (a *AssetServer) processWebViewRequestInternal(r webview.Request) {
	uri := "unknown"
	var err error

	ctx, cancel := webview.RequestContext(r)
	defer cancel()

	wrw := &requestContextResponseWriter{
		ResponseWriter: r.Response(),
		ctx:            ctx,
	}
	defer func() {
		if err := wrw.Finish(); err != nil {
			a.options.Logger.Error("Error finishing request.", "uri", uri, "error", err)
		}
	}()

	rw := newContentTypeSniffer(wrw) // Make sure we have a Content-Type sniffer
	defer func() {
		if _, err := rw.complete(); err != nil {
			a.options.Logger.Error("Error writing response data.", "uri", uri, "error", err)
		}
	}()
	defer rw.WriteHeader(http.StatusNotImplemented) // This is a NOP when a handler has already written and set the status

	uri, err = r.URL()
	if err != nil {
		a.webviewRequestErrorHandler(uri, rw, fmt.Errorf("URL: %w", err))
		return
	}

	method, err := r.Method()
	if err != nil {
		a.webviewRequestErrorHandler(uri, rw, fmt.Errorf("HTTP-Method: %w", err))
		return
	}

	header, err := r.Header()
	if err != nil {
		a.webviewRequestErrorHandler(uri, rw, fmt.Errorf("HTTP-Header: %w", err))
		return
	}

	body, err := r.Body()
	if err != nil {
		a.webviewRequestErrorHandler(uri, rw, fmt.Errorf("HTTP-Body: %w", err))
		return
	}

	if body == nil {
		body = http.NoBody
	}
	defer body.Close()

	req, err := http.NewRequestWithContext(ctx, method, uri, body)
	if err != nil {
		a.webviewRequestErrorHandler(uri, rw, fmt.Errorf("HTTP-Request: %w", err))
		return
	}

	// For server requests, the URL is parsed from the URI supplied on the Request-Line as stored in RequestURI. For
	// most requests, fields other than Path and RawQuery will be empty. (See RFC 7230, Section 5.3)
	req.URL.Scheme = ""
	req.URL.Host = ""
	req.URL.Fragment = ""
	req.URL.RawFragment = ""

	req.RequestURI = req.URL.RequestURI()

	req.Header = header

	if req.RemoteAddr == "" {
		// A webview request originates from the embedded webview on this
		// machine, not from a routable peer, so give it a loopback RemoteAddr:
		// a handler that gates on request origin (net.ParseIP(host).IsLoopback())
		// then sees it as the local request it is. The previous placeholder
		// (192.0.2.1, RFC 5737 TEST-NET) is non-loopback — the same address the
		// host checks elsewhere in this tree treat as the canonical remote peer
		// — so it made the most-local surface look remote.
		req.RemoteAddr = "127.0.0.1:0"
	}

	if req.ContentLength == 0 {
		if contentLength := req.Header.Get(HeaderContentLength); contentLength != "" {
			req.ContentLength, _ = strconv.ParseInt(contentLength, 10, 64)
		} else if body != http.NoBody {
			// WebView2 doesn't send a Content-Length header, mark the length as unknown so the body isn't dropped
			req.ContentLength = -1
		}
	} else {
		req.Header.Set(HeaderContentLength, fmt.Sprintf("%d", req.ContentLength))
	}

	if host := req.Header.Get(HeaderHost); host != "" {
		req.Host = host
	}

	// iOS uses "localhost" while other platforms might use different hosts
	// Skip host check for iOS requests from wails:// scheme
	if expectedHost := a.ExpectedWebViewHost; expectedHost != "" && expectedHost != req.Host && !strings.HasPrefix(uri, "wails://") {
		a.webviewRequestErrorHandler(uri, rw, fmt.Errorf("expected host '%s' in request, but was '%s'", expectedHost, req.Host))
		return
	}

	a.ServeHTTP(rw, req)
}

func (a *AssetServer) webviewRequestErrorHandler(uri string, rw http.ResponseWriter, err error) {
	logInfo := uri
	if uri, err := url.ParseRequestURI(uri); err == nil {
		logInfo = strings.Replace(logInfo, fmt.Sprintf("%s://%s", uri.Scheme, uri.Host), "", 1)
	}

	a.options.Logger.Error("Error processing request (HttpResponse=500)", "details", logInfo, "error", err)
	http.Error(rw, err.Error(), http.StatusInternalServerError)
}

func queueingDispatcher[T any](minQueueSize uint, inC <-chan T, outC chan<- T) {
	q := newRingqueue[T](minQueueSize)
	for {
		in, ok := <-inC
		if !ok {
			return
		}

		q.Add(in)
		for q.Len() != 0 {
			out, _ := q.Peek()
			select {
			case outC <- out:
				q.Remove()
			case in, ok := <-inC:
				if !ok {
					return
				}

				q.Add(in)
			}
		}
	}
}

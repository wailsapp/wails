package assetserver

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	webViewRequestHeaderWindowId   = "x-wails-window-id"
	webViewRequestHeaderWindowName = "x-wails-window-name"
	HeaderAcceptLanguage           = "accept-language"
)

type RuntimeHandler interface {
	HandleRuntimeCall(w http.ResponseWriter, r *http.Request)
}

type service struct {
	Route   string
	Handler http.Handler
}

type AssetServer struct {
	options  *Options
	handler  http.Handler
	services []service

	assetServerWebView
}

func NewAssetServer(options *Options) (*AssetServer, error) {
	if options.Logger == nil {
		config := *options
		config.Logger = slog.New(slog.DiscardHandler)
		options = &config
	}
	result := &AssetServer{
		options: options,
	}

	userHandler := options.Handler
	if userHandler == nil {
		userHandler = http.NotFoundHandler()
	}

	handler := http.Handler(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				result.serveHTTP(w, r, userHandler)
			}))

	if middleware := options.Middleware; middleware != nil {
		handler = middleware(handler)
	}

	result.handler = handler

	return result, nil
}

func (a *AssetServer) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	debugEnabled := a.options.Logger.Enabled(req.Context(), slog.LevelDebug)
	var start time.Time
	if debugEnabled {
		start = time.Now()
	}
	wrapped := newContentTypeSniffer(rw)
	defer func() {
		// A response that nobody waits for any more is not an error.
		if _, err := wrapped.complete(); err != nil && req.Context().Err() == nil {
			a.options.Logger.ErrorContext(req.Context(), "Error writing response data.", "uri", req.RequestURI, "error", err)
		}
	}()

	req = req.WithContext(contextWithLogger(req.Context(), a.options.Logger))
	a.handler.ServeHTTP(wrapped, req)

	if debugEnabled {
		a.options.Logger.DebugContext(req.Context(),
			"Asset Request:",
			"windowName", req.Header.Get(webViewRequestHeaderWindowName),
			"windowID", req.Header.Get(webViewRequestHeaderWindowId),
			"code", wrapped.status,
			"method", req.Method,
			"path", req.URL.EscapedPath(),
			"duration", time.Since(start),
		)
	}
}

func (a *AssetServer) serveHTTP(rw http.ResponseWriter, req *http.Request, userHandler http.Handler) {
	if isWebSocket(req) {
		// WebSockets are not supported by the AssetServer
		rw.WriteHeader(http.StatusNotImplemented)
		return
	}

	header := rw.Header()
	// TODO: I don't think this is needed now?
	//if a.servingFromDisk {
	//	header.Add(HeaderCacheControl, "no-cache")
	//}

	reqPath := req.URL.Path
	switch reqPath {
	case "", "/", "/index.html":
		// Cache the accept-language header
		// before passing the request down the chain.
		acceptLanguage := req.Header.Get(HeaderAcceptLanguage)
		if acceptLanguage == "" {
			acceptLanguage = "en"
		}

		wrapped := &fallbackResponseWriter{
			rw:  rw,
			req: req,
			fallback: http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
				// Set content type for default index.html
				header.Set(HeaderContentType, "text/html; charset=utf-8")
				blob := defaultIndexHTML(acceptLanguage)
				if req.Method == http.MethodHead {
					header.Set(HeaderContentLength, strconv.Itoa(len(blob)))
					rw.WriteHeader(http.StatusOK)
					return
				}
				a.writeBlob(rw, indexHTML, blob)
			}),
		}
		userHandler.ServeHTTP(wrapped, req)

	default:
		// Check if the path matches a service route
		for _, svc := range a.services {
			if strings.HasPrefix(reqPath, svc.Route) {
				svc.Handler.ServeHTTP(rw, req)
				return
			}
		}

		// Forward to the user-provided handler
		userHandler.ServeHTTP(rw, req)
	}
}

func (a *AssetServer) AttachServiceHandler(route string, handler http.Handler) {
	a.services = append(a.services, service{route, http.StripPrefix(route, handler)})
}

func (a *AssetServer) writeBlob(rw http.ResponseWriter, filename string, blob []byte) {
	err := ServeFile(rw, filename, blob)
	if err != nil {
		a.serveError(rw, err, "Error writing file content.", "filename", filename)
	}
}

func (a *AssetServer) serveError(rw http.ResponseWriter, err error, msg string, args ...interface{}) {
	args = append(args, "error", err)
	a.options.Logger.Error(msg, args...)
	rw.WriteHeader(http.StatusInternalServerError)
}

func GetStartURL(userURL string) (string, error) {
	requestBaseURL := baseURL
	devServerURL := GetDevServerURL()
	startURL := requestBaseURL.String()
	if devServerURL != "" {
		// Parse the port
		parsedURL, err := url.Parse(devServerURL)
		if err != nil {
			return "", fmt.Errorf("error parsing environment variable `FRONTEND_DEVSERVER_URL`: %w. Please check your `Taskfile.yml` file", err)
		}
		port := parsedURL.Port()
		if port != "" {
			requestBaseURL.Host = net.JoinHostPort(requestBaseURL.Hostname(), port)
			startURL = requestBaseURL.String()
		}
	}

	if userURL != "" {
		parsedURL, err := requestBaseURL.Parse(userURL)
		if err != nil {
			return "", fmt.Errorf("error parsing URL: %w", err)
		}

		startURL = parsedURL.String()
	}

	return startURL, nil
}

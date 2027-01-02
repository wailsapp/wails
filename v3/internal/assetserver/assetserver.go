package assetserver

import (
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

const (
	webViewRequestHeaderWindowId   = "x-wails-window-id"
	webViewRequestHeaderWindowName = "x-wails-window-name"
	HeaderAcceptLanguage           = "accept-language"
)

type RuntimeHandler interface {
	HandleRuntimeCall(w assethttp.ResponseWriter, r *assethttp.Request)
}

type service struct {
	Route   string
	Handler assethttp.Handler
}

type AssetServer struct {
	options  *Options
	handler  assethttp.Handler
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

	userHandler := options.resolveUserHandler()

	handler := assethttp.Handler(
		assethttp.HandlerFunc(
			func(w assethttp.ResponseWriter, r *assethttp.Request) {
				result.serveAsset(w, r, userHandler)
			}))

	if middleware := options.resolveMiddleware(); middleware != nil {
		handler = middleware(handler)
	}

	result.handler = handler

	return result, nil
}

func (a *AssetServer) ServeAsset(rw assethttp.ResponseWriter, req *assethttp.Request) {
	debugEnabled := a.options.Logger.Enabled(req.Context(), slog.LevelDebug)
	var start time.Time
	if debugEnabled {
		start = time.Now()
	}
	wrapped := newContentTypeSniffer(rw)
	defer func() {
		if _, err := wrapped.complete(); err != nil {
			a.options.Logger.ErrorContext(req.Context(), "Error writing response data.", "uri", req.RequestURI, "error", err)
		}
	}()

	req = req.WithContext(contextWithLogger(req.Context(), a.options.Logger))
	a.handler.ServeAsset(wrapped, req)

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

func (a *AssetServer) serveAsset(rw assethttp.ResponseWriter, req *assethttp.Request, userHandler assethttp.Handler) {
	if isWebSocket(req) {
		// WebSockets are not supported by the AssetServer
		rw.WriteHeader(assethttp.StatusNotImplemented)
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
			fallback: assethttp.HandlerFunc(func(rw assethttp.ResponseWriter, req *assethttp.Request) {
				// Set content type for default index.html
				header.Set(HeaderContentType, "text/html; charset=utf-8")
				blob := defaultIndexHTML(acceptLanguage)
				if req.Method == assethttp.MethodHead {
					header.Set(HeaderContentLength, strconv.Itoa(len(blob)))
					rw.WriteHeader(assethttp.StatusOK)
					return
				}
				a.writeBlob(rw, indexHTML, blob)
			}),
		}
		userHandler.ServeAsset(wrapped, req)

	default:
		// Check if the path matches a service route
		for _, svc := range a.services {
			if strings.HasPrefix(reqPath, svc.Route) {
				svc.Handler.ServeAsset(rw, req)
				return
			}
		}

		// Forward to the user-provided handler
		userHandler.ServeAsset(rw, req)
	}
}

func (a *AssetServer) AttachAssetServiceHandler(route string, handler assethttp.Handler) {
	a.services = append(a.services, service{route, assethttp.StripPrefix(route, handler)})
}

func (a *AssetServer) writeBlob(rw assethttp.ResponseWriter, filename string, blob []byte) {
	err := ServeFile(rw, filename, blob)
	if err != nil {
		a.serveError(rw, err, "Error writing file content.", "filename", filename)
	}
}

func (a *AssetServer) serveError(rw assethttp.ResponseWriter, err error, msg string, args ...interface{}) {
	args = append(args, "error", err)
	a.options.Logger.Error(msg, args...)
	rw.WriteHeader(assethttp.StatusInternalServerError)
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
			requestBaseURL.Host = joinHostPort(requestBaseURL.Hostname(), port)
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

func joinHostPort(host, port string) string {
	if strings.IndexByte(host, ':') >= 0 {
		return "[" + host + "]:" + port
	}
	return host + ":" + port
}

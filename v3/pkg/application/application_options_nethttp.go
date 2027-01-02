//go:build !wails_no_nethttp

package application

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"

	"github.com/wailsapp/wails/v3/internal/assetserver"
	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

// AssetOptions defines the configuration of the AssetServer.
type AssetOptions struct {
	// FS serves static assets directly from an fs.FS (e.g. embed.FS).
	// If Handler is also set, Handler takes precedence.
	// Using FS instead of Handler allows building offline apps with -tags production,wails_no_nethttp.
	FS fs.FS

	// Handler which serves all the content to the WebView.
	Handler http.Handler

	// Middleware is a HTTP Middleware which allows to hook into the AssetServer request chain. It allows to skip the default
	// request handler dynamically, e.g. implement specialized Routing etc.
	// The Middleware is called to build a new `http.Handler` used by the AssetSever and it also receives the default
	// handler used by the AssetServer as an argument.
	//
	// This middleware injects itself before any of Wails internal middlewares.
	//
	// If not defined, the default AssetServer request chain is executed.
	//
	// Multiple Middlewares can be chained together with:
	//   ChainMiddleware(middleware ...Middleware) Middleware
	Middleware Middleware

	// DisableLogging disables logging of the AssetServer. By default, the AssetServer logs every request.
	DisableLogging bool
}

// Middleware defines HTTP middleware that can be applied to the AssetServer.
// The handler passed as next is the next handler in the chain. One can decide to call the next handler
// or implement a specialized handling.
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

// AssetFileServerFS returns a http handler which serves the assets from the fs.FS.
// If an external devserver has been provided 'FRONTEND_DEVSERVER_URL' the files are being served
// from the external server, ignoring the `assets`.
func AssetFileServerFS(assets fs.FS) http.Handler {
	return assetserver.NewAssetFileServer(assets)
}

// BundledAssetFileServer returns a http handler which serves the assets from the fs.FS.
// If an external devserver has been provided 'FRONTEND_DEVSERVER_URL' the files are being served
// from the external server, ignoring the `assets`.
// It also serves the compiled runtime.js file at `/wails/runtime.js`.
// It will provide the production runtime.js file from the embedded assets if the `production` tag is used.
func BundledAssetFileServer(assets fs.FS) http.Handler {
	return assetserver.NewBundledAssetFileServer(assets)
}

// AlphaAssets is the default assets for the alpha application.
var AlphaAssets = AssetOptions{
	Handler: BundledAssetFileServer(alphaAssets),
}

func (o AssetOptions) resolveHandler() assethttp.Handler {
	if o.Handler != nil {
		return assetserver.FromHTTPHandler(o.Handler)
	}
	if o.FS != nil {
		return assetserver.NewAssetFileServerHandler(o.FS)
	}
	return nil
}

func (o AssetOptions) resolveMiddleware() assetserver.AssetMiddleware {
	if o.Middleware == nil {
		return nil
	}
	return assetserver.FromHTTPMiddleware(assetserver.Middleware(o.Middleware))
}

func transportAssetMiddleware(transport Transport) assetserver.AssetMiddleware {
	// Use the zero-adapter fast path only for *HTTPTransport itself so a custom
	// transport embedding *HTTPTransport and overriding Handler() is respected.
	if h, ok := transport.(*HTTPTransport); ok {
		return h.assetHandler()
	}
	if h, ok := transport.(TransportHTTPHandler); ok {
		return assetserver.FromHTTPMiddleware(h.Handler())
	}
	return nil
}

func configureAssetServerTransport(transport Transport, srv *assetserver.AssetServer) (bool, error) {
	if assetTransport, ok := transport.(AssetServerTransport); ok {
		return true, assetTransport.ServeAssets(srv)
	}
	return false, nil
}

func attachServiceRouteHandler(a *App, service Service) error {
	handler, ok := service.Instance().(http.Handler)
	if !ok {
		a.assets.AttachAssetServiceHandler(service.options.Route, assethttp.HandlerFunc(func(rw assethttp.ResponseWriter, req *assethttp.Request) {
			assethttp.Error(
				rw,
				fmt.Sprintf(
					"Service '%s' does not handle HTTP requests",
					getServiceName(service),
				),
				assethttp.StatusServiceUnavailable,
			)
		}))
		return nil
	}
	a.assets.AttachServiceHandler(service.options.Route, handler)
	return nil
}

func isMaxBytesError(err error) (int64, bool) {
	var assetSizeErr *assethttp.MaxBytesError
	if errors.As(err, &assetSizeErr) {
		return assetSizeErr.Limit, true
	}
	var httpSizeErr *http.MaxBytesError
	if errors.As(err, &httpSizeErr) {
		return httpSizeErr.Limit, true
	}
	return 0, false
}

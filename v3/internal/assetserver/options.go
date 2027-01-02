//go:build !wails_no_nethttp

package assetserver

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

// Options defines the configuration of the AssetServer.
type Options struct {
	// AssetHandler serves content to the WebView using the lightweight assethttp interface.
	// If nil, Handler is adapted and used instead.
	AssetHandler assethttp.Handler

	// AssetMiddleware wraps the AssetServer request chain using assethttp.
	AssetMiddleware AssetMiddleware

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

	// Logger is the logger used by the AssetServer. If not defined, no logging will be done.
	Logger *slog.Logger
}

// Validate the options
func (o Options) Validate() error {
	if o.AssetHandler == nil && o.AssetMiddleware == nil && o.Handler == nil && o.Middleware == nil {
		return errors.New("AssetServer options invalid: either Handler or Middleware must be set")
	}

	return nil
}

func (o *Options) resolveUserHandler() assethttp.Handler {
	if o.AssetHandler != nil {
		return o.AssetHandler
	}
	if o.Handler != nil {
		return FromHTTPHandler(o.Handler)
	}
	return assethttp.NotFoundHandler()
}

func (o *Options) resolveMiddleware() AssetMiddleware {
	switch {
	case o.AssetMiddleware != nil && o.Middleware != nil:
		return ChainAssetMiddleware(FromHTTPMiddleware(o.Middleware), o.AssetMiddleware)
	case o.AssetMiddleware != nil:
		return o.AssetMiddleware
	case o.Middleware != nil:
		return FromHTTPMiddleware(o.Middleware)
	default:
		return nil
	}
}

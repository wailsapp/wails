//go:build wails_no_nethttp

package assetserver

import (
	"errors"
	"io"
	"log/slog"
	"time"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

func serveContent(rw assethttp.ResponseWriter, req *assethttp.Request, name string, modtime time.Time, content io.ReadSeeker) {
	assethttp.ServeContent(rw, req, name, modtime, content)
}

// Options defines the configuration of the AssetServer in wails_no_nethttp builds.
type Options struct {
	// AssetHandler serves content to the WebView using the lightweight assethttp interface.
	AssetHandler assethttp.Handler

	// AssetMiddleware wraps the AssetServer request chain using assethttp.
	AssetMiddleware AssetMiddleware

	// Logger is the logger used by the AssetServer. If not defined, no logging will be done.
	Logger *slog.Logger
}

// Validate the options
func (o Options) Validate() error {
	if o.AssetHandler == nil && o.AssetMiddleware == nil {
		return errors.New("AssetServer options invalid: either AssetHandler or AssetMiddleware must be set")
	}

	return nil
}

func (o *Options) resolveUserHandler() assethttp.Handler {
	if o.AssetHandler != nil {
		return o.AssetHandler
	}
	return assethttp.NotFoundHandler()
}

func (o *Options) resolveMiddleware() AssetMiddleware {
	return o.AssetMiddleware
}

//go:build wails_no_nethttp

package application

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/wailsapp/wails/v3/internal/assetserver"
	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

// AssetOptions defines the configuration of the AssetServer in wails_no_nethttp builds.
type AssetOptions struct {
	// FS serves static assets directly from an fs.FS (e.g. embed.FS) without
	// importing net/http.
	FS fs.FS

	// DisableLogging disables logging of the AssetServer. By default, the AssetServer logs every request.
	DisableLogging bool
}

// AlphaAssets is the default assets for the alpha application.
var AlphaAssets = AssetOptions{
	FS: alphaAssets,
}

func (o AssetOptions) resolveHandler() assethttp.Handler {
	if o.FS != nil {
		return assetserver.NewAssetFileServerHandler(o.FS)
	}
	return nil
}

func (o AssetOptions) resolveMiddleware() assetserver.AssetMiddleware {
	return nil
}

func transportAssetMiddleware(transport Transport) assetserver.AssetMiddleware {
	if h, ok := transport.(*HTTPTransport); ok {
		return h.assetHandler()
	}
	return nil
}

func configureAssetServerTransport(Transport, *assetserver.AssetServer) (bool, error) {
	return false, nil
}

func attachServiceRouteHandler(_ *App, service Service) error {
	return fmt.Errorf("service %q declares HTTP route %q, which is unsupported in wails_no_nethttp builds", getServiceName(service), service.options.Route)
}

func isMaxBytesError(err error) (int64, bool) {
	var assetSizeErr *assethttp.MaxBytesError
	if errors.As(err, &assetSizeErr) {
		return assetSizeErr.Limit, true
	}
	return 0, false
}

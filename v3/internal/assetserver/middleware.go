package assetserver

import (
	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

// AssetMiddleware defines a middleware that can be applied to the AssetServer
// without depending on net/http.
type AssetMiddleware func(next assethttp.Handler) assethttp.Handler

// ChainAssetMiddleware allows chaining multiple asset middlewares into one.
func ChainAssetMiddleware(middleware ...AssetMiddleware) AssetMiddleware {
	return func(h assethttp.Handler) assethttp.Handler {
		for i := len(middleware) - 1; i >= 0; i-- {
			if middleware[i] != nil {
				h = middleware[i](h)
			}
		}
		return h
	}
}

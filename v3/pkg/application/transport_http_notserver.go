//go:build !server

package application

import "github.com/wailsapp/wails/v3/internal/assetserver/assethttp"

// checkRuntimeRequest permits every request outside server mode: desktop and
// mobile webviews deliver runtime calls through the app's own asset handler
// rather than a network listener.
func checkRuntimeRequest(assethttp.ResponseWriter, *assethttp.Request) bool {
	return true
}

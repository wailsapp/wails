//go:build !wails_no_nethttp

package application

import (
	"net/http"

	"github.com/wailsapp/wails/v3/internal/assetserver"
)

// Handler implements TransportHTTPHandler for net/http callers and server mode.
func (t *HTTPTransport) Handler() func(next http.Handler) http.Handler {
	middleware := t.assetHandler()
	return func(next http.Handler) http.Handler {
		return assetserver.ToHTTPHandler(middleware(assetserver.FromHTTPHandler(next)))
	}
}

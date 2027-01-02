//go:build js

package assetserver

import "net/url"

// The page's own host serves it, so in the browser nothing answers at this address.
var baseURL = url.URL{
	Scheme: "http",
	Host:   "wails.localhost",
}

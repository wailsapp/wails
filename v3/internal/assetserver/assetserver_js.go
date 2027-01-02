//go:build js

package assetserver

import "net/url"

// The page and its assets are served by the web host, so nothing resolves against this.
var baseURL = url.URL{Scheme: "http", Host: "localhost"}

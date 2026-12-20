//go:build cef && !server

package assetserver

import "net/url"

// CEF builds serve assets over a custom scheme handled inside the application
// process, exactly as the macOS and Linux webviews do. Nothing is bound to a
// socket, so neither the assets nor the /wails/runtime endpoint behind them is
// reachable from any other process on the machine.
var baseURL = url.URL{
	Scheme: "wails",
	Host:   "localhost",
}

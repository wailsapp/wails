//go:build server || gpuview || (!windows && !(darwin && cgo && !ios) && !(linux && (cgo || purego || fluidui) && !android && !gtk3))

package application

import "fmt"

func newEmbeddedWebView(*WebviewWindow, *EmbeddedWebView) (embeddedWebViewImpl, error) {
	return nil, fmt.Errorf("system webview embedding is unavailable on this host")
}

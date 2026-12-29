//go:build !linux || (!purego && !fluidui) || gtk3 || android || server

package application

// canShowPages reports whether there can be a webview. Here the application does not even
// start without what it needs for one.
func canShowPages() bool { return true }

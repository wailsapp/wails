//go:build darwin && purego && !ios && !server

package application

// windowIgnoresCloseRequest reports whether windowShouldClose: should refuse a
// close without emitting WindowShouldClose: the window is ordered out, as Hide()
// leaves it, where AppKit can still ask it to close (#4389). The window's own
// state decides, not the Hidden option: a window created hidden and ordered in
// without Show() is on screen, and a minimised one is still open. It mirrors
// the cgo backend's windowIgnoresCloseRequest in webview_window_darwin.h.
func windowIgnoresCloseRequest(window id) bool {
	return !get[bool](window, "isVisible") && !get[bool](window, "isMiniaturized")
}

// windowShouldUnconditionallyClose is the pure-Go entry point for the
// WindowShouldClose check.
func windowShouldUnconditionallyClose(windowId uint) bool {
	return checkUnconditionalClose(windowId)
}

//go:build darwin && !ios && !server && !purego && !cef

package application

// getScreenForWindow binds the shared, pointer-based screenForNSWindow in
// screen_darwin.go to the native macOS window. The CEF backend calls
// screenForNSWindow with its own NSWindow. The macosApp screen methods live in
// screen_darwin_shared.go.
func getScreenForWindow(window *macosWebviewWindow) (*Screen, error) {
	return screenForNSWindow(window.nsWindow)
}

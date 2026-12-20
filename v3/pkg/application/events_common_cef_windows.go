//go:build cef && !server && windows

package application

// CEF builds on Windows map application events the same way a default build
// does; the map itself is shared, in events_common_windows.go.
func (c *cefApp) setupCommonEvents() {
	setupWindowsCommonEvents(c.app)
}

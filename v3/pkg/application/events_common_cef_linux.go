//go:build cef && !server && linux

package application

// CEF builds on Linux map application events the same way a default build
// does; the map itself is shared, in events_common_linux.go.
func (c *cefApp) setupCommonEvents() { setupLinuxCommonEvents(c.app) }

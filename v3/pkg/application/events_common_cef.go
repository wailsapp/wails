//go:build cef && !windows && !linux

package application

// setupCommonEvents maps platform events onto Wails' common events.
// CEF exposes its own event stream, which is not wired up yet.
func (c *cefApp) setupCommonEvents() {}

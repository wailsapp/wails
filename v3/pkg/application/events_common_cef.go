//go:build cef && !server && !windows && !linux

package application

import "github.com/wailsapp/wails/v3/pkg/events"

// setupCommonEvents maps platform events onto Wails' common events. The start
// of the application is the only one this backend reports on macOS.
func (c *cefApp) setupCommonEvents() {
	c.app.Event.OnApplicationEvent(events.Mac.ApplicationDidFinishLaunching, func(event *ApplicationEvent) {
		applicationEvents <- &ApplicationEvent{
			Id:  uint(events.Common.ApplicationStarted),
			ctx: event.ctx,
		}
	})
}

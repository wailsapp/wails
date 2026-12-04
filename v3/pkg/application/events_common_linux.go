//go:build linux && !android && !server

package application

import "github.com/wailsapp/wails/v3/pkg/events"

var commonApplicationEventMap = map[events.ApplicationEventType]events.ApplicationEventType{
	events.Linux.ApplicationStartup: events.Common.ApplicationStarted,
	events.Linux.SystemThemeChanged: events.Common.ThemeChanged,
	events.Linux.SystemWillSleep:    events.Common.SystemWillSleep,
	events.Linux.SystemDidWake:      events.Common.SystemDidWake,
}

// setupLinuxCommonEvents maps this platform's application events onto Wails'
// common ones. It is a free function taking the application so that the CEF
// backend can share it, exactly as the Windows one is shared.
func setupLinuxCommonEvents(app *App) {
	for sourceEvent, targetEvent := range commonApplicationEventMap {
		sourceEvent := sourceEvent
		targetEvent := targetEvent
		app.Event.OnApplicationEvent(sourceEvent, func(event *ApplicationEvent) {
			applicationEvents <- &ApplicationEvent{
				Id:  uint(targetEvent),
				ctx: event.ctx,
			}
		})
	}
}

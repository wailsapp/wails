//go:build windows && !server

package application

import "github.com/wailsapp/wails/v3/pkg/events"

// The map from Windows' own application events onto the cross-platform ones is
// nothing to do with the webview, so both backends share it. Without it an
// application listening on events.Common hears nothing at all.

var commonApplicationEventMap = map[events.ApplicationEventType]events.ApplicationEventType{
	events.Windows.SystemThemeChanged: events.Common.ThemeChanged,
	events.Windows.ApplicationStarted: events.Common.ApplicationStarted,
	events.Windows.APMSuspend:         events.Common.SystemWillSleep,
	events.Windows.APMResumeAutomatic: events.Common.SystemDidWake,
}

func setupWindowsCommonEvents(app *App) {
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

//go:build linux && !android && !server && !cef

package application

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/events"
)

// The Linux platform events are re-raised as their common equivalents. Only the
// Go mapping is exercised: no native application is created.
func TestHeadlessWindowLinuxCommonApplicationEvents(t *testing.T) {
	h := newWinHarness(t)
	(&linuxApp{parent: h.app}).setupCommonEvents()
	eventually(t, "the platform to be asked for all four events", func() bool {
		return len(h.rec.Calls()) == 4
	})

	for source, target := range map[events.ApplicationEventType]events.ApplicationEventType{
		events.Linux.ApplicationStartup: events.Common.ApplicationStarted,
		events.Linux.SystemThemeChanged: events.Common.ThemeChanged,
		events.Linux.SystemWillSleep:    events.Common.SystemWillSleep,
		events.Linux.SystemDidWake:      events.Common.SystemDidWake,
	} {
		in := newApplicationEvent(source)
		// App.Run in another test leaves a consumer parked on applicationEvents
		// which may take the event, so trigger until it arrives here.
		eventually(t, "the common event", func() bool {
			h.app.Event.handleApplicationEvent(in)
			select {
			case out := <-applicationEvents:
				if out.Id != uint(target) || out.Context() != in.Context() {
					return false
				}
				return true
			case <-time.After(20 * time.Millisecond):
				return false
			}
		})
	}
}

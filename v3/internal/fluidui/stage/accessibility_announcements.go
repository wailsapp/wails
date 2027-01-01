package stage

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"reflect"
)

// A replacement adapter owns a different native tree. Only retire a producer
// through the adapter that published it, and retain it if delivery fails.
func (g *Stage) flushPreviousAnnouncements(adapter AccessibilityAdapter) error {
	state := &g.accessibilityPublication
	if state.view == nil || state.view == g.UI || state.adapter == nil || !reflect.TypeOf(adapter).Comparable() || state.adapter != adapter {
		return nil
	}
	return fluidui.PublishAccessibilityAnnouncementsSince(state.view, state.adapter, state.announced)
}

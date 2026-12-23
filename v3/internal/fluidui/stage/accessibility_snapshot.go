package stage

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"reflect"
)

type accessibilityPublication struct {
	version          uint64
	publishedVersion uint64
	adapter          AccessibilityAdapter
	view             *fluidui.UI
	announced        uint64
	invocations      fluidui.AccessibilityInvocationPublication
}

// AccessibilitySnapshotVersion lets native hosts reuse an unchanged semantic
// snapshot for this game's own UI in explicit on-demand mode. As with painting,
// programmatic property changes must call Invalidate. Custom providers and
// continuous games are deliberately not assigned that contract. Announcements
// and native window geometry must still be refreshed independently.
func (g *Stage) AccessibilitySnapshotVersion(provider fluidui.AccessibilityProvider) (uint64, bool) {
	view, ok := provider.(*fluidui.UI)
	return g.accessibilityPublication.version, ok && view != nil && view == g.UI && (g.OnDemand || g.PaintOnDemand)
}

func (g *Stage) publishAccessibility() error {
	state := &g.accessibilityPublication
	adapter := g.Accessibility
	if err := state.invocations.Publish(g.UI, adapter); err != nil {
		return err
	}
	same := state.adapter != nil && reflect.TypeOf(adapter).Comparable() && state.adapter == adapter && state.view == g.UI
	if err := g.flushPreviousAnnouncements(adapter); err != nil {
		return err
	}
	version, reusable := g.AccessibilitySnapshotVersion(g.UI)
	if !same || !g.UI.AccessibilitySettling() && (!reusable || state.publishedVersion != version) {
		if err := adapter.Publish(g.UI.AccessibilityTree()); err != nil {
			return err
		}
		if !same {
			state.announced = 0
		}
		state.adapter, state.view, state.publishedVersion = adapter, g.UI, version
	} else if geometry, ok := adapter.(interface{ RefreshGeometry() error }); ok {
		if err := geometry.RefreshGeometry(); err != nil {
			return err
		}
	}
	sink, ok := adapter.(interface {
		PublishAnnouncements([]fluidui.AccessibilityAnnouncement) error
	})
	if !ok {
		return nil
	}
	notices := g.UI.AccessibilityAnnouncements(state.announced)
	if len(notices) == 0 {
		return nil
	}
	if err := sink.PublishAnnouncements(notices); err != nil {
		return err
	}
	state.announced = notices[len(notices)-1].Sequence
	return nil
}

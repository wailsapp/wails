//go:build (windows && !server) || darwin || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview) || (android && cgo)

package wailsui

import "github.com/wailsapp/wails/v3/pkg/fluidui"

func accessibilityEventSourceID(provider fluidui.AccessibilityProvider) uint64 {
	if source, ok := provider.(interface{ AccessibilityAnnouncementSourceID() uint64 }); ok {
		return source.AccessibilityAnnouncementSourceID()
	}
	if source, ok := provider.(fluidui.AccessibilityInvocationSource); ok {
		return source.AccessibilityInvocationSourceID()
	}
	return 0
}

// Capture before native dispatch. A custom provider may lend immutable storage;
// stamping its stream identity must never mutate that storage.
func captureAnnouncements(provider fluidui.AccessibilityProvider, after uint64) []fluidui.AccessibilityAnnouncement {
	source, ok := provider.(interface {
		AccessibilityAnnouncements(uint64) []fluidui.AccessibilityAnnouncement
	})
	if !ok {
		return nil
	}
	notices := append([]fluidui.AccessibilityAnnouncement(nil), source.AccessibilityAnnouncements(after)...)
	if identity, ok := provider.(interface{ AccessibilityAnnouncementSourceID() uint64 }); ok {
		for i := range notices {
			notices[i].SourceID = identity.AccessibilityAnnouncementSourceID()
		}
	}
	return notices
}

func (g *accessibleGame) announcementBatches(sourceID uint64) (previous, current []fluidui.AccessibilityAnnouncement) {
	after := g.announced
	if sourceID != g.sourceID {
		if g.publishedProvider != nil {
			previous = captureAnnouncements(g.publishedProvider, g.announced)
		}
		after = 0
	}
	return previous, captureAnnouncements(g.provider, after)
}

func (g *accessibleGame) deliverAnnouncements(notices []fluidui.AccessibilityAnnouncement) error {
	if sink, ok := g.bridge.(interface {
		PublishAnnouncements([]fluidui.AccessibilityAnnouncement) error
	}); ok && len(notices) > 0 {
		return sink.PublishAnnouncements(notices)
	}
	return nil
}

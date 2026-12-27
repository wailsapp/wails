package fluidui

import "strings"

// AccessibilityAnnouncement is an ordered, detached live notification. Sequence
// identifies repeated messages too; publishing a frame twice never repeats speech.
type AccessibilityAnnouncement struct {
	SourceID  uint64
	Sequence  uint64
	Text      string
	Assertive bool
}

type accessibilityState struct {
	snapshotNodeCount  int
	invocationStage    *accessibilityInvocationStage
	invocationSequence uint64
	invocationSource   uint64
	invocations        []AccessibilityInvocation
	sequence           uint64
	children           map[accessibilityChildKey]accessibilityChildEntry
	building           map[accessibilityChildKey]accessibilityChildEntry
	announcements      []AccessibilityAnnouncement
	liveWords          map[AccessibilityID]string // each live region's words at the last snapshot (accessibility_live.go)
}

// Announce queues polite speech without moving focus. Call on the UI goroutine.
// Native hosts publish it with the next accessibility update.
func (ui *UI) Announce(text string) { ui.AnnounceAccessibility(text, false) }

func (ui *UI) AnnounceAccessibility(text string, assertive bool) {
	if strings.TrimSpace(text) == "" {
		return
	}
	if ui.accessibility == nil {
		ui.accessibility = &accessibilityState{}
	}
	s := ui.accessibility
	s.sequence++
	if len(s.announcements) == 128 {
		copy(s.announcements, s.announcements[1:])
		s.announcements = s.announcements[:127]
	}
	s.announcements = append(s.announcements, AccessibilityAnnouncement{SourceID: ui.AccessibilityAnnouncementSourceID(), Sequence: s.sequence, Text: text, Assertive: assertive})
}

// AccessibilityAnnouncementSourceID identifies this producer independently of
// its sequence. Custom sources must use a stable nonzero ID unique among the
// sources attached to an adapter. Zero remains the legacy single-source stream.
func (ui *UI) AccessibilityAnnouncementSourceID() uint64 {
	return ui.AccessibilityInvocationSourceID()
}

// AccessibilityAnnouncements returns the retained notification window after a
// subscriber's cursor. Subscribers independently acknowledge their own sequence.
func (ui *UI) AccessibilityAnnouncements(after uint64) []AccessibilityAnnouncement {
	if ui.accessibility == nil {
		return nil
	}
	var result []AccessibilityAnnouncement
	for _, a := range ui.accessibility.announcements {
		if a.Sequence > after {
			result = append(result, a)
		}
	}
	return result
}

// PublishAccessibilityAnnouncements is optional on both sides, so older hosts
// and third-party providers keep working without synthetic hidden controls.
func PublishAccessibilityAnnouncements(provider AccessibilityProvider, adapter any) error {
	return PublishAccessibilityAnnouncementsSince(provider, adapter, 0)
}

// PublishAccessibilityAnnouncementsSince publishes one producer after the
// caller's acknowledged sequence, stamping its optional stable source identity.
func PublishAccessibilityAnnouncementsSince(provider AccessibilityProvider, adapter any, after uint64) error {
	p, ok := provider.(interface {
		AccessibilityAnnouncements(uint64) []AccessibilityAnnouncement
	})
	if !ok {
		return nil
	}
	a, ok := adapter.(interface {
		PublishAnnouncements([]AccessibilityAnnouncement) error
	})
	if !ok {
		return nil
	}
	notices := p.AccessibilityAnnouncements(after)
	if source, ok := provider.(interface{ AccessibilityAnnouncementSourceID() uint64 }); ok {
		notices = append([]AccessibilityAnnouncement(nil), notices...)
		for i := range notices {
			notices[i].SourceID = source.AccessibilityAnnouncementSourceID()
		}
	}
	return a.PublishAnnouncements(notices)
}

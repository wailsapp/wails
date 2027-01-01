package fluidui

import "testing"

func TestAnnouncementCursorsKeepProducerSequencesIndependent(t *testing.T) {
	var cursor AccessibilityAnnouncementCursor
	for _, a := range []AccessibilityAnnouncement{{SourceID: 11, Sequence: 9}, {SourceID: 22, Sequence: 1}, {SourceID: 0, Sequence: 1}, {SourceID: 11, Sequence: 10}} {
		if cursor.Contains(a) {
			t.Fatalf("new producer event suppressed: %+v", a)
		}
		cursor.Acknowledge(a)
		if !cursor.Contains(a) {
			t.Fatal("event not acknowledged")
		}
	}
	if !cursor.Contains(AccessibilityAnnouncement{SourceID: 11, Sequence: 9}) || cursor.Contains(AccessibilityAnnouncement{SourceID: 22, Sequence: 2}) {
		t.Fatal("return-to-old replay or independent cursor lost")
	}
}

func TestUIAnnouncementIdentityStableAcrossMessages(t *testing.T) {
	a, b := NewUI(), NewUI()
	a.Announce("First")
	a.Announce("Second")
	b.Announce("Other")
	x, y := a.AccessibilityAnnouncements(0), b.AccessibilityAnnouncements(0)
	if x[0].SourceID == 0 || x[0].SourceID != x[1].SourceID || x[0].SourceID == y[0].SourceID || y[0].Sequence != 1 {
		t.Fatal("producer identity is not stable and independent")
	}
}

type borrowedAnnouncementProvider struct {
	*UI
	notices []AccessibilityAnnouncement
}

func (p *borrowedAnnouncementProvider) AccessibilityAnnouncements(uint64) []AccessibilityAnnouncement {
	return p.notices
}

type announcementCollector struct{ items []AccessibilityAnnouncement }

func (c *announcementCollector) PublishAnnouncements(items []AccessibilityAnnouncement) error {
	c.items = append(c.items, items...)
	return nil
}
func TestAnnouncementSourceStampDoesNotMutateProviderStorage(t *testing.T) {
	p := &borrowedAnnouncementProvider{UI: NewUI(), notices: []AccessibilityAnnouncement{{Sequence: 1, Text: "Ready"}}}
	sink := &announcementCollector{}
	if err := PublishAccessibilityAnnouncements(p, sink); err != nil {
		t.Fatal(err)
	}
	if p.notices[0].SourceID != 0 || len(sink.items) != 1 || sink.items[0].SourceID != p.AccessibilityAnnouncementSourceID() {
		t.Fatal("source identity missing or provider storage changed")
	}
}

package fluidui

// AccessibilityAnnouncementCursor acknowledges each producer independently.
// It retains scalar source/sequence pairs for the adapter lifetime, so returning
// to an earlier source cannot repeat its speech. Its owner supplies locking.
type AccessibilityAnnouncementCursor map[uint64]uint64

func (c AccessibilityAnnouncementCursor) Contains(a AccessibilityAnnouncement) bool {
	return a.Sequence <= c[a.SourceID]
}
func (c *AccessibilityAnnouncementCursor) Acknowledge(a AccessibilityAnnouncement) {
	if *c == nil {
		*c = make(AccessibilityAnnouncementCursor)
	}
	if a.Sequence > (*c)[a.SourceID] {
		(*c)[a.SourceID] = a.Sequence
	}
}

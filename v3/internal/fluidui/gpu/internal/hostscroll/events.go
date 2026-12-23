// Package hostscroll preserves native scroll precision and gesture boundaries
// for fluidui's adapter. The ordinary Ebitengine wheel API remains unchanged.
package hostscroll

import "sync"

// Event uses AppKit phase bits (zero on other platforms) and deltas positive
// left/up. Precise uses logical pixels; otherwise use lines, or pages with Page.
// Zero-delta begin/end events are significant and must remain ordered.
type Event struct {
	DeltaX, DeltaY, Timestamp float64
	Precise, Page             bool
	Phase, MomentumPhase      uintptr
	// Magnify is a pinch on a trackpad, as a fraction of the size now. An event
	// with it has no scroll deltas.
	Magnify float64
}

var pending struct {
	sync.Mutex
	events []Event
}

func Push(event Event) {
	pending.Lock()
	defer pending.Unlock()
	// Other Ebitengine applications may never drain this optional queue. Bound it
	// and cancel a lost gesture rather than fabricate a refresh from its tail.
	if len(pending.events) >= 256 {
		pending.events = append(pending.events[:0], Event{Phase: 16})
	}
	pending.events = append(pending.events, event)
}

func AppendTo(dst []Event) []Event {
	pending.Lock()
	defer pending.Unlock()
	dst = append(dst, pending.events...)
	pending.events = pending.events[:0]
	return dst
}

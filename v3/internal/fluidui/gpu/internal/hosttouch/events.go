// Package hosttouch preserves browser touch edges between rendered frames.
package hosttouch

import "sync"

const (
	Start = iota + 1
	Move
	End
	Cancel
)

// Event coordinates are logical game coordinates, including the final release.
// Contacts is the number of contacts remaining after the native event.
type Event struct {
	Gesture         uint64
	ID              int
	X, Y            float64
	Phase, Contacts int
}

var pending struct {
	sync.Mutex
	events     []Event
	generation uint64
	gesture    uint64
}

func Push(event Event) {
	pending.Lock()
	defer pending.Unlock()
	if n := len(pending.events); n > 0 && event.Phase == Move {
		last := &pending.events[n-1]
		if last.Phase == Move && last.ID == event.ID && last.Contacts == event.Contacts {
			if last.X == event.X && last.Y == event.Y {
				*last = event
				return
			}
			// Retain turns and reversals: a drag out and back must still cross the
			// application's drag threshold rather than become a stationary tap.
			if n >= 2 {
				previous := pending.events[n-2]
				if (previous.Phase == Start || previous.Phase == Move) && previous.ID == event.ID && previous.Contacts == event.Contacts {
					ax, ay := last.X-previous.X, last.Y-previous.Y
					bx, by := event.X-last.X, event.Y-last.Y
					if ax*by == ay*bx && ax*bx+ay*by >= 0 {
						*last = event
						return
					}
				}
			}
		}
	}
	// An application may never drain this optional bridge. Overflow cancels the
	// interrupted gesture; an orphaned move/end cannot manufacture a new press.
	if len(pending.events) >= 256 {
		pending.gesture = 0
		pending.events = append(pending.events[:0], Event{Phase: Cancel})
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

func BeginGesture() uint64 {
	pending.Lock()
	defer pending.Unlock()
	pending.generation++
	pending.gesture = pending.generation
	return pending.gesture
}
func CurrentGesture() uint64     { pending.Lock(); defer pending.Unlock(); return pending.gesture }
func ValidGesture(g uint64) bool { return g != 0 && g == CurrentGesture() }
func RevokeGesture() {
	pending.Lock()
	defer pending.Unlock()
	pending.gesture = 0
	pending.events = append(pending.events[:0], Event{Phase: Cancel})
}

func TakeCompleteTap(dst []Event) []Event {
	pending.Lock()
	defer pending.Unlock()
	es := pending.events
	if len(es) < 2 || es[0].Phase != Start || es[len(es)-1].Phase != End || es[0].Gesture == 0 || es[0].Gesture != pending.gesture {
		return dst
	}
	for i, e := range es {
		if e.ID != es[0].ID || e.Gesture != es[0].Gesture || i > 0 && i < len(es)-1 && e.Phase != Move {
			return dst
		}
		if i < len(es)-1 && e.Contacts != 1 || i == len(es)-1 && e.Contacts != 0 {
			return dst
		}
	}
	dst = append(dst, es...)
	pending.events = pending.events[:0]
	return dst
}

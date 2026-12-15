package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (g *Stage) pollTouchEvents(focused bool) bool {
	t := &g.touch
	if g.touchSync.consumed {
		g.touchSync.consumed = false
		return true
	}
	return t.dispatchEvents(g.UI, t.events, focused)
}

func (t *touchInput) dispatchEvents(app *fluidui.UI, events []gpu.TouchEvent, focused bool) bool {
	active := t.beginEvents(app, focused)
	for _, e := range events {
		if !focused && e.Phase != gpu.TouchCancel && !gpu.TouchGestureValid(e.Gesture) {
			continue
		}
		if e.Phase == gpu.TouchCancel || e.Contacts > 1 {
			app.CancelPointer()
			t.active, t.blocked, t.gesture, t.owner = false, e.Contacts > 0, 0, nil
			continue
		}
		if t.blocked {
			if e.Contacts == 0 {
				t.blocked = false
			}
			continue
		}
		switch e.Phase {
		case gpu.TouchStart:
			if t.active {
				app.CancelPointer()
			}
			t.gesture, t.owner = e.Gesture, app
			if t.activation != nil {
				t.activation.DispatchDown()
			} else {
				app.TouchDown(e.X, e.Y)
			}
			if gpu.TouchGestureValid(e.Gesture) {
				t.deliveredGesture, t.deliveredOwner = e.Gesture, app
			}
			t.id, t.active = gpu.TouchID(e.ID), true
		case gpu.TouchMove:
			if t.active && t.id == gpu.TouchID(e.ID) {
				app.TouchMove(e.X, e.Y)
			}
		case gpu.TouchEnd:
			if t.active && t.id == gpu.TouchID(e.ID) {
				app.TouchUp(e.X, e.Y)
				t.active, t.owner = false, nil
			}
		}
		t.x, t.y = e.X, e.Y
	}
	return active || t.active || t.blocked || len(events) > 0
}

// beginEvents retires prior ownership before any queued edge is dispatched.
func (t *touchInput) beginEvents(app *fluidui.UI, focused bool) bool {
	if t.owner != app {
		if t.active && t.owner != nil {
			t.owner.CancelPointer()
		}
		t.active, t.gesture, t.owner = false, 0, nil
	}
	active := t.active
	t.deliveredGesture, t.deliveredOwner = 0, nil
	if !focused && !gpu.TouchGestureValid(t.gesture) {
		if t.active {
			app.CancelPointer()
		}
		t.active, t.blocked, t.owner = false, false, nil
		t.gesture = 0
	}
	return active
}

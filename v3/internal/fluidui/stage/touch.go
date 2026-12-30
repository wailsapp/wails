package stage

import (
	"runtime"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type touchInput struct {
	activation                *fluidui.TouchActivation
	ids                       []gpu.TouchID
	events                    []gpu.TouchEvent
	id                        gpu.TouchID
	x, y                      float64
	active, blocked           bool
	fingers                   []touchPoint
	two                       touchPinch
	gesture, deliveredGesture uint64
	owner, deliveredOwner     *fluidui.UI
}

// touchPoint is a finger on the screen, in logical pixels.
type touchPoint struct {
	id   gpu.TouchID
	x, y float64
}

// Snapshot before keyboard callbacks: events arriving while a callback yields
// must not change focus ahead of edits held for the following Update.
func (g *Stage) captureTouchEvents() {
	g.touch.events = g.touch.events[:0]
	if runtime.GOOS == "js" && !g.touchSync.consumed {
		g.touch.events = gpu.AppendFluidUITouchEvents(g.touch.events)
	}
}

func (g *Stage) pollTouch(focused bool) bool {
	if runtime.GOOS == "js" {
		return g.pollTouchEvents(focused)
	}
	t := &g.touch
	t.ids = gpu.AppendTouchIDs(t.ids[:0])
	t.fingers = t.fingers[:0]
	for _, id := range t.ids {
		x, y := gpu.TouchPositionF(id)
		t.fingers = append(t.fingers, touchPoint{id: id, x: x, y: y})
	}
	return t.follow(g.UI, t.fingers, focused)
}

// follow takes the fingers that are on the screen now. One is a pointer, and two pinch
// what zooms. Any others cancel, and nothing more happens until all are lifted.
func (t *touchInput) follow(app *fluidui.UI, fingers []touchPoint, focused bool) bool {
	if focused && len(fingers) == 2 && t.pinch(app, fingers[0], fingers[1]) {
		return true
	}
	if !focused || len(fingers) > 1 || t.two.on {
		if t.active || t.two.on {
			app.CancelPointer()
		}
		busy := len(fingers) > 0 || t.two.on
		t.active, t.blocked, t.two.on = false, len(fingers) > 0, false
		return busy
	}
	if len(fingers) == 0 {
		active := t.active
		if active {
			app.TouchUp(t.x, t.y)
		}
		t.active, t.blocked = false, false
		return active
	}
	if t.blocked {
		return true
	}
	id, x, y := fingers[0].id, fingers[0].x, fingers[0].y
	if t.active && t.id != id {
		app.CancelPointer()
		t.active = false
	}
	if !t.active {
		app.TouchDown(x, y)
	} else {
		app.TouchMove(x, y)
	}
	t.id, t.x, t.y, t.active = id, x, y, true
	return true
}

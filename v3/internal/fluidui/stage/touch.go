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
	gesture, deliveredGesture uint64
	owner, deliveredOwner     *fluidui.UI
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
	if !focused || len(t.ids) > 1 {
		if t.active {
			g.UI.CancelPointer()
		}
		t.active, t.blocked = false, len(t.ids) > 0
		return len(t.ids) > 0
	}
	if len(t.ids) == 0 {
		active := t.active
		if active {
			g.UI.TouchUp(t.x, t.y)
		}
		t.active, t.blocked = false, false
		return active
	}
	if t.blocked {
		return true
	}
	id := t.ids[0]
	x, y := gpu.TouchPositionF(id)
	if t.active && t.id != id {
		g.UI.CancelPointer()
		t.active = false
	}
	if !t.active {
		g.UI.TouchDown(x, y)
	} else {
		g.UI.TouchMove(x, y)
	}
	t.id, t.x, t.y, t.active = id, x, y, true
	return true
}

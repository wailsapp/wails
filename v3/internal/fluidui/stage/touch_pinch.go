package stage

import (
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// touchPinch is a gesture of two fingers on something that zooms.
type touchPinch struct {
	on     bool
	a, b   gpu.TouchID // the fingers, the lower first
	x, y   float64     // the middle between them
	spread float64     // from one to the other
}

// pinch follows two fingers, and reports whether they are on something that zooms.
func (t *touchInput) pinch(app *fluidui.UI, first, second touchPoint) bool {
	now := touchPinch{on: true, a: min(first.id, second.id), b: max(first.id, second.id),
		x: (first.x + second.x) / 2, y: (first.y + second.y) / 2,
		spread: max(1, math.Hypot(second.x-first.x, second.y-first.y))}
	last := t.two
	if !last.on {
		if t.blocked || !app.HostPinchStart(uihost.Key{}, now.x, now.y) {
			return false
		}
		t.active = false
	} else if last.a != now.a || last.b != now.b {
		return false
	} else {
		app.HostPinchMove(uihost.Key{}, last.x, last.y, now.x, now.y, now.spread/last.spread)
	}
	t.two = now
	return true
}

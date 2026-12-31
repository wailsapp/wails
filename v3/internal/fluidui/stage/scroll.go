package stage

import (
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// NSEventPhase is a bitmask, including zero-delta begin/end/cancel events.
// The browser hook uses phase zero and preserves WheelEvent's delta units.
func nativeScrollInput(e gpu.ScrollEvent, x, y, width, height int, shift bool) fluidui.ScrollInput {
	dx, dy := -e.DeltaX, -e.DeltaY
	if e.Page {
		dx *= float64(width)
		dy *= float64(height)
	} else if !e.Precise {
		dx *= 40
		dy *= 40
	}
	if shift && dx == 0 {
		dx, dy = dy, 0
	}
	phase := e.Phase
	if e.MomentumPhase != 0 {
		phase = e.MomentumPhase
	}
	p := fluidui.ScrollDelta
	switch {
	case phase&16 != 0:
		p = fluidui.ScrollCancel
	case phase&8 != 0:
		p = fluidui.ScrollEnd
	case phase&1 != 0 || phase&32 != 0:
		p = fluidui.ScrollBegin
	case phase != 0:
		p = fluidui.ScrollUpdate
	}
	return fluidui.ScrollInput{X: float64(x), Y: float64(y), DeltaX: dx, DeltaY: dy, Precise: e.Precise, Phase: p, Momentum: e.MomentumPhase != 0}
}

func (g *Stage) stepScroll(now time.Time) {
	elapsed := now.Sub(g.scrollUpdated).Seconds()
	if g.scrollUpdated.IsZero() {
		elapsed = 0
	}
	g.scrollUpdated = now
	if g.UI.StepScroll(elapsed) {
		g.frameValid, g.fullPending = false, true
	}
	if g.layoutOwed && !g.UI.HostScrolled(uihost.Key{}) {
		// The scroll is over: make up for the layouts it did without.
		g.Invalidate()
		g.layoutOwed, g.scrollKept = false, true
	}
}

func (g *Stage) pollScroll(x, y int, shift, focused bool) bool {
	g.scrollEvents = gpu.AppendFluidUIScrollEvents(g.scrollEvents[:0])
	dx, dy := gpu.Wheel()
	return g.dispatchScroll(g.scrollEvents, dx, dy, x, y, shift, focused)
}

// dispatchScroll hands this update's scroll input to the UI and reports
// whether the input needs a full layout. Native events are
// handled whether or not the window is focused: the platform sends them to the
// window under the pointer, as every desktop scrolls an inactive window, and
// the host has already moved the pointer to where each one happened. Draining
// them here, rather than leaving them queued, also keeps stale finger releases
// from refreshing a view after focus returns. The wheel fallback, which has no
// position of its own, is used only while focused.
func (g *Stage) dispatchScroll(events []gpu.ScrollEvent, dx, dy float64, x, y int, shift, focused bool) bool {
	if len(events) > 0 {
		targetOnly := true
		for _, event := range events {
			if !g.retargetWheel(event, x, y, shift) {
				targetOnly = false
			}
		}
		if targetOnly {
			// A touchpad has moved the pixels, and a wheel's next physics step will.
			// Refresh hover at the stationary pointer just as a layout would, without
			// reflowing.
			g.pointerLayoutReady, g.scrollKept, g.layoutOwed = false, true, true
			g.frameValid, g.fullPending = false, true
			return false
		}
		return true
	}
	if !focused || dx == 0 && dy == 0 {
		return false
	}
	// Windows/Linux wheel ticks use the same shared smooth motion and inferred
	// release. macOS/browser events above already carry precise logical deltas.
	if shift && dx == 0 {
		dx, dy = dy, 0
	}
	g.UI.Wheel(float64(x), float64(y), -dx*40, -dy*40)
	return true
}

// retargetWheel delivers one native event and reports whether it only went on with
// an existing scroll, so that the layout still holds.
func (g *Stage) retargetWheel(event gpu.ScrollEvent, x, y int, shift bool) bool {
	if event.Magnify != 0 {
		g.UI.Pinch(float64(x), float64(y), 1+event.Magnify)
		return false
	}
	in := nativeScrollInput(event, x, y, g.Width, g.Height, shift)
	in.Modifiers.Control = gpu.IsKeyPressed(gpu.KeyControl)
	in.Modifiers.Meta = gpu.IsKeyPressed(gpu.KeyMeta)
	if in.Phase == fluidui.ScrollCancel {
		g.UI.CancelPointer()
		g.touch.active = false
		g.touch.blocked = true
	}
	return g.UI.HostWheel(uihost.Key{}, in)
}

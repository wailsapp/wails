package automation

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
)

const (
	pointerHold = 2.0
	pointerFade = .4
	ringLife    = .55
)

// InputVisuals draws app-local automation feedback on the GPU. Observe, Step,
// and Draw belong on the app's UI goroutine. The zero value is ready to use.
// It never changes input coordinates or intercepts hit testing. Key and text
// events accumulate in a centered row, then fall away after a quiet interval.
type InputVisuals struct {
	x, y                 float64
	pointerAt, releaseAt float64
	pointer, pressed     bool
	releasing, dirty     bool
	rings                [8]inputRing
	ringNext             int
	keyboard             keyboardVisuals
	previous             inputVisualFrame
}

type inputRing struct {
	x, y, at float64
	active   bool
}

type inputVisualFrame struct {
	cursorAlpha, cursorScale float64
	keyboard                 keyboardFrame
	rings                    [8]float64
}

func NewInputVisuals() *InputVisuals { return &InputVisuals{} }

// Observe receives an event when it is actually dispatched, after any timed
// pointer interpolation. now is the app's monotonically increasing seconds.
func (v *InputVisuals) Observe(e InputEvent, now float64) {
	if v == nil {
		return
	}
	switch e.Type {
	case "move", "down", "up", "click", "scroll":
		v.x, v.y, v.pointerAt, v.pointer = e.X, e.Y, now, true
	}
	switch e.Type {
	case "down":
		v.pressed, v.releasing = true, false
		v.addRing(e.X, e.Y, now)
	case "up", "click":
		v.pressed, v.releasing, v.releaseAt = false, true, now
		if e.Type == "click" {
			v.addRing(e.X, e.Y, now)
		}
	case "key":
		v.keyboard.append(inputKeycaps(e), now)
	case "text":
		v.keyboard.append(textKeycaps(e.Text), now)
	case "reset":
		*v = InputVisuals{}
	}
	v.dirty = true
}

func (v *InputVisuals) addRing(x, y, now float64) {
	v.rings[v.ringNext] = inputRing{x: x, y: y, at: now, active: true}
	v.ringNext = (v.ringNext + 1) % len(v.rings)
}

// Step reports visual changes, including the final frame that erases feedback. A
// pointer at rest, faded feedback and settled keycaps do not cause continuous repainting.
func (v *InputVisuals) Step(now float64, reducedMotion bool) bool {
	if v == nil {
		return false
	}
	next := v.frame(now, reducedMotion)
	changed := v.dirty || next != v.previous
	v.previous, v.dirty = next, false
	return changed
}

func (v *InputVisuals) frame(now float64, reduced bool) inputVisualFrame {
	var f inputVisualFrame
	if v.pointer {
		f.cursorAlpha = feedbackAlpha(now-v.pointerAt, pointerHold, pointerFade, reduced)
		f.cursorScale = 1
		if v.pressed {
			f.cursorAlpha = 1
		}
		if !reduced {
			f.cursorScale = v.pointerScale(now)
		}
	}
	f.keyboard = v.keyboard.frame(now, reduced)
	for i, ring := range v.rings {
		f.rings[i] = ring.progress(now, reduced)
	}
	return f
}

func (r inputRing) progress(now float64, reduced bool) float64 {
	age := max(0, now-r.at)
	if !r.active || age >= ringLife {
		return 0
	}
	if reduced {
		if age < .2 {
			return .7
		}
		return 0
	}
	return max(.001, age/ringLife)
}

func (v *InputVisuals) pointerScale(now float64) float64 {
	if v.pressed {
		return .88
	}
	if v.releasing {
		t := min(1, max(0, now-v.releaseAt)/.18)
		return 1 - .12*math.Pow(1-t, 3)
	}
	return 1
}

func feedbackAlpha(age, hold, fade float64, reduced bool) float64 {
	if reduced {
		if age < hold+fade {
			return 1
		}
		return 0
	}
	return 1 - min(1, max(0, (age-hold)/fade))
}

// Draw adds feedback above the app, including in screenshots and recordings.
// All geometry, shadows, and composition use the existing GPU renderer; there
// are no raster images, readbacks, native cursor calls, or platform bridges.
func (v *InputVisuals) Draw(r *fluidui.Renderer, viewport fluidui.Rect, now float64, reducedMotion bool) {
	if v == nil || r == nil || viewport.W <= 0 || viewport.H <= 0 {
		return
	}
	v.keyboard.resize(viewport.W-24, now)
	f := v.frame(now, reducedMotion)
	v.drawRings(r, f, reducedMotion)
	if f.cursorAlpha > 0 {
		v.drawPointer(r, f)
	}
	if viewport.W >= 80 && viewport.H >= 80 {
		v.keyboard.draw(r, viewport, f.keyboard)
	}
}

func (v *InputVisuals) drawRings(r *fluidui.Renderer, f inputVisualFrame, reduced bool) {
	for i, progress := range f.rings {
		if progress == 0 {
			continue
		}
		ring := v.rings[i]
		radius, alpha := 7+17*(1-math.Pow(1-progress, 3)), 1-progress
		if reduced {
			radius, alpha = 12, .7
		}
		b := fluidui.Rect{X: ring.x - radius, Y: ring.y - radius, W: 2 * radius, H: 2 * radius}
		r.Fill(b, radius, feedbackColor(13, 148, 136, alpha*.13))
		r.Border(b, radius, 2, feedbackColor(13, 148, 136, alpha*.85))
	}
}

func pointerPolygon(shape [][2]float64, x, y, scale float64) [][2]float64 {
	points := make([][2]float64, len(shape))
	for i, p := range shape {
		points[i] = [2]float64{x + p[0]*scale, y + p[1]*scale}
	}
	return points
}

func feedbackColor(r, g, b uint8, alpha float64) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: uint8(math.Round(255 * min(1, max(0, alpha))))}
}

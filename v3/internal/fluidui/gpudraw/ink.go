package gpudraw

import (
	"image"
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Ink is the extent of what a widget draws, measured as the draws are issued: the union of
// the rectangles the geometry covers, within the clips that apply. A host that repaints part
// of a frame uses it to know which widgets can have drawn into a rectangle.

// (in float32, which the pixels it is rounded to need no more than: a measure is made for
// every draw recorded, and copied)
type inkBox struct {
	x0, y0, x1, y1 float32
	any            bool
	raw            rawBox // the same before the clips
}

type rawBox struct {
	x0, y0, x1, y1 float32
	any            bool
}

func (k *inkBox) addRaw(x0, y0, x1, y1 float64) {
	r := &k.raw
	a, b, c, d := float32(x0), float32(y0), float32(x1), float32(y1)
	if !r.any {
		r.x0, r.y0, r.x1, r.y1, r.any = a, b, c, d, true
		return
	}
	r.x0, r.y0, r.x1, r.y1 = min(r.x0, a), min(r.y0, b), max(r.x1, c), max(r.y1, d)
}

// addBox and addRawBox add another measure.
func (k *inkBox) addBox(o inkBox) {
	if !o.any {
		return
	}
	if !k.any {
		k.x0, k.y0, k.x1, k.y1, k.any = o.x0, o.y0, o.x1, o.y1, true
		return
	}
	k.x0, k.y0, k.x1, k.y1 = min(k.x0, o.x0), min(k.y0, o.y0), max(k.x1, o.x1), max(k.y1, o.y1)
}

func (k *inkBox) addRawBox(o rawBox) {
	if !o.any {
		return
	}
	r := &k.raw
	if !r.any {
		*r = o
		return
	}
	r.x0, r.y0, r.x1, r.y1 = min(r.x0, o.x0), min(r.y0, o.y0), max(r.x1, o.x1), max(r.y1, o.y1)
}

// measuring reports whether what is drawn now is measured.
func (b *Backend) measuring() bool { return !b.inkMuted && (b.inLeaf || len(b.inkStack) != 0) }

func (k inkBox) inner() rawBox { return rawBox{k.x0, k.y0, k.x1, k.y1, k.any} }

func (r rawBox) rect() [4]float32 {
	return inkBox{x0: r.x0, y0: r.y0, x1: r.x1, y1: r.y1, any: r.any}.rect()
}

func (k *inkBox) add(x0, y0, x1, y1 float64) {
	a, b, c, d := float32(x0), float32(y0), float32(x1), float32(y1)
	if !k.any {
		k.x0, k.y0, k.x1, k.y1, k.any = a, b, c, d, true
		return
	}
	k.x0, k.y0, k.x1, k.y1 = min(k.x0, a), min(k.y0, b), max(k.x1, c), max(k.y1, d)
}

// InkBegin starts measuring what is drawn until the matching InkEnd. Measures nest: the
// outer one includes what the inner ones drew.
func (b *Backend) InkBegin() { b.inkStack = append(b.inkStack, inkBox{}) }

// InkEnd ends the innermost measure and returns the rectangle (logical) that the draws
// within it covered: empty if nothing was drawn.
func (b *Backend) InkEnd() fluidui.Rect {
	n := len(b.inkStack)
	if n == 0 {
		return fluidui.Rect{}
	}
	box := b.inkStack[n-1]
	b.inkStack = b.inkStack[:n-1]
	if r := box.raw; r.any && n > 1 {
		b.inkStack[n-2].addRawBox(r)
	}
	if !box.any {
		return fluidui.Rect{}
	}
	if n > 1 {
		b.inkStack[n-2].addBox(box)
	}
	x0, y0, x1, y1 := float64(box.x0), float64(box.y0), float64(box.x1), float64(box.y1)
	return fluidui.Rect{X: x0 / b.scale, Y: y0 / b.scale, W: (x1 - x0) / b.scale, H: (y1 - y0) / b.scale}
}

// ReadsTarget reports whether anything drawn since the last Clear took its pixels from the
// target (glass blurring what is behind it): a rectangle of the frame is then not a function
// of what is drawn within it.
func (b *Backend) ReadsTarget() bool { return b.readsTarget }

// ink records that a draw covered the physical rectangle, as far as the clips allow.
func (b *Backend) ink(x0, y0, x1, y1 float64) {
	var top *inkBox
	switch {
	case b.inLeaf: // (a recorded call: see recCall)
		top = &b.leafInk
	case len(b.inkStack) != 0:
		top = &b.inkStack[len(b.inkStack)-1]
	default:
		return
	}
	top.addRaw(x0, y0, x1, y1)
	x0, y0, x1, y1 = hi(x0, 0), hi(y0, 0), lo(x1, float64(b.width)), lo(y1, float64(b.height))
	for i := range b.clips {
		c := &b.clips[i]
		if c.outside || c.inverse != ([6]float64{}) {
			continue // (it does not bound where the draw lands)
		}
		x0, y0, x1, y1 = hi(x0, c.box.X), hi(y0, c.box.Y), lo(x1, c.box.X+c.box.W), lo(y1, c.box.Y+c.box.H)
	}
	if x1 > x0 && y1 > y0 {
		top.add(x0, y0, x1, y1)
	}
}

// inkEverywhere records a draw whose extent is not known as covering the whole target.
func (b *Backend) inkEverywhere() { b.ink(0, 0, float64(b.width), float64(b.height)) }

// ClearRegion replaces the pixels of the region (logical, on whole pixels) with the colour,
// as Clear does for the whole target.
func (b *Backend) ClearRegion(region fluidui.Rect, c color.Color) {
	if b.closed || !validRect(region) {
		return
	}
	if b.recording() {
		b.recCall(&Entry{Op: OpClearRegion, r: region, c: c})
		defer b.recEnd()
	}
	b.Flush()
	p := b.physical(region)
	area := image.Rect(int(math.Round(p.X)), int(math.Round(p.Y)), int(math.Round(p.X+p.W)), int(math.Round(p.Y+p.H))).
		Intersect(b.destination.Bounds())
	if area.Empty() {
		return
	}
	b.ink(float64(area.Min.X), float64(area.Min.Y), float64(area.Max.X), float64(area.Max.Y))
	if b.dry {
		return
	}
	b.modify()
	b.destination.SubImage(area).(*gpu.Image).Fill(c)
	b.shared.stats.DrawCalls++
}

// lo and hi are min and max of coordinates, which are finite: without math.Min's care for NaN
// and signed zeros, which the ink of every draw would pay for.
func lo(a, b float64) float64 {
	if b < a {
		return b
	}
	return a
}

func hi(a, b float64) float64 {
	if b > a {
		return b
	}
	return a
}

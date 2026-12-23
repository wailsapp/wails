package fluidui

import (
	"image/color"
	"math"
)

// gpuBackendGradient optionally paints a rounded vertical gradient without
// generating a bitmap. Existing backends can use the renderer's fill fallback.
type gpuBackendGradient interface {
	FillVerticalGradient(Rect, float64, color.Color, color.Color)
}

// FillVerticalGradient interpolates premultiplied colours from top to bottom.
// The native GPU backend batches gradient geometry with ordinary shapes.
func (r *Renderer) FillVerticalGradient(b Rect, radius float64, top, bottom color.Color) {
	if !validRenderBounds(b) || !finite(radius) {
		return
	}
	if r.panel != nil && r.panelFill(b, radius, verticalPaint(top, bottom)) {
		return
	}
	if g, ok := r.gpu.(gpuBackendGradient); ok {
		g.FillVerticalGradient(b, radius, top, bottom)
		return
	}
	tr, tg, tb, ta := top.RGBA()
	br, bg, bb, ba := bottom.RGBA()
	channel := func(a, z uint32, f float64) uint16 {
		return uint16(math.Round(float64(a)*(1-f) + float64(z)*f))
	}
	r.clip(b, radius, func() {
		steps := min(256, max(1, int(math.Ceil(b.H*r.scale))))
		for i := 0; i < steps; i++ {
			f := (float64(i) + .5) / float64(steps)
			ink := color.RGBA64{R: channel(tr, br, f), G: channel(tg, bg, f), B: channel(tb, bb, f), A: channel(ta, ba, f)}
			y := b.Y + b.H*float64(i)/float64(steps)
			r.Fill(Rect{X: b.X, Y: y, W: b.W, H: b.H / float64(steps)}, 0, ink)
		}
	})
}

// Shadow paints a soft rounded shadow. Bounds describe its solid source shape;
// blur and radius are logical pixels. Painting respects current clip and opacity.
func (r *Renderer) Shadow(b Rect, radius, blur float64, ink color.Color) {
	if !validRenderBounds(b) || !finite(radius) || !finite(blur) || blur <= 0 {
		return
	}
	r.shadow(b, radius, blur, ink)
}

package fluidui

import "math"

// scrollDrawnOffset is the offset a scroll area's content is at: while the tree is drawn, its
// visual offset on whole pixels, as browsers draw a scroll; otherwise (layout, input, Bounds)
// the visual offset itself. Content moved by whole pixels is drawn the same, so a backend that
// keeps the last frame can move its pixels instead of drawing it again (ScrollContentBackend),
// and what it drew of the content too (ReuseBackend): at whole scales the pixels are logical
// (some of what widgets draw is rounded to logical pixels, which a move by part of one would
// not move as much); at others, device pixels.
func (ui *UI) scrollDrawnOffset(w *Widget) ScrollOffset {
	o := scrollVisualOffset(w)
	if s := ui.drawScale; s > 0 && ui.drawing {
		if s == math.Trunc(s) {
			s = 1
		}
		o.X, o.Y = math.Round(o.X*s)/s, math.Round(o.Y*s)/s
	}
	return o
}

// noteDrawScale keeps the scale of the renderer drawing the tree, for scrollDrawnOffset.
func (ui *UI) noteDrawScale(r *Renderer) {
	if r != nil && r.scale > 0 && !math.IsInf(r.scale, 0) {
		ui.drawScale = r.scale
	}
}

// ScrollContentBackend optionally learns which draws are the content of a scroll area: draw
// draws the content of the area id, whose viewport (logical pixels) shows it moved by -offset.
// A backend that keeps the last frame can then move the pixels of a scroll instead of drawing
// them again.
type ScrollContentBackend interface {
	ScrollContent(id string, viewport Rect, offset [2]float64, draw func())
}

func (r *Renderer) scrollContent(id string, viewport Rect, offset ScrollOffset, draw func()) {
	if b, ok := r.gpu.(ScrollContentBackend); ok {
		b.ScrollContent(id, viewport, [2]float64{offset.X, offset.Y}, draw)
		return
	}
	draw()
}

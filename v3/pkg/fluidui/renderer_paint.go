package fluidui

import (
	"image/color"
	"math"
)

func (r *Renderer) opacity(value float64, draw func()) {
	if r.gpu != nil {
		r.gpu.Opacity(value, draw)
		return
	}
	native.c.PushGroup(r.context)
	draw()
	native.c.PopGroup(r.context)
	native.c.PaintAlpha(r.context, value)
}

func (r *Renderer) shadow(b Rect, radius, blur float64, c color.Color) {
	if r.panel != nil && r.panelShadow(b, radius, blur, c) {
		return
	}
	if r.gpu != nil {
		r.gpu.Shadow(b, radius, blur, c)
		return
	}
}

func (r *Renderer) outside(b Rect, radius float64, draw func()) {
	if r.panel != nil {
		radius = r.panel.radiusOf(radius)
	}
	if r.gpu != nil {
		r.gpu.Outside(b, radius, draw)
		return
	}
}

func (r *Renderer) shadowXs(b Rect, radius float64, opaque bool) {
	r.shadowClip(b, radius, opaque, func() { r.shadow(Rect{b.X, b.Y + 1, b.W, b.H}, radius, 2, alpha(rgb(0), .05)) })
}

func (r *Renderer) shadowClip(b Rect, radius float64, opaque bool, draw func()) {
	if opaque {
		b = b.Inset(1)
		radius = math.Max(0, radius-1)
	}
	r.outside(b, radius, draw)
}

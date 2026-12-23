package fluidui

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// cairoIconPath traces Lucide geometry onto a Cairo context. Cairo has no
// quadratic curve, so those are raised to cubics.
type cairoIconPath struct {
	context uintptr
	x, y    float32
}

func (p *cairoIconPath) MoveTo(x, y float32) {
	native.c.MoveTo(p.context, float64(x), float64(y))
	p.x, p.y = x, y
}

func (p *cairoIconPath) LineTo(x, y float32) {
	native.c.LineTo(p.context, float64(x), float64(y))
	p.x, p.y = x, y
}

func (p *cairoIconPath) QuadTo(cx, cy, x, y float32) {
	p.CubicTo(p.x+(cx-p.x)*2/3, p.y+(cy-p.y)*2/3, x+(cx-x)*2/3, y+(cy-y)*2/3, x, y)
}

func (p *cairoIconPath) CubicTo(x1, y1, x2, y2, x, y float32) {
	native.c.CurveTo(p.context, float64(x1), float64(y1), float64(x2), float64(y2), float64(x), float64(y))
	p.x, p.y = x, y
}

func (p *cairoIconPath) Close() { native.c.ClosePath(p.context) }

// cairoIcon draws an icon on the CPU renderer, for pictures taken without a GPU.
func (r *Renderer) cairoIcon(bounds Rect, icon lucide.Icon, width float64, ink color.NRGBA) {
	r.clip(bounds, 0, func() {
		path := &cairoIconPath{context: r.context}
		scale := float32(bounds.W / 24)
		for element := range icon.Elements() {
			native.c.NewPath(r.context)
			element.Trace(path, scale, float32(bounds.X), float32(bounds.Y))
			r.source(ink)
			if element.Filled() {
				native.c.Fill(r.context)
				continue
			}
			native.c.LineWidth(r.context, width)
			native.c.LineCap(r.context, 1)
			native.c.LineJoin(r.context, 1)
			native.c.Stroke(r.context)
		}
	})
}

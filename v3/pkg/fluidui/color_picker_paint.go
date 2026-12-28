package fluidui

import "image/color"

func (p *ColorPicker) paintSwatch(r *Renderer, bounds Rect) {
	b := bounds.Inset(1)
	r.clip(b, 5, func() {
		paintColorChecker(r, b)
		r.Fill(b, 0, p.color)
	})
	r.Border(bounds, 6, 1, r.Theme.Border)
}

func (p *ColorPicker) paintField(r *Renderer, bounds Rect, field string) {
	b := bounds.Inset(5)
	x, y := b.X, b.Y+b.H/2
	switch field {
	case "sv":
		hue := hsvColor(p.hue, 1, 1, 255)
		paintColorRamp(r, b, false, []ColorStop{{Offset: 0, Color: color.NRGBA{255, 255, 255, 255}}, {Offset: 1, Color: hue}})
		paintColorRamp(r, b, true, []ColorStop{{Offset: 0, Color: color.NRGBA{}}, {Offset: 1, Color: color.NRGBA{A: 255}}})
		x, y = b.X+p.sat*b.W, b.Y+(1-p.val)*b.H
	case "hue":
		stops := make([]ColorStop, 7)
		for i := range stops {
			stops[i] = ColorStop{Offset: float64(i) / 6, Color: hsvColor(float64(i)*60, 1, 1, 255)}
		}
		paintColorRamp(r, b, false, stops)
		x = b.X + p.hue/360*b.W
	case "alpha":
		paintColorChecker(r, b)
		clear, opaque := p.color, p.color
		clear.A, opaque.A = 0, 255
		paintColorRamp(r, b, false, []ColorStop{{Offset: 0, Color: clear}, {Offset: 1, Color: opaque}})
		x = b.X + float64(p.color.A)/255*b.W
	}
	r.Border(b, 3, 1, r.Theme.Border)
	marker := Rect{X: x - 4, Y: y - 4, W: 8, H: 8}
	r.Border(marker.Inset(-1), 5, 1, color.NRGBA{A: 190})
	r.Border(marker, 4, 2, color.NRGBA{255, 255, 255, 255})
}

func paintColorRamp(r *Renderer, bounds Rect, vertical bool, stops []ColorStop) {
	gradient := &Gradient{X1: 1, Stops: stops}
	if vertical {
		gradient.X1, gradient.Y1 = 0, 1
	}
	_ = r.DrawSurface(bounds, SurfaceStyle{Radius: 3, Fill: Paint{Gradient: gradient}})
}

func paintColorChecker(r *Renderer, b Rect) {
	r.Fill(b, 0, color.NRGBA{224, 224, 224, 255})
	const cell = 6.0
	for y := b.Y; y < b.Y+b.H; y += cell {
		for x := b.X; x < b.X+b.W; x += cell {
			if (int((x-b.X)/cell)+int((y-b.Y)/cell))%2 == 0 {
				r.Fill(Rect{X: x, Y: y, W: min(cell, b.X+b.W-x), H: min(cell, b.Y+b.H-y)}, 0, color.NRGBA{156, 156, 156, 255})
			}
		}
	}
}

package borealis

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

func SelectionColors(t fluidui.Theme, kind fluidui.Kind, s fluidui.ControlState) (fill, edge color.NRGBA) {
	p := Presentation(s)
	fill, edge = t.Muted, Mix(t.Input, t.Foreground, .12)
	if !t.Dark {
		fill = t.Popover
	}
	if kind == fluidui.SwitchKind {
		fill, edge = t.Secondary, Mix(t.Secondary, t.Input, .25)
	}
	fill = Mix(fill, t.Secondary, .35*p.Hover*(1-p.Checked))
	edge = Mix(edge, t.Ring, .35*p.Hover*(1-p.Checked))
	fill, edge = Mix(fill, t.Primary, p.Checked), Mix(edge, t.Primary, p.Checked)
	fill = Mix(fill, t.Foreground, .10*p.Pressed)
	if s.Invalid {
		edge = t.Destructive
	}
	return
}

func paintSelection(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	r.WithOpacity(s.DisabledOpacity(.45), func() {
		b, radius := w.Bounds, 4.
		if w.Kind == fluidui.SwitchKind || w.Kind == fluidui.RadioKind {
			radius = b.H / 2
		}
		fill, edge := SelectionColors(r.Theme, w.Kind, s)
		if s.Focused && !s.Disabled {
			FocusRing(r, b, radius)
		}
		if g, lit := rigOf(r.Theme); lit {
			g.field(r, b, radius, fill, edge, 1-.6*Presentation(s).Checked)
		} else {
			r.Fill(b, radius, fill)
			r.Border(b, radius, 1, edge)
		}
		paintSelectionMark(r, w, s)
	})
	return true
}

func paintSelectionMark(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) {
	b, t := w.Bounds, r.Theme
	p := Presentation(s)
	switch w.Kind {
	case fluidui.RadioKind:
		if p.Checked > 0 {
			r.WithOpacity(p.Checked, func() {
				inset := 5 + (1 - p.Checked)
				r.Fill(b.Inset(inset), max(0, b.W/2-inset), t.PrimaryForeground)
			})
		}
	case fluidui.CheckboxKind:
		if p.Indeterminate > 0 {
			r.WithOpacity(p.Indeterminate, func() {
				r.Fill(fluidui.Rect{X: b.X + 4, Y: b.Y + b.H/2 - 1, W: max(0, b.W-8), H: 2}, 1, t.PrimaryForeground)
			})
		}
		if amount := max(0, p.Checked-p.Indeterminate); amount > 0 {
			r.WithOpacity(amount, func() { DrawIcon(r, b.Inset(2+(1-amount)*.5), Check, t.PrimaryForeground) })
		}
	case fluidui.SwitchKind:
		size := b.H - 4
		x := b.X + 2 + (b.W-size-4)*p.Checked
		thumb := fluidui.Rect{X: x, Y: b.Y + 2, W: size, H: size}
		if g, lit := rigOf(t); lit {
			g.knob(r, thumb, matPaperWhite)
			return
		}
		r.Shadow(fluidui.Rect{X: thumb.X, Y: thumb.Y + 1, W: thumb.W, H: thumb.H}, size/2, 2, ShadowInk(t, .12))
		r.Fill(thumb, size/2, matPaperWhite)
	}
}

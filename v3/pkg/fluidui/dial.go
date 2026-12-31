package fluidui

import (
	"image/color"
	"math"
)

// NewDial is a slider drawn as a round dial: drag across it, or use the slider's
// arrow, Home and End keys. Its value, range, step and callbacks are a Slider's.
func NewDial(p SliderProps) Element {
	return idNewDial(placeholderID(), p)
}

// idNewDial is NewDial with the ID it is given.
func idNewDial(id string, p SliderProps) Element {
	e := idNewSlider(id, p).WithFlex(FlexStyle{Width: Px(52), Height: Px(52), NoShrink: true})
	e.Widget.PaintControl = func(r *Renderer, w *Widget, s ControlState) bool {
		r.WithOpacity(s.DisabledOpacity(.45), func() { paintDial(r, w, s) })
		return true
	}
	return e
}

func paintDial(r *Renderer, w *Widget, s ControlState) {
	b := w.Bounds
	size := min(b.W, b.H)
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	ring := Rect{X: cx - size/2 + 2, Y: cy - size/2 + 2, W: size - 4, H: size - 4}
	f := 0.
	if w.Max > w.Min {
		f = unitFraction((w.Value - w.Min) / (w.Max - w.Min))
	}
	if s.Focused {
		r.Border(ring.Inset(-2), size/2, 2, r.Theme.Ring)
	}
	dialArc(r, cx, cy, size/2-3, 2, 1, r.Theme.Border)
	dialArc(r, cx, cy, size/2-3, 2, f, r.Theme.Ring)
	cap := ring.Inset(size * .13)
	fill := r.Theme.Card
	if s.Hovered {
		fill = mixInk(fill, r.Theme.Secondary, .6)
	}
	if s.Pressed {
		fill = mixInk(fill, r.Theme.Background, .4)
	}
	r.paintControlBody(cap, fill, r.Theme.Input, cap.W/2, !s.Pressed)
	a := (.75 + f*1.5) * math.Pi
	ux, uy := math.Cos(a), math.Sin(a)
	near, far := cap.W*.20, cap.W*.38
	width := max(1, size*.018)
	ink := r.Theme.Ring
	if s.Hovered {
		ink = r.Theme.Foreground
	}
	r.Polygon([][2]float64{{cx + ux*near - uy*width, cy + uy*near + ux*width}, {cx + ux*far - uy*width, cy + uy*far + ux*width}, {cx + ux*far + uy*width, cy + uy*far - ux*width}, {cx + ux*near + uy*width, cy + uy*near - ux*width}}, ink)
}

// arc is a single annular polygon, so joins cannot expose the surface below.
func dialArc(r *Renderer, cx, cy, radius, width, fraction float64, ink color.Color) {
	if fraction <= 0 || radius <= width {
		return
	}
	steps := max(1, int(math.Ceil(64*fraction)))
	points := make([][2]float64, 0, (steps+1)*2)
	for i := 0; i <= steps; i++ {
		a := (.75 + float64(i)/float64(steps)*1.5*fraction) * math.Pi
		points = append(points, [2]float64{cx + math.Cos(a)*radius, cy + math.Sin(a)*radius})
	}
	for i := steps; i >= 0; i-- {
		a := (.75 + float64(i)/float64(steps)*1.5*fraction) * math.Pi
		points = append(points, [2]float64{cx + math.Cos(a)*(radius-width), cy + math.Sin(a)*(radius-width)})
	}
	r.Polygon(points, ink)
}

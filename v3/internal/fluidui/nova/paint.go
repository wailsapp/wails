package nova

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/skinkit"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Shared helpers live in skinkit so other component sets reuse them.
var (
	blend   = skinkit.Mix
	opacity = skinkit.WithAlpha
	fitText = skinkit.FitText
)

func paintPanel(r *fluidui.Renderer, b fluidui.Rect) {
	r.FillVerticalGradient(b, metrics.ControlRadius, r.Theme.Card, blend(r.Theme.Card, r.Theme.Background, .40))
	r.Border(b, metrics.ControlRadius, 1, r.Theme.Border)
}

func paintFrame(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	b, t := w.Bounds, r.Theme
	a := 1.
	if s.Disabled {
		a = .5
	}
	r.WithOpacity(a, func() {
		edge := t.Input
		if s.Focused && !s.Disabled {
			edge = t.Ring
		}
		if s.Invalid {
			edge = t.Destructive
		}
		if s.Focused && !s.Disabled {
			r.Shadow(b, metrics.ControlRadius, 7, opacity(edge, .24))
		}
		r.FillVerticalGradient(b, metrics.ControlRadius, fluidui.RGB(0x202734), fluidui.RGB(0x1a202b))
		if s.Focused && !s.Disabled {
			r.Border(b.Inset(-1), 8, 2, edge)
		}
		r.Border(b, metrics.ControlRadius, 1, edge)
		r.Border(b.Inset(1), 6, 1, fluidui.RGB(0x242d3d))
	})
	return true
}

func paintControl(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	switch w.Kind {
	case fluidui.ButtonKind, fluidui.DropdownKind, fluidui.ToggleKind, fluidui.TabKind:
		a := 1.
		if s.Disabled {
			a = .45
		}
		r.WithOpacity(a, func() { paintAction(r, w, s, metrics.ControlRadius) })
	case fluidui.CheckboxKind, fluidui.RadioKind, fluidui.SwitchKind:
		paintSelection(r, w, s)
	case fluidui.SliderKind:
		paintSlider(r, w, s)
	case fluidui.SelectKind:
		paintSelect(r, w, s)
	case fluidui.ProgressKind:
		paintProgress(r, w)
	case fluidui.BadgeKind:
		paintBadge(r, w)
	default:
		return false
	}
	return true
}

func paintAction(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState, radius float64) {
	b, t := w.Bounds, r.Theme
	top, bottom, edge, fg := fluidui.RGB(0x293242), fluidui.RGB(0x222a38), t.Input, t.Foreground
	primary := w.Variant == "" || w.Variant == fluidui.Default
	switch w.Variant {
	case fluidui.Destructive:
		top, bottom, edge, fg = fluidui.RGB(0x382027), fluidui.RGB(0x2b1820), fluidui.RGB(0x622631), t.DestructiveForeground
	case fluidui.Link:
		top, bottom, edge, fg = fluidui.RGB(0x142c54), fluidui.RGB(0x102341), fluidui.RGB(0x18417c), t.AccentForeground
	case fluidui.Ghost:
		top, bottom, edge = color.NRGBA{}, color.NRGBA{}, color.NRGBA{}
	case fluidui.Outline:
		top, bottom = fluidui.RGB(0x1c2431), fluidui.RGB(0x171e29)
	}
	if w.Kind == fluidui.TabKind {
		primary = s.Checked
		top, bottom, edge, fg = color.NRGBA{}, color.NRGBA{}, color.NRGBA{}, t.Foreground
	}
	if w.Kind == fluidui.ToggleKind {
		primary = s.Checked
	}
	if primary {
		top, bottom, edge, fg = fluidui.RGB(0x329aff), fluidui.RGB(0x2453ff), fluidui.RGB(0x468bff), t.PrimaryForeground
	}
	if s.Hovered && !s.Disabled {
		if top.A == 0 {
			top, bottom = t.Secondary, t.Secondary
		}
		top, bottom = blend(top, t.Ring, .13), blend(bottom, t.Ring, .1)
	}
	if s.Pressed && !s.Disabled {
		top, bottom = blend(bottom, t.Background, .16), blend(bottom, t.Background, .16)
	}
	if s.Focused && !s.Disabled {
		r.Border(b.Inset(-3), radius+3, 2, opacity(t.Ring, .8))
	}
	if top.A != 0 {
		// Grouped buttons share their inner corners and the border between them.
		r.PaintJoined(b, radius, 8, s.Joins, func(b fluidui.Rect, radius float64) {
			if primary && !s.Pressed {
				r.Shadow(b, radius, 7, opacity(t.Primary, .34))
			}
			r.FillVerticalGradient(b, radius, top, bottom)
			r.Border(b, radius, 1, edge)
			if primary {
				r.Border(b.Inset(1), max(0, radius-1), 1, color.NRGBA{R: 180, G: 220, B: 255, A: 35})
			}
		})
	}
	padding, size := 10., 12.
	if w.Variant == fluidui.Ghost {
		padding = 2
	}
	if w.Text == "" {
		padding = 0
	}
	if radius > 10 {
		size = 13
	}
	paintLabel(r, fluidui.Rect{X: b.X + padding, Y: b.Y, W: max(0, b.W-2*padding), H: b.H}, w.Text, w.Icons, size, fg, true)
}

func drawIcon(r *fluidui.Renderer, b fluidui.Rect, glyph lucide.Icon, ink color.NRGBA) {
	if err := r.DrawIcon(b, glyph, fluidui.IconOptions{Color: ink, StrokeWidth: 1.5, AbsoluteStrokeWidth: true}); err != nil {
		panic(err)
	}
}

func paintLabel(r *fluidui.Renderer, b fluidui.Rect, text string, icons fluidui.IconSlots, size float64, ink color.NRGBA, center bool) {
	const iconSize, gap = 16., 8.
	extra := 0.
	if icons.Leading.Valid() {
		extra += iconSize
		if text != "" || icons.Trailing.Valid() {
			extra += gap
		}
	}
	if icons.Trailing.Valid() {
		extra += iconSize
		if text != "" {
			extra += gap
		}
	}
	text = fitText(r, text, max(0, b.W-extra), size, 400)
	width, _ := r.Measure(text, size, 400)
	x := b.X
	if center {
		x += max(0, (b.W-width-extra)/2)
	}
	if icons.Leading.Valid() {
		drawIcon(r, fluidui.Rect{X: x, Y: b.Y + (b.H-iconSize)/2, W: iconSize, H: iconSize}, icons.Leading, ink)
		x += iconSize + gap
	}
	if text != "" {
		r.Text(fluidui.Rect{X: x, Y: b.Y, W: width, H: b.H}, text, size, 400, ink, false)
		x += width + gap
	}
	if icons.Trailing.Valid() {
		drawIcon(r, fluidui.Rect{X: x, Y: b.Y + (b.H-iconSize)/2, W: iconSize, H: iconSize}, icons.Trailing, ink)
	}
}

func paintSelection(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) {
	b, t := w.Bounds, r.Theme
	radius := 4.
	if w.Kind != fluidui.CheckboxKind {
		radius = b.H / 2
	}
	top, bottom, edge := fluidui.RGB(0x19202b), fluidui.RGB(0x10161f), fluidui.RGB(0x99abc9)
	if w.Kind == fluidui.SwitchKind {
		top, bottom, edge = fluidui.RGB(0x424d60), fluidui.RGB(0x303949), fluidui.RGB(0x576176)
	}
	if s.Checked {
		top, bottom, edge = fluidui.RGB(0x3087ff), fluidui.RGB(0x2055fa), fluidui.RGB(0x4981f0)
	}
	if s.Disabled {
		top, bottom, edge = fluidui.RGB(0x485265), fluidui.RGB(0x3c4557), fluidui.RGB(0x4c576b)
	}
	if s.Invalid {
		edge = t.Destructive
	}
	if s.Focused && !s.Disabled {
		r.Border(b.Inset(-3), radius+3, 2, t.Ring)
	}
	r.FillVerticalGradient(b, radius, top, bottom)
	r.Border(b, radius, 1, edge)
	ink := fluidui.RGB(0xf6f8ff)
	if s.Disabled {
		ink = fluidui.RGB(0x94a1ba)
	}
	switch w.Kind {
	case fluidui.CheckboxKind:
		if s.Checked {
			drawIcon(r, b.Inset(3), lucide.Check, ink)
		}
	case fluidui.RadioKind:
		if s.Checked {
			r.Fill(b.Inset(b.W*.32), b.W/2, ink)
		} else if s.Disabled {
			r.Fill(b.Inset(4), b.W/2, fluidui.RGB(0x1a202e))
		}
	case fluidui.SwitchKind:
		size := b.H - 4
		x := b.X + 2
		if s.Checked {
			x = b.X + b.W - size - 2
		}
		thumb := fluidui.Rect{X: x, Y: b.Y + 2, W: size, H: size}
		if s.Disabled {
			ink = fluidui.RGB(0x7a88a2)
		} else {
			r.Shadow(thumb, size/2, 2, color.NRGBA{A: 100})
		}
		r.FillVerticalGradient(thumb, size/2, ink, blend(ink, fluidui.RGB(0xb4c9ff), .4))
	}
}

func paintSlider(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) {
	b, t := w.Bounds, r.Theme
	fraction := 0.
	if w.Max > w.Min {
		fraction = max(0, min(1, (w.Value-w.Min)/(w.Max-w.Min)))
	}
	// The value may have become NaN since the slider was added.
	if math.IsNaN(fraction) {
		fraction = 0
	}
	track := fluidui.Rect{X: b.X + 8, Y: b.Y + (b.H-7)/2, W: max(0, b.W-16), H: 7}
	a := 1.
	if s.Disabled {
		a = .45
	}
	r.WithOpacity(a, func() {
		r.Fill(track, 3.5, fluidui.RGB(0x313a4c))
		fill := track
		fill.W *= fraction
		r.FillVerticalGradient(fill, 3.5, fluidui.RGB(0x429fff), fluidui.RGB(0x2567ff))
		thumb := fluidui.Rect{X: track.X + track.W*fraction - 7, Y: b.Y + (b.H-14)/2, W: 14, H: 14}
		ink := t.Primary
		if w.Variant == fluidui.Secondary {
			ink = fluidui.RGB(0xdbe8ff)
		}
		r.Shadow(thumb, 7, 3, color.NRGBA{A: 100})
		r.Fill(thumb, 7, ink)
		r.Border(thumb, 7, 1.5, fluidui.RGB(0xdae8ff))
		if s.Focused {
			r.Border(thumb.Inset(-3), 10, 2, t.Ring)
		}
	})
}

func paintSelect(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) {
	paintFrame(r, w, s)
	label, ink := w.Placeholder, r.Theme.MutedForeground
	for _, option := range w.Options {
		if option.Value == w.Choice && w.Choice != "" {
			label, ink = option.Label, r.Theme.Foreground
			break
		}
	}
	b := w.Bounds
	a := 1.
	if s.Disabled {
		a = .5
	}
	r.WithOpacity(a, func() {
		r.Text(fluidui.Rect{X: b.X + 10, Y: b.Y, W: max(0, b.W-34), H: b.H}, fitText(r, label, max(0, b.W-34), 12, 400), 12, 400, ink, false)
		drawIcon(r, fluidui.Rect{X: b.X + b.W - 24, Y: b.Y + (b.H-14)/2, W: 14, H: 14}, lucide.ChevronDown, r.Theme.MutedForeground)
	})
}

func paintProgress(r *fluidui.Renderer, w *fluidui.Widget) {
	b := w.Bounds
	r.Fill(b, b.H/2, fluidui.RGB(0x202836))
	r.Border(b, b.H/2, 1, r.Theme.Border)
	fill := b
	fill.W *= max(0, min(1, w.Value))
	if fill.W > 0 {
		r.FillVerticalGradient(fill, b.H/2, fluidui.RGB(0x398fff), fluidui.RGB(0x235bfc))
		r.Border(fill, b.H/2, .7, fluidui.RGB(0x4c92ff))
	}
}

func badgeColors(t fluidui.Theme, variant fluidui.Variant) (color.NRGBA, color.NRGBA, color.NRGBA) {
	switch variant {
	case fluidui.Default, "":
		return t.Primary, fluidui.RGB(0x458fff), t.PrimaryForeground
	case Success:
		return fluidui.RGB(0x205b49), fluidui.RGB(0x249771), fluidui.RGB(0xe0fff5)
	case Warning:
		return fluidui.RGB(0x594522), fluidui.RGB(0x94702d), fluidui.RGB(0xffe9bd)
	case fluidui.Destructive:
		return fluidui.RGB(0x45242d), fluidui.RGB(0x923943), fluidui.RGB(0xffb6bc)
	case Info:
		return fluidui.RGB(0x253c69), fluidui.RGB(0x3e6bbb), fluidui.RGB(0x94c8ff)
	default:
		return fluidui.RGB(0x323b4c), fluidui.RGB(0x505b70), t.Foreground
	}
}

func paintBadge(r *fluidui.Renderer, w *fluidui.Widget) {
	b := w.Bounds
	fill, edge, ink := badgeColors(r.Theme, w.Variant)
	if w.Variant == fluidui.Default || w.Variant == "" {
		r.Shadow(b, 12, 5, opacity(fill, .25))
		r.FillVerticalGradient(b, 12, fluidui.RGB(0x3995ff), fluidui.RGB(0x2051ff))
	} else {
		r.FillVerticalGradient(b, 12, blend(fill, fluidui.RGB(0xffffff), .03), blend(fill, fluidui.RGB(0), .10))
	}
	r.Border(b, 12, 1, edge)
	r.Text(b, fitText(r, w.Text, max(0, b.W-16), 12, 400), 12, 400, ink, true)
}

func paintRing(r *fluidui.Renderer, w *fluidui.Widget) {
	b := w.Bounds
	size := min(b.W, b.H)
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	radius := (size - 8) / 2
	circle := fluidui.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size}
	r.Border(circle, size/2, 7, fluidui.RGB(0x30394a))
	value := max(0, min(1, w.Value))
	if value > 0 {
		steps := max(2, int(value*128))
		points := make([][2]float64, 0, steps*2+2)
		for i := 0; i <= steps; i++ {
			a := -math.Pi/2 + 2*math.Pi*value*float64(i)/float64(steps)
			points = append(points, [2]float64{cx + (radius+3.5)*math.Cos(a), cy + (radius+3.5)*math.Sin(a)})
		}
		for i := steps; i >= 0; i-- {
			a := -math.Pi/2 + 2*math.Pi*value*float64(i)/float64(steps)
			points = append(points, [2]float64{cx + (radius-3.5)*math.Cos(a), cy + (radius-3.5)*math.Sin(a)})
		}
		r.Polygon(points, fluidui.RGB(0x3262ff))
		for _, a := range []float64{-math.Pi / 2, -math.Pi/2 + 2*math.Pi*value} {
			r.Fill(fluidui.Rect{X: cx + radius*math.Cos(a) - 3.5, Y: cy + radius*math.Sin(a) - 3.5, W: 7, H: 7}, 3.5, fluidui.RGB(0x3262ff))
		}
	}
	r.Text(b, w.Text, 13, 500, r.Theme.Foreground, true)
}

func paintTabList(r *fluidui.Renderer, b fluidui.Rect) {
	r.FillVerticalGradient(b, 8, fluidui.RGB(0x242d3a), fluidui.RGB(0x1b222e))
	r.Border(b, 8, 1, r.Theme.Border)
}

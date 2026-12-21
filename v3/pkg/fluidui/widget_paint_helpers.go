package fluidui

import (
	"image/color"
)

// paintPart asks the skin of the UI being painted to draw a part of a widget, and
// reports whether it did. A widget's own painter calls it for the pieces a skin may
// give its own material (a dial's cap, a grid's header), and draws the theme's
// version itself when it returns false.
func (r *Renderer) paintPart(p *PartPaint) bool {
	return r.skin != nil && r.skin.PaintPart(r, p)
}

// mixInk blends every channel, alpha included, from a (amount 0) to b (1).
func mixInk(a, b color.NRGBA, amount float64) color.NRGBA {
	channel := func(x, y uint8) uint8 { return uint8(float64(x)*(1-amount) + float64(y)*amount + .5) }
	return color.NRGBA{R: channel(a.R, b.R), G: channel(a.G, b.G), B: channel(a.B, b.B), A: channel(a.A, b.A)}
}

// inkAlpha scales ink's alpha by a (0..1).
func inkAlpha(ink color.NRGBA, a float64) color.NRGBA {
	ink.A = uint8(float64(ink.A) * a)
	return ink
}

// fitText returns text, or the longest prefix plus an ellipsis that fits width, and
// "" when not even the ellipsis fits.
func fitText(r *Renderer, text string, width, size float64, weight int) string {
	if measured, _ := r.Measure(text, size, weight); measured <= width {
		return text
	}
	if measured, _ := r.Measure("…", size, weight); measured > width {
		return ""
	}
	runes := []rune(text)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if measured, _ := r.Measure(string(runes[:mid])+"…", size, weight); measured <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:lo]) + "…"
}

// paintControlBody draws a PartControlBody: the skin's material when it has one, a flat
// fill and hairline otherwise.
func (r *Renderer) paintControlBody(b Rect, fill, edge color.NRGBA, radius float64, raised bool) {
	if fill.A == 0 || r.paintPart(&PartPaint{Kind: PartControlBody, Bounds: b, Fill: fill, Edge: edge, Radius: radius, Raised: raised}) {
		return
	}
	r.Fill(b, radius, fill)
	r.Border(b, radius, 1, edge)
}

// paintButtonBody draws w as a button with no label or icons, by the skin when it
// paints buttons and by the built-in painter otherwise, for a widget that draws its
// own content on top.
func (r *Renderer) paintButtonBody(w *Widget, s ControlState) {
	body := *w
	body.Text = ""
	body.Icons, body.Icon = IconSlots{}, ""
	if r.skin != nil && r.skin.PaintControl(r, &body, s) {
		return
	}
	r.ButtonWithIcons(body.Bounds, "", body.Variant, s.State, IconSlots{})
}

// controlRadius is the skin's corner for controls, or the theme's medium corner.
func (r *Renderer) controlRadius() float64 {
	if r.skin != nil {
		if radius := r.skin.Metrics().ControlRadius; radius > 0 {
			return radius
		}
	}
	return r.Theme.Corner(RadiusMD)
}

// presentation is s as amounts from 0 to 1, its transitions included, with nothing
// but Checked on a disabled control.
func presentation(s ControlState) InteractionProgress {
	flag := func(on bool) float64 {
		if on {
			return 1
		}
		return 0
	}
	p := InteractionProgress{Hover: flag(s.Hovered), Focus: flag(s.Focused), Pressed: flag(s.Pressed), Checked: flag(s.Checked || s.Indeterminate)}
	if s.Progress != nil {
		p = *s.Progress
	}
	clamp := func(v float64) float64 { return max(0, min(1, v)) }
	p.Hover, p.Focus, p.Pressed, p.Checked = clamp(p.Hover), clamp(p.Focus), clamp(p.Pressed), clamp(p.Checked)
	if s.Disabled {
		p.Hover, p.Focus, p.Pressed = 0, 0, 0
	}
	return p
}

// actionInk is the background and text colour of a button of variant v.
func actionInk(t Theme, v Variant) (background, foreground color.NRGBA) {
	switch v {
	case "", Default:
		return t.Primary, t.PrimaryForeground
	case Destructive:
		return t.Destructive, t.DestructiveForeground
	case Ghost:
		return color.NRGBA{}, t.Foreground
	case Link:
		return color.NRGBA{}, t.Primary
	case Outline:
		return t.Card, t.Foreground
	}
	return t.Secondary, t.SecondaryForeground
}

// caption is a line of small muted text that shortens with an ellipsis: a note under a
// heading, a page count.
func caption(id, text string) Element {
	return idNewText(id, text, TextProps{Size: 12, Weight: 400, Truncate: true}).Muted().WithFlex(FlexStyle{Height: TextPx(18), NoShrink: true})
}

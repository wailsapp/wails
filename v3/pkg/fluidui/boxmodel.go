package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"strings"
)

// BoxModelValues is what a box-model diagram shows: the used edges, top,
// right, bottom, left, and the content size. Present is false for an element
// without a box.
type BoxModelValues struct {
	Margin, Border, Padding [4]float64
	Width, Height           float64
	Present                 bool
	// Position names the element's position when it is not static, for the
	// diagram's caption.
	Position string
}

// Box-model tints, the ones inspectors share: margin orange, border tan,
// padding green, content blue.
var (
	boxMarginTint  = color.NRGBA{R: 246, G: 178, B: 107, A: 255}
	boxBorderTint  = color.NRGBA{R: 255, G: 229, B: 153, A: 255}
	boxPaddingTint = color.NRGBA{R: 147, G: 196, B: 125, A: 255}
	boxContentTint = color.NRGBA{R: 111, G: 168, B: 220, A: 255}
)

// NewBoxModel paints the nested margin, border, padding and content boxes of
// *values, which the application updates in place (then invalidates the
// host). Hovering a ring reports it through OnHover ("margin", "border",
// "padding", "content" or "") when Hover is set.
func NewBoxModel(values *BoxModelValues) Element {
	return idNewBoxModel(placeholderID(), values)
}

// idNewBoxModel is NewBoxModel with the ID it is given.
func idNewBoxModel(id string, values *BoxModelValues) Element {
	return idNewCustom(id, func(r *Renderer, b Rect) { paintBoxModel(r, b, values) }).WithFlex(FlexStyle{Height: Px(190), NoShrink: true})
}

func paintBoxModel(r *Renderer, b Rect, v *BoxModelValues) {
	t := r.Theme
	if v == nil || !v.Present {
		r.Text(b, "No box", 12, 400, t.MutedForeground, true)
		return
	}
	ring := math.Floor(min(26, (min(b.W, b.H)-40)/6))
	if ring < 14 {
		ring = 14
	}
	outer := Rect{X: b.X + 4, Y: b.Y + 4, W: b.W - 8, H: b.H - 8}
	num := func(x float64) string {
		if x == 0 {
			return "-"
		}
		s := fmt.Sprintf("%.2f", x)
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
		return s
	}
	alpha := func(c color.NRGBA, a uint8) color.NRGBA { c.A = a; return c }
	tintA := uint8(150)
	if t.Dark {
		tintA = 120
	}
	rings := []struct {
		name  string
		edges [4]float64
		tint  color.NRGBA
	}{{"margin", v.Margin, boxMarginTint}, {"border", v.Border, boxBorderTint}, {"padding", v.Padding, boxPaddingTint}}
	// Own the diagram's backing so opaque Card tokens give its small labels a
	// known surface, independently of the surrounding inspector. Translucent
	// custom Card tokens retain their alpha; their contrast still depends on the
	// parent's surface, with Background used as the ink-selection estimate.
	r.Fill(outer, 2, t.Card)
	backing := mixInk(t.Background, t.Card, float64(t.Card.A)/255)
	backing.A = 255
	marginInk := boxModelInk(mixInk(backing, boxMarginTint, float64(tintA)/255))
	box := outer
	for _, ri := range rings {
		r.Fill(box, 2, alpha(ri.tint, tintA))
		r.Border(box, 2, 1, alpha(mixInk(ri.tint, t.Foreground, .35), 200))
		backing = mixInk(backing, ri.tint, float64(tintA)/255)
		ink := boxModelInk(backing)
		r.Text(Rect{X: box.X + 5, Y: box.Y + 1, W: 60, H: ring - 2}, ri.name, 10, 500, ink, false)
		// the four values on the ring
		r.Text(Rect{X: box.X, Y: box.Y, W: box.W, H: ring}, num(ri.edges[0]), 10, 400, ink, true)
		r.Text(Rect{X: box.X, Y: box.Y + box.H - ring, W: box.W, H: ring}, num(ri.edges[2]), 10, 400, ink, true)
		r.Text(Rect{X: box.X, Y: box.Y, W: ring, H: box.H}, num(ri.edges[3]), 10, 400, ink, true)
		r.Text(Rect{X: box.X + box.W - ring, Y: box.Y, W: ring, H: box.H}, num(ri.edges[1]), 10, 400, ink, true)
		box = Rect{X: box.X + ring, Y: box.Y + ring, W: max(0, box.W-2*ring), H: max(0, box.H-2*ring)}
	}
	r.Fill(box, 2, alpha(boxContentTint, tintA))
	r.Border(box, 2, 1, alpha(mixInk(boxContentTint, t.Foreground, .35), 200))
	backing = mixInk(backing, boxContentTint, float64(tintA)/255)
	r.Text(box, num(v.Width)+" × "+num(v.Height), 11, 500, boxModelInk(backing), true)
	if v.Position != "" && v.Position != "static" {
		r.Text(Rect{X: outer.X + outer.W - 70, Y: outer.Y + 1, W: 64, H: ring - 2}, v.Position, 10, 400, marginInk, false)
	}
}

// Keep the established dark ink wherever it is readable. A light outer ring
// and a dark one can need different ink even within the same theme.
func boxModelInk(backing color.NRGBA) color.NRGBA {
	luminance := func(c color.NRGBA) float64 {
		channel := func(v uint8) float64 {
			s := float64(v) / 255
			if s <= .04045 {
				return s / 12.92
			}
			return math.Pow((s+.055)/1.055, 2.4)
		}
		return .2126*channel(c.R) + .7152*channel(c.G) + .0722*channel(c.B)
	}
	dark := RGB(0x1c2733)
	level := luminance(backing)
	if (level+.05)/(luminance(dark)+.05) >= 4.5 {
		return dark
	}
	if 1.05/(level+.05) >= 4.5 {
		return RGB(0xffffff)
	}
	return RGB(0x000000)
}

package borealis

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

var (
	matPaperWhite = fluidui.RGB(0xffffff)
	MatDeepInk    = fluidui.RGB(0x111318)
)

func MaterialShade(t fluidui.Theme) color.NRGBA {
	return Mix(t.Background, MatDeepInk, .18)
}

func MaterialRim(t fluidui.Theme) color.NRGBA {
	if !t.Dark {
		return matPaperWhite
	}
	return Mix(t.Foreground, matPaperWhite, .5)
}

// A short contact shadow separates raised actions from the working surface.
func ShadowInk(t fluidui.Theme, strength float64) color.NRGBA {
	ink := MatDeepInk
	if t.Dark {
		strength *= 1.15
	}
	ink.A = uint8(255 * max(0, min(1, strength)))
	return ink
}

// surface gives raised actions a fine upper edge; pressed and selected actions
// sit flush. Transparent ghost actions carry no surface until interaction.
func Surface(r *fluidui.Renderer, b fluidui.Rect, fill, edge color.NRGBA, radius float64, raised bool) {
	if fill.A == 0 {
		// An outline with nothing inside it, such as an unpressed item of an
		// outline toggle group.
		if edge.A != 0 {
			r.Border(b, radius, 1, edge)
		}
		return
	}
	t := r.Theme
	if g, lit := rigOf(t); lit {
		g.surface(r, b, fill, edge, radius, raised)
		return
	}
	if raised {
		strength := .08
		if t.Dark {
			strength = .18
		}
		r.Shadow(fluidui.Rect{X: b.X, Y: b.Y + 1, W: b.W, H: b.H}, radius, 2, ShadowInk(t, strength))
	}
	r.Fill(b, radius, fill)
	r.Border(b, radius, 1, edge)
	if raised {
		amount := .09
		if !t.Dark {
			amount = .2
		}
		// One inset hairline, clipped to the upper half of the rounded body.
		// Keeping the sides unlit makes the control crisp rather than bevelled.
		r.Clip(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: 2}, 0, func() {
			r.Border(b.Inset(1), max(0, radius-1), 1, Mix(fill, MaterialRim(t), amount))
		})
	}
}

// focusRing is separate from hover and selection and never changes layout.
func FocusRing(r *fluidui.Renderer, b fluidui.Rect, radius float64) {
	r.Border(b.Inset(-2), radius+2, 2, r.Theme.Ring)
}

// Package paintcolor preserves premultiplied paint components until submission.
package paintcolor

import (
	"image/color"
	"math"
)

type translucent struct {
	base    color.Color
	opacity float64
}

func (c translucent) RGBA() (r, g, b, a uint32) {
	red, green, blue, alpha := Components(c)
	convert := func(v float32) uint32 { return uint32(math.Round(float64(v) * 65535)) }
	return convert(red), convert(green), convert(blue), convert(alpha)
}

// Components returns premultiplied sRGB components without reducing opacity to
// a byte. Standard Go colours retain their documented premultiplied semantics.
func Components(c color.Color) (r, g, b, a float32) {
	switch c := c.(type) {
	case translucent:
		r, g, b, a = Components(c.base)
		factor := float32(c.opacity)
		return r * factor, g * factor, b * factor, a * factor
	case color.NRGBA:
		return NRGBAComponents(c)
	case *color.NRGBA:
		return NRGBAComponents(*c)
	case nil:
		return 0, 0, 0, 0
	default:
		r, g, b, a := c.RGBA()
		return float32(r) / 65535, float32(g) / 65535, float32(b) / 65535, float32(a) / 65535
	}
}

// NRGBAComponents also serves typed particle buffers without interface boxing.
func NRGBAComponents(c color.NRGBA) (r, g, b, a float32) {
	a = float32(c.A) / 255
	return float32(c.R) / 255 * a, float32(c.G) / 255 * a, float32(c.B) / 255 * a, a
}

func Alpha(c color.Color) float32 {
	_, _, _, a := Components(c)
	return a
}

// StraightComponents adapts premultiplied colours for native reference APIs.
func StraightComponents(c color.Color) (r, g, b, a float32) {
	r, g, b, a = Components(c)
	if a > 0 {
		r, g, b = r/a, g/a, b/a
	}
	return
}

// Base separates a paint multiplier from its source colour. Reference renderers
// can resolve source theme tokens before applying the same multiplier.
func Base(c color.Color) (color.Color, float64) {
	if c, ok := c.(translucent); ok {
		return c.base, c.opacity
	}
	return c, 1
}

// WithOpacity multiplies alpha and premultiplied RGB together. The result is a
// standard color.Color, with full float precision available to Components.
func WithOpacity(c color.Color, opacity float64) color.Color {
	if math.IsNaN(opacity) || opacity <= 0 {
		return color.NRGBA{}
	}
	if opacity >= 1 {
		return c
	}
	base, previous := Base(c)
	return translucent{base, previous * opacity}
}

// Package skinkit holds the small painting helpers component sets share, so a
// new skin does not copy them. It has no state and no dependencies beyond the
// renderer.
package skinkit

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

// Mix interpolates every channel, alpha included, from a (amount 0) to b (1).
func Mix(a, b color.NRGBA, amount float64) color.NRGBA {
	channel := func(x, y uint8) uint8 { return uint8(float64(x)*(1-amount) + float64(y)*amount + .5) }
	return color.NRGBA{R: channel(a.R, b.R), G: channel(a.G, b.G), B: channel(a.B, b.B), A: channel(a.A, b.A)}
}

// WithAlpha scales ink's alpha by a (0..1).
func WithAlpha(ink color.NRGBA, a float64) color.NRGBA {
	ink.A = uint8(float64(ink.A) * a)
	return ink
}

// FitText returns text, or the longest prefix plus an ellipsis that fits width.
// It returns "" when not even the ellipsis fits.
func FitText(r *fluidui.Renderer, text string, width, size float64, weight int) string {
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

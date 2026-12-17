package fluidui

import (
	"image/color"

	"github.com/wailsapp/wails/v3/internal/fluidui/skia"
)

func (r *Renderer) updatePalette() {
	if r.Theme == r.paletteTheme {
		return
	}
	r.paletteTheme = r.Theme
	palette := neutralPalette(r.Theme, r.skia.CSSOklch)
	if r.skia.Profile() == skia.ChromiumMacOS && r.Theme == NeutralDark() {
		// The .152 border calibration belongs to the Linux byte-raster path.
		// macOS Chromium keeps the original CSS white/15% token.
		input := palette[argb(r.Theme.Input)]
		input.A = .15
		palette[argb(r.Theme.Input)] = input
	}
	r.skia.SetPalette(palette)
}

// Retain the upstream CSS colours through compositing. Rounding a token to eight
// bits before applying opacity changes borders and antialiased corners.
func neutralPalette(t Theme, oklch func(float64, float64, float64) skia.Color) map[uint32]skia.Color {
	if t != NeutralLight() && t != NeutralDark() {
		return nil // Custom themes keep the caller's byte colours.
	}
	tokens := []struct {
		key color.NRGBA
		css skia.Color
	}{
		{rgb(0), skia.Color{A: 1}},
		{rgb(0xffffff), oklch(1, 0, 0)},
		{rgb(0x0a0a0a), oklch(.145, 0, 0)},
		{rgb(0x171717), oklch(.205, 0, 0)},
		{rgb(0xfafafa), oklch(.985, 0, 0)},
		{rgb(0xe5e5e5), oklch(.922, 0, 0)},
		{rgb(0xf5f5f5), oklch(.97, 0, 0)},
		{rgb(0x262626), oklch(.269, 0, 0)},
		{rgb(0x737373), oklch(.556, 0, 0)},
		{rgb(0xa1a1a1), oklch(.708, 0, 0)},
		{rgb(0x8d8d8d), oklch(.6434, 0, 0)}, // light focus ring, 3:1 against every light surface
		{rgb(0x909090), oklch(.6534, 0, 0)}, // light sidebar focus ring, 3:1 against the sidebar
	}
	destructive := oklch(.577, .245, 27.325)
	if t.Dark {
		destructive = oklch(.704, .191, 22.216)
		tokens = append(tokens,
			struct {
				key color.NRGBA
				css skia.Color
			}{t.Border, white(.1, oklch)},
			struct {
				key color.NRGBA
				css skia.Color
			}{t.Input, white(.15, oklch)},
		)
	}
	tokens = append(tokens, struct {
		key color.NRGBA
		css skia.Color
	}{t.Destructive, destructive})
	palette := make(map[uint32]skia.Color)
	for _, token := range tokens {
		for _, opacity := range []float64{.05, .1, .2, .3, .4, .5, .54, .6, .8, .9, 1} {
			css := token.css
			css.A *= float32(opacity)
			// Compensate the CPU border layer rounding at the native surface.
			// This is an interim raster calibration; the pinned CSS token is 15%.
			if t.Dark && token.key == t.Input && opacity == 1 {
				css.A = .152
			}
			// Neutral input mixtures use exact white; unmixed Oklch borders
			// retain the native conversion, including its floating-point precision.
			if t.Dark && token.key == t.Input && opacity < 1 {
				css.R, css.G, css.B = 1, 1, 1
			}
			key := token.key
			key.A = uint8(float64(key.A) * opacity)
			palette[argb(key)] = css
		}
	}
	return palette
}

func white(a float32, convert func(float64, float64, float64) skia.Color) skia.Color {
	c := convert(1, 0, 0)
	c.A = a
	return c
}

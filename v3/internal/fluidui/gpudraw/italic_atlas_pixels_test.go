//go:build gpu_pixels

package gpudraw

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestVTSIndependentItalicAtlas(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
				t.Run(fmt.Sprintf("%gx/dark=%t/%s", scale, theme.Dark, direction), func(t *testing.T) {
					actual, reference := inkBackend(t, scale), inkBackend(t, scale)
					actual.Text(fluidui.Rect{W: 300, H: 30}, "zzz yyy", 14, 500, theme.Foreground, false, 0)
					reference.Text(fluidui.Rect{W: 300, H: 30}, "WWW MMM", 14, 500, theme.Foreground, false, 0)
					reference.text.hinted = &hintedFonts{faces: make(map[*text.GoTextFace]fontKey), glyphs: make(map[hintedKey]hintedGlyph)}
					got := drawOutlineClipFrame(actual, theme, direction, "italic", 180, 80)
					want := drawOutlineClipFrame(reference, theme, direction, "italic", 180, 80)
					if got.Raw != want.Raw || got.Ink != want.Ink {
						t.Fatalf("ink mismatch: %+v/%+v", got, want)
					}
					assertTextPixels(t, textImagePixels(actual.Image()), textImagePixels(reference.Image()), actual.width)
				})
			}
		}
	}
}

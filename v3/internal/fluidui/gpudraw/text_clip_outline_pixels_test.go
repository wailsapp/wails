//go:build gpu_pixels

package gpudraw

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestOutlineBoundsMatchRealizedGlyphs(t *testing.T) {
	cache := testFontCache(t)
	defer cache.close()
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		for _, family := range []fluidui.FontFamily{fluidui.SansFont, fluidui.MonospaceFont} {
			cache.family = family
			face := cache.textFace(14*scale, 14, 500)
			for _, glyph := range text.AppendLazyGlyphs(nil, "Office e\u0301 العربية", face, nil) {
				if glyph.ImageBounds.Empty() {
					continue
				}
				for _, x := range []float64{-3.125, 0, .125, .25, .5, .875, 12.35} {
					bounds, ok := glyph.OutlineBoundsAtX(x)
					img, actual := glyph.ImageAtX(x)
					if !ok || img == nil || bounds != actual {
						t.Fatalf("scale=%g family=%v glyph=%d x=%g bounds=%v actual=%v supported=%v", scale, family, glyph.GID, x, bounds, actual, ok)
					}
				}
			}
		}
	}
}

func TestClippedOutlineRevealMatchesRealizedPixels(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
				for _, mode := range []string{"left", "center", "spans", "italic"} {
					t.Run(fmt.Sprintf("%gx/dark=%t/%s/%s", scale, theme.Dark, direction, mode), func(t *testing.T) {
						actual := inkBackend(t, scale)
						// An unregistered hinting face falls back to the original
						// ImageAtX realization, with no early outline culling.
						fallback := &hintedFonts{faces: make(map[*text.GoTextFace]fontKey), glyphs: make(map[hintedKey]hintedGlyph)}
						for _, frame := range []struct{ width, clipHeight float64 }{{80, 20}, {180, 20}, {180, 50}, {180, 80}} {
							actual.text.hinted = nil
							got := drawOutlineClipFrame(actual, theme, direction, mode, frame.width, frame.clipHeight)
							pixels := textImagePixels(actual.Image())
							actual.text.hinted = fallback
							clear(actual.textInks)
							want := drawOutlineClipFrame(actual, theme, direction, mode, frame.width, frame.clipHeight)
							if got.Raw != want.Raw || got.Ink != want.Ink {
								t.Fatalf("ink differs: actual=%v/%v reference=%v/%v", got.Raw, got.Ink, want.Raw, want.Ink)
							}
							assertTextPixels(t, pixels, textImagePixels(actual.Image()), actual.width)
						}
					})
				}
			}
		}
	}
}

func drawOutlineClipFrame(b *Backend, theme fluidui.Theme, direction fluidui.Direction, mode string, width, clipHeight float64) Entry {
	var record Recording
	b.Record(&record, false)
	b.Clear(theme.Background)
	b.Clip(fluidui.Rect{W: 300, H: clipHeight}, 0, func() {
		b.WithTextDirection(direction, func() {
			b.text.italic = mode == "italic"
			bounds := fluidui.Rect{X: 12.35, Y: 40.35, W: width, H: 24}
			if mode == "spans" {
				b.TextSpans(bounds, "Office e\u0301 العربية", 14, 500, theme.Foreground, []fluidui.TextSpan{{Start: 0, End: 2, Color: color.NRGBA{}}, {Start: 3, End: 8, Color: theme.Primary}})
			} else {
				b.Text(bounds, "Office e\u0301 العربية", 14, 500, theme.Foreground, mode == "center", .15)
			}
		})
	})
	b.StopRecording()
	for _, entry := range record.Entries {
		if entry.Op == OpText || entry.Op == OpTextSpans {
			return entry
		}
	}
	panic("text recording missing")
}

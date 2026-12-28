package gpudraw

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

func TestClippedUncachedOutlinePreservesRawInk(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 2} {
		for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
			for _, center := range []bool{false, true} {
				var expected [4]float32
				for _, clipped := range []bool{false, true} {
					b := inkBackend(t, scale)
					b.text.direction = direction
					if clipped {
						b.clips = []clip{{box: fluidui.Rect{W: 100 * scale, H: 100 * scale}}}
					}
					var record Recording
					b.Record(&record, false)
					b.dry = true
					b.Text(fluidui.Rect{X: 12.25, Y: 210.5, W: 280, H: 24}, "Office e\u0301 — العربية", 14, 400, color.NRGBA{A: 255}, center, .15)
					b.StopRecording()
					entry := record.Entries[0]
					if !clipped {
						expected = entry.Raw
						if expected == ([4]float32{}) {
							t.Fatal("reference text has no ink")
						}
					} else if entry.Raw != expected || entry.Ink != ([4]float32{}) || len(b.text.seen) != 0 || b.Stats().Primitives != 0 {
						t.Fatalf("scale=%g direction=%v center=%v raw=%v want=%v ink=%v cached glyphs=%d", scale, direction, center, entry.Raw, expected, entry.Ink, len(b.text.seen))
					}
					b.Close()
				}
			}
		}
	}
}

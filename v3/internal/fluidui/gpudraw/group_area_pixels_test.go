//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A group as large as its clip has to look like one as large as the window.
func TestAGroupBoundedByItsClipLooksTheSame(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		for _, radius := range []float64{0, 9} {
			picture := func(whole bool) []byte {
				b, err := New(160, 120, scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				defer b.Close()
				b.Fill(fluidui.Rect{W: 160, H: 120}, 0, color.NRGBA{R: 240, G: 230, B: 220, A: 255})
				b.Clip(fluidui.Rect{X: 20.3, Y: 15.7, W: 71.4, H: 52.2}, radius, func() {
					draw := func() {
						b.Fill(fluidui.Rect{X: 5, Y: 5, W: 60, H: 90}, 6, color.NRGBA{R: 200, A: 255})
						b.Fill(fluidui.Rect{X: 40, Y: 30, W: 110, H: 25}, 12, color.NRGBA{B: 220, A: 255})
					}
					if whole {
						b.compose(fluidui.Rect{W: float64(b.width) / b.scale, H: float64(b.height) / b.scale}, fluidui.Composition{Opacity: .6}, draw)
					} else {
						b.Opacity(.6, draw)
					}
				})
				pixels := make([]byte, 4*b.target.Bounds().Dx()*b.target.Bounds().Dy())
				b.target.ReadPixels(pixels)
				return pixels
			}
			whole, bounded := picture(true), picture(false)
			if !bytes.Equal(whole, bounded) {
				worst, count := 0, 0
				for i := range whole {
					if d := max(int(whole[i])-int(bounded[i]), int(bounded[i])-int(whole[i])); d > 0 {
						worst, count = max(worst, d), count+1
					}
				}
				t.Errorf("scale %g radius %g: %d values differ, by up to %d", scale, radius, count, worst)
			}
		}
	}
}

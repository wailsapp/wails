//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"image/color"
	"math"
	"testing"
)

func TestTranslucentBoxPreservesAlphaOverDifferentBackgrounds(t *testing.T) {
	r := cairoTestRenderer(t, 224, 128)
	r.Theme = NeutralDark()
	r.Clear()
	for i, background := range []color.NRGBA{rgb(0x0a0a0a), rgb(0xc8c8c8), rgb(0x50aa14), rgb(0x1133cc)} {
		b := Rect{float64(8 + 52*i), 8, 40, 40}
		r.literalColor(background, func() { r.Fill(b, 0, background) })
		r.box(b, 0, alpha(r.Theme.Input, .3), r.Theme.Input)
		got := r.Image().RGBAAt(int(b.X+20), 28)
		for channel, pair := range [][2]uint8{{got.R, background.R}, {got.G, background.G}, {got.B, background.B}} {
			// The upstream colour is white at 15% × 30% = 4.5%, irrespective
			// of the background. The F16 layer must preserve that alpha.
			want := math.Round(float64(pair[1]) + (255-float64(pair[1]))*.045)
			if math.Abs(float64(pair[0])-want) > 1 {
				t.Fatalf("background %v channel%d: got%d want%.0f", background, channel, pair[0], want)
			}
		}
		if got.A != 255 {
			t.Fatal("translucent box changed opaque target alpha")
		}
	}
	// The temporary layer must not retain its bounds or alter subsequent paint.
	r.Fill(Rect{8, 70, 208, 16}, 0, r.Theme.Primary)
	if r.Image().RGBAAt(200, 78).R < 220 {
		t.Fatal("precision layer leaked clipping state")
	}
}

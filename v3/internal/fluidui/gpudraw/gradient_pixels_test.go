//go:build gpu_pixels

package gpudraw

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestMaterialGradientGPU(t *testing.T) {
	for _, scale := range []float64{1, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			size := int(48 * scale)
			b, err := New(size, size, scale, "../assets/Manrope.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, size, size, scale, fluidui.NeutralDark(), b)
			if err != nil {
				b.Close()
				t.Fatal(err)
			}
			defer r.Close()
			b.Clear(color.NRGBA{})
			calls := b.Stats().DrawCalls
			r.FillVerticalGradient(fluidui.Rect{X: 8, Y: 8, W: 32, H: 32}, 8,
				color.NRGBA{R: 255, A: 128}, color.NRGBA{B: 255, A: 64})
			pixels := textImagePixels(b.Image())
			if b.Stats().DrawCalls-calls != 1 {
				t.Fatal("gradient split into multiple draw submissions")
			}
			for y := int(8 * scale); y < int(40*scale); y++ {
				f := (float64(y) + .5 - 8*scale) / (32 * scale)
				want := [4]float64{128 * (1 - f), 0, 64 * f, 128*(1-f) + 64*f}
				offset := (y*size + int(24*scale)) * 4
				for c, v := range want {
					if math.Abs(float64(pixels[offset+c])-v) > 2 {
						t.Fatalf("row %d channel %d: got %d want %.2f", y, c, pixels[offset+c], v)
					}
				}
			}
			for _, p := range [][2]int{{2, 2}, {8, 8}, {39, 39}} {
				offset := (int(float64(p[1])*scale)*size + int(float64(p[0])*scale)) * 4
				if pixels[offset+3] != 0 {
					t.Fatal("gradient escaped rounded bounds")
				}
			}
			if b.Stats().TextureUploads != 0 {
				t.Fatal("gradient uploaded a CPU texture")
			}
		})
	}
}

//go:build gpu_pixels

package gpudraw

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestTwoStopGradientsDrawOnTheGPU holds a renderer's two-colour angled gradient, drawn
// natively, to CSS's directions and colours, with no picture uploaded for it.
func TestTwoStopGradientsDrawOnTheGPU(t *testing.T) {
	red, blue := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	for _, c := range []struct {
		angle         float64
		redAt, blueAt [2]int // where each end's colour is
	}{
		{90, [2]int{9, 24}, [2]int{38, 24}},  // to the right
		{180, [2]int{24, 9}, [2]int{24, 38}}, // to the bottom
		{0, [2]int{24, 38}, [2]int{24, 9}},   // to the top
		{270, [2]int{38, 24}, [2]int{9, 24}}, // to the left
	} {
		t.Run(fmt.Sprint(c.angle), func(t *testing.T) {
			const size = 48
			b, err := New(size, size, 1, "../assets/Manrope.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, size, size, 1, fluidui.NeutralDark(), b)
			if err != nil {
				b.Close()
				t.Fatal(err)
			}
			defer r.Close()
			b.Clear(color.NRGBA{})
			uploads := b.Stats().TextureUploads
			if err := r.FillGradient(fluidui.Rect{X: 8, Y: 8, W: 32, H: 32}, 0, fluidui.Gradient{Kind: fluidui.AngledGradient, X0: c.angle, Stops: []fluidui.ColorStop{{Offset: 0, Color: red}, {Offset: 1, Color: blue}}}); err != nil {
				t.Fatal(err)
			}
			pixels := textImagePixels(b.Image())
			at := func(p [2]int) []uint8 { o := (p[1]*size + p[0]) * 4; return pixels[o : o+4] }
			if p := at(c.redAt); p[0] < 200 || p[2] > 55 {
				t.Errorf("at %v got %v, want red", c.redAt, p)
			}
			if p := at(c.blueAt); p[2] < 200 || p[0] > 55 {
				t.Errorf("at %v got %v, want blue", c.blueAt, p)
			}
			if b.Stats().TextureUploads != uploads {
				t.Error("a two-colour gradient uploaded a picture")
			}
		})
	}
}

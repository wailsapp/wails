//go:build gpu_pixels

package gpudraw

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
	"testing"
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

// TestSurfaceGradientsMatchTheCPU holds the picture wails3 shot draws to what a window
// draws, for each way of placing a gradient, over a colour and with transparency in it.
func TestSurfaceGradientsMatchTheCPU(t *testing.T) {
	const size, scale = 64, 2.
	red, blue, green := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}, color.NRGBA{G: 200, A: 255}
	clear := color.NRGBA{}
	box := fluidui.Rect{X: 6, Y: 10, W: 50, H: 34}
	for name, style := range map[string]fluidui.SurfaceStyle{
		"angle":       {Fill: fluidui.LinearFill(30, red, blue)},
		"stops":       {Fill: fluidui.LinearFill(120, red, fluidui.Stop(.2, green), fluidui.Stop(.7, green), blue)},
		"hard stop":   {Fill: fluidui.LinearFill(90, red, fluidui.Stop(.5, red), fluidui.Stop(.5, blue), blue)},
		"transparent": {Fill: fluidui.LinearFill(200, red, clear)},
		"over colour": {Fill: fluidui.LinearFill(0, clear, blue).Over(fluidui.Solid(green))},
		"radial":      {Fill: fluidui.RadialFill(red, green, blue)},
		"radial fade": {Fill: fluidui.RadialFill(blue, clear)},
		"circle":      {Fill: fluidui.Paint{Gradient: &fluidui.Gradient{Kind: fluidui.CircleGradient, X0: .3, Y0: .6, X1: .8, Stops: []fluidui.ColorStop{{Color: red}, {Offset: 1, Color: blue}}}}},
		"two points":  {Fill: fluidui.Paint{Gradient: &fluidui.Gradient{X0: .2, Y0: .1, X1: .6, Y1: .9, Stops: []fluidui.ColorStop{{Color: red}, {Offset: 1, Color: blue}}}}},
		"rounded":     {Radius: 12, Fill: fluidui.LinearFill(45, red, blue)},
		"border":      {Radius: 8, BorderWidth: 3, Border: fluidui.LinearFill(90, red, blue)},
	} {
		t.Run(name, func(t *testing.T) {
			gpu := newSurfaceCanvas(t, size, scale)
			if err := gpu.r.DrawSurface(box, style); err != nil {
				t.Fatal(err)
			}
			cpu, err := fluidui.NewRenderer(size*scale, size*scale, scale, fluidui.NeutralLight())
			if err != nil {
				t.Skip("no Cairo here: ", err)
			}
			defer cpu.Close()
			if err := cpu.DrawSurface(box, style); err != nil {
				t.Fatal(err)
			}
			picture := cpu.Image()
			// A pixel's edge is left out: there the two rasterisers cover it differently,
			// which has nothing to do with the gradient.
			inside := func(x, y int) bool {
				px, py := (float64(x)+.5)/scale, (float64(y)+.5)/scale
				dx, dy := max(box.X-px, px-box.X-box.W), max(box.Y-py, py-box.Y-box.H)
				r := style.Radius
				if r > 0 {
					cx, cy := max(box.X+r-px, px-box.X-box.W+r), max(box.Y+r-py, py-box.Y-box.H+r)
					if cx > 0 && cy > 0 {
						return math.Hypot(cx, cy) < r-1
					}
				}
				return max(dx, dy) < -1
			}
			worst := 0
			for y := range int(size * scale) {
				for x := range int(size * scale) {
					if !inside(x, y) {
						continue
					}
					c := picture.RGBAAt(x, y)
					want := gpu.at(x, y)
					for i, v := range [4]int{int(c.R), int(c.G), int(c.B), int(c.A)} {
						// The edge of a stroke is the rasterisers' again.
						if style.BorderWidth > 0 && (want[3] < 255 || c.A < 255) {
							continue
						}
						diff := v - want[i]
						if diff < 0 {
							diff = -diff
						}
						worst = max(worst, diff)
						if diff > 4 {
							t.Fatalf("pixel %d,%d: the CPU drew %v and the GPU %v", x, y, c, want)
						}
					}
				}
			}
			t.Log("largest difference in a channel:", worst)
		})
	}
}

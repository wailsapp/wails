package gpudraw

import (
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestPaintPrecisionReachesEveryPrimitive(t *testing.T) {
	for _, tc := range []struct {
		name string
		ink  color.Color
		want [4]float32
	}{
		{"rgba64", color.RGBA64{12345, 4567, 123, 32768}, [4]float32{12345. / 65535, 4567. / 65535, 123. / 65535, 32768. / 65535}},
		{"nested", paintcolor.WithOpacity(paintcolor.WithOpacity(color.NRGBA{R: 255, A: 255}, .6), .9), [4]float32{.54, 0, 0, .54}},
		{"small", paintcolor.WithOpacity(color.NRGBA{R: 255, A: 255}, .00001), [4]float32{.00001, 0, 0, .00001}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &Backend{scale: 1, shared: &resources{}}
			bounds := fluidui.Rect{W: 20, H: 20}
			operations := []func(){
				func() { backend.Fill(bounds, 3, tc.ink) },
				func() { backend.Border(bounds, 3, 1, tc.ink) },
				func() { backend.Shadow(bounds, 3, 2, tc.ink) },
				func() { backend.Line([][2]float64{{0, 0}, {10, 5}}, 1, tc.ink) },
				func() { backend.Line([][2]float64{{0, 0}, {10, 5}, {15, 0}}, 1, tc.ink) },
				func() { backend.Polygon([][2]float64{{0, 0}, {10, 0}, {5, 10}}, tc.ink) },
			}
			for i, draw := range operations {
				start := len(backend.vertices)
				draw()
				if len(backend.vertices) == start {
					t.Fatalf("operation %d lost nonzero alpha", i)
				}
				v := backend.vertices[start]
				for channel, got := range [4]float32{v.ColorR, v.ColorG, v.ColorB, float32(math.Abs(float64(v.ColorA)))} {
					if math.Abs(float64(got-tc.want[channel])) > 1e-7 {
						t.Fatalf("operation %d channel %d = %.9f want %.9f", i, channel, got, tc.want[channel])
					}
				}
			}
			if len(backend.groups) != 0 || backend.Stats().DrawCalls != 0 {
				t.Fatal("paint opacity introduced a layer or draw flush")
			}
		})
	}
}

// Variable particle colours exercise interface conversion that a constant colour
// benchmark can optimise away. This measures submission only, without a device.
func BenchmarkVariablePaintColors(b *testing.B) {
	for _, borrowed := range []bool{false, true} {
		name := "value"
		if borrowed {
			name = "borrowed"
		}
		b.Run(name, func(b *testing.B) {
			backend := &Backend{scale: 1, shared: &resources{}}
			colors := make([]color.NRGBA, 3000)
			for i := range colors {
				colors[i] = color.NRGBA{R: uint8(i), G: uint8(i >> 3), B: uint8(i >> 7), A: 128}
			}
			benchmarkMotionSubmission(b, backend, len(colors), func() {
				for i := range colors {
					bounds := fluidui.Rect{X: float64(i % 100), Y: float64(i / 100), W: 2, H: 2}
					if borrowed {
						backend.Fill(bounds, 1, &colors[i])
					} else {
						backend.Fill(bounds, 1, colors[i])
					}
				}
			})
		})
	}
}

func TestBorrowedPaintColorsAreConsumedBeforeReturning(t *testing.T) {
	backend := &Backend{scale: 1, shared: &resources{}}
	ink := color.NRGBA{R: 255, A: 128}
	backend.Fill(fluidui.Rect{W: 10, H: 10}, 0, &ink)
	first := backend.vertices[0]
	ink = color.NRGBA{B: 255, A: 64}
	backend.Fill(fluidui.Rect{X: 20, W: 10, H: 10}, 0, &ink)
	if backend.vertices[0] != first || backend.vertices[4].ColorB != float32(64)/255 || backend.vertices[4].ColorR != 0 {
		t.Fatal("backend retained a borrowed colour")
	}
}

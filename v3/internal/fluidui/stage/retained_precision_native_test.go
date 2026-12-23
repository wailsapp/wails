package stage

import (
	"image"
	"image/color"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestRetainedShapeEdgesStayExactWhenSamplingAtlasPeers(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	b, err := gpudraw.New(1536, 968, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	background := color.NRGBA{R: 246, G: 247, B: 249, A: 255}
	ink := color.NRGBA{R: 82, G: 91, B: 111, A: 255}
	for _, size := range []image.Point{{1536, 968}, {1593, 996}, {1597, 998}} {
		if err := b.Resize(size.X, size.Y); err != nil {
			t.Fatal(err)
		}
		for phase := range 8 {
			// Occupy varying atlas spans, then create a source peer while the
			// frame is being drawn. Sampling an atlas peer can relocate a managed
			// destination after its shape edges have already been rasterized.
			blocker := gpu.NewImage(33+phase*32, 128)
			blocker.Fill(background)
			b.Invalidate()
			b.BeginFrame()
			b.Clear(background)
			peer := gpu.NewImage(32, 32)
			peer.Fill(ink)
			for i := range 16 {
				x := float64(size.X-70-i*47) + float64(phase)/13
				y := 300 + float64(i)*31.25
				circle := fluidui.Rect{X: x, Y: y, W: 20.5, H: 20.5}
				b.Fill(circle, circle.W/2, color.NRGBA{R: 192, G: 204, B: 215, A: 255})
				b.Border(circle, circle.W/2, 1, ink)
				b.Polygon([][2]float64{{x, y + 30}, {x + 5.5, y + 35.5}, {x + 4.8, y + 36.2}, {x - .7, y + 30.7}}, ink)
				b.Polygon([][2]float64{{x + 5.5, y + 35.5}, {x + 11, y + 30}, {x + 11.7, y + 30.7}, {x + 6.2, y + 36.2}}, ink)
			}
			if err := b.DrawTexture(peer, fluidui.Rect{W: 32, H: 32}, fluidui.Rect{X: 8, Y: 8, W: 32, H: 32}); err != nil {
				t.Fatal(err)
			}
			b.EndFrame()
			x, y, differed, steps := b.VerifyFrame()
			peer.Dispose()
			blocker.Dispose()
			if differed != 0 || steps != 0 {
				t.Fatalf("size %v phase %d: replay changed %d bytes and %d one-step channels, first at (%d,%d)", size, phase, differed, steps, x, y)
			}
		}
	}
}

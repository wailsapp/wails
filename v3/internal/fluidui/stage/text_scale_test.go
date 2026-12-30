package stage

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestFractionalScaleTextFitsMeasuredWidth(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native text pixel checks")
	}
	// H has no right overhang. Repetition exposes spacing accumulation in real
	// GPU pixels independently of the shaping data used by the renderer.
	label := strings.Repeat("H", 40)
	for _, scale := range []float64{.75, 1, 1.25, 1.5, 1.75, 2} {
		for _, size := range []float64{10, 11, 14, 14.5} {
			t.Run(fmt.Sprintf("%gpx/%gx", size, scale), func(t *testing.T) {
				b, err := gpudraw.New(int(600*scale), int(72*scale), scale, "")
				if err != nil {
					t.Fatal(err)
				}
				defer b.Close()
				width, _ := b.Measure(label, size, 400)
				b.Clear(color.NRGBA{})
				b.Text(fluidui.Rect{X: 8, Y: 8, W: 580, H: 56}, label, size, 400, color.NRGBA{255, 255, 255, 255}, false, 0)
				frame := b.Image()
				pixels := make([]byte, frame.Bounds().Dx()*frame.Bounds().Dy()*4)
				frame.ReadPixels(pixels)
				right := -1
				for i := 3; i < len(pixels); i += 4 {
					if pixels[i] != 0 {
						right = max(right, (i/4)%frame.Bounds().Dx())
					}
				}
				// Allow the antialias fringe and integer pixel placement.
				limit := int(math.Ceil((8+width)*scale)) + 1
				if right < 0 || right > limit {
					t.Fatalf("rendered right edge %d exceeds measured text edge %d", right, limit)
				}
			})
		}
	}
}

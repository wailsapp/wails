package stage

import (
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	components "github.com/wailsapp/wails/v3/internal/templates/fluid-components/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Measure the CPU paint paths affected by vertex emission, with warm glyphs and
// no GPU submission in timed draws. This is neither frame cadence nor resize timing.
func TestTextureSamplingCPUCost(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" || os.Getenv("FLUIDUI_FRAME_SCENARIOS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 FLUIDUI_FRAME_SCENARIOS=1 to measure")
	}
	if !hasThreadCPU {
		t.Skip("thread CPU clock unavailable")
	}
	for _, scene := range []string{"plain-text", "italic-text", "borealis-gallery"} {
		t.Run(scene, func(t *testing.T) {
			const width, height = 1100, 760
			backend, err := gpudraw.New(width, height, 1, "../assets/Inter.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, width, height, 1, borealis.Light(), backend)
			if err != nil {
				backend.Close()
				t.Fatal(err)
			}
			defer r.Close()
			var draw func()
			if scene == "borealis-gallery" {
				d, err := components.New(false)
				if err != nil {
					t.Fatal(err)
				}
				defer d.Close()
				d.UI.ReducedMotion = true
				d.UI.MeasureWidget = r.MeasureWidget
				if err := d.UI.Layout(fluidui.Rect{W: width, H: height}); err != nil {
					t.Fatal(err)
				}
				draw = func() { r.Clear(); d.UI.DrawPrepared(r) }
			} else {
				labels := make([]string, 200)
				for i := range labels {
					labels[i] = fmt.Sprintf("Row %03d", i)
				}
				draw = func() {
					r.Clear()
					backend.WithItalic(scene == "italic-text", func() {
						for i, label := range labels {
							backend.Text(fluidui.Rect{X: float64(i%10)*108 + 8, Y: float64(i/10)*30 + 8, W: 100, H: 24}, label, 14, 500, r.Theme.Foreground, false, 0)
						}
					})
				}
			}
			for range 3 {
				draw()
				backend.Flush()
			}
			backend.Image().ReadPixels(make([]byte, width*height*4))
			before := backend.Stats()
			result := testing.Benchmark(func(b *testing.B) {
				runtime.LockOSThread()
				defer runtime.UnlockOSThread()
				b.ReportAllocs()
				start := threadCPU()
				for range b.N {
					backend.Dry(draw)
				}
				b.ReportMetric(float64(threadCPU()-start)/float64(b.N), "thread-ns/op")
			})
			after := backend.Stats()
			if after.DrawCalls != before.DrawCalls || after.TextureUploads != before.TextureUploads {
				t.Fatal("timed warm CPU painting submitted GPU draws or uploaded glyphs")
			}
			t.Logf("scene=%s %d ns/op %.0f thread-ns/op %d B/op %d allocs/op (%d iterations; warm CPU paint only)", scene, result.NsPerOp(), result.Extra["thread-ns/op"], result.AllocedBytesPerOp(), result.AllocsPerOp(), result.N)
		})
	}
}

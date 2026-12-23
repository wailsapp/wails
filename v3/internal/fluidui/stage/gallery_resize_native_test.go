package stage

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	components "github.com/wailsapp/wails/v3/internal/templates/fluid-components/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestFullGalleryResizeRetainedFrames(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) {
				d, err := components.New(dark)
				if err != nil {
					t.Fatal(err)
				}
				defer d.Close()
				b, err := gpudraw.New(int(960*scale), int(640*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, int(960*scale), int(640*scale), scale, fluiduidemo.ApplicationTheme(dark), b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				d.UI.MeasureWidget = r.MeasureWidget
				sizes := []fluidui.Rect{{W: 960, H: 640}, {W: 1160, H: 760}, {W: 1040, H: 700}, {W: 960, H: 640}}
				for frame := range 8 {
					view := sizes[frame%len(sizes)]
					if err := r.Resize(int(view.W*scale), int(view.H*scale)); err != nil {
						t.Fatal(err)
					}
					d.UI.Update(time.Duration(frame) * time.Second / 60)
					if err := d.UI.Layout(view); err != nil {
						t.Fatal(err)
					}
					if frame == 3 {
						if err := d.UI.ScrollTo("gallery", 0, 1200); err != nil {
							t.Fatal(err)
						}
					}
					if frame == 6 {
						d.UI.ReducedMotion = true
					}
					b.BeginFrame()
					r.Clear()
					d.UI.DrawPrepared(r)
					b.EndFrame()
					record, _ := b.Retained()
					if record == nil || len(record.Entries) == 0 {
						t.Fatal("gallery produced no retained drawing")
					}
					if x, y, n, steps := b.VerifyFrame(); n != 0 {
						t.Fatalf("frame %d differs in %d bytes at %d,%d", frame, n, x, y)
					} else if steps != 0 {
						t.Logf("frame %d: %d one-step channel differences within the existing verifier tolerance", frame, steps)
					}
					saveEffectFrame(t, b, fmt.Sprintf("gallery-resize-dark-%t-%gx-%02d.png", dark, scale, frame))
				}
			})
		}
	}
}

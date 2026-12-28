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

func TestGalleryIdleRevealDocumentRetainedFrames(t *testing.T) {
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
				d.UI.MeasureWidget, d.UI.MeasureTextBaseline = r.MeasureWidget, r.MeasureTextBaseline
				view := fluidui.Rect{W: 960, H: 640}
				if err := d.UI.Layout(view); err != nil {
					t.Fatal(err)
				}
				var elapsed time.Duration
				settleAndVerifyGallery(t, d, r, b, &elapsed)
				// The document is opened the first time its section is in view.
				if err := d.ShowGallerySection("pdf"); err != nil {
					t.Fatal(err)
				}
				settleAndVerifyGallery(t, d, r, b, &elapsed)
				for _, button := range []string{"catalogue-pdf::zoom-in", "catalogue-pdf::zoom-out"} {
					if err := d.UI.Focus(button); err != nil {
						t.Fatal(err)
					}
					settleAndVerifyGallery(t, d, r, b, &elapsed)
					bounds, ok := d.UI.Bounds(button)
					if !ok {
						t.Fatal("PDF zoom control missing")
					}
					label, ok := d.UI.Lookup("catalogue-pdf::zoom-label")
					if !ok {
						t.Fatal("PDF zoom label missing")
					}
					before := label.Text
					d.UI.PointerDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
					d.UI.PointerUp(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
					settleAndVerifyGallery(t, d, r, b, &elapsed)
					if label.Text == before {
						t.Fatalf("%s did not change PDF zoom", button)
					}
				}
				d.UI.Blur()
				if err := d.UI.ScrollTo("gallery", 0, 0); err != nil {
					t.Fatal(err)
				}
				settleAndVerifyGallery(t, d, r, b, &elapsed)
			})
		}
	}
}

func settleAndVerifyGallery(t *testing.T, d *components.Demo, r *fluidui.Renderer, b *gpudraw.Backend, elapsed *time.Duration) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		*elapsed += 50 * time.Millisecond
		changed := d.UI.Update(*elapsed)
		if d.UI.Flush() || changed { // as a window's host does
			if err := d.UI.Layout(d.UI.Viewport); err != nil {
				t.Fatal(err)
			}
		}
		if !d.UI.HasPendingTimers() {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if d.UI.HasPendingTimers() {
		t.Fatal("gallery failed to settle")
	}
	b.BeginFrame()
	r.Clear()
	d.UI.DrawPrepared(r)
	b.EndFrame()
	record, _ := b.Retained()
	if record == nil || len(record.Entries) == 0 {
		t.Fatal("gallery produced no retained drawing")
	}
	x, y, n, _ := b.VerifyFrame()
	if n != 0 {
		t.Fatalf("retained mismatch: %d bytes at %d,%d", n, x, y)
	}
}

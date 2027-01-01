package stage

import (
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	components "github.com/wailsapp/wails/v3/internal/templates/fluid-components/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestGridNativeLayoutAndInteraction(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) {
				app := fluidui.NewUI()
				app.SetSkin(borealis.Skin())
				app.Motion = fluidui.DefaultMotion()
				root := components.GridLayoutSample(app, nil).Padding(24)
				if err := app.AddTree(root); err != nil {
					t.Fatal(err)
				}
				width, height := 720, 380
				b, err := gpudraw.New(int(float64(width)*scale), int(float64(height)*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				theme := borealis.Light()
				if dark {
					theme = borealis.Dark()
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, int(float64(width)*scale), int(float64(height)*scale), scale, theme, b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app.MeasureWidget, app.MeasureTextBaseline = r.MeasureWidget, r.MeasureTextBaseline
				for frame := 0; frame < 60; frame++ {
					app.Update(time.Duration(frame) * time.Second / 60)
					if frame == 35 {
						width = 420
						if err := r.Resize(int(float64(width)*scale), int(float64(height)*scale)); err != nil {
							t.Fatal(err)
						}
					}
					if err := app.Layout(fluidui.Rect{W: float64(width), H: float64(height)}); err != nil {
						t.Fatal(err)
					}
					if frame == 3 {
						box, _ := app.Bounds("grid-project")
						app.PointerDown(box.X+box.W/2, box.Y+box.H/2)
						app.PointerUp(box.X+box.W/2, box.Y+box.H/2)
						if err := app.SetSelection("grid-project", 0, len([]rune("Northern lights"))); err != nil {
							t.Fatal(err)
						}
						app.TextInput("Retained draft")
					}
					if frame == 10 || frame == 40 {
						box, _ := app.Bounds("grid-label-size")
						app.PointerDown(box.X+box.W/2, box.Y+box.H/2)
						app.PointerUp(box.X+box.W/2, box.Y+box.H/2)
					}
					large, _ := app.Lookup("grid-price")
					small, _ := app.Lookup("grid-unit")
					lb := large.Bounds.Y + r.MeasureTextBaseline(fluidui.SansFont, 32, 600, large.Bounds.H)
					// Plain text leaves Size and Weight zero and is drawn at 14px/400 (as the layout's
					// baseline alignment assumes); asking for a zero size measures no text at all.
					smallSize, smallWeight := small.Size, small.Weight
					if smallSize == 0 {
						smallSize = 14
					}
					if smallWeight == 0 {
						smallWeight = 400
					}
					sb := small.Bounds.Y + r.MeasureTextBaseline(fluidui.SansFont, smallSize, smallWeight, small.Bounds.H)
					if math.Abs(lb-sb) > .01 {
						t.Fatalf("baselines differ: %g vs %g", lb, sb)
					}
					b.BeginFrame()
					r.Clear()
					app.DrawPrepared(r)
					b.EndFrame()
					if x, y, n, _ := b.VerifyFrame(); n != 0 {
						t.Fatalf("frame %d retained mismatch %d bytes at %d,%d", frame, n, x, y)
					}
					if frame == 1 || frame == 25 || frame == 59 {
						saveEffectFrame(t, b, fmt.Sprintf("grid-dark-%t-%gx-%d.png", dark, scale, frame))
					}
				}
				input, _ := app.Lookup("grid-project")
				if input.Text != "Retained draft" {
					t.Fatalf("editing/reflow lost draft: %q", input.Text)
				}
			})
		}
	}
}

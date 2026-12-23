package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSharedMorphNativeFramesAndEditing(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) {
				app := fluidui.NewUI()
				app.SetSkin(borealis.Skin())
				app.Motion = borealis.Skin().Motion()
				if err := app.AddTree(fluiduidemo.SharedMorphSample(app, func(message string) { t.Error(message) }).Padding(24)); err != nil {
					t.Fatal(err)
				}
				b, err := gpudraw.New(int(780*scale), int(380*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				theme := borealis.Light()
				if dark {
					theme = borealis.Dark()
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, int(780*scale), int(380*scale), scale, theme, b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app.MeasureWidget = r.MeasureWidget
				activate := func(id string) {
					t.Helper()
					box, ok := app.Bounds(id)
					if !ok {
						t.Fatal(id)
					}
					app.PointerDown(box.X+box.W/2, box.Y+box.H/2)
					app.PointerUp(box.X+box.W/2, box.Y+box.H/2)
				}
				for frame := 0; frame < 120; frame++ {
					app.Update(time.Duration(frame) * time.Second / 60)
					width := 780.
					if frame >= 75 {
						width = 640
					}
					if err := app.Layout(fluidui.Rect{W: width, H: 380}); err != nil {
						t.Fatal(err)
					}
					switch frame {
					case 5, 38:
						activate("shared-combine")
					case 20:
						activate("shared-split")
					case 46:
						activate("shared-name")
						if err := app.SetSelection("shared-name", 0, len([]rune("FluidUI workspace"))); err != nil {
							t.Fatal(err)
						}
						app.TextInput("Edited while moving")
					}
					b.BeginFrame()
					r.Clear()
					app.DrawPrepared(r)
					b.EndFrame()
					if x, y, n, _ := b.VerifyFrame(); n != 0 {
						t.Fatalf("frame %d: %d retained bytes differ at %d,%d", frame, n, x, y)
					}
					if frame == 1 || frame == 16 || frame == 48 || frame == 119 {
						saveEffectFrame(t, b, fmt.Sprintf("shared-dark-%t-%gx-%d.png", dark, scale, frame))
					}
				}
				field, _ := app.Lookup("shared-name")
				group, _ := app.Lookup("shared-controls-group")
				if field.Text != "Edited while moving" || group.Parent != "shared-destination" {
					t.Fatalf("interaction lost across morph: text=%q parent=%q", field.Text, group.Parent)
				}
			})
		}
	}
}

package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestCombiningControlsNativeFrames(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) {
				d, err := fluiduidemo.NewMorphs(dark)
				if err != nil {
					t.Fatal(err)
				}
				defer d.Close()
				b, err := gpudraw.New(int(1000*scale), int(850*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, int(1000*scale), int(850*scale), scale, fluiduidemo.ApplicationTheme(dark), b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app := d.UI
				app.MeasureWidget = r.MeasureWidget
				view := fluidui.Rect{W: 1000, H: 850}
				activate := func(id string) {
					t.Helper()
					rect, ok := app.Bounds(id)
					if !ok {
						t.Fatal(id)
					}
					x, y := rect.X+rect.W/2, rect.Y+rect.H/2
					app.PointerMove(x, y)
					app.PointerDown(x, y)
					app.PointerUp(x, y)
				}
				for frame := 0; frame < 165; frame++ {
					app.Update(time.Duration(frame) * time.Second / 60)
					if err := app.Layout(view); err != nil {
						t.Fatal(err)
					}
					switch frame {
					case 5:
						activate("morph-demo-pair")
					case 40:
						if err := app.Focus("morph-demo-shared-opacity"); err != nil {
							t.Fatal(err)
						}
						app.KeyDown(fluidui.KeyEnd, false)
					case 45, 55:
						activate("morph-demo-shared-lock")
					case 60:
						activate("morph-demo-layer-0-select")
					case 92:
						first, _ := app.Lookup("morph-demo-layer-0-opacity")
						second, _ := app.Lookup("morph-demo-layer-1-opacity")
						third, _ := app.Lookup("morph-demo-layer-2-opacity")
						if first.Value != 100 || second.Value != 100 || third.Value != 84 {
							t.Fatal("combined controls changed the wrong values")
						}
						group, _ := app.Lookup("morph-demo-group")
						if !group.Inert {
							t.Fatal("single remaining member did not split the group")
						}
					case 100:
						activate("morph-demo-all")
					case 106:
						activate("morph-demo-clear")
					case 117:
						activate("morph-editor-pick")
					case 118:
						b, _ := app.Bounds("morph-demo-layer-0-opacity")
						app.PointerMove(b.X+b.W/2, b.Y+b.H/2)
						if app.Cursor() != fluidui.CursorCrosshair {
							t.Fatal("picker did not highlight the live slider")
						}
					case 120:
						activate("morph-demo-layer-0-opacity")
						target, _ := app.Lookup("morph-editor-target")
						slider, _ := app.Lookup("morph-demo-layer-0-opacity")
						if target.Choice != slider.ID || slider.Value != 100 {
							t.Fatalf("picking: selected %q, want %q; value %g, want 100", target.Choice, slider.ID, slider.Value)
						}
					case 121:
						activate("morph-editor-parent")
						target, _ := app.Lookup("morph-editor-target")
						if target.Choice != "morph-demo-layer-0-editors" {
							t.Fatal("parent selection failed")
						}
					case 123:
						activate("morph-editor-pick")
						app.KeyDown(fluidui.KeyEscape, false)
					case 130:
						activate("morph-demo-all")
					case 132:
						app.ReducedMotion = true
					case 150:
						view.W = 680
						view.H = 700
						if err := r.Resize(int(view.W*scale), int(view.H*scale)); err != nil {
							t.Fatal(err)
						}
						if err := app.Layout(view); err != nil {
							t.Fatal(err)
						}
					}
					b.BeginFrame()
					r.Clear()
					app.DrawPrepared(r)
					b.EndFrame()
					if x, y, n, _ := b.VerifyFrame(); n != 0 {
						t.Fatalf("frame %d: %d differing bytes at %d,%d", frame, n, x, y)
					}
					switch frame {
					case 4, 16, 32, 90, 119, 156:
						saveEffectFrame(t, b, fmt.Sprintf("morph-dark-%t-%gx-%03d.png", dark, scale, frame))
					}
				}
				t.Log("verified 165 frames: combine, shared editing, lock, member removal, reversal, gate and resize")
			})
		}
	}
}

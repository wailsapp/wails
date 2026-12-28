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

func TestPropertyMorphNativeFrames(t *testing.T) {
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
				b, err := gpudraw.New(int(1280*scale), int(1000*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, int(1280*scale), int(1000*scale), scale, fluiduidemo.ApplicationTheme(dark), b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app := d.UI
				app.MeasureWidget = r.MeasureWidget
				view := fluidui.Rect{W: 1280, H: 1000}
				activate := func(id string) {
					t.Helper()
					if err := app.Focus(id); err != nil {
						t.Fatal(err)
					}
					app.KeyDown(fluidui.KeyEnter, false)
				}
				edit := func(key, value string) {
					t.Helper()
					id := "morph-editor-property-" + key
					if err := app.Focus(id); err != nil {
						t.Fatal(err)
					}
					w, _ := app.Lookup(id)
					if err := app.SetSelection(id, 0, len([]rune(w.Text))); err != nil {
						t.Fatal(err)
					}
					app.TextInput(value)
					app.KeyDown(fluidui.KeyEnter, false)
					if w.Invalid {
						t.Fatal("invalid property", key, value)
					}
				}
				button, _ := app.Lookup("morph-demo-pair")
				for frame := 0; frame < 140; frame++ {
					app.Update(time.Duration(frame) * time.Second / 60)
					if err := app.Layout(view); err != nil {
						t.Fatal(err)
					}
					switch frame {
					case 5:
						activate("morph-editor-pick")
					case 6:
						rect, _ := app.Bounds(button.ID)
						x, y := rect.X+rect.W/2, rect.Y+rect.H/2
						app.PointerMove(x, y)
						app.PointerDown(x, y)
						app.PointerUp(x, y)
					case 8:
						activate("morph-editor-capture-a")
					case 10:
						edit("width", "300px")
					case 11:
						edit("height", "64px")
					case 12:
						edit("background", "#4C7399")
					case 13:
						edit("foreground", "#FFFFFF")
					case 14:
						edit("radius", "18")
					case 15:
						edit("padding-left", "24")
					case 17:
						activate("morph-editor-capture-b")
					case 20:
						activate("morph-editor-morph-play")
					case 48:
						if button.Theme != nil || button.Flex.Height != fluidui.Px(32) || button.Flex.Width.Unit != fluidui.AutoLength {
							t.Fatal("A did not restore inherited palette and size")
						}
					case 50:
						activate("morph-editor-morph-play")
					case 78:
						if button.Theme == nil || button.Theme.Card != fluidui.RGB(0x4c7399) || button.Theme.Corner(fluidui.RadiusMD) != 18 || button.Flex.Height != fluidui.Px(64) {
							t.Fatal("B did not restore edited properties")
						}
					case 80:
						activate("morph-editor-morph-a")
					case 86:
						before, _ := app.Bounds(button.ID)
						activate("morph-editor-morph-b")
						after, _ := app.Bounds(button.ID)
						if before != after {
							t.Fatal("interruption jumped geometry", before, after)
						}
					case 90:
						app.ReducedMotion = true
					case 110:
						view = fluidui.Rect{W: 1000, H: 820}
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
						t.Fatalf("frame %d differs: %d bytes at %d,%d", frame, n, x, y)
					}
					switch frame {
					case 18, 32, 48, 62, 78, 114:
						saveEffectFrame(t, b, fmt.Sprintf("ab-dark-%t-%gx-%03d.png", dark, scale, frame))
					}
				}
				check, _ := app.Lookup("morph-demo-layer-0-select")
				if check.Checked {
					t.Fatal("preview activated the selected button")
				}
			})
		}
	}
}

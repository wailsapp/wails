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

func TestElementPropertiesNativeFrames(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark-%t", dark), func(t *testing.T) {
			d, err := fluiduidemo.NewMorphs(dark)
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			b, err := gpudraw.New(1280, 1000, 1, "../assets/Inter.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 1280, 1000, 1, fluiduidemo.ApplicationTheme(dark), b)
			if err != nil {
				b.Close()
				t.Fatal(err)
			}
			defer r.Close()
			app := d.UI
			app.MeasureWidget = r.MeasureWidget
			app.ReducedMotion = true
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
					t.Fatal("property rejected", key, value)
				}
			}
			click := func(id string) {
				t.Helper()
				rect, _ := app.Bounds(id)
				x, y := rect.X+rect.W/2, rect.Y+rect.H/2
				app.PointerMove(x, y)
				app.PointerDown(x, y)
				app.PointerUp(x, y)
			}
			for frame := 0; frame < 40; frame++ {
				app.Update(time.Duration(frame) * time.Second / 60)
				if err := app.Layout(fluidui.Rect{W: 1280, H: 1000}); err != nil {
					t.Fatal(err)
				}
				switch frame {
				case 3:
					// The inspector starts on the structural sample; edit the first layer.
					if err := app.Focus("morph-editor-pick"); err != nil {
						t.Fatal(err)
					}
					app.KeyDown(fluidui.KeyEnter, false)
				case 4:
					// A press on the row's own padding picks the row, not one of its controls.
					rect, _ := app.Bounds("morph-demo-layer-0")
					x, y := rect.X+4, rect.Y+4
					app.PointerMove(x, y)
					app.PointerDown(x, y)
					app.PointerUp(x, y)
					if target, _ := app.Lookup("morph-editor-target"); target.Choice != "morph-demo-layer-0" {
						t.Fatalf("picked %q, want the first layer", target.Choice)
					}
				case 5:
					edit("width", "560px")
				case 6:
					edit("gap", "12")
				case 7:
					edit("padding-left", "20")
				case 8:
					edit("margin-top", "6")
				case 9:
					edit("background", "#33465AFF")
				case 10:
					edit("foreground", "#FFFFFFFF")
				case 11:
					edit("border", "#A8C8E8FF")
				case 12:
					edit("radius", "22")
				case 14:
					row, _ := app.Lookup("morph-demo-layer-0")
					slider, _ := app.Lookup("morph-demo-layer-0-opacity")
					if row.Flex.Width != fluidui.Px(560) || row.Surface.Radius != 22 || row.Surface.Fill.Color != fluidui.RGB(0x33465a) || slider.Value != 42 {
						t.Fatal("live property edit missed target or changed data")
					}
				case 16:
					// Reveal and activate the picker through the inspector's own scrolling.
					if err := app.Focus("morph-editor-pick"); err != nil {
						t.Fatal(err)
					}
					app.KeyDown(fluidui.KeyEnter, false)
					click("morph-demo-pair")
					target, _ := app.Lookup("morph-editor-target")
					check, _ := app.Lookup("morph-demo-layer-0-select")
					if target.Choice != "morph-demo-pair" || check.Checked {
						t.Fatal("pick activated preset")
					}
				case 18:
					edit("background", "#405B7AFF")
				case 19:
					edit("foreground", "#FFFFFFFF")
				case 20:
					edit("radius", "14")
				case 22:
					button, _ := app.Lookup("morph-demo-pair")
					if button.Theme == nil || button.Theme.Card != fluidui.RGB(0x405b7a) || button.Theme.Corner(fluidui.RadiusMD) != 14 {
						t.Fatal("button style not applied")
					}
				case 28:
					if err := app.Focus("morph-editor-properties-reset"); err != nil {
						t.Fatal(err)
					}
					app.KeyDown(fluidui.KeyEnter, false)
					button, _ := app.Lookup("morph-demo-pair")
					if button.Theme != nil {
						t.Fatal("reset did not restore inherited palette")
					}
				}
				b.BeginFrame()
				r.Clear()
				app.DrawPrepared(r)
				b.EndFrame()
				if x, y, n, _ := b.VerifyFrame(); n != 0 {
					t.Fatalf("frame %d differs: %d bytes at %d,%d", frame, n, x, y)
				}
				if frame == 14 || frame == 22 {
					saveEffectFrame(t, b, fmt.Sprintf("properties-dark-%t-%02d.png", dark, frame))
				}
			}
		})
	}
}

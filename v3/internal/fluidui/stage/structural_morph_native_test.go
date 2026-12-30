package stage

import (
	"encoding/json"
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

func TestStructuralMorphNativeFramesAndEditing(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) {
				app := fluidui.NewUI()
				app.SetSkin(borealis.Skin())
				app.Motion = borealis.Skin().Motion()
				sample, register := fluiduidemo.StructuralMorphSample(app, func(message string) { t.Error(message) })
				if err := app.AddTree(sample.Padding(24)); err != nil {
					t.Fatal(err)
				}
				if err := register(); err != nil {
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
				var individual, combined fluidui.ComponentMorph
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
					case 0:
						individual, err = app.CaptureComponentMorph("structure-scene")
						if err != nil {
							t.Fatal(err)
						}
					case 5:
						activate("structure-name")
						_ = app.SetSelection("structure-name", 0, len("Studio mix"))
						app.TextInput("Retained mix")
					case 10, 32:
						if frame == 10 {
							activate("structure-combine")
							combined, err = app.CaptureComponentMorph("structure-scene")
							if err != nil {
								t.Fatal(err)
							}
							data, err := json.Marshal(combined)
							if err != nil {
								t.Fatal(err)
							}
							if err := json.Unmarshal(data, &combined); err != nil {
								t.Fatal(err)
							}
						} else if err := app.MorphComponent("structure-scene", combined, fluidui.Transition{Duration: .32, Easing: fluidui.EaseInOut}); err != nil {
							t.Fatal(err)
						}
						if _, ok := app.Lookup("structure-channel-0-level"); ok {
							t.Fatal("old control survived combine")
						}
					case 20:
						if err := app.Focus("structure-master"); err != nil {
							t.Fatal(err)
						}
						app.KeyDown(fluidui.KeyEnd, false)
					case 25:
						activate("structure-enabled")
					case 28, 60:
						if err := app.MorphComponent("structure-scene", individual, fluidui.Transition{Duration: .32, Easing: fluidui.EaseInOut}); err != nil {
							t.Fatal(err)
						}
						if _, ok := app.Lookup("structure-master"); ok {
							t.Fatal("master survived split")
						}
					case 65:
						activate("structure-name")
						if !app.Undo("structure-name") {
							t.Fatal("retained undo was lost")
						}
					}

					b.BeginFrame()
					r.Clear()
					app.DrawPrepared(r)
					b.EndFrame()
					if x, y, n, _ := b.VerifyFrame(); n != 0 {
						t.Fatalf("frame %d: %d retained bytes differ at %d,%d", frame, n, x, y)
					}
					if frame == 1 || frame == 16 || frame == 48 || frame == 119 {
						saveEffectFrame(t, b, fmt.Sprintf("structural-dark-%t-%gx-%d.png", dark, scale, frame))
					}
				}
				field, _ := app.Lookup("structure-name")
				left, _ := app.Lookup("structure-channel-0-level")
				right, _ := app.Lookup("structure-channel-1-level")
				if field.Text != "Studio mix" || left.Value != 80 || right.Value != 100 {
					t.Fatalf("state lost: %q, %g/%g", field.Text, left.Value, right.Value)
				}

			})
		}
	}
}

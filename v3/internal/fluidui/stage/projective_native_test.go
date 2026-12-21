package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image/color"
	"math"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestProjectiveSamplingAndRoundedClip(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, scale := range []float64{1, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			b := glassTestBackend(t, int(520*scale), int(420*scale), scale)
			box := fluidui.Rect{X: 110, Y: 90, W: 240, H: 180}
			transform := fluidui.Transform{RotationX: .35, RotationY: .7, Perspective: 480, OriginX: .5, OriginY: .5, SkewX: .1}
			b.Clear(color.NRGBA{A: 255})
			b.Compose(box, fluidui.Composition{Opacity: 1, Transform: transform}, func() {
				b.Fill(fluidui.Rect{X: box.X, Y: box.Y, W: box.W / 2, H: box.H}, 0, color.NRGBA{R: 255, A: 255})
				b.Fill(fluidui.Rect{X: box.X + box.W/2, Y: box.Y, W: box.W / 2, H: box.H}, 0, color.NRGBA{B: 255, A: 255})
			})
			pixels := glassPixels(t, b)
			for _, point := range [][2]float64{{140, 120}, {140, 230}, {210, 180}, {270, 110}, {310, 230}, {245, 200}} {
				x, y := transform.Point(box, point[0], point[1])
				c := pixels.RGBAAt(int(x*scale), int(y*scale))
				if point[0] < 230 && (c.R < 250 || c.B > 4) || point[0] >= 230 && (c.B < 250 || c.R > 4) {
					t.Fatal("perspective UV mapping incorrect", point, x, y, c)
				}
			}
			b.Clear(color.NRGBA{A: 255})
			b.ClipProjected(box, 20, transform.ProjectiveMatrix(box), func() { b.Fill(fluidui.Rect{W: 520, H: 420}, 0, color.NRGBA{G: 255, A: 255}) })
			pixels = glassPixels(t, b)
			x, y := transform.Point(box, box.X+box.W/2, box.Y+box.H/2)
			if c := pixels.RGBAAt(int(x*scale), int(y*scale)); c.G < 250 {
				t.Fatal("projected clip lost center", c)
			}
			x, y = transform.Point(box, box.X+2, box.Y+2)
			if c := pixels.RGBAAt(int(x*scale), int(y*scale)); c.G > 4 {
				t.Fatal("projected rounded corner not clipped", c)
			}
		})
	}
}
func TestProjectedControlsRetainedInputAndBackface(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) {
				app := fluidui.NewUI()
				app.SetSkin(borealis.Skin())
				theme := borealis.Light()
				if dark {
					theme = borealis.Dark()
				}
				transform := fluidui.Transform{RotationY: .5, RotationX: -.12, Perspective: 600, OriginX: .5, OriginY: .5, BackfaceHidden: true}
				panel := &fluidui.Widget{ID: "panel", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{X: 56, Y: 56, W: 480, H: 330}, Transform: &transform, ContentHeight: 640}
				calls := 0
				field := fluidui.NewInput(fluidui.InputProps{Value: "Edit through the projection"}).ID("field")
				field.Widget.Bounds = fluidui.Rect{X: 28, Y: 64, W: 300, H: 32}
				field.Widget.Flex = &fluidui.FlexStyle{Width: fluidui.Px(300), Height: fluidui.TextPx(32), NoShrink: true}
				button := fluidui.NewButton("Apply changes", fluidui.ButtonProps{OnClick: func() { calls++ }}).ID("button")
				button.Widget.Bounds = fluidui.Rect{X: 28, Y: 116, W: 200, H: 32}
				button.Widget.Flex = &fluidui.FlexStyle{Width: fluidui.Px(200), Height: fluidui.TextPx(32), NoShrink: true}
				nested := fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Px(440), Height: fluidui.Px(280), Direction: fluidui.Column, Padding: fluidui.AllEdges(28), Gap: 12}, fluidui.NewText("Projected live controls", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("heading"), field, button).ID("nested")

				nested.Widget.Bounds = fluidui.Rect{W: 440, H: 280}
				nested.Widget.Transform = &fluidui.Transform{SkewX: .08, RotationY: -.16, Perspective: 700, OriginX: .5, OriginY: .5}
				nested.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
					r.Fill(b, 12, r.Theme.Card)
				}
				if err := app.Add(panel); err != nil {
					t.Fatal(err)
				}
				if err := app.AddChildTree("panel", nested); err != nil {
					t.Fatal(err)
				}
				b, err := gpudraw.New(int(620*scale), int(440*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, int(620*scale), int(440*scale), scale, theme, b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app.MeasureWidget, app.MeasureTextBaseline = r.MeasureWidget, r.MeasureTextBaseline
				for frame := 0; frame < 60; frame++ {
					transform.RotationY = .5 + .2*math.Sin(float64(frame)/10)
					if frame >= 45 && frame < 50 {
						transform.RotationY = math.Pi
					}
					app.Update(time.Duration(frame) * time.Second / 60)
					if err := app.Layout(fluidui.Rect{W: 620, H: 440}); err != nil {
						t.Fatal(err)
					}
					if frame == 4 {
						s, err := app.InspectElement("button")
						if err != nil {
							t.Fatal(err)
						}
						x, y := s.Screen.X+s.Screen.W/2, s.Screen.Y+s.Screen.H/2
						app.PointerMove(x, y)
						app.PointerDown(x, y)
						app.PointerUp(x, y)
						if calls != 1 {
							t.Fatal("projected control missed click", s)
						}
					}
					if frame == 8 {
						if err := app.Focus("field"); err != nil {
							t.Fatal(err)
						}
						app.TextInput("!")
						if field.Widget.Text == "Edit through the projection" {
							t.Fatal("projected field did not edit")
						}
					}
					if frame == 16 {
						panel.ScrollY = 12
					}
					if frame == 26 {
						nested.Widget.Transform.SkewX = -.12
					}
					if frame == 45 && app.Visible("button") {
						t.Fatal("backface button remains visible")
					}
					b.BeginFrame()
					r.Clear()
					app.DrawPrepared(r)
					b.EndFrame()
					if x, y, n, _ := b.VerifyFrame(); n != 0 {
						t.Fatalf("frame%d retained mismatch%d at%d,%d", frame, n, x, y)
					}
					if frame == 2 || frame == 28 || frame == 46 || frame == 59 {
						saveEffectFrame(t, b, fmt.Sprintf("projection-dark-%t-%gx-%d.png", dark, scale, frame))
					}
				}
			})
		}
	}
}

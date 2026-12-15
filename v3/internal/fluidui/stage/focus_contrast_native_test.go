package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Measure the solid center of the ring, not its antialiased fringe. Readback is
// test-only: normal focus rendering never samples the framebuffer.
func TestNativeFocusContrast(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU pixels are opt-in")
	}
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []int{1, 2} {
			sheet := image.NewRGBA(image.Rect(0, 0, 800*scale, 240*scale))
			for row := 0; row < 3; row++ {
				for col, kind := range []fluidui.Kind{fluidui.ButtonKind, fluidui.CheckboxKind, fluidui.SwitchKind, fluidui.SliderKind} {
					name := fmt.Sprintf("dark-%t/%dx/surface-%d/%s", theme.Dark, scale, row, kind)
					t.Run(name, func(t *testing.T) {
						frame := checkFocusContrast(t, theme, scale, row, kind)
						draw.Draw(sheet, image.Rect(col*200*scale, row*80*scale, (col+1)*200*scale, (row+1)*80*scale), frame, image.Point{}, draw.Src)
					})
				}
			}
			writeNativePNG(t, os.Getenv("FLUIDUI_FOCUS_CAPTURE_DIR"), fmt.Sprintf("focus-dark-%t-%dx.png", theme.Dark, scale), sheet)
		}
	}
}

func checkFocusContrast(t *testing.T, theme fluidui.Theme, scale, surface int, kind fluidui.Kind) image.Image {
	t.Helper()
	b, err := gpudraw.New(200*scale, 80*scale, float64(scale), "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 200*scale, 80*scale, float64(scale), theme, b)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	bounds := fluidui.Rect{X: 20, Y: 20, W: 120, H: 32}
	switch kind {
	case fluidui.CheckboxKind:
		bounds.W, bounds.H = 16, 16
	case fluidui.SwitchKind:
		bounds.W, bounds.H = 44, 24
	}
	point := image.Pt(int(bounds.X+bounds.W/2)*scale, 18*scale)
	if kind == fluidui.SliderKind {
		point.Y = 26 * scale
	}
	paint := func(state fluidui.State) *image.RGBA {
		r.Clear()
		switch surface {
		case 1:
			r.Fill(fluidui.Rect{W: 200, H: 80}, 0, theme.Card)
		case 2:
			r.Fill(fluidui.Rect{W: 200, H: 80}, 0, theme.Muted)
			panel := theme.Card
			panel.A = 160
			r.Fill(fluidui.Rect{W: 200, H: 80}, 0, panel)
		}
		switch kind {
		case fluidui.ButtonKind:
			r.Button(bounds, "Button", fluidui.Outline, state)
		case fluidui.CheckboxKind:
			r.Checkbox(bounds, state)
		case fluidui.SwitchKind:
			r.Switch(bounds, state)
		case fluidui.SliderKind:
			r.Slider(bounds, .5, state)
		}
		frame := image.NewRGBA(image.Rect(0, 0, 200*scale, 80*scale))
		b.Image().ReadPixels(frame.Pix)
		return frame
	}
	base := paint(fluidui.State{})
	focused := paint(fluidui.State{Focused: true})
	ring, background := focused.RGBAAt(point.X, point.Y), base.RGBAAt(point.X, point.Y)
	ratio := focusContrast(ring, background)
	t.Logf("ring #%02x%02x%02x background #%02x%02x%02x contrast %.3f", ring.R, ring.G, ring.B, background.R, background.G, background.B, ratio)
	if ratio < 3 {
		t.Errorf("focus contrast %.3f is below 3:1", ratio)
	}
	disabled := paint(fluidui.State{Disabled: true, Focused: true})
	disabledBase := paint(fluidui.State{Disabled: true})
	if disabled.RGBAAt(point.X, point.Y) != disabledBase.RGBAAt(point.X, point.Y) {
		t.Error("disabled control painted a focus ring")
	}
	return focused
}

func focusContrast(a, b color.RGBA) float64 {
	luminance := func(c color.RGBA) float64 {
		linear := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= .04045 {
				return x / 12.92
			}
			return math.Pow((x+.055)/1.055, 2.4)
		}
		return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
	}
	x, y := luminance(a), luminance(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}

func TestNativeFocusCustomAlphaAndTransition(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU pixels are opt-in")
	}
	theme := fluidui.NeutralLight()
	theme.Ring = color.NRGBA{R: 20, G: 100, B: 200, A: 128}
	b, err := gpudraw.New(200, 80, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 200, 80, 1, theme, b)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for _, amount := range []float64{0, .5, 1} {
		r.Clear()
		r.Button(fluidui.Rect{X: 20, Y: 20, W: 120, H: 32}, "", fluidui.Outline, fluidui.State{Focused: true, Progress: &fluidui.InteractionProgress{Focus: amount}})
		frame := image.NewRGBA(image.Rect(0, 0, 200, 80))
		b.Image().ReadPixels(frame.Pix)
		got := frame.RGBAAt(80, 18)
		a := float64(uint8(float64(theme.Ring.A)*amount)) / 255
		for i, v := range []uint8{theme.Ring.R, theme.Ring.G, theme.Ring.B} {
			want := float64(v)*a + 255*(1-a)
			if math.Abs(float64([]uint8{got.R, got.G, got.B}[i])-want) > 1 {
				t.Fatalf("focus %g: custom alpha/color not preserved: %v", amount, got)
			}
		}
	}
}

func TestNativeFocusDestructiveAndInvalid(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU pixels are opt-in")
	}
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		b, err := gpudraw.New(200, 80, 1, "../assets/Inter.ttf")
		if err != nil {
			t.Fatal(err)
		}
		r, err := fluidui.NewGPURenderer(uihost.Key{}, 200, 80, 1, theme, b)
		if err != nil {
			t.Fatal(err)
		}
		for _, variant := range []fluidui.Variant{fluidui.Outline, fluidui.Destructive} {
			r.Clear()
			r.Button(fluidui.Rect{X: 20, Y: 20, W: 120, H: 32}, "", variant, fluidui.State{Focused: true, Invalid: variant == fluidui.Outline})
			frame := image.NewRGBA(image.Rect(0, 0, 200, 80))
			b.Image().ReadPixels(frame.Pix)
			ratio := focusContrast(frame.RGBAAt(80, 18), frame.RGBAAt(80, 10))
			if ratio < 3 {
				t.Errorf("dark %t variant %s: error focus contrast %.3f", theme.Dark, variant, ratio)
			}
		}
		r.Close()
	}
}

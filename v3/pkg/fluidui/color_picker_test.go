package fluidui

import (
	"image/color"
	"math"
	"testing"
)

func colorPickerFixture(t *testing.T, compact bool) (*UI, *ColorPicker, *[]color.NRGBA) {
	t.Helper()
	app := NewUI()
	var commits []color.NRGBA
	p := NewColorPicker(ColorPickerOptions{Color: color.NRGBA{255, 0, 0, 255}, Alpha: true, Compact: compact, OnCommit: func(c color.NRGBA) { commits = append(commits, c) }})
	if err := app.AddWidgets(p.Widgets(app, "color", "")...); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 400, H: 400}); err != nil {
		t.Fatal(err)
	}
	return app, p, &commits
}

func TestColorPickerPointerCaptureAndAtomicCommit(t *testing.T) {
	app, p, commits := colorPickerFixture(t, false)
	b, _ := app.Bounds("color:sv")
	b = b.Inset(5)
	app.PointerDown(b.X+b.W/2, b.Y+b.H/4)
	app.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	if len(*commits) != 0 || p.Color() != (color.NRGBA{128, 64, 64, 255}) {
		t.Fatal("vertical SV movement failed or committed early", p.Color(), *commits)
	}
	app.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	if len(*commits) != 1 || (*commits)[0] != p.Color() {
		t.Fatal("pointer gesture was not one commit", *commits)
	}
	before := p.Color()
	app.PointerDown(b.X+b.W, b.Y+b.H)
	app.CancelPointer()
	if p.Color() != before || len(*commits) != 1 {
		t.Fatal("cancel did not restore starting colour without commit")
	}
	app.PointerDown(b.X, b.Y)
	app.PointerMove(b.X+b.W+100, b.Y-100)
	app.PointerUp(b.X+b.W+100, b.Y-100)
	if p.Color() != (color.NRGBA{255, 0, 0, 255}) {
		t.Fatal("capture outside bounds did not clamp", p.Color())
	}
}

func TestColorPickerKeyboardAlphaAndHex(t *testing.T) {
	app, p, commits := colorPickerFixture(t, false)
	if !app.FocusWidget("color:hue") {
		t.Fatal("hue is not focusable")
	}
	_ = app.KeyDownWithModifiers(KeyRight, Modifiers{Shift: true})
	if p.Color().G == 0 || len(*commits) != 1 {
		t.Fatal("keyboard hue did not change colour", p.Color())
	}
	app.FocusWidget("color:alpha")
	app.KeyDown(KeyHome, false)
	if p.Color().A != 0 || len(*commits) != 2 {
		t.Fatal("alpha Home did not select transparent")
	}
	app.KeyDown(KeyEnd, false)
	if p.Color().A != 255 {
		t.Fatal("alpha End did not select opaque")
	}
	app.FocusWidget("color:hex")
	_ = app.KeyDownWithModifiers(KeyA, Modifiers{Control: true})
	app.TextInput("#12345678")
	app.KeyDown(KeyEnter, false)
	if p.Color() != (color.NRGBA{18, 52, 86, 120}) || app.byID["color:hex"].Invalid {
		t.Fatal("valid hex was not applied", p.Color())
	}
	before := p.Color()
	_ = app.KeyDownWithModifiers(KeyA, Modifiers{Control: true})
	app.TextInput("#bad")
	app.TextInput("??")
	if !app.byID["color:hex"].Invalid {
		t.Fatal("invalid hex lacks validation state")
	}
	app.FocusWidget("color:hue")
	if p.Color() != before || app.byID["color:hex"].Text != "#12345678" {
		t.Fatal("invalid hex blur failed to restore committed colour", p.Color())
	}
}

func TestColorPickerCompactPopupAndFocusRestoration(t *testing.T) {
	app, _, _ := colorPickerFixture(t, true)
	app.FocusWidget("color:swatch")
	app.KeyDown(KeyEnter, false)
	if !app.byID["color:popover"].Open || app.focused != "color:sv" {
		t.Fatal("compact swatch did not open a focused picker", app.focused)
	}
	b, _ := app.Bounds("color:popover")
	if b.X < 0 || b.Y < 0 || b.X+b.W > 400 || b.Y+b.H > 400 {
		t.Fatal("picker exceeds viewport", b)
	}
	app.KeyDown(KeyEscape, false)
	if !app.byID["color:popover"].Open || app.tooltipOwner() != nil {
		t.Fatal("first Escape did not dismiss focused field help while retaining the picker")
	}
	app.KeyDown(KeyEscape, false)
	if app.byID["color:popover"].Open || app.focused != "color:swatch" {
		t.Fatal("Escape did not close and restore swatch focus")
	}
}

func TestColorPickerHexFormatsAndHSVConversion(t *testing.T) {
	for _, text := range []string{"#123", "#1234", "#123456", "#12345678", "  ABCDEF  "} {
		c, ok := ParseHexColor(text)
		if !ok {
			t.Fatal("rejected valid hex", text)
		}
		if got, ok := ParseHexColor(FormatHexColor(c, true)); !ok || got != c {
			t.Fatal("hex roundtrip changed colour", text)
		}
	}
	for _, text := range []string{"", "#12", "#gggggg", "#12345", "red"} {
		if _, ok := ParseHexColor(text); ok {
			t.Fatal("accepted invalid hex", text)
		}
	}
	for _, c := range []color.NRGBA{{0, 0, 0, 0}, {255, 255, 255, 255}, {32, 94, 222, 70}, {200, 30, 120, 255}, {60, 155, 48, 100}} {
		h, s, v := colorHSV(c)
		got := hsvColor(h, s, v, c.A)
		if math.Abs(float64(got.R)-float64(c.R))+math.Abs(float64(got.G)-float64(c.G))+math.Abs(float64(got.B)-float64(c.B)) > 1 || got.A != c.A {
			t.Fatal("HSV roundtrip changed colour", c, got)
		}
	}
}

type colorSurfaceGPU struct {
	*recordingGPU
	gradients []Gradient
}

func (g *colorSurfaceGPU) DrawSurface(_ Rect, style SurfaceStyle) bool {
	if style.Fill.Gradient != nil {
		g.gradients = append(g.gradients, *style.Fill.Gradient)
	}
	return true
}
func TestColorPickerPaintUsesGPUGradients(t *testing.T) {
	r, base := gpuRoutingRenderer(t, 400, 400, 1, NeutralDark())
	gpu := &colorSurfaceGPU{recordingGPU: base}
	r.gpu = gpu
	_, p, _ := colorPickerFixture(t, false)
	for _, field := range []string{"sv", "hue", "alpha"} {
		p.paintField(r, Rect{W: 240, H: 144}, field)
	}
	if len(gpu.gradients) != 4 || gpu.gradients[0].X1 != 1 || gpu.gradients[1].Y1 != 1 || len(gpu.gradients[2].Stops) != 7 || gpu.gradients[3].Stops[0].Color.A != 0 || gpu.gradients[3].Stops[1].Color.A != 255 {
		t.Fatalf("picker did not use native SV/hue/alpha gradients: %#v", gpu.gradients)
	}
}

package main

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func ink(hex uint32) color.NRGBA {
	return color.NRGBA{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: 255}
}

func demoTheme() fluidui.Theme {
	t := fluidui.NeutralLight()
	t.Background = ink(0xf1f4f8)
	t.Foreground = ink(0x203248)
	t.Primary = ink(0x345cd7)
	t.Ring = ink(0x6580df) // 3:1 against every surface it rings
	t.Muted = ink(0xeaf0f7)
	t.MutedForeground = ink(0x66768b)
	t.Border = ink(0xdde5ef)
	t.Input = t.Border
	return t
}

type demoScene struct {
	name          string
	intensity     float64
	notify, saved bool
}

func newDemoScene() (*fluidui.UI, func(*fluidui.Renderer), error) {
	app := fluidui.NewUI()
	app.Motion = fluidui.DefaultMotion()
	d := &demoScene{name: "Untitled space", intensity: 35}
	widgets := []*fluidui.Widget{
		{ID: "demo-form", Kind: fluidui.FlexKind, Bounds: fluidui.Rect{X: 40, Y: 120, W: 520, H: 400}, Flex: &fluidui.FlexStyle{Width: fluidui.Px(520), Height: fluidui.Px(400)}, Surface: &fluidui.SurfaceStyle{Radius: 22, Fill: fluidui.Paint{Color: ink(0xffffff)}, BorderWidth: 1, Border: fluidui.Paint{Color: ink(0xe0e7f0)}, Shadows: []fluidui.BoxShadow{{Y: 10, Blur: 26, Spread: -12, Color: color.NRGBA{R: 33, G: 55, B: 92, A: 24}}}}},
		{ID: "demo-name", Kind: fluidui.InputKind, Bounds: fluidui.Rect{X: 72, Y: 234, W: 456, H: 44}, Text: d.name},
		{ID: "demo-notify", Kind: fluidui.SwitchKind, Bounds: fluidui.Rect{X: 484, Y: 307, W: 44, H: 24}},
		{ID: "demo-intensity", Kind: fluidui.SliderKind, Bounds: fluidui.Rect{X: 72, Y: 388, W: 360, H: 24}, Min: 0, Max: 100, Step: 1, Value: d.intensity},
		{ID: "demo-action", Kind: fluidui.ButtonKind, Bounds: fluidui.Rect{X: 72, Y: 448, W: 456, H: 44}, Text: "Apply changes", Icons: fluidui.IconSlots{Leading: lucide.Check}},
		{ID: "demo-preview", Kind: fluidui.FlexKind, Bounds: fluidui.Rect{X: 596, Y: 120, W: 324, H: 400}, Flex: &fluidui.FlexStyle{Width: fluidui.Px(324), Height: fluidui.Px(400)}, Surface: &fluidui.SurfaceStyle{Radius: 22, Fill: fluidui.Paint{Color: ink(0xe8eef8)}, BorderWidth: 1, Border: fluidui.Paint{Color: ink(0xdce5f2)}}},
		{ID: "demo-art", Parent: "demo-preview", Kind: fluidui.CustomKind, Bounds: fluidui.Rect{X: 20, Y: 20, W: 284, H: 182}, Flex: absoluteBounds(fluidui.Rect{X: 20, Y: 20, W: 284, H: 182}), Paint: d.paintArt},
		{ID: "demo-preview-title", Parent: "demo-preview", Kind: fluidui.CustomKind, Bounds: fluidui.Rect{X: 20, Y: 207, W: 284, H: 24}, Flex: absoluteBounds(fluidui.Rect{X: 20, Y: 207, W: 284, H: 24}), Paint: func(r *fluidui.Renderer, b fluidui.Rect) { r.Text(b, d.name, 18, 600, r.Theme.Foreground, false) }},
		{ID: "demo-caption", Kind: fluidui.TextKind, Bounds: fluidui.Rect{X: 44, Y: 548, W: 872, H: 34}, Text: "A real agent connection. Every action happens live.", Size: 19, Weight: 500},
	}
	for _, w := range widgets {
		if err := app.Add(w); err != nil {
			return nil, nil, err
		}
	}
	// Form labels paint inside their surface so the background never covers them.
	if err := app.Add(&fluidui.Widget{ID: "demo-form-labels", Kind: fluidui.CustomKind, Parent: "demo-form", Bounds: fluidui.Rect{W: 520, H: 400}, Flex: absoluteBounds(fluidui.Rect{W: 520, H: 400}), Paint: d.paintForm}); err != nil {
		return nil, nil, err
	}
	app.OnEvent = d.onEvent
	return app, d.paint, nil
}

func (d *demoScene) onEvent(e fluidui.Event) {
	if e.Type == fluidui.Change {
		d.saved = false
		switch e.ID {
		case "demo-name":
			d.name = e.Value.(string)
		case "demo-notify":
			d.notify = e.Value.(bool)
		case "demo-intensity":
			d.intensity = e.Value.(float64)
		}
	}
	if e.ID == "demo-action" && e.Type == fluidui.Click {
		d.saved = true
	}
}

func (d *demoScene) paint(r *fluidui.Renderer) {
	r.Text(fluidui.Rect{X: 40, Y: 28, W: 650, H: 38}, "An agent, at work.", 29, 600, r.Theme.Foreground, false)
	r.Text(fluidui.Rect{X: 42, Y: 72, W: 720, H: 24}, "Native controls. Visible actions. A screen that changes in real time.", 14, 400, r.Theme.MutedForeground, false)
	r.Text(fluidui.Rect{X: 44, Y: 586, W: 872, H: 22}, "Glide to a field, click, type, drag — then add a new component without restarting.", 13, 400, r.Theme.MutedForeground, false)
}

func (d *demoScene) paintForm(r *fluidui.Renderer, b fluidui.Rect) {
	label := func(x, y, w, h float64, text string, size float64, weight int, c color.NRGBA) {
		r.Text(fluidui.Rect{X: b.X + x, Y: b.Y + y, W: w, H: h}, text, size, weight, c, false)
	}
	label(32, 26, 450, 30, "Make room for a slower morning.", 21, 600, r.Theme.Foreground)
	label(32, 65, 450, 22, "A little focus space, shaped by an agent.", 13, 400, r.Theme.MutedForeground)
	label(32, 91, 450, 22, "Space name", 12, 500, r.Theme.MutedForeground)
	label(32, 183, 360, 24, "Soft wake-up", 15, 500, r.Theme.Foreground)
	label(32, 209, 360, 20, "Ease into your session with a gentle start.", 12, 400, r.Theme.MutedForeground)
	label(32, 240, 350, 24, "Morning light", 13, 500, r.Theme.MutedForeground)
	label(414, 264, 58, 26, lightLabel(d.intensity), 13, 500, r.Theme.Foreground)
	if d.saved {
		label(32, 297, 456, 24, "Changes applied", 11, 500, ink(0x168a70))
	}
}

func lightLabel(value float64) string {
	if value < 30 {
		return "Low"
	}
	if value < 65 {
		return "Soft"
	}
	return "Bright"
}

func (d *demoScene) paintArt(r *fluidui.Renderer, b fluidui.Rect) {
	_ = r.DrawSurface(b, fluidui.SurfaceStyle{Radius: 15, Fill: fluidui.Paint{Gradient: &fluidui.Gradient{X1: 1, Y1: 1, Stops: []fluidui.ColorStop{{Offset: 0, Color: ink(0xa7b9ee)}, {Offset: .6, Color: ink(0xd4dffa)}, {Offset: 1, Color: ink(0xe8ecfa)}}}}})
	// Layered light and a folded horizon keep the preview entirely GPU drawn.
	sun := 40 + d.intensity*.22
	r.Fill(fluidui.Rect{X: b.X + b.W*.63 - sun/2, Y: b.Y + 28, W: sun, H: sun}, sun/2, ink(0xfbf4d7))
	for layer := 0; layer < 3; layer++ {
		points := make([][2]float64, 0, 44)
		points = append(points, [2]float64{b.X, b.Y + b.H - 12})
		for i := 0; i <= 40; i++ {
			x := float64(i) / 40
			y := 106 + float64(layer)*16 + math.Sin(x*math.Pi*1.6+float64(layer)*.8)*20
			points = append(points, [2]float64{b.X + 8 + x*(b.W-16), b.Y + y})
		}
		points = append(points, [2]float64{b.X + b.W - 8, b.Y + b.H - 8}, [2]float64{b.X + 8, b.Y + b.H - 8})
		r.Polygon(points, []color.NRGBA{ink(0x9cafd6), ink(0x7e96c4), ink(0x657fae)}[layer])
	}
	if d.notify {
		r.Fill(fluidui.Rect{X: b.X + 18, Y: b.Y + 18, W: 7, H: 7}, 3.5, ink(0xffffff))
	}
}

// Absolute children retain their authored coordinates inside each flex surface.
func absoluteBounds(b fluidui.Rect) *fluidui.FlexStyle {
	return &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(b.X), Top: fluidui.Px(b.Y), Width: fluidui.Px(b.W), Height: fluidui.Px(b.H)}
}

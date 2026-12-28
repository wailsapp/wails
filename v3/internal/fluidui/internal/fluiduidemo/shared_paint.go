package fluiduidemo

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Painting helpers the studies share.

func mixTone(a, b color.NRGBA, amount float64) color.NRGBA {
	amount = max(0, min(1, amount))
	return color.NRGBA{
		R: uint8(math.Round(float64(a.R)*(1-amount) + float64(b.R)*amount)),
		G: uint8(math.Round(float64(a.G)*(1-amount) + float64(b.G)*amount)),
		B: uint8(math.Round(float64(a.B)*(1-amount) + float64(b.B)*amount)),
		A: uint8(math.Round(float64(a.A)*(1-amount) + float64(b.A)*amount)),
	}
}

func paintRoot(r *fluidui.Renderer, b fluidui.Rect) {
	r.Fill(b, 0, r.Theme.Background)
}

func dividerLine(id string) fluidui.Element {
	e := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H/2, W: b.W, H: 1}, 0, mixTone(r.Theme.Border, r.Theme.Background, .25))
	}).ID(id)
	return e.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(1), NoShrink: true})
}

func settingRow(id, label string, control fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(30), NoShrink: true, Gap: 10, AlignItems: fluidui.AlignCenter},
		fluidui.NewText(label, fluidui.TextProps{Size: 12.5, Weight: 500}).ID(id+"::label").
			WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(18), NoShrink: true}),
		control).ID(id)
}

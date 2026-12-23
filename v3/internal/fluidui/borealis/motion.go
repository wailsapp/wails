package borealis

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

type ControlPresentation struct {
	fluidui.InteractionProgress
	Indeterminate float64
}

func Presentation(s fluidui.ControlState) ControlPresentation {
	flag := func(value bool) float64 {
		if value {
			return 1
		}
		return 0
	}
	p := ControlPresentation{InteractionProgress: fluidui.InteractionProgress{Hover: flag(s.Hovered), Focus: flag(s.Focused), Pressed: flag(s.Pressed), Checked: flag(s.Checked || s.Indeterminate)}, Indeterminate: flag(s.Indeterminate)}
	if s.Progress != nil {
		p.InteractionProgress = *s.Progress
	}
	if s.IndeterminateProgress != nil {
		p.Indeterminate = *s.IndeterminateProgress
	}
	p.Hover, p.Focus, p.Pressed = clampAmount(p.Hover), clampAmount(p.Focus), clampAmount(p.Pressed)
	p.Checked = clampAmount(p.Checked)
	p.Indeterminate = min(p.Checked, clampAmount(p.Indeterminate))
	if s.Disabled {
		p.Hover, p.Focus, p.Pressed = 0, 0, 0
	}
	return p
}

func clampAmount(value float64) float64 { return max(0, min(1, value)) }

// Transparent surfaces fade in their own colour, without a dark intermediate rim.
func mixPaint(a, b color.NRGBA, amount float64) color.NRGBA {
	if a.A == 0 {
		a.R, a.G, a.B = b.R, b.G, b.B
	}
	if b.A == 0 {
		b.R, b.G, b.B = a.R, a.G, a.B
	}
	return Mix(a, b, amount)
}

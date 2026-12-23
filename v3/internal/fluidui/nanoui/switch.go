package nanoui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
)

const (
	// SwitchWidth and SwitchHeight are NanoUI's pill-track proportions in
	// logical pixels (40 × 24 with a 12 px corner radius).
	SwitchWidth  = 40
	SwitchHeight = 24
	// SwitchKnobSize is the 20 px circular knob, inset by two logical pixels.
	SwitchKnobSize  = 20
	SwitchKnobInset = 2
	// SwitchLabelGap is the reference's spacing between the pill and its label.
	SwitchLabelGap = 10
)

// SwitchProps configures a NanoUI pill switch. Checked is the initial value;
// the native switch behaviour toggles it and reports the new value via OnChange.
type SwitchProps struct {
	Checked  bool
	Disabled bool
	OnChange func(bool)
}

// ToggleProps configures the labelled toggle form of the switch. It is the
// same value type so applications can move between the two forms.
type ToggleProps = SwitchProps

// NewSwitch creates a standalone NanoUI pill switch. The widget keeps the
// native switch input, focus, keyboard and accessibility behaviour; only its
// appearance is supplied by the NanoUI painter.
func NewSwitch(id string, props SwitchProps) fluidui.Element {
	e := fluidui.NewSwitch(fluidui.SwitchProps{
		Checked:  props.Checked,
		Disabled: props.Disabled,
		OnChange: props.OnChange,
	}).ID(id)
	e.Widget.PaintControl = paintSwitch
	return e.WithFlex(fluidui.FlexStyle{
		Width:    fluidui.Px(SwitchWidth),
		Height:   fluidui.Px(SwitchHeight),
		NoShrink: true,
	})
}

// NewToggle creates NanoUI's labelled toggle: a pill switch followed by its
// text label with the reference's 10 px gap. The switch retains switch
// semantics (it is not a pressed button), and the label text becomes its
// accessible name while the visual text stays presentational.
func NewToggle(id, label string, props ToggleProps) fluidui.Element {
	sw := NewSwitch(id+"::switch", props)
	if label != "" {
		sw.Widget.Text = label
		sw.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
	}
	children := []fluidui.Element{sw}
	if label != "" {
		text := NewText(id+"::label", label, TextProps{Size: 13})
		text.Widget.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityPresentation}
		children = append(children, text)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction:  fluidui.Row,
		Gap:        SwitchLabelGap,
		AlignItems: fluidui.AlignCenter,
		NoShrink:   true,
	}, children...).ID(id)
}

// paintSwitch reproduces NanoUI's toggle: a muted rounded track that eases to
// the system success green, and a white (foreground in dark mode) knob with a
// short lowered shadow. Keyboard focus adds the theme's blue ring; disabled
// controls keep their geometry while painting at half opacity.
func paintSwitch(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	if r == nil || w == nil {
		return true
	}
	draw := func() {
		b := w.Bounds
		if b.W <= 0 || b.H <= 0 {
			return
		}
		if amount := switchFocusAmount(s); amount > 0 {
			r.Border(b.Inset(-3), b.H/2+3, 3, alphaColor(r.Theme.Ring, amount))
		}
		checked := switchCheckedAmount(s)
		r.Fill(b, b.H/2, mixInk(r.Theme.Muted, switchOnInk(r.Theme), checked))
		inset := math.Min(SwitchKnobInset, b.H/2)
		size := math.Min(SwitchKnobSize, b.H-2*inset)
		travel := math.Max(0, b.W-2*inset-size)
		knob := fluidui.Rect{
			X: b.X + inset + travel*checked,
			Y: b.Y + (b.H-size)/2,
			W: size,
			H: size,
		}
		_ = r.DrawSurface(knob, fluidui.SurfaceStyle{
			Radius: size / 2,
			Fill:   fluidui.Paint{Color: switchKnobInk(r.Theme)},
			Shadows: []fluidui.BoxShadow{{
				Y:     1,
				Blur:  3,
				Color: color.NRGBA{A: 64}, // NanoUI's 25% knob shadow.
			}},
		})
	}
	if s.Disabled {
		r.WithOpacity(.5, draw)
	} else {
		draw()
	}
	return true
}

// switchOnInk resolves the on-track colour from the theme. NanoUI's light and
// dark palettes define the second chart token as the system success green used
// by its toggle, so the port stays on theme values rather than fixed colours.
func switchOnInk(theme fluidui.Theme) color.NRGBA { return theme.Chart[1] }

// switchKnobInk matches the reference knob: white in the light palette and the
// foreground ink in the dark palette.
func switchKnobInk(theme fluidui.Theme) color.NRGBA {
	if theme.Dark {
		return theme.Foreground
	}
	return theme.Card
}

func switchCheckedAmount(s fluidui.ControlState) float64 {
	if s.Progress != nil {
		return switchClamp(s.Progress.Checked)
	}
	if s.Checked {
		return 1
	}
	return 0
}

func switchFocusAmount(s fluidui.ControlState) float64 {
	if s.Disabled {
		return 0
	}
	if s.Progress != nil {
		return switchClamp(s.Progress.Focus)
	}
	if s.Focused {
		return 1
	}
	return 0
}

func switchClamp(value float64) float64 { return math.Max(0, math.Min(1, value)) }

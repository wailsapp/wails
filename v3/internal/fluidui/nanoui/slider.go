package nanoui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
)

const (
	// SliderHeight is NanoUI's compact slider hit target height, in logical pixels.
	SliderHeight = 22
	// SliderKnobSize is the raised circular thumb diameter used by NanoUI.
	SliderKnobSize = 18
	// SliderTrackHeight is the slim rounded track thickness used by NanoUI.
	SliderTrackHeight = 4
)

// SliderProps configures a NanoUI slider. A zero Max and Min use the shared
// FluidUI default range of 0..100; a zero Step uses 1. Label and Description
// provide native accessibility semantics, and FormatValue can localise the
// range value for assistive technology.
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled              bool
	Label, Description    string
	FormatValue           func(float64) string
	OnChange, OnCommit    func(float64)
}

// NewSlider creates an accessible numeric control with NanoUI's slim track,
// accent range and raised thumb. FluidUI continues to own pointer capture,
// keyboard stepping, range clamping, focus and accessibility actions.
func NewSlider(id string, props SliderProps) fluidui.Element {
	e := fluidui.NewSlider(fluidui.SliderProps{
		Value: props.Value, Min: props.Min, Max: props.Max, Step: props.Step,
		Disabled: props.Disabled, OnChange: props.OnChange, OnCommit: props.OnCommit,
	}).ID(id)
	label := props.Label
	if label == "" {
		label = id
	}
	e.Widget.Accessibility = &fluidui.AccessibilityOptions{
		Role: fluidui.AccessibilitySlider, Label: &label,
		Description: props.Description, FormatValue: props.FormatValue,
	}
	e.Widget.Flex = &fluidui.FlexStyle{Height: fluidui.Px(SliderHeight), NoShrink: true}
	e.Widget.PaintControl = paintSlider
	return e
}

func paintSlider(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
	if r == nil || w == nil {
		return true
	}
	draw := func() { paintNanoSlider(r, w.Bounds, (w.Value-w.Min)/(w.Max-w.Min), state) }
	if state.Disabled {
		r.WithOpacity(.5, draw)
	} else {
		draw()
	}
	return true
}

func paintNanoSlider(r *fluidui.Renderer, bounds fluidui.Rect, fraction float64, state fluidui.ControlState) {
	fraction = clampSlider(fraction, 0, 1)
	knob := SliderKnobSize
	if state.Pressed {
		knob -= 1
	}
	trackY := math.Round(bounds.Y + (bounds.H-SliderTrackHeight)/2)
	track := fluidui.Rect{X: bounds.X + SliderKnobSize/2, Y: trackY, W: math.Max(0, bounds.W-SliderKnobSize), H: SliderTrackHeight}
	if track.W == 0 {
		return
	}
	r.Fill(track, SliderTrackHeight/2, r.Theme.Muted)
	r.Fill(fluidui.Rect{X: track.X, Y: track.Y, W: track.W * fraction, H: track.H}, SliderTrackHeight/2, r.Theme.Primary)

	hover := sliderProgress(state.State, state.State.Hovered, false)
	focus := sliderProgress(state.State, state.State.Focused, true)
	centerX := track.X + track.W*fraction
	thumb := fluidui.Rect{
		X: math.Round(centerX - float64(knob)/2),
		Y: math.Round(bounds.Y + (bounds.H-float64(knob))/2),
		W: float64(knob), H: float64(knob),
	}
	shadowAlpha := uint8(math.Round(38 + 20*hover))
	shadowBlur := 3 + 2*hover
	r.Shadow(thumb, float64(knob)/2, shadowBlur, color.NRGBA{A: shadowAlpha})
	border := mixInk(r.Theme.Border, r.Theme.Primary, hover)
	r.Fill(thumb, float64(knob)/2, r.Theme.Card)
	r.Border(thumb, float64(knob)/2, 1, border)
	if focus > 0 {
		r.Border(thumb.Inset(-3), float64(knob)/2+3, 2, sliderAlpha(r.Theme.Ring, .65*focus))
	}
}

func sliderProgress(state fluidui.State, current, focused bool) float64 {
	if state.Disabled {
		return 0
	}
	if state.Progress != nil {
		amount := state.Progress.Hover
		if focused {
			amount = state.Progress.Focus
		}
		return clampSlider(amount, 0, 1)
	}
	if current {
		return 1
	}
	return 0
}

func sliderAlpha(c color.NRGBA, amount float64) color.NRGBA {
	c.A = uint8(math.Round(float64(c.A) * clampSlider(amount, 0, 1)))
	return c
}

func clampSlider(value, low, high float64) float64 {
	if !finiteNumber(value) {
		return low
	}
	return math.Max(low, math.Min(value, high))
}

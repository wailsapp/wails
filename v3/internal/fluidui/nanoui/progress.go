package nanoui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
)

const (
	// ProgressHeight is NanoUI's slim progress track height in logical pixels.
	ProgressHeight = 6
	// ProgressRadius is half the track height, giving the reference's rounded
	// capsule ends.
	ProgressRadius = ProgressHeight / 2
	// ProgressAnimationDuration approximates NanoUI's eased value transition.
	// Retargeting starts from the currently displayed fraction.
	ProgressAnimationDuration = 0.22
	// ProgressDisabledOpacity keeps a disabled bar visible and discoverable
	// while matching the subdued disabled treatment of the other NanoUI controls.
	ProgressDisabledOpacity = 0.45
)

// ProgressProps configures a determinate NanoUI progress bar. Value is a
// fraction in [0,1]; out-of-range and non-finite values are clamped for display.
// Label and Description supply accessibility semantics. Disabled dims the bar
// without changing the displayed fraction.
type ProgressProps struct {
	Value       float64
	Label       string
	Description string
	Disabled    bool
}

// NewProgress creates NanoUI's slim determinate progress bar: a rounded track
// in the theme's muted token with an accent fill, a 6 px height and an eased
// value transition. It retains FluidUI's ProgressKind accessibility snapshot, so
// the clamped fraction is exposed as a progress role with a 0–1 range.
//
// The widget is display-only, matching the reference; it does not take focus or
// keyboard input. Update the returned element's Widget.Value after layout and
// call UI.Update to animate to the new fraction.
func NewProgress(id string, props ProgressProps) fluidui.Element {
	value := clampProgress(props.Value)
	element := fluidui.NewProgress(value).ID(id)
	w := element.Widget
	w.Min, w.Max = 0, 1
	w.Flex = &fluidui.FlexStyle{
		Width:    fluidui.Percent(100),
		Height:   fluidui.Px(ProgressHeight),
		MinWidth: fluidui.Px(0),
		NoShrink: true,
	}
	if props.Label != "" || props.Description != "" {
		options := &fluidui.AccessibilityOptions{Description: props.Description}
		if props.Label != "" {
			label := props.Label
			options.Label = &label
		}
		w.Accessibility = options
	}
	motion := newProgressMotion(value)
	w.OnStep = motion.step
	w.PaintControl = motion.paint
	return element
}

// progressMotion owns the displayed fraction between completed transitions.
// Paint callbacks are outside the UI package, so the component keeps its own
// interruptible tween instead of reaching into the renderer's private effects.
type progressMotion struct {
	from, value, target, started float64
}

func newProgressMotion(value float64) *progressMotion {
	return &progressMotion{from: value, value: value, target: value}
}

func (p *progressMotion) step(app *fluidui.UI, w *fluidui.Widget) bool {
	target := clampProgress(w.Value)
	previous := p.value
	if app.ReducedMotion || ProgressAnimationDuration <= 0 {
		p.from, p.value, p.target, p.started = target, target, target, app.AnimationTime
		return previous != target
	}
	p.value = p.sample(app.AnimationTime)
	retargeted := p.target != target
	if retargeted {
		p.from, p.target, p.started = p.value, target, app.AnimationTime
	}
	return previous != p.value || retargeted
}

func (p *progressMotion) sample(now float64) float64 {
	u := clampProgress((now - p.started) / ProgressAnimationDuration)
	u = 1 - math.Pow(1-u, 3) // NanoUI's eased value response.
	return p.from + (p.target-p.from)*u
}

// paint draws the reference's track and accent fill with theme tokens. The
// value is clamped again here so a target changed outside a UI update can never
// paint past the track.
func (p *progressMotion) paint(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	if r == nil || w == nil {
		return true
	}
	b := w.Bounds
	if b.W <= 0 || b.H <= 0 {
		return true
	}
	opacity := 1.0
	if s.Disabled {
		opacity = ProgressDisabledOpacity
	}
	r.WithOpacity(opacity, func() {
		r.Fill(b, b.H/2, r.Theme.Muted)
		if width := clampProgress(p.value) * b.W; width > 0 {
			r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: width, H: b.H}, b.H/2, r.Theme.Primary)
		}
	})
	return true
}

// clampProgress keeps the public fraction finite and inside [0,1].
func clampProgress(value float64) float64 {
	if math.IsNaN(value) {
		return 0
	}
	return math.Min(1, math.Max(0, value))
}

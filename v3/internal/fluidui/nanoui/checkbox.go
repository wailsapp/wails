package nanoui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/skinkit"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	// CheckboxSize is NanoUI's compact checkbox square in logical pixels.
	CheckboxSize = 18
	// CheckboxRadius reproduces the reference's rounded 5 px control geometry.
	CheckboxRadius = 5
	// CheckboxGap separates the box from its aligned label.
	CheckboxGap = 8
	// CheckboxLabelSize and CheckboxLabelWeight keep the row label on NanoUI's
	// regular body step instead of emphasizing it like a heading.
	CheckboxLabelSize   = 13
	CheckboxLabelWeight = 400
	// CheckboxGlyphSize and CheckboxGlyphWeight match the reference checkmark,
	// which is a bold 12 px glyph centred in the box.
	CheckboxGlyphSize   = 12
	CheckboxGlyphWeight = 700
	// CheckboxAnimationDuration approximates the reference's eased 22/20 speed
	// state changes. Retargeting starts from the currently displayed value.
	CheckboxAnimationDuration = 0.22
	// CheckboxDisabledOpacity matches FluidUI's conventional disabled emphasis
	// while leaving disabled controls visible and discoverable.
	CheckboxDisabledOpacity = 0.45
	// CheckboxFocusOffset and CheckboxFocusWidth draw the shared keyboard focus
	// ring outside the control so the compact box itself stays unchanged.
	CheckboxFocusOffset = 3
	CheckboxFocusWidth  = 3
)

// CheckboxProps configures a NanoUI checkbox row. Label is both the visible
// label and the native accessible name; empty leaves the box unlabelled, so
// callers should then set Widget.Accessibility.Label explicitly. Description
// supplies optional supporting accessibility text.
//
// Checked, Disabled, Invalid and OnChange retain FluidUI's native checkbox
// behaviour, including keyboard activation and accessibility actions.
type CheckboxProps struct {
	Label       string
	Description string
	Checked     bool
	Disabled    bool
	Invalid     bool
	OnChange    func(bool)
}

// NewCheckbox creates a compact NanoUI checkbox with an aligned label. It
// reuses FluidUI's CheckboxKind, so pointer activation (including on the label),
// Space/Enter activation, focus order, disabled handling, change events and
// accessibility semantics all remain native. Only the appearance is replaced:
// the reference's calm surface, blue accent fill, hover tint and eased
// checkmark are painted from the active theme tokens.
//
// A labelled checkbox fills the available width so the whole row is a pointer
// target, matching NanoUI's pressable checkbox row. Use WithFlex to give it a
// fixed width. An unlabelled checkbox stays an 18 px square.
func NewCheckbox(id string, props CheckboxProps) fluidui.Element {
	element := fluidui.NewCheckbox(fluidui.CheckboxProps{
		Checked:  props.Checked,
		Disabled: props.Disabled,
		Invalid:  props.Invalid,
		OnChange: props.OnChange,
	}).ID(id)
	w := element.Widget
	w.Text = props.Label
	w.Size = CheckboxLabelSize
	w.Weight = CheckboxLabelWeight
	w.Transition = &fluidui.Transition{Duration: CheckboxAnimationDuration, Easing: fluidui.EaseOut}
	style := fluidui.FlexStyle{
		Height:   fluidui.Px(CheckboxSize),
		NoShrink: true,
	}
	if props.Label == "" {
		style.Width = fluidui.Px(CheckboxSize)
	} else {
		style.Width = fluidui.Percent(100)
		style.MinWidth = fluidui.Px(0)
	}
	w.Flex = &style
	w.PaintControl = paintCheckbox
	if props.Description != "" {
		w.Accessibility = &fluidui.AccessibilityOptions{Description: props.Description}
	}
	return element
}

// paintCheckbox draws the reference's box and aligned label. Hover mixes the
// card surface towards the secondary surface while unchecked; checked status
// fills the box with the system accent. The checkmark and its state changes
// follow ControlState.Progress, so hosts that advance AnimationTime get the
// reference's eased reveal without any extra timers. Focus, invalid and
// disabled treatments stay aligned with the rest of FluidUI.
func paintCheckbox(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	if r == nil || w == nil {
		return true
	}
	b := w.Bounds
	if b.W <= 0 || b.H <= 0 {
		return true
	}
	opacity := 1.0
	if s.Disabled {
		opacity = CheckboxDisabledOpacity
	}
	r.WithOpacity(opacity, func() {
		theme := r.Theme
		box := fluidui.Rect{
			X: b.X,
			Y: b.Y + (b.H-CheckboxSize)/2,
			W: CheckboxSize,
			H: CheckboxSize,
		}
		checked := checkboxAmount(s.Checked, s.Progress,
			func(p *fluidui.InteractionProgress) float64 { return p.Checked }, true)
		hovered := checkboxAmount(s.Hovered, s.Progress,
			func(p *fluidui.InteractionProgress) float64 { return p.Hover }, !s.Disabled)

		fill := skinkit.Mix(theme.Card, theme.Secondary, hovered*(1-checked))
		fill = skinkit.Mix(fill, theme.Primary, checked)
		border := skinkit.Mix(theme.Border, theme.Primary, checked)
		if s.Invalid {
			border = theme.Destructive
		}
		focus := checkboxAmount(s.Focused, s.Progress,
			func(p *fluidui.InteractionProgress) float64 { return p.Focus }, !s.Disabled)
		if focus > 0 {
			ring := theme.Ring
			if s.Invalid {
				ring = theme.Destructive
			}
			r.Border(box.Inset(-CheckboxFocusOffset), CheckboxRadius+CheckboxFocusOffset,
				CheckboxFocusWidth, skinkit.WithAlpha(ring, focus))
		}
		r.Fill(box, CheckboxRadius, fill)
		r.Border(box, CheckboxRadius, 1, border)

		if checked > 0.01 {
			// NanoUI fades in a bold check glyph and nudges it half a pixel up.
			r.Text(fluidui.Rect{X: box.X, Y: box.Y - 0.5, W: box.W, H: box.H}, "✓",
				CheckboxGlyphSize, CheckboxGlyphWeight,
				skinkit.WithAlpha(theme.PrimaryForeground, checked), true)
		}
		if w.Text != "" {
			label := fluidui.Rect{
				X: box.X + CheckboxSize + CheckboxGap,
				Y: b.Y,
				W: max(0, b.W-CheckboxSize-CheckboxGap),
				H: b.H,
			}
			if label.W > 0 {
				text := skinkit.FitText(r, w.Text, label.W, CheckboxLabelSize, CheckboxLabelWeight)
				r.Text(label, text, CheckboxLabelSize, CheckboxLabelWeight,
					textInk(theme, TextToneDefault), false)
			}
		}
	})
	return true
}

// checkboxAmount reads the retained interaction progress when available and
// falls back to the boolean state. Paint callbacks are outside the UI package,
// so this mirrors the renderer's own progress helpers.
func checkboxAmount(value bool, progress *fluidui.InteractionProgress, read func(*fluidui.InteractionProgress) float64, enabled bool) float64 {
	if !enabled {
		return 0
	}
	if progress != nil {
		return max(0, min(1, read(progress)))
	}
	if value {
		return 1
	}
	return 0
}

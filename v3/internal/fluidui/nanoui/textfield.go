package nanoui

import "github.com/wailsapp/wails/v3/pkg/fluidui"

const (
	// TextFieldHeight is NanoUI's single-line field height in logical pixels.
	// The 14 px text line sits inside the reference's seven-pixel vertical
	// padding and the result rounds to the same 34 px control height as the
	// NanoUI button.
	TextFieldHeight = 34
	// TextFieldFontSize matches the reference's 14 px field text. FluidUI owns
	// the editor's 1.5 line box and native caret geometry.
	TextFieldFontSize = 14
	// TextFieldRadius is the reference's rounded field geometry, smaller than
	// a card so the field reads as a compact control.
	TextFieldRadius = 8
	// TextFieldAnimationDuration approximates the reference's eased 20 tick
	// focus transition. Retargeting starts from the displayed value.
	TextFieldAnimationDuration = 0.2
	// TextFieldDisabledOpacity matches the surrounding NanoUI controls while
	// keeping a disabled field visible and discoverable.
	TextFieldDisabledOpacity = 0.5
	// TextFieldFocusThreshold is the smallest focus amount that paints the
	// reference's accent glow, avoiding a faint shadow at rest.
	TextFieldFocusThreshold = 0.01
)

// TextFieldProps configures a NanoUI single-line text field.
//
// Value, Placeholder, Disabled, Invalid, OnChange and OnCommit retain FluidUI's
// native input behaviour, including keyboard editing, selection, clipboard,
// undo/redo, IME composition, platform key bindings and accessibility actions.
// Password masks the presented text through the native input flag.
//
// Label and Description supply the accessible name and supporting text. The
// visible presentation stays the reference's single-line field; use a separate
// NanoUI label when the form needs a visible caption.
type TextFieldProps struct {
	Value, Placeholder string
	Password           bool
	Disabled, Invalid  bool
	Label, Description string
	OnChange, OnCommit func(string)
}

// NewTextField creates an accessible NanoUI text field. It is a native
// FluidUI InputKind, so focus traversal, editing, IME and caret behaviour are
// unchanged. Only the frame is replaced with the reference's calm surface,
// rounded geometry, blue accent focus border and eased accent glow.
//
// The returned element keeps a 34 px control height. Use WithFlex to set a form
// width, or hover/focus it to see the native I-beam and caret.
func NewTextField(id string, props TextFieldProps) fluidui.Element {
	element := fluidui.NewInput(fluidui.InputProps{
		Value:       props.Value,
		Placeholder: props.Placeholder,
		Disabled:    props.Disabled,
		Invalid:     props.Invalid,
		OnChange:    props.OnChange,
		OnCommit:    props.OnCommit,
	}).ID(id)
	w := element.Widget
	w.Size = TextFieldFontSize
	w.Password = props.Password
	w.Transition = &fluidui.Transition{Duration: TextFieldAnimationDuration, Easing: fluidui.EaseOut}
	w.Flex = &fluidui.FlexStyle{Height: fluidui.Px(TextFieldHeight), NoShrink: true}
	w.PaintFrame = paintTextFieldFrame
	if props.Label != "" || props.Description != "" {
		label := props.Label
		options := &fluidui.AccessibilityOptions{Description: props.Description}
		if props.Label != "" {
			options.Label = &label
		}
		w.Accessibility = options
	}
	return element
}

// paintTextFieldFrame draws NanoUI's field frame while leaving native text,
// selection, composition and caret paint to FluidUI. The resting surface is the
// theme's card token; focus mixes the border towards the system accent, doubles
// its width and adds the reference's restrained accent glow. Invalid fields use
// the destructive token, and disabled fields fade the frame without changing
// geometry.
func paintTextFieldFrame(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
	if r == nil || w == nil {
		return true
	}
	b := w.Bounds
	if b.W <= 0 || b.H <= 0 {
		return true
	}
	draw := func() {
		theme := r.Theme
		focus := textFieldFocusAmount(state)
		border := mixInk(theme.Border, theme.Primary, focus)
		glow := theme.Primary
		if state.Invalid {
			border = theme.Destructive
			glow = theme.Destructive
		}
		if focus > TextFieldFocusThreshold {
			r.Shadow(b, TextFieldRadius, 6, alphaColor(glow, .25*focus))
		}
		r.Fill(b, TextFieldRadius, theme.Card)
		r.Border(b, TextFieldRadius, 1+focus, border)
	}
	if state.Disabled {
		r.WithOpacity(TextFieldDisabledOpacity, draw)
	} else {
		draw()
	}
	return true
}

// textFieldFocusAmount reads the retained interaction progress when available
// and falls back to the boolean focus state, matching the other NanoUI
// painters. Disabled fields never show a focus treatment.
func textFieldFocusAmount(state fluidui.ControlState) float64 {
	if state.Disabled {
		return 0
	}
	if state.Progress != nil {
		return clampTextField(state.Progress.Focus)
	}
	if state.Focused {
		return 1
	}
	return 0
}

func clampTextField(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

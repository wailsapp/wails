package fluidui

import "fmt"

// FieldProps connects a visible label, description and validation message to
// a control. Required is displayed explicitly rather than by colour alone.
type FieldProps struct {
	Label, Description, Error string
	Required, Horizontal      bool
}

type fieldState struct {
	controlID string
	required  bool
}

// NewField labels a control and puts its description and validation message
// beneath it, connected for assistive technology. Pressing the label focuses the
// control. A non-empty Error marks the control invalid and shows the message;
// Required adds an asterisk to the label and keeps room for the message, so the
// layout does not move when one appears. Horizontal puts the label beside the
// control.
func NewField(props FieldProps, control Element) Element {
	return idNewField(placeholderID(), props, control)
}

// idNewField is NewField with the ID it is given.
func idNewField(id string, props FieldProps, control Element) Element {
	root := idFlexColumn(id).Gap(8).NoShrink()
	if control.Widget == nil {
		root.err = fmt.Errorf("field requires a control")
		return root
	}
	root.Widget.component = &componentHooks{state: &fieldState{controlID: control.Widget.ID, required: props.Required}}
	if props.Horizontal {
		root.Widget.Flex.Direction = Row
	}
	label := props.Label
	if props.Required && label != "" {
		label += " *"
	}
	if label != "" {
		caption := idNewLabel(id+"::label", label).NoShrink()
		if props.Horizontal {
			caption.Widget.Flex.Width, caption.Widget.Flex.MaxWidth = Px(140), Percent(35)
		}
		caption.Widget.component = &componentHooks{pointer: func(ui *UI, label *Widget, phase pointerPhase, x, y float64) bool {
			if !ui.worldBounds(label).Contains(x, y) || !ui.pointVisible(label, x, y) {
				return false
			}
			if phase == pointerDown {
				ui.focusFieldControl(label)
			}
			return true
		}}
		root.Children = append(root.Children, caption)
	}
	if control.Widget.Kind == CheckboxKind || control.Widget.Kind == SwitchKind || control.Widget.Kind == RadioKind {
		style := flexStyle(control.Widget)
		if style.AlignSelf == AlignAuto {
			style.AlignSelf = AlignStart
			control.Widget.Flex = &style
		}
	}
	// An error makes the control invalid; no error leaves the control's own
	// Invalid as it was given.
	if props.Error != "" {
		setFieldElementInvalid(control, true)
	}
	bodyStyle := FlexStyle{Direction: Column, Gap: 8, MinWidth: Px(0)}
	if props.Horizontal {
		bodyStyle.Grow, bodyStyle.Basis = 1, Px(0)
	}
	body := idNewFlex(id+"::body", bodyStyle, control)
	if props.Description != "" {
		body.Children = append(body.Children, idNewTypography(id+"::description", props.Description, TypographyProps{Style: MutedText}))
	}
	message := idNewFieldError(id+"::error", props.Error)
	if props.Required {
		// It will be needed, and when it is, what is below must not move: the person has
		// just pressed the button that is there.
		message = idNewFlex(id+"::error-row", FlexStyle{Direction: Column, MinHeight: Px(FieldErrorHeight), NoShrink: true}, message)
	}
	body.Children = append(body.Children, message)
	root.Children = append(root.Children, body)
	return root
}

// FieldErrorHeight is the room one line of a field's message takes.
const FieldErrorHeight = 20

// focusFieldControl does what pressing a field's label does. It starts from the
// label because a row of a List gives everything in it another ID.
func (ui *UI) focusFieldControl(label *Widget) {
	root := ui.parentOf(label)
	if root == nil || root.component == nil {
		return
	}
	state, ok := root.component.state.(*fieldState)
	if !ok {
		return
	}
	ui.chooseRowOf(label)
	for _, target := range ui.focusOrder() {
		if ui.descendant(target, root.ID) && ui.descendant(target, state.controlID) && ui.tabStop(target) {
			ui.setFocus(target, false)
			if target.Kind == CheckboxKind || target.Kind == RadioKind || target.Kind == SwitchKind {
				ui.activate(target)
			}
			return
		}
	}
}

// NewFieldError creates a validation message in the theme's destructive colour,
// hidden while it is empty.
func NewFieldError(message string) Element {
	return idNewFieldError(placeholderID(), message)
}

// idNewFieldError is NewFieldError with the ID it is given.
func idNewFieldError(id, message string) Element {
	errorText := idNewTypography(id, message, TypographyProps{Style: SmallText})
	errorText.Widget.Hidden = message == ""
	paint := errorText.Widget.component.paint
	errorText.Widget.component.paint = func(r *Renderer, w *Widget, b Rect) {
		theme := r.Theme
		r.Theme.Foreground = r.Theme.Destructive
		defer func() { r.Theme = theme }()
		paint(r, w, b)
	}
	return errorText
}

func setFieldElementInvalid(element Element, invalid bool) {
	if element.Widget != nil && !isDecoration(element.Widget.Kind) {
		element.Widget.Invalid = invalid
	}
	for _, child := range element.Children {
		setFieldElementInvalid(child, invalid)
	}
}

// NativeSelectProps exposes platform-style select semantics through the native
// GPU menu. It is not an operating-system-owned popup or an HTML select.
type NativeSelectProps struct {
	Options            []SelectOption
	Value, Placeholder string
	Disabled, Invalid  bool
	OnChange           func(string)
}

func NewNativeSelect(props NativeSelectProps) Element {
	return idNewNativeSelect(placeholderID(), props)
}

// idNewNativeSelect is NewNativeSelect with the ID it is given.
func idNewNativeSelect(id string, props NativeSelectProps) Element {
	w := &Widget{ID: id, Kind: SelectKind, Choice: props.Value, Placeholder: props.Placeholder, Options: cloneSelectOptions(props.Options), Disabled: props.Disabled, Invalid: props.Invalid, Bounds: Rect{W: 240, H: 36}}
	w.OnEvent = func(e Event) {
		if e.Type == Change && props.OnChange != nil {
			if v, ok := e.Value.(string); ok {
				props.OnChange(v)
			}
		}
	}
	return Element{Widget: w}
}

// SetFieldError updates a composed field's visible validation message and the
// invalid treatment of its controls. An empty message clears the error.
func (ui *UI) SetFieldError(id, message string) error {
	root, label := ui.byID[id], ui.byID[id+"::error"]
	if root == nil || root.component == nil || label == nil {
		return fmt.Errorf("unknown field %q", id)
	}
	state, ok := root.component.state.(*fieldState)
	if !ok || !ui.descendant(label, id) {
		return fmt.Errorf("widget %q is not a field", id)
	}
	control := ui.byID[state.controlID]
	if control == nil || !ui.descendant(control, id) {
		return fmt.Errorf("field %q control has been removed", id)
	}
	label.Text, label.Hidden = message, message == ""
	for _, child := range ui.widgets {
		if ui.descendant(child, state.controlID) && !isDecoration(child.Kind) {
			child.Invalid = message != ""
		}
	}
	return nil
}

package fluidui

import "github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

// ButtonProps configures an action. Trigger opens an overlay or toggles a
// collapsible; CloseTarget dismisses an overlay. OnClick runs after activation.
type ButtonProps struct {
	Variant  Variant
	Disabled bool
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square button. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly             bool
	Trigger, CloseTarget string
	OnClick              func()
}

// NewButton is a button labelled text that runs props.OnClick when it is
// pressed with the pointer, Enter or Space. With IconOnly, text is its tooltip
// and the name a screen reader says.
func NewButton(id, text string, props ButtonProps) Element {
	e := Element{Widget: &Widget{ID: id, Kind: ButtonKind, Text: text, Variant: props.Variant, Disabled: props.Disabled,
		Trigger: props.Trigger, CloseTarget: props.CloseTarget, Icons: props.Icons, OnEvent: elementAction(Click, props.OnClick)}}
	if props.IconOnly {
		return iconOnly(e, props.Icons, false)
	}
	return e
}

type CheckboxProps struct {
	Checked, Disabled, Invalid bool
	// Indeterminate displays a mixed selection. Activation checks the checkbox
	// and clears this state. Ignored by switches.
	Indeterminate bool
	OnChange      func(bool)
}

// SwitchProps are the props of a Switch, the on/off switch for a setting. They are
// CheckboxProps, so Checked, Disabled, Invalid and OnChange mean the same; a
// switch ignores Indeterminate.
type SwitchProps = CheckboxProps

func NewCheckbox(id string, props CheckboxProps) Element {
	return Element{Widget: &Widget{ID: id, Kind: CheckboxKind, Checked: props.Checked, Disabled: props.Disabled,
		Indeterminate: props.Indeterminate, Invalid: props.Invalid, OnEvent: elementValue(Change, props.OnChange)}}
}

func NewSwitch(id string, props SwitchProps) Element {
	e := NewCheckbox(id, props)
	e.Widget.Kind = SwitchKind
	e.Widget.Indeterminate = false
	return e
}

type ToggleProps struct {
	Pressed, Disabled bool
	Variant           Variant
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square toggle. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly bool
	OnChange func(bool)
}

func NewToggle(id, text string, props ToggleProps) Element {
	e := Element{Widget: &Widget{ID: id, Kind: ToggleKind, Text: text, Checked: props.Pressed, Disabled: props.Disabled,
		Variant: props.Variant, Icons: props.Icons, OnEvent: elementValue(Change, props.OnChange)}}
	if props.IconOnly {
		return iconOnly(e, props.Icons, true)
	}
	return e
}

type InputProps struct {
	Value, Placeholder string
	Disabled, Invalid  bool
	// Resizable adds a drag grip so users can change a Textarea's height.
	// Textareas are fixed-size by default; Inputs ignore it.
	Resizable bool
	// LineNumbers adds a gutter to a Textarea. Wrapped continuations share the
	// source line's number; Inputs ignore this option.
	LineNumbers        bool
	OnChange, OnCommit func(string)
}

type TextareaProps = InputProps

func NewInput(id string, props InputProps) Element {
	return Element{Widget: &Widget{ID: id, Kind: InputKind, Text: props.Value, Placeholder: props.Placeholder,
		Disabled: props.Disabled, Invalid: props.Invalid, OnEvent: elementEvents(elementValue(Change, props.OnChange), elementValue(Commit, props.OnCommit))}}
}

func NewTextarea(id string, props TextareaProps) Element {
	e := NewInput(id, props)
	e.Widget.Kind = TextareaKind
	e.Widget.AllowResize = props.Resizable
	e.Widget.LineNumbers = props.LineNumbers
	return e
}

// SliderProps uses a 0..100 range when both bounds are zero. Step defaults to 1.
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}

func NewSlider(id string, props SliderProps) Element {
	maximum, step := props.Max, props.Step
	if maximum == 0 && props.Min == 0 {
		maximum = 100
	}
	if step == 0 {
		step = 1
	}
	return Element{Widget: &Widget{ID: id, Kind: SliderKind, Value: props.Value, Min: props.Min, Max: maximum, Step: step,
		Disabled: props.Disabled, Invalid: props.Invalid, OnEvent: elementEvents(elementValue(Change, props.OnChange), elementValue(Commit, props.OnCommit))}}
}

type SelectProps struct {
	Value, Placeholder string
	Options            []SelectOption
	Disabled, Invalid  bool
	// PopupAnimation overrides the entrance of this select's menu.
	PopupAnimation PopupAnimation
	OnChange       func(string)
}

func NewSelect(id string, props SelectProps) Element {
	return Element{Widget: &Widget{ID: id, Kind: SelectKind, Choice: props.Value, Placeholder: props.Placeholder,
		Options: cloneSelectOptions(props.Options), Disabled: props.Disabled, Invalid: props.Invalid, PopupAnimation: props.PopupAnimation, OnEvent: elementValue(Change, props.OnChange)}}
}

type DropdownMenuProps struct {
	Options  []SelectOption
	Variant  Variant
	Disabled bool
	// PopupAnimation overrides the entrance of this menu.
	PopupAnimation PopupAnimation
	OnAction       func(string)
	OnChange       func(MenuChange)
}

type ContextMenuProps = DropdownMenuProps

func NewDropdownMenu(id, text string, props DropdownMenuProps) Element {
	return Element{Widget: &Widget{ID: id, Kind: DropdownKind, Text: text, Options: cloneSelectOptions(props.Options),
		Variant: props.Variant, Disabled: props.Disabled, PopupAnimation: props.PopupAnimation, OnEvent: elementEvents(elementValue(Click, props.OnAction), elementValue(Change, props.OnChange))}}
}

func NewContextMenu(id string, props ContextMenuProps, children ...Element) Element {
	e := NewDropdownMenu(id, "", props)
	e.Widget.Kind = ContextMenuKind
	return e.WithChildren(children...)
}

// TextProps styles a Text. A Text wraps at the width layout gives it, and its height
// is that of the lines it wraps to; text that fits is one line, as wide as itself.
type TextProps struct {
	// Size zero uses the skin's text size.
	Size   float64
	Weight int
	// Truncate keeps the text to one line, shortened with an ellipsis to fit its width.
	Truncate bool
	// Align places each line across the width: start, centre or end.
	Align TextAlign
}

func NewLabel(id, text string) Element {
	return Element{Widget: &Widget{ID: id, Kind: LabelKind, Text: text}}
}

func NewText(id, text string, props TextProps) Element {
	return Element{Widget: &Widget{ID: id, Kind: TextKind, Text: text, Size: props.Size, Weight: props.Weight, Truncate: props.Truncate, TextAlign: props.Align}}
}

func NewBadge(id, text string, variant Variant) Element {
	return Element{Widget: &Widget{ID: id, Kind: BadgeKind, Text: text, Variant: variant}}
}

func NewSeparator(id string) Element { return Element{Widget: &Widget{ID: id, Kind: SeparatorKind}} }

// NewProgress shows how far a task has got, as value from 0 (nothing) to 1
// (done). Change Widget.Value as the work advances, or bind it with BindNumber.
func NewProgress(id string, value float64) Element {
	return Element{Widget: &Widget{ID: id, Kind: ProgressKind, Value: value}}
}
func NewSkeleton(id string) Element { return Element{Widget: &Widget{ID: id, Kind: SkeletonKind}} }

type AlertProps struct {
	Description, Icon string
	Variant           Variant
}

func NewAlert(id, title string, props AlertProps) Element {
	return Element{Widget: &Widget{ID: id, Kind: AlertKind, Text: title, Content: props.Description, Icon: props.Icon, Variant: props.Variant}}
}

type AvatarProps struct {
	Fallback string
	Image    *Bitmap
	// Source names a picture to load, as Widget.ImageSource does. The fallback shows
	// until it has loaded, and if it cannot.
	Source string
	Fit    ImageFit
}

func NewAvatar(id string, props AvatarProps) Element {
	return Element{Widget: &Widget{ID: id, Kind: AvatarKind, Text: props.Fallback, Image: props.Image, ImageSource: props.Source, ImageFit: props.Fit}}
}

// ImageProps is what an image shows. An SVG (see DecodeSVG, or a Source ending in
// .svg or a data:image/svg+xml URL) draws as a vector at any size and plays its CSS
// animations once as it is first shown, or shows where they end when motion is
// reduced. currentColor in it is the theme's foreground.
type ImageProps struct {
	Image *Bitmap
	// Source names a picture to load, off the UI thread, as Widget.ImageSource does.
	// Image shows until it has loaded, and a placeholder if there is none.
	Source string
	Fit    ImageFit
	Radius float64
}

// NewImage shows a picture: a bitmap, or an SVG, which draws as a vector and plays its
// CSS animations once. Give it Image, or a Source to load in the background, and size
// it with its flex style; Fit chooses how the picture fills that box.
func NewImage(id string, props ImageProps) Element {
	return Element{Widget: &Widget{ID: id, Kind: ImageKind, Image: props.Image, ImageSource: props.Source, ImageFit: props.Fit, ImageRadius: props.Radius}}
}

func NewKbd(id, text string) Element {
	return Element{Widget: &Widget{ID: id, Kind: KbdKind, Text: text}}
}
func NewSpinner(id string) Element { return Element{Widget: &Widget{ID: id, Kind: SpinnerKind}} }

// NewIcon shows one Lucide icon on its own. Its natural size is 24×24. To put an
// icon inside a button, toggle or similar, give the component IconSlots instead.
// Element.Icon(name) takes a string name and suits names known only at run time.
func NewIcon(id string, glyph lucide.Icon, options IconOptions) Element {
	return Element{Widget: &Widget{ID: id, Kind: IconKind, Glyph: glyph, IconOptions: options}}
}

type EmptyProps struct{ Description, Icon string }

func NewEmpty(id, title string, props EmptyProps) Element {
	return Element{Widget: &Widget{ID: id, Kind: EmptyKind, Text: title, Content: props.Description, Icon: props.Icon}}
}

type ItemProps struct {
	Description, Icon string
	Variant           Variant
}

func NewItem(id, title string, props ItemProps) Element {
	return Element{Widget: &Widget{ID: id, Kind: ItemKind, Text: title, Content: props.Description, Icon: props.Icon, Variant: props.Variant}}
}

// NewCustom retains a custom paint callback within the normal layout, clipping
// and opacity system. Renderer methods use the selected rendering backend.
func NewCustom(id string, paint func(*Renderer, Rect)) Element {
	return Element{Widget: &Widget{ID: id, Kind: CustomKind, Paint: paint}}
}

func elementAction(eventType EventType, callback func()) func(Event) {
	if callback == nil {
		return nil
	}
	return func(event Event) {
		if event.Type == eventType {
			callback()
		}
	}
}

func elementValue[T any](eventType EventType, callback func(T)) func(Event) {
	if callback == nil {
		return nil
	}
	return func(event Event) {
		if event.Type == eventType {
			if value, ok := event.Value.(T); ok {
				callback(value)
			}
		}
	}
}

func elementEvents(callbacks ...func(Event)) func(Event) {
	return func(event Event) {
		for _, callback := range callbacks {
			if callback != nil {
				callback(event)
			}
		}
	}
}

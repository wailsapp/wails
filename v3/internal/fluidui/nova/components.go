package nova

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	ControlHeight = 32
	ButtonHeight  = 36
	Gap           = 8
)

// metrics is the single source of Nova's standard-control sizes (extra widgets such as the pill button and ring keep their own): constructors apply them as
// explicit styles and Skin reports them so plain ui.* widgets size the same way.
var metrics = fluidui.Metrics{
	ControlHeight: ControlHeight, ButtonHeight: ButtonHeight, ToggleHeight: ButtonHeight, TabHeight: 34,
	BadgeHeight: 30, TextareaHeight: 88, SliderHeight: 22, ProgressHeight: 8,
	CheckboxSize: 18, RadioSize: 19, SwitchWidth: 48, SwitchHeight: 22, MenuFontSize: 12, EditorFontSize: 13, ControlRadius: 7, Gap: Gap,
}

func NewButton(id, text string, props fluidui.ButtonProps) fluidui.Element {
	return control(fluidui.NewButton(text, props).ID(id), ButtonHeight)
}

func NewPillButton(id, text string, props fluidui.ButtonProps) fluidui.Element {
	e := NewButton(id, text, props)
	e.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		a := 1.
		if s.Disabled {
			a = .45
		}
		r.WithOpacity(a, func() { paintAction(r, w, s, w.Bounds.H/2) })
		return true
	}
	return e.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(40), NoShrink: true})
}

func NewIconButton(id, label string, glyph lucide.Icon, props fluidui.ButtonProps) fluidui.Element {
	e := NewButton(id, "", props).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(40), Height: fluidui.Px(36), NoShrink: true}).WithTooltip(label)
	e.Widget.Icons.Leading = glyph
	e.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
	return e
}

func NewIcon(id string, glyph lucide.Icon) fluidui.Element {
	return fluidui.Element{Widget: &fluidui.Widget{ID: id, Kind: fluidui.IconKind, Glyph: glyph, IconOptions: fluidui.IconOptions{StrokeWidth: 1.5, AbsoluteStrokeWidth: true}}}.WithFlex(fluidui.FlexStyle{Width: fluidui.Px(16), Height: fluidui.Px(16), NoShrink: true})
}

func NewToggle(id, text string, props fluidui.ToggleProps) fluidui.Element {
	return control(fluidui.NewToggle(text, props).ID(id), ButtonHeight)
}

func NewInput(id string, props fluidui.InputProps) fluidui.Element {
	e := fluidui.NewInput(props).ID(id).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(ControlHeight), NoShrink: true})
	e.Widget.PaintFrame = paintFrame
	e.Widget.Size = 13
	return e
}

func NewTextarea(id string, props fluidui.TextareaProps) fluidui.Element {
	e := fluidui.NewTextarea(props).ID(id).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(metrics.TextareaHeight), NoShrink: true})
	e.Widget.PaintFrame = paintFrame
	e.Widget.Size = 13
	return e
}

func NewSelect(id string, props fluidui.SelectProps) fluidui.Element {
	e := control(fluidui.NewSelect(props).ID(id), ControlHeight)
	e.Widget.Size = 12
	return e
}

func NewDropdownMenu(id, text string, props fluidui.DropdownMenuProps) fluidui.Element {
	e := control(fluidui.NewDropdownMenu(text, props).ID(id), ButtonHeight)
	e.Widget.Size = 12
	return e
}

func NewCheckbox(id string, props fluidui.CheckboxProps) fluidui.Element {
	e := control(fluidui.NewCheckbox(props).ID(id), metrics.CheckboxSize)
	return e.WithFlex(fluidui.FlexStyle{Width: fluidui.Px(metrics.CheckboxSize), Height: fluidui.Px(metrics.CheckboxSize), NoShrink: true})
}

func NewSwitch(id string, props fluidui.SwitchProps) fluidui.Element {
	e := control(fluidui.NewSwitch(props).ID(id), metrics.SwitchHeight)
	return e.WithFlex(fluidui.FlexStyle{Width: fluidui.Px(metrics.SwitchWidth), Height: fluidui.Px(metrics.SwitchHeight), NoShrink: true})
}

func NewRadioGroup(id string, props fluidui.RadioGroupProps) fluidui.Element {
	e := fluidui.NewRadioGroup(props).ID(id)
	e.Widget.Flex.Gap = 9
	for _, row := range e.Children {
		radio := row.Children[0].Widget
		radio.PaintControl = paintControl
		radio.Bounds.W, radio.Bounds.H = metrics.RadioSize, metrics.RadioSize
		row.Children[1].Widget.Size = 12
		row.Children[1].Widget.PaintControl = paintText
	}
	return e
}

func NewSlider(id string, props fluidui.SliderProps) fluidui.Element {
	return control(fluidui.NewSlider(props).ID(id), metrics.SliderHeight)
}

func NewProgress(id string, value float64) fluidui.Element {
	return control(fluidui.NewProgress(value).ID(id), metrics.ProgressHeight)
}

func NewProgressRing(id string, value float64) fluidui.Element {
	e := fluidui.NewProgress(value).ID(id).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(66), Height: fluidui.Px(66), NoShrink: true})
	e.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, _ fluidui.ControlState) bool {
		w.Text = fmt.Sprintf("%.0f%%", max(0, min(1, w.Value))*100)
		paintRing(r, w)
		return true
	}
	return e
}

func NewBadge(id, text string, variant fluidui.Variant) fluidui.Element {
	return control(fluidui.NewBadge(text, variant).ID(id), metrics.BadgeHeight)
}

func NewAvatar(id string, props fluidui.AvatarProps) fluidui.Element {
	return fluidui.NewAvatar(props).ID(id)
}

func NewTabs(id string, props fluidui.TabsProps) fluidui.Element {
	props.Variant = fluidui.Default
	return skinTabs(fluidui.NewTabs(props).ID(id), props.Orientation)
}
func skinTabs(e fluidui.Element, orientation fluidui.TabsOrientation) fluidui.Element {
	list := &e.Children[0]
	list.Widget.Paint = paintTabList
	list.Widget.Flex.Padding = fluidui.AllEdges(1)
	if orientation != fluidui.TabsVertical {
		list.Widget.Flex.Height = fluidui.Px(36)
	}
	for _, tab := range list.Children {
		tab.Widget.PaintControl = paintControl
		tab.Widget.Flex.Height = fluidui.Px(metrics.TabHeight)
	}
	return e
}

func NewScrollArea(id string, children ...fluidui.Element) fluidui.Element {
	return fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, children...).ID(id)
}

func NewText(id, text string) fluidui.Element { return textAt(id, text, 13, 400, false) }

func NewHeading(id, text string) fluidui.Element { return textAt(id, text, 13, 500, false) }

func NewCaption(id, text string) fluidui.Element { return textAt(id, text, 12, 400, true) }

func textAt(id, text string, size float64, weight int, muted bool) fluidui.Element {
	e := fluidui.NewText(text, fluidui.TextProps{Size: size, Weight: weight}).ID(id)
	if muted {
		e.Widget.Variant = fluidui.Secondary
	}
	e.Widget.PaintControl = paintText
	return e
}

func paintText(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	ink := r.Theme.Foreground
	if w.Variant == fluidui.Secondary {
		ink = r.Theme.MutedForeground
	}
	if s.Disabled {
		ink = fluidui.RGB(0x8793aa)
	}
	size, weight := w.Size, w.Weight
	if size == 0 {
		size = 13
	}
	if weight == 0 {
		weight = 400
	}
	r.Text(w.Bounds, fitText(r, w.Text, w.Bounds.W, size, weight), size, weight, ink, false)
	return true
}

func NewCard(id string, layout *fluidui.FlexStyle, children ...fluidui.Element) fluidui.Element {
	style := fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10, Padding: fluidui.AllEdges(14), MinWidth: fluidui.Px(0)}
	if layout != nil {
		style = *layout
	}
	e := fluidui.NewFlex(style, children...).ID(id)
	e.Widget.Paint = paintPanel
	return e
}

func NewPanel(id, title string, children ...fluidui.Element) fluidui.Element {
	nodes := append([]fluidui.Element{NewHeading(id+"::title", title).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(20), NoShrink: true})}, children...)
	return NewCard(id, &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(16)}, nodes...)
}

func NewSearchBar(id string, props fluidui.InputProps) fluidui.Element {
	field := NewInput(id+"::input", props)
	field.Widget.Size = 12
	icon := NewIcon(id+"::icon", lucide.Search)
	icon.Widget.IconOptions.Color = Dark().MutedForeground
	group := fluidui.NewInputGroup(field, fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{}, icon).ID(id+"::leading")).ID(id)
	group.Widget.Disabled = props.Disabled
	group.Widget.PaintFrame = paintFrame
	return group.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(34), MinWidth: fluidui.Px(0), NoShrink: true})
}

func NewClearableInput(id string, props fluidui.InputProps) fluidui.Element {
	field := NewInput(id+"::input", props)
	clear := NewIconButton(id+"::clear", "Clear text", lucide.X, fluidui.ButtonProps{Variant: fluidui.Ghost, Disabled: props.Disabled, OnClick: func() {
		if field.Widget.Text == "" {
			return
		}
		field.Widget.Text = ""
		if props.OnChange != nil {
			props.OnChange("")
		}
	}}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(24), Height: fluidui.Px(24), NoShrink: true})
	// Input group children keep the editor's selection and IME path borderless.
	group := fluidui.NewInputGroup(field, fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{Align: fluidui.InputGroupInlineEnd}, clear).ID(id+"::trailing")).ID(id)
	group.Widget.Disabled = props.Disabled
	group.Widget.PaintFrame = paintFrame
	return group.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(36), NoShrink: true})
}

func NewNavItem(id, label string, active bool, action func()) fluidui.Element {
	e := Button(id, label).Variant(fluidui.Ghost).OnClick(action).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true})
	e.Widget.Checked = active
	e.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		b, ink := w.Bounds, r.Theme.Foreground
		if s.Checked {
			r.FillVerticalGradient(b, 6, fluidui.RGB(0x183260), fluidui.RGB(0x13284a))
			r.Border(b, 6, 1, fluidui.RGB(0x203e6e))
			ink = r.Theme.AccentForeground
		} else if s.Hovered {
			r.Fill(b, 6, r.Theme.Muted)
		}
		if s.Focused {
			r.Border(b.Inset(-2), 8, 1, r.Theme.Ring)
		}
		size := 12.
		if w.Size > 0 {
			size = w.Size
		}
		paintLabel(r, fluidui.Rect{X: b.X + 10, Y: b.Y, W: max(0, b.W-20), H: b.H}, w.Text, w.Icons, size, ink, false)
		return true
	}
	return e
}

func control(e fluidui.Element, height float64) fluidui.Element {
	e.Widget.PaintControl = paintControl
	return e.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(height), NoShrink: true})
}

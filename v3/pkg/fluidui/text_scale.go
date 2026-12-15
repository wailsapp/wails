package fluidui

import "fmt"

func validTextScale(scale float64) bool { return finite(scale) && scale >= .5 && scale <= 4 }

// TextScale is the accessibility font multiplier, independent of pixel density.
// Font sizes passed to Text, TextSpans and Measure remain nominal.
func (r *Renderer) TextScale() float64 {
	if r.textScale == 0 {
		return 1
	}
	return r.textScale
}
func (r *Renderer) SetTextScale(scale float64) error {
	if !validTextScale(scale) {
		return fmt.Errorf("text scale must be finite and between 0.5 and 4")
	}
	r.textScale = scale
	for _, layer := range r.layers {
		_ = layer.SetTextScale(scale)
	}
	return nil
}

func (ui *UI) TextScale() float64 {
	if ui.textScale == 0 {
		return 1
	}
	return ui.textScale
}

// SetTextScale changes natural control and line metrics. Explicit application
// width/height constraints still win. Set the renderer to the same scale before
// layout; Game.ApplySystemPreferences handles both and invalidates its frame.
func (ui *UI) SetTextScale(scale float64) error {
	if !validTextScale(scale) {
		return fmt.Errorf("text scale must be finite and between 0.5 and 4")
	}
	if scale == ui.TextScale() {
		return nil
	}
	previous := ui.TextScale()
	ui.textScale = scale
	for _, w := range ui.widgets {
		w.textScale = scale
		if p := w.textPresentation; p != nil {
			p.font, p.width, p.measured = "", -1, false
			p.glyphWidths = nil
			p.textScale = scale
			ratio := scale / previous
			p.lineHeight *= ratio
			p.scrollX *= ratio
			p.scrollY *= ratio
			p.reveal = p.reveal || ui.focused == w.ID
		}
		if w.Calendar != nil {
			w.Calendar.textScale = scale
		}
		if w.DatePicker != nil {
			w.DatePicker.Calendar.textScale = scale
		}
	}
	return nil
}

func textSizedControl(w *Widget) bool {
	switch w.Kind {
	case ButtonKind, DropdownKind, PaginationKind, TabKind, ToggleKind, ToggleGroupKind,
		BadgeKind, LabelKind, TextKind, KbdKind, BreadcrumbKind, InputKind, TextareaKind,
		SelectKind, ComboboxKind, TimePickerKind, DatePickerKind, InputGroupTextKind, InputGroupButtonKind:
		return true
	}
	return false
}

func (ui *UI) menuOptionRow(b Rect, options []SelectOption, index int, scroll float64) Rect {
	return scaledMenuOptionRow(b, options, index, scroll, ui.TextScale())
}
func scaledMenuOptionRow(b Rect, options []SelectOption, index int, scroll, scale float64) Rect {
	row := Rect{b.X + 5, b.Y + 5 - scroll, max(0, b.W-10), 0}
	if index < 0 || index >= len(options) {
		return row
	}
	for _, option := range options[:index] {
		row.Y += scaledOptionHeight(option, scale)
	}
	row.H = scaledOptionHeight(options[index], scale)
	return row
}
func (ui *UI) optionHeight(option SelectOption) float64 {
	return scaledOptionHeight(option, ui.TextScale())
}
func scaledOptionHeight(option SelectOption, scale float64) float64 {
	height := optionHeight(option)
	if option.Kind != MenuSeparator {
		height *= scale
	}
	return height
}
func (ui *UI) menuOptionsHeight(options []SelectOption) float64 {
	height := 10.
	for _, option := range options {
		height += ui.optionHeight(option)
	}
	return height
}

func scaleFlexTextLengths(w *Widget, style *FlexStyle) {
	scale := w.textScale
	if scale == 0 {
		scale = 1
	}
	for _, length := range []*Length{&style.Width, &style.Height, &style.MinWidth, &style.MaxWidth, &style.MinHeight, &style.MaxHeight, &style.Basis, &style.Left, &style.Right, &style.Top, &style.Bottom} {
		if length.Unit == TextPixelLength {
			*length = Px(length.Value * scale)
		}
	}
}

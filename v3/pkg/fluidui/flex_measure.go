package fluidui

import "math"

// MeasureWidget supplies natural dimensions for leaves without explicit Bounds.
// FlexStyle dimensions override this measurement. Applications can replace
// UI.MeasureWidget for custom controls or content whose size depends on state.
func (r *Renderer) measureWidget(w *Widget) (float64, float64) {
	if x, y, ok := r.measureGroupedButton(w); ok {
		return x, y
	}
	switch w.Kind {
	case ChartKind:
		return 480, 300
	case honeycombKind:
		return 480, 300
	case InputOTPKind:
		return inputOTPSize(w)
	case InputGroupTextKind, InputGroupButtonKind:
		return r.inputGroupPartSize(w)
	case ButtonGroupTextKind, ButtonGroupSeparatorKind:
		return r.measureButtonGroupPart(w)
	case CommandKind:
		return 320, 336
	case ResizableKind:
		return 320, 200
	case DatePickerKind:
		width, _ := r.Measure(datePickerLabel(w), 14, 400)
		return max(172, width+50), 36
	case CalendarKind:
		return calendarSize(w)
	case ButtonKind, DropdownKind, PaginationKind:
		width, height := r.buttonContentSize(w.Text, w.componentIcons())
		if w.Variant == Link && !w.componentIcons().any() {
			width -= 32 // A link hugs its text, so it lines up with the text around it.
		}
		return width, height
	case IconKind:
		return 24, 24
	case ImageKind:
		width, height := w.Image.Size()
		return float64(width), float64(height)
	case CarouselKind:
		return 320, 200
	case CheckboxKind, RadioKind:
		return 16, 16
	case SwitchKind:
		return 32, 18.390625
	case InputKind, SelectKind, ComboboxKind:
		return 240, 36
	case TimePickerKind:
		return 176, 36
	case TextareaKind:
		return 240, 64
	case SliderKind:
		return 160, 20
	case ProgressKind:
		return 160, 8
	case SeparatorKind:
		return 1, 1
	case AvatarKind:
		return 32, 32
	case AlertKind:
		return 320, 80
	case KbdKind:
		width, _ := r.Measure(w.Text, 12, 500)
		return max(20, width+8), 20
	case SpinnerKind:
		return 16, 16
	case EmptyKind:
		return 320, 220
	case ItemKind:
		return 320, 80
	}
	return r.measureLabelWidget(w)
}

func (r *Renderer) measureLabelWidget(w *Widget) (float64, float64) {
	size, weight, height, padding := 14., 400, 20., 0.
	switch w.Kind {
	case TabKind:
		size, weight, height, padding = 14, 500, 30, 18
	case ToggleKind, ToggleGroupKind:
		size, weight, height, padding = 14, 500, 36, 32
	case BadgeKind:
		size, weight, height, padding = 12, 500, 22, 18
	case LabelKind:
		weight = 500
		height = 22
	case TextKind:
		return r.measureTextWidget(w.Text, w.textSize(), w.Weight)
	case CustomKind:
		// Painted text measures as itself, or a heavier weight would wrap.
		if w.Text != "" {
			return r.measureTextWidget(w.Text, w.textSize(), w.Weight)
		}
	}
	width, _ := r.Measure(w.Text, size, weight)
	style := menuLabelStyle
	switch w.Kind {
	case BadgeKind:
		style = badgeLabelStyle
	case TabKind:
		style = tabLabelStyle
	case ToggleKind, ToggleGroupKind:
		style = buttonLabelStyle
		if w.Text == "" && w.componentIcons().any() {
			return max(36, w.componentIcons().extraWidth("", 16, 8)+16), height
		}
	case BreadcrumbKind:
	default:
		return width + padding, height
	}
	if pill, ok := badgeOwnPill(w); ok {
		return pill + r.badgeAsideRoom(w), height
	}
	return width + padding + w.componentIcons().extraWidth(w.Text, style.iconSize, style.gap) + r.badgeAsideRoom(w), height
}

// TextLineHeight is the height of one line of text of the given size, in whole
// pixels: 20 for the 14 a Text has when it sets no size. A Text measures and wraps
// with it, and so does a view's text, so the same words take the same room in both.
func TextLineHeight(size float64) float64 {
	if !(size > 0) {
		size = 14
	}
	return math.Round(size * 1.4)
}

func (r *Renderer) measureTextWidget(text string, size float64, weight int) (float64, float64) {
	fontSize, fontWeight, height := 14., 400, TextLineHeight(size)
	if size > 0 {
		fontSize = size
	}
	if weight > 0 {
		fontWeight = weight
	}
	width, _ := r.Measure(text, fontSize, fontWeight)
	return width, height
}

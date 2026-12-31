package fluidui

import "math"

// TextBaseline locates the first line painted by a custom component. Zero
// LineHeight uses the allocated height; standard text defaults to 14px/400.
type TextBaseline struct {
	Size, LineHeight, Top float64
	Weight                int
}

func validItemAlign(a FlexAlign) bool { return a <= AlignCenter || a == AlignBaseline }

// gpuTextBaseline is optional for custom drawing backends. The GPU renderer's
// implementation uses the same font metrics and rounding as glyph placement.
type gpuTextBaseline interface {
	TextBaseline(size float64, weight int, lineHeight float64) float64
}

func (r *Renderer) MeasureTextBaseline(family FontFamily, size float64, weight int, lineHeight float64) float64 {
	size *= r.TextScale()
	value := fallbackBaseline(size, lineHeight)
	r.WithFontFamily(family, func() {
		if backend, ok := r.gpu.(gpuTextBaseline); ok {
			value = backend.TextBaseline(size, weight, lineHeight)
		}
	})
	return value
}

// Headless model hosts may provide their own font metrics. Without one, a
// deterministic em-box approximation is used; pixel acceptance uses the GPU.
func fallbackBaseline(size, lineHeight float64) float64 {
	return math.Round(size*.8 + math.Floor((lineHeight-size)/2))
}

func (ui *UI) widgetBaseline(w *Widget, width, height float64) float64 {
	metrics, ok := ui.widgetBaselineMetrics(w)
	if wrapped, many := ui.textBaseline(w, width, height); many {
		metrics = wrapped
	}
	if ok {
		if metrics.Size == 0 {
			metrics.Size = 14
		}
		if metrics.Weight == 0 {
			metrics.Weight = 400
		}
		if metrics.LineHeight == 0 {
			metrics.LineHeight = height
		} else {
			metrics.LineHeight *= ui.TextScale()
		}
		value := fallbackBaseline(metrics.Size*ui.TextScale(), metrics.LineHeight)
		if ui.MeasureTextBaseline != nil {
			value = ui.MeasureTextBaseline(widgetFontFamily(w), metrics.Size, metrics.Weight, metrics.LineHeight)
		}
		if finite(value) {
			return metrics.Top + value
		}
	}
	if isFlexContainer(w) {
		before := w.Bounds
		w.Bounds = Rect{W: width, H: height}
		ui.layoutFlex(w)
		w.Bounds = before
		var first *Widget
		for _, child := range ui.paintChildren(w.ID) {
			if ui.skipLayout(child) || absolutelyPositioned(child) || isOverlay(child) {
				continue
			}
			if first == nil {
				first = child
			}
			childStyle, style := flexStyle(child), flexStyle(w)
			if horizontal(style.Direction) && alignment(&childStyle, &style) == AlignBaseline {
				first = child
				break
			}
		}
		if first != nil {
			return first.Bounds.Y + ui.widgetBaseline(first, first.Bounds.W, first.Bounds.H)
		}
	}
	return height
}

func (ui *UI) widgetBaselineMetrics(w *Widget) (TextBaseline, bool) {
	if w.Baseline != nil {
		return *w.Baseline, true
	}
	m := TextBaseline{Size: w.Size, Weight: w.Weight}
	switch w.Kind {
	case TextKind:
		m.Size = w.textSize()
		return m, true
	case LabelKind, ButtonKind, DropdownKind, TabKind, ToggleKind, ToggleGroupKind, BreadcrumbKind:
		if m.Weight == 0 {
			m.Weight = 500
		}
		return m, true
	case BadgeKind, KbdKind:
		if m.Size == 0 {
			m.Size = 12
		}
		if m.Weight == 0 {
			m.Weight = 500
		}
		return m, true
	case InputKind, SelectKind, ComboboxKind, TimePickerKind, DatePickerKind:
		if m.Size == 0 && ui.skin != nil {
			m.Size = ui.skin.Metrics().EditorFontSize
		}
		return m, true
	}
	return m, false
}

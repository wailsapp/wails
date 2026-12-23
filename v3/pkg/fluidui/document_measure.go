package fluidui

import (
	"reflect"
	"unicode/utf8"
)

type documentMeasureKey struct {
	text   string
	size   float64
	weight int
	family FontFamily
}

// Document layout repeatedly measures the same words and prefixes. Like flex
// measurement, widths are stable within one layout pass. Keep this cache local
// to that pass so later font, scale or application measurer changes take effect.
func documentMeasurement(ui *UI, fallbackScale float64) func(string, float64, int, FontFamily) float64 {
	var widths map[documentMeasureKey]float64
	return func(text string, size float64, weight int, family FontFamily) float64 {
		if ui.MeasureWidget == nil {
			factor := .52
			if family == MonospaceFont {
				factor = .6
			}
			return float64(utf8.RuneCountInString(text)) * size * factor * fallbackScale
		}
		key := documentMeasureKey{text, size, weight, family}
		if width, ok := widths[key]; ok {
			return width
		}
		// Recognize the private binding's published value, never a shared code PC.
		var width float64
		if binding := ui.rendererMeasurer.Value(); binding != nil && reflect.ValueOf(ui.MeasureWidget) == binding.callback {
			width, _ = binding.renderer.measureDocumentText(text, size, weight, family)
		} else {
			// A custom measurer may retain its argument. Never reuse a scratch Widget.
			width, _ = ui.MeasureWidget(&Widget{Kind: TextKind, Text: text, Size: size, Weight: weight, FontFamily: family})
		}
		if widths == nil {
			widths = make(map[documentMeasureKey]float64)
		}
		// Large or highly varied documents must not grow a second unbounded cache.
		if len(widths) < 512 {
			widths[key] = width
		}
		return width
	}
}

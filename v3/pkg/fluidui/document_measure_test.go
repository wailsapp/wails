package fluidui

import (
	"math"
	"testing"
	"unicode/utf8"
)

func TestDocumentMeasurementRetainsIndependentCallbackArguments(t *testing.T) {
	app := NewUI()
	var retained []*Widget
	app.MeasureWidget = func(w *Widget) (float64, float64) { retained = append(retained, w); return float64(len(retained)), 1 }
	measure := documentMeasurement(app, 1)
	inputs := []documentMeasureKey{{"word", 14, 400, SansFont}, {"word", 16, 400, SansFont}, {"word", 14, 700, SansFont}, {"word", 14, 400, MonospaceFont}, {"other", 14, 400, SansFont}}
	for i, k := range inputs {
		if got := measure(k.text, k.size, k.weight, k.family); got != float64(i+1) {
			t.Fatalf("query %d width=%g", i, got)
		}
	}
	for i, k := range inputs {
		w := retained[i]
		if w.Text != k.text || w.Size != k.size || w.Weight != k.weight || w.FontFamily != k.family {
			t.Fatal("measurement reused or changed a retained callback argument")
		}
		if got := measure(k.text, k.size, k.weight, k.family); got != float64(i+1) {
			t.Fatal("font/text keys collided")
		}
	}
	if len(retained) != len(inputs) {
		t.Fatal("identical queries were remeasured within the layout")
	}
	app.MeasureWidget = func(*Widget) (float64, float64) { return 99, 1 }
	if documentMeasurement(app, 1)("word", 14, 400, SansFont) != 99 {
		t.Fatal("width cache outlived its layout")
	}
}

func TestDocumentMeasurementFallbacksPreserveScaling(t *testing.T) {
	app := NewUI()
	const text = "café 👩‍💻"
	for _, family := range []FontFamily{SansFont, MonospaceFont} {
		factor := .52
		if family == MonospaceFont {
			factor = .6
		}
		for _, scale := range []float64{1, 1.5, 2} {
			want := float64(utf8.RuneCountInString(text)) * 14 * factor * scale
			if got := documentMeasurement(app, scale)(text, 14, 400, family); math.Abs(got-want) > 1e-8 {
				t.Fatalf("fallback=%g want=%g", got, want)
			}
		}
	}
}

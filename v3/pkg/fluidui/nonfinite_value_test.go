package fluidui

import (
	"math"
	"testing"
)

// A value worked out as done/total is NaN while total is 0.
func TestAddingNaNSliderOrProgressStartsItAtTheBottom(t *testing.T) {
	app := NewUI()
	slider := &Widget{ID: "slider", Kind: SliderKind, Min: 2, Max: 10, Step: 1, Value: math.NaN()}
	progress := &Widget{ID: "progress", Kind: ProgressKind, Value: math.NaN()}
	addWidget(t, app, slider)
	addWidget(t, app, progress)
	if slider.Value != 2 || progress.Value != 0 {
		t.Fatalf("slider %v, progress %v; want 2 and 0", slider.Value, progress.Value)
	}
	if node := accessibleNode(t, app, slider.ID); node.Range == nil || node.Actions&AccessibilityIncrement == 0 {
		t.Fatalf("a screen reader cannot use the slider: %+v", node)
	}
}

func TestArrowKeysRecoverASliderFromNaN(t *testing.T) {
	for _, key := range []Key{KeyLeft, KeyRight, KeyUp, KeyDown, KeyHome, KeyEnd} {
		app := NewUI()
		w := &Widget{ID: "slider", Kind: SliderKind, Min: 2, Max: 10, Step: 1, Value: 5}
		addWidget(t, app, w)
		var sent []float64
		w.OnEvent = func(e Event) {
			if value, ok := e.Value.(float64); ok {
				sent = append(sent, value)
			}
		}
		w.Value = math.NaN()
		app.sliderKey(w, key)
		if !(w.Value >= w.Min && w.Value <= w.Max) {
			t.Fatalf("key %v left the value %v", key, w.Value)
		}
		for _, value := range sent {
			if math.IsNaN(value) {
				t.Fatalf("key %v sent the app NaN", key)
			}
		}
	}
}

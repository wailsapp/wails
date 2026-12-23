package fluidui

import (
	"fmt"
	"math"
	"testing"
)

func TestAccessibilityFormattedSliderValue(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "volume", Kind: SliderKind, Max: 100, Step: 5, Value: 50,
		Accessibility: &AccessibilityOptions{FormatValue: func(v float64) string { return fmt.Sprintf("%g percent", v) }}}
	addWidget(t, app, w)
	before := accessibleNode(t, app, w.ID)
	if before.ValueText != "50 percent" || before.Range.Value != 50 {
		t.Fatalf("initial value: %+v", before)
	}
	if !app.PerformAccessibilityAction(before.ID, AccessibilityIncrement) {
		t.Fatal("increment refused")
	}
	after := accessibleNode(t, app, w.ID)
	if after.ValueText != "55 percent" || after.Range.Value != 55 || before.ValueText != "50 percent" {
		t.Fatalf("updated/detached value: %+v / %+v", before, after)
	}
	w.Accessibility.FormatValue = nil
	if accessibleNode(t, app, w.ID).ValueText != "" {
		t.Fatal("removed formatter left value text")
	}
}

func TestAccessibilityFormatterAvailability(t *testing.T) {
	for _, tc := range []struct {
		name            string
		kind            Kind
		invalid, hidden bool
	}{
		{name: "valid", kind: SliderKind}, {name: "invalid", kind: SliderKind, invalid: true},
		{name: "hidden", kind: SliderKind, hidden: true}, {name: "role override", kind: ButtonKind},
		{name: "editable", kind: InputKind},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := NewUI()
			calls := 0
			w := &Widget{ID: "control", Kind: tc.kind, Max: 100, Step: 5, Value: 50,
				Accessibility: &AccessibilityOptions{Role: AccessibilitySlider, Hidden: tc.hidden,
					FormatValue: func(float64) string { calls++; return "" }}}
			addWidget(t, app, w)
			if tc.invalid {
				w.Value = math.NaN()
			}
			nodes := app.AccessibilityTree()
			want := 0
			if tc.name == "valid" {
				want = 1
			}
			if calls != want {
				t.Fatalf("formatter calls %d, want %d", calls, want)
			}
			for _, n := range nodes {
				if n.ValueText != "" {
					t.Fatal("empty formatter did not preserve numeric fallback")
				}
			}
		})
	}
}

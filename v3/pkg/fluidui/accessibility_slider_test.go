package fluidui

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

func TestAccessibilitySliderMatchesKeyboard(t *testing.T) {
	for _, action := range []AccessibilityAction{AccessibilityIncrement, AccessibilityDecrement} {
		for _, value := range []float64{-1, -.25, 0, .75, 1} {
			t.Run(fmt.Sprintf("action-%d/value-%g", action, value), func(t *testing.T) {
				checkAccessibilitySliderKeyboard(t, action, value)
			})
		}
	}
}

func checkAccessibilitySliderKeyboard(t *testing.T, action AccessibilityAction, value float64) {
	t.Helper()
	app := NewUI()
	a := &Widget{ID: "semantic", Kind: SliderKind, Text: "Volume", Min: -1, Max: 1, Step: .25, Value: value}
	b := &Widget{ID: "keyboard", Kind: SliderKind, Min: -1, Max: 1, Step: .25, Value: value}
	addWidget(t, app, a)
	addWidget(t, app, b)
	var got, want []Event
	a.OnEvent = func(e Event) { e.ID = ""; got = append(got, e) }
	b.OnEvent = func(e Event) { e.ID = ""; want = append(want, e) }
	node := accessibleNode(t, app, a.ID)
	if node.Role != AccessibilitySlider || node.Name != "Volume" || node.Range == nil || *node.Range != (AccessibilityRange{-1, 1, value}) {
		t.Fatalf("bad slider semantics: %+v", node)
	}
	if !app.PerformAccessibilityAction(node.ID, action) {
		t.Fatal("slider action rejected")
	}
	key := KeyUp
	if action == AccessibilityDecrement {
		key = KeyDown
	}
	app.sliderKey(b, key)
	if a.Value != b.Value || !reflect.DeepEqual(got, want) {
		t.Fatalf("semantic value/events %v/%+v differ from keyboard %v/%+v", a.Value, got, b.Value, want)
	}
	if app.focused != "" {
		t.Fatal("adjusting slider stole keyboard focus")
	}
	node.Range.Value = 999
	if accessibleNode(t, app, a.ID).Range.Value != a.Value {
		t.Fatal("range aliases snapshot")
	}
}

func TestAccessibilitySliderRejectsUnavailableAndInvalid(t *testing.T) {
	cases := map[string]func(*Widget){
		"disabled":         func(w *Widget) { w.Disabled = true },
		"hidden":           func(w *Widget) { w.Hidden = true },
		"inert":            func(w *Widget) { w.Inert = true },
		"zero step":        func(w *Widget) { w.Step = 0 },
		"infinite step":    func(w *Widget) { w.Step = math.Inf(1) },
		"nan value":        func(w *Widget) { w.Value = math.NaN() },
		"infinite minimum": func(w *Widget) { w.Min = math.Inf(-1) },
		"nan maximum":      func(w *Widget) { w.Max = math.NaN() },
		"reversed range":   func(w *Widget) { w.Min = 2 },
		"out of bounds":    func(w *Widget) { w.Value = 2 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			app := NewUI()
			w := &Widget{ID: "slider", Kind: SliderKind, Max: 1, Step: .1, Value: .5}
			addWidget(t, app, w)
			id := accessibleNode(t, app, w.ID).ID
			calls := 0
			w.OnEvent = func(Event) { calls++ }
			mutate(w)
			for _, action := range []AccessibilityAction{AccessibilityIncrement, AccessibilityDecrement, AccessibilityActivate, AccessibilityIncrement | AccessibilityDecrement, 128} {
				if app.PerformAccessibilityAction(id, action) {
					t.Fatalf("accepted unavailable action %v", action)
				}
			}
			if calls != 0 {
				t.Fatal("rejected action emitted events")
			}
		})
	}
}

func TestAccessibilitySliderRevalidatesIncarnationAndModal(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "slider", Kind: SliderKind, Max: 10, Step: 1, Value: 5}
	addWidget(t, app, w)
	id := accessibleNode(t, app, w.ID).ID
	addWidget(t, app, &Widget{ID: "dialog", Kind: DialogKind, Bounds: Rect{W: 200, H: 100}})
	if err := app.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if app.PerformAccessibilityAction(id, AccessibilityIncrement) {
		t.Fatal("background slider changed behind modal")
	}
	if err := app.CloseOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if err := app.Replace(w.ID, &Widget{Kind: SliderKind, Max: 10, Step: 1, Value: 5}); err != nil {
		t.Fatal(err)
	}
	if app.PerformAccessibilityAction(id, AccessibilityIncrement) {
		t.Fatal("stale slider accepted action")
	}
	current := accessibleNode(t, app, w.ID)
	if !app.PerformAccessibilityAction(current.ID, AccessibilityFocus) || !accessibleNode(t, app, w.ID).Focused {
		t.Fatal("slider cannot be focused")
	}
	if !app.PerformAccessibilityAction(current.ID, AccessibilityIncrement) {
		t.Fatal("replacement slider rejected current ID")
	}
}

func TestAccessibilitySliderRangeAvailability(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "slider", Kind: SliderKind, Max: 10, Step: 1, Value: 5}
	addWidget(t, app, w)
	w.Max = math.Inf(1)
	node := accessibleNode(t, app, w.ID)
	if node.Range != nil || node.Actions != AccessibilityFocus {
		t.Fatalf("invalid range was exposed: %+v", node)
	}
	if !app.PerformAccessibilityAction(node.ID, AccessibilityFocus) {
		t.Fatal("malformed slider cannot be focused")
	}
	addWidget(t, app, &Widget{ID: "custom", Kind: ButtonKind, Accessibility: &AccessibilityOptions{Role: AccessibilitySlider}})
	custom := accessibleNode(t, app, "custom")
	if custom.Range != nil || app.PerformAccessibilityAction(custom.ID, AccessibilityIncrement) {
		t.Fatal("role override manufactured slider behaviour")
	}
}

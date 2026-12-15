package fluidui

import (
	"reflect"
	"testing"
)

func addWidget(t *testing.T, ui *UI, w *Widget) {
	t.Helper()
	if err := ui.Add(w); err != nil {
		t.Fatal(err)
	}
}

func TestPointerCaptureAndDisabled(t *testing.T) {
	ui := NewUI()
	var events []Event
	ui.OnEvent = func(e Event) { events = append(events, e) }
	w := &Widget{ID: "accept", Kind: CheckboxKind, Bounds: Rect{0, 0, 16, 16}}
	addWidget(t, ui, w)
	ui.PointerDown(8, 8)
	ui.PointerUp(40, 40)
	if w.Checked {
		t.Fatal("release outside activated checkbox")
	}
	events = nil
	ui.PointerDown(8, 8)
	ui.PointerUp(8, 8)
	want := []Event{{Type: Change, ID: "accept", Value: true}, {Type: Click, ID: "accept"}}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events: %#v", events)
	}
	events = nil
	w.Disabled = true
	ui.PointerDown(8, 8)
	ui.PointerUp(8, 8)
	for _, e := range events {
		if e.Type == Click || e.Type == Change {
			t.Fatalf("disabled control emitted %v", e)
		}
	}
	w.Disabled = false
	events = nil
	ui.PointerDown(8, 8)
	ui.CancelPointer()
	ui.PointerUp(8, 8)
	for _, e := range events {
		if e.Type == Click {
			t.Fatal("cancelled capture emitted click")
		}
	}
}

func TestKeyboardEditingAndEventValues(t *testing.T) {
	ui := NewUI()
	var events []Event
	ui.OnEvent = func(e Event) { events = append(events, e) }
	addWidget(t, ui, &Widget{ID: "disabled", Kind: ButtonKind, Bounds: Rect{0, 0, 60, 36}, Disabled: true})
	input := &Widget{ID: "name", Kind: InputKind, Bounds: Rect{0, 40, 200, 36}, Text: "a🦊"}
	addWidget(t, ui, input)
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeyLeft, false)
	ui.TextInput("界")
	ui.KeyDown(KeyDelete, false)
	ui.KeyDown(KeyEnter, false)
	if input.Text != "a界" {
		t.Fatalf("Unicode editing produced %q", input.Text)
	}
	want := []Event{{Type: Focus, ID: "name"}, {Type: Change, ID: "name", Value: "a界🦊"}, {Type: Change, ID: "name", Value: "a界"}, {Type: Commit, ID: "name", Value: "a界"}}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events: %#v", events)
	}
	ui.KeyDown(KeyTab, true)
	if ui.focused != "name" {
		t.Fatal("tab focused disabled button")
	}
}

func TestSliderDragContinuesOutsideAndCommits(t *testing.T) {
	ui := NewUI()
	var events []Event
	ui.OnEvent = func(e Event) { events = append(events, e) }
	w := &Widget{ID: "volume", Kind: SliderKind, Bounds: Rect{10, 10, 116, 20}, Min: 10, Max: 20, Step: 2, Value: 10}
	addWidget(t, ui, w)
	ui.PointerDown(18, 20)
	ui.PointerMove(70, 200)
	ui.PointerUp(900, 200)
	if w.Value != 20 {
		t.Fatalf("value=%g", w.Value)
	}
	want := []Event{{Type: Focus, ID: "volume"}, {Type: Change, ID: "volume", Value: float64(16)}, {Type: Change, ID: "volume", Value: float64(20)}, {Type: Commit, ID: "volume", Value: float64(20)}}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events: %#v", events)
	}
	ui.KeyDown(KeyHome, false)
	if w.Value != 10 {
		t.Fatal("Home did not set minimum")
	}
}

func TestCallbacksSeeUpdatedValue(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "switch", Kind: SwitchKind, Bounds: Rect{0, 0, 32, 18.4}}
	w.OnEvent = func(e Event) {
		if e.Type == Change && e.Value != w.Checked {
			t.Fatal("callback observed stale state")
		}
	}
	addWidget(t, ui, w)
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeySpace, false)
	if !w.Checked {
		t.Fatal("Space did not toggle switch")
	}
	if err := ui.Add(w); err == nil {
		t.Fatal("duplicate ID accepted")
	}
}

package fluidui

import (
	"reflect"
	"testing"
)

func TestWidgetPointerCaptureLocalCoordinatesAndCancellation(t *testing.T) {
	app := NewUI()
	addWidget(t, app, &Widget{ID: "host", Kind: ScrollAreaKind, Bounds: Rect{X: 20, Y: 40, W: 200, H: 200}})
	var events []PointerEvent
	field := &Widget{ID: "field", Parent: "host", Kind: CustomKind, Bounds: Rect{X: 10, Y: 15, W: 100, H: 80}, OnPointer: func(e PointerEvent) bool { events = append(events, e); return true }}
	addWidget(t, app, field)
	app.PointerDown(35, 60)
	app.PointerMove(300, 400)
	app.PointerUp(300, 400)
	if len(events) != 3 || events[0].Phase != PointerPress || events[0].X != 5 || events[0].Y != 5 || events[0].Bounds != (Rect{W: 100, H: 80}) || events[1].Phase != PointerMove || events[1].X != 270 || events[2].Phase != PointerRelease || app.captured != "" {
		t.Fatalf("wrong pointer events: %#v", events)
	}
	app.PointerDown(35, 60)
	app.CancelPointer()
	if events[len(events)-1].Phase != PointerCancel || app.captured != "" {
		t.Fatal("focus-loss cancellation was not delivered")
	}
	app.PointerDown(35, 60)
	field.Disabled = true
	app.PointerMove(40, 65)
	if events[len(events)-1].Phase != PointerCancel || app.captured != "" {
		t.Fatal("unavailable captured control did not cancel")
	}
}

func TestWidgetInputBubblesAndPreservesDefaultBehavior(t *testing.T) {
	app := NewUI()
	var order []string
	consume := false
	addWidget(t, app, &Widget{ID: "parent", Kind: FlexKind, Bounds: Rect{W: 200, H: 200}, OnPointer: func(e PointerEvent) bool { order = append(order, "parent:"+string(e.Phase)); return consume }, OnKey: func(Key, Modifiers) bool { order = append(order, "parent:key"); return consume }})
	addWidget(t, app, &Widget{ID: "button", Parent: "parent", Kind: ButtonKind, Bounds: Rect{W: 100, H: 32}, OnPointer: func(e PointerEvent) bool { order = append(order, "button:"+string(e.Phase)); return false }, OnKey: func(Key, Modifiers) bool { order = append(order, "button:key"); return false }, OnEvent: func(e Event) {
		if e.Type == Click {
			order = append(order, "click")
		}
	}})
	app.OnKey = func(Key, Modifiers) bool { order = append(order, "application:key"); return false }
	app.PointerDown(10, 10)
	app.PointerUp(10, 10)
	app.KeyDown(KeyEnter, false)
	want := []string{"button:press", "parent:press", "button:release", "parent:release", "click", "button:key", "parent:key", "application:key", "click"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("dispatch order = %v", order)
	}
	order, consume = nil, true
	app.PointerDown(10, 10)
	app.PointerUp(10, 10)
	app.KeyDown(KeyEnter, false)
	if !reflect.DeepEqual(order, []string{"button:press", "parent:press", "button:release", "parent:release", "button:key", "parent:key"}) {
		t.Fatal("handled callback did not consume built-in behaviour", order)
	}
}

func TestCustomInputCallbacksSurviveAtomicTreeEdits(t *testing.T) {
	app := NewUI()
	presses, keys := 0, 0
	defs := []*Widget{{ID: "root", Kind: FlexKind, Bounds: Rect{W: 200, H: 200}}, {ID: "field", Parent: "root", Kind: CustomKind, Bounds: Rect{W: 100, H: 100}, OnPointer: func(e PointerEvent) bool {
		if e.Phase == PointerPress {
			presses++
		}
		return true
	}, OnKey: func(Key, Modifiers) bool { keys++; return true }}}
	if err := app.AddWidgets(defs...); err != nil {
		t.Fatal(err)
	}
	if presses != 0 || keys != 0 {
		t.Fatal("staging invoked callbacks")
	}
	app.PointerDown(10, 10)
	app.PointerUp(10, 10)
	app.KeyDown(KeyRight, false)
	if presses != 1 || keys != 1 {
		t.Fatal("AddTree lost custom input callbacks", presses, keys)
	}
}

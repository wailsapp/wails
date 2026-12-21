package fluidui

import "testing"

func TestFlexReentrantLayoutPreservesOuterItems(t *testing.T) {
	app := NewUI()
	first := idButton("first", "first").WithFlex(FlexStyle{Width: Px(100), Height: Px(20)})
	trigger := idButton("trigger", "trigger")
	last := idButton("last", "last").WithFlex(FlexStyle{Width: Px(80), Height: Px(20)})
	if err := app.AddTree(idFlexRow("root", first, trigger, last)); err != nil {
		t.Fatal(err)
	}
	nested := false
	app.MeasureWidget = func(w *Widget) (float64, float64) {
		if w.ID == "trigger" && !nested {
			nested = true
			first.Widget.Hidden = true
			if err := app.Layout(Rect{W: 400, H: 100}); err != nil {
				t.Fatal(err)
			}
			if !app.inLayout || !app.layoutSnap || app.Viewport != (Rect{W: 500, H: 100}) {
				t.Fatalf("nested layout changed outer context: inLayout=%t snap=%t viewport=%+v", app.inLayout, app.layoutSnap, app.Viewport)
			}
			first.Widget.Hidden = false
		}
		return 20, 20
	}
	if err := app.Layout(Rect{W: 500, H: 100}); err != nil {
		t.Fatal(err)
	}
	if app.inLayout || app.layoutSnap || app.Viewport != (Rect{W: 500, H: 100}) {
		t.Fatalf("outer layout retained nested context: inLayout=%t snap=%t viewport=%+v", app.inLayout, app.layoutSnap, app.Viewport)
	}
	for _, expected := range []struct {
		id       string
		x, width float64
	}{{"first", 0, 100}, {"trigger", 100, 20}, {"last", 120, 80}} {
		box := app.byID[expected.id].Bounds
		if box.X != expected.x || box.W != expected.width {
			t.Fatalf("nested layout changed outer %s: %+v", expected.id, box)
		}
	}
}

func TestFlexLayoutRecoversAfterMeasurementPanic(t *testing.T) {
	app := NewUI()
	if err := app.AddTree(idFlexRow("root", idButton("first", "first"), idButton("second", "second"))); err != nil {
		t.Fatal(err)
	}
	app.MeasureWidget = func(w *Widget) (float64, float64) {
		if w.ID == "second" {
			panic("measurement failed")
		}
		return 40, 20
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected measurement panic")
			}
		}()
		_ = app.Layout(Rect{W: 200, H: 100})
	}()
	app.MeasureWidget = func(*Widget) (float64, float64) { return 60, 30 }
	if err := app.Layout(Rect{W: 200, H: 100}); err != nil {
		t.Fatal(err)
	}
	if b := app.byID["second"].Bounds; b.X != 60 || b.W != 60 {
		t.Fatalf("next layout reused stale measurements: %+v", b)
	}
}

func BenchmarkFlexLayoutSmall(b *testing.B) {
	app := NewUI()
	if err := app.AddTree(idFlexRow("root", idButton("first", "first"), idButton("second", "second"))); err != nil {
		b.Fatal(err)
	}
	app.MeasureWidget = func(*Widget) (float64, float64) { return 60, 30 }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := app.Layout(Rect{W: 200 + float64(i%2), H: 100}); err != nil {
			b.Fatal(err)
		}
	}
}

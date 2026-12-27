package fluidui

import "testing"

// TestToasterSetArea: a toaster given an area stacks its toasts in the
// area's corner, 16 px in, as wide as fits up to 360; it follows the area
// when it moves, as the area is read on every layout; a left or top
// position takes the area's left or top; nil, or an empty area, means the
// window's corner again.
func TestToasterSetArea(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	toaster, err := ui.AddToaster(ToasterOptions{ID: "toaster"})
	if err != nil {
		t.Fatal(err)
	}
	id, err := toaster.Add(ToastOptions{ID: "saved", Title: "Saved", Persistent: true})
	if err != nil {
		t.Fatal(err)
	}
	at := func(when string) Rect {
		t.Helper()
		if err := ui.Layout(ui.Viewport); err != nil {
			t.Fatal(err)
		}
		b, ok := ui.Bounds(id)
		if !ok || b.W <= 0 || b.H <= 0 {
			t.Fatalf("%s: the toast has no bounds: %+v", when, b)
		}
		return b
	}
	window := at("the window")
	if right := window.X + window.W; right != 800-16 || window.Y+window.H > 600-16 || window.Y+window.H < 600-16-1 {
		t.Fatalf("in the window the toast is at %+v", window)
	}

	area := Rect{X: 120, Y: 60, W: 500, H: 300}
	toaster.SetArea(func() Rect { return area })
	panel := at("the panel")
	if panel.X+panel.W != area.X+area.W-16 || panel.W != 360 {
		t.Fatalf("in the area %+v the toast is at %+v", area, panel)
	}
	if bottom := panel.Y + panel.H; bottom > area.Y+area.H-16 || bottom < area.Y+area.H-16-1 {
		t.Fatalf("in the area %+v the toast's bottom is %v", area, bottom)
	}

	area = Rect{X: 40, Y: 100, W: 300, H: 200} // the panel moved and narrowed
	moved := at("the moved panel")
	if moved.X != area.X+16 || moved.W != area.W-32 || moved.Y+moved.H > area.Y+area.H-16 {
		t.Fatalf("after the area moved to %+v the toast is at %+v", area, moved)
	}

	top, err := ui.AddToaster(ToasterOptions{ID: "top", Position: ToastTopLeft})
	if err != nil {
		t.Fatal(err)
	}
	topID, err := top.Add(ToastOptions{ID: "top-saved", Title: "Saved", Persistent: true})
	if err != nil {
		t.Fatal(err)
	}
	top.SetArea(func() Rect { return area })
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if b, _ := ui.Bounds(topID); b.X != area.X+16 || b.Y != area.Y+16 {
		t.Fatalf("a top-left toaster in %+v is at %+v", area, b)
	}

	area = Rect{}
	if b := at("an empty area"); b != window {
		t.Fatalf("an empty area put the toast at %+v, not the window's corner %+v", b, window)
	}
	area = Rect{X: 120, Y: 60, W: 500, H: 300}
	toaster.SetArea(nil)
	if b := at("no area"); b != window {
		t.Fatalf("no area put the toast at %+v, not the window's corner %+v", b, window)
	}
	var none *Toaster
	none.SetArea(func() Rect { return area }) // a nil toaster ignores it
}

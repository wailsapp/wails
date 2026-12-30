package fluidui

import "testing"

func TestElementPickConsumesControlGestureAndCancels(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 400, H: 300}
	button := &Widget{ID: "button", Kind: ButtonKind, Bounds: Rect{10, 10, 100, 30}}
	addWidget(t, app, button)
	clicks, hooks := 0, 0
	button.OnPointer = func(PointerEvent) bool { hooks++; return false }
	button.OnEvent = func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}
	picked := ""
	begin := func() {
		t.Helper()
		if err := app.BeginElementPick(ElementPickOptions{Root: button.ID, OnFinish: func(id string) { picked = id }}); err != nil {
			t.Fatal(err)
		}
	}
	begin()
	app.PointerMove(20, 20)
	if app.Cursor() != CursorCrosshair || app.elementPick.hover != button {
		t.Fatal("missing pick feedback")
	}
	app.PointerDown(20, 20)
	app.PointerUp(20, 20)
	if picked != button.ID || clicks != 0 || hooks != 0 || app.Focused() != "" {
		t.Fatal("selection activated or focused control", picked, clicks, hooks)
	}
	app.PointerDown(20, 20)
	app.PointerUp(20, 20)
	if clicks != 1 {
		t.Fatal("ordinary input not restored")
	}
	begin()
	app.PointerDown(20, 20)
	app.KeyDown(KeyEscape, false)
	app.PointerUp(20, 20)
	if picked != "" || clicks != 1 || app.elementPick != nil {
		t.Fatal("cancel leaked gesture")
	}
}

func TestElementPickClippingDisabledDecorationsAndReplacements(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 400, H: 300}
	area := &Widget{ID: "area", Kind: ScrollAreaKind, Bounds: Rect{10, 20, 200, 100}, ContentHeight: 400}
	addWidget(t, app, area)
	label := &Widget{ID: "label", Parent: area.ID, Kind: LabelKind, Bounds: Rect{10, 150, 80, 30}, Disabled: true}
	addWidget(t, app, label)
	picked := ""
	if err := app.BeginElementPick(ElementPickOptions{Root: area.ID, OnFinish: func(id string) { picked = id }}); err != nil {
		t.Fatal(err)
	}
	if app.elementPickHit(30, 180) != nil {
		t.Fatal("picked clipped child")
	}
	if err := app.ScrollTo(area.ID, 0, 120); err != nil {
		t.Fatal(err)
	}
	b, _ := app.Bounds(label.ID)
	x, y := b.X+10, b.Y+10
	if app.elementPickHit(x, y) != label {
		t.Fatal("cannot pick disabled decoration after scroll")
	}
	label.Inert = true
	if app.elementPickHit(x, y) == label {
		t.Fatal("picked inert editor")
	}
	label.Inert = false
	app.PointerDown(x, y)
	if err := app.Replace(label.ID, &Widget{Kind: LabelKind, Bounds: label.Bounds}); err != nil {
		t.Fatal(err)
	}
	app.PointerUp(x, y)
	if picked != "" || app.elementPick == nil {
		t.Fatal("stale gesture selected replacement")
	}
	app.CancelPointer()
	if app.elementPick != nil {
		t.Fatal("focus loss did not cancel picking")
	}
}

func TestElementPickRespectsTransformsAndExcludedForeground(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 400, H: 300}
	button := &Widget{ID: "button", Kind: ButtonKind, Bounds: Rect{20, 30, 100, 30}, Transform: &Transform{X: 120}}
	addWidget(t, app, button)
	if err := app.BeginElementPick(ElementPickOptions{Accept: func(id string) bool { return id == button.ID }}); err != nil {
		t.Fatal(err)
	}
	if app.elementPickHit(150, 40) != button || app.elementPickHit(30, 40) != nil {
		t.Fatal("pick ignored transform")
	}
	addWidget(t, app, &Widget{ID: "inspector", Kind: FlexKind, Bounds: Rect{140, 30, 100, 40}})
	if app.elementPickHit(150, 40) != nil {
		t.Fatal("picked through excluded foreground")
	}
}

func TestElementPickDoesNotCrossModalBackdrop(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 500, H: 300}
	addWidget(t, app, &Widget{ID: "button", Kind: ButtonKind, Bounds: Rect{10, 10, 100, 30}})
	addWidget(t, app, &Widget{ID: "dialog", Kind: DialogKind, Bounds: Rect{200, 100, 200, 150}})
	if err := app.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if err := app.BeginElementPick(ElementPickOptions{}); err != nil {
		t.Fatal(err)
	}
	if app.elementPickHit(20, 20) != nil {
		t.Fatal("picked background through modal backdrop")
	}
}

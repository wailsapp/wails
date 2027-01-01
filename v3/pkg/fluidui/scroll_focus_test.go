package fluidui

import (
	"math"
	"testing"
)

func TestFocusRevealIncludesIndicatorAndRepeats(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		app := NewUI()
		app.ReducedMotion = reduced
		area := &Widget{ID: "area", Kind: ScrollAreaKind, Bounds: Rect{W: 200, H: 100}, ContentHeight: 500}
		button := &Widget{ID: "button", Kind: ButtonKind, Parent: area.ID, Bounds: Rect{20, 250, 80, 36}}
		focusEvents := 0
		button.OnEvent = func(e Event) {
			if e.Type == Focus {
				focusEvents++
			}
		}
		addWidget(t, app, area)
		addWidget(t, app, button)
		for _, native := range []bool{false, true} {
			_ = app.ScrollTo(area.ID, 0, 40)
			if native {
				if !app.PerformAccessibilityAction(button.accessibilityID, AccessibilityFocus) {
					t.Fatal("native focus rejected")
				}
			} else if !app.FocusWidget(button.ID) {
				t.Fatal("keyboard focus rejected")
			}
			assertFocusRingVisible(t, app, button, area)
			if area.ScrollY != 190 {
				t.Fatalf("reveal offset = %g, want 190 with indicator space", area.ScrollY)
			}
		}
		if focusEvents != 1 {
			t.Fatal("repeated focus emitted duplicate events", focusEvents)
		}
	}
}

func assertFocusRingVisible(t *testing.T, app *UI, target, area *Widget) {
	t.Helper()
	ring := transformedBounds(app.worldBounds(target).Inset(-4), app.widgetMatrix(target, area))
	view := app.scrollViewport(area)
	if ring.X < view.X-1e-8 || ring.Y < view.Y-1e-8 || ring.X+ring.W > view.X+view.W+1e-8 || ring.Y+ring.H > view.Y+view.H+1e-8 {
		t.Fatalf("focus indicator %+v outside viewport %+v", ring, view)
	}
}

func TestFocusRevealTransformedNestedControl(t *testing.T) {
	app := NewUI()
	outer := &Widget{ID: "outer", Kind: ScrollAreaKind, Bounds: Rect{W: 240, H: 140}, ContentHeight: 700}
	inner := &Widget{ID: "inner", Kind: ScrollAreaKind, Parent: outer.ID, Bounds: Rect{20, 260, 180, 110}, ContentHeight: 600}
	button := &Widget{ID: "button", Kind: ButtonKind, Parent: inner.ID, Bounds: Rect{30, 360, 80, 32}, Transform: &Transform{ScaleX: 1.2, ScaleY: 1.2, Rotation: .1, OriginX: .5, OriginY: .5}}
	for _, w := range []*Widget{outer, inner, button} {
		addWidget(t, app, w)
	}
	if !app.FocusWidget(button.ID) {
		t.Fatal("focus rejected")
	}
	assertFocusRingVisible(t, app, button, inner)
	assertFocusRingVisible(t, app, button, outer)
	x, y := inner.ScrollY, outer.ScrollY
	for i := 0; i < 5; i++ {
		app.FocusWidget(button.ID)
		if math.Abs(inner.ScrollY-x) > 1e-8 || math.Abs(outer.ScrollY-y) > 1e-8 {
			t.Fatalf("repeated focus drifted nested offsets: %.17g %.17g vs %.17g %.17g", inner.ScrollY, outer.ScrollY, x, y)
		}
	}
}

func TestFocusRevealClampsEdgesAndOversizedControls(t *testing.T) {
	app := NewUI()
	area := &Widget{ID: "area", Kind: ScrollAreaKind, Bounds: Rect{W: 200, H: 100}, ContentHeight: 400}
	button := &Widget{ID: "button", Kind: ButtonKind, Parent: area.ID, Bounds: Rect{0, 364, 80, 36}}
	addWidget(t, app, area)
	addWidget(t, app, button)
	app.FocusWidget(button.ID)
	if area.ScrollY != 300 || area.ScrollX != 0 {
		t.Fatal("focus added artificial scrollable content", area.ScrollY, area.ScrollX)
	}
	button.Bounds.Y = 0
	app.FocusWidget(button.ID)
	if area.ScrollY != 0 {
		t.Fatal("top edge did not clamp", area.ScrollY)
	}
	button.Bounds = Rect{20, 50, 80, 200}
	_ = app.ScrollTo(area.ID, 0, 100)
	for i := 0; i < 5; i++ {
		app.FocusWidget(button.ID)
		if area.ScrollY != 100 {
			t.Fatal("oversized focus oscillated", area.ScrollY)
		}
	}
	button.Bounds = Rect{20, 99, 80, 98}
	app.FocusWidget(button.ID)
	if app.worldBounds(button).Y != 0 {
		t.Fatal("oversized ring prevented control body from being fully revealed")
	}
}

func TestNonFocusRevealKeepsBodyAlignment(t *testing.T) {
	app := NewUI()
	area := &Widget{ID: "area", Kind: ScrollAreaKind, Bounds: Rect{W: 200, H: 100}, ContentHeight: 500}
	button := &Widget{ID: "button", Kind: ButtonKind, Parent: area.ID, Bounds: Rect{20, 250, 80, 36}}
	addWidget(t, app, area)
	addWidget(t, app, button)
	app.scrollIntoView(button)
	if area.ScrollY != 186 {
		t.Fatal("non-focus reveal changed", area.ScrollY)
	}
}

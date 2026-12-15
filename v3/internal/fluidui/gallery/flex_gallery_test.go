package gallery

import (
	"reflect"
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestFlexGalleryRetainsEditsAcrossResize(t *testing.T) {
	app, _ := FlexGallery(NeutralDark())
	app.MeasureWidget = func(w *Widget) (float64, float64) { return 100, 22 }
	for _, size := range []Rect{{W: 772, H: 636}, {W: 360, H: 400}, {W: 1200, H: 800}} {
		layoutAt(t, app, size.W, size.H)
		for _, id := range []string{"buttons", "form", "scrolling", "table-card"} {
			b, _ := app.Bounds(id)
			body, _ := app.Bounds("body")
			if b.X < body.X || b.X+b.W > body.X+body.W+.001 {
				t.Fatalf("%s exceeds body at %+v: %+v", id, size, b)
			}
		}
	}
	field := byID(app, "name")
	focusWidget(app, field, true)
	app.TextInput("!")
	original := field.Text
	layoutAt(t, app, 500, 500)
	layoutAt(t, app, 900, 700)
	if field.Text != original || app.Focused() != "name" || !reflect.DeepEqual(byID(app, "notify-switch").Checked, true) {
		t.Fatal("resize lost interaction state")
	}
}

func TestFlexResizePreservesScrollWithFocusedField(t *testing.T) {
	app, _ := FlexGallery(NeutralDark())
	app.MeasureWidget = func(w *Widget) (float64, float64) { return 100, 22 }
	layoutAt(t, app, 420, 636)
	focusWidget(app, byID(app, "name"), false)
	// Scroll away from the field, then drag a window edge. Resizing must not
	// pull the user's reading position back to whichever field has focus.
	_ = app.ScrollTo("body", 0, 500)
	for _, size := range []Rect{{W: 421, H: 636}, {W: 421, H: 637}, {W: 420, H: 636}} {
		layoutAt(t, app, size.W, size.H)
		if got := byID(app, "body").ScrollY; got != 500 {
			t.Fatalf("resize moved scroll position to %g, want 500", got)
		}
	}
}

func TestGalleryDragReorderPreservesFields(t *testing.T) {
	app, _ := FlexGallery(NeutralDark())
	app.MeasureWidget = func(w *Widget) (float64, float64) { return 100, 22 }
	layoutAt(t, app, 772, 636)
	field := byID(app, "name")
	field.Text = "Keep this edit"
	source, _ := app.Bounds("form-title")
	target, _ := app.Bounds("buttons")
	app.PointerDown(source.X+10, source.Y+10)
	app.PointerMove(target.X+10, target.Y+50)
	app.PointerUp(target.X+10, target.Y+50)
	layoutAt(t, app, 772, 636)
	if order := paintChildren(app, "cards"); order[0].ID != "form" {
		t.Fatalf("wrong reordered cards: %s", order[0].ID)
	}
	if byID(app, "name") != field || field.Text != "Keep this edit" {
		t.Fatal("reordering recreated the edited field")
	}
}

func TestGalleryAccordionResizesCardAndCollapsibleMovesSibling(t *testing.T) {
	app, _ := FlexGallery(NeutralLight())
	view := Rect{W: 772, H: 636}
	if err := app.Layout(view); err != nil {
		t.Fatal(err)
	}
	app.StepEffects()
	card, accordion := byID(app, "effects"), byID(app, "effects-accordion")
	before := card.Bounds.H
	activate(app, accordion)
	if err := app.Layout(view); err != nil {
		t.Fatal(err)
	}
	if card.Bounds.H != before+64 || worldBounds(app, card).H != before {
		t.Fatal("accordion did not reserve content and retain the displayed card size")
	}
	sibling := byID(app, "project-sibling")
	oldY := worldBounds(app, sibling).Y
	if err := app.SetCollapsibleOpen("project-section", false); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(view); err != nil {
		t.Fatal(err)
	}
	app.AnimationTime = .1
	app.StepEffects()
	if h := worldBounds(app, card).H; h <= before || h >= before+64 {
		t.Fatal("card did not interpolate expansion", h)
	}
	if worldBounds(app, sibling).Y >= oldY {
		t.Fatal("gallery sibling did not move as content collapsed")
	}
	app.AnimationTime = 1
	app.StepEffects()
	if worldBounds(app, card).H != before+64 {
		t.Fatal("expanded card did not settle")
	}
}

func TestGalleryRestoresSourceOpacityAfterDropAndEscape(t *testing.T) {
	for _, finish := range []string{"drop", "escape"} {
		for _, initial := range []string{"default", "translucent"} {
			t.Run(finish+"/"+initial, func(t *testing.T) {
				app, _ := FlexGallery(NeutralDark())
				layoutAt(t, app, 772, 636)
				panel := byID(app, "form")
				original := .8
				if initial == "translucent" {
					panel.Opacity = &original
				}
				previous := panel.Opacity
				source, _ := app.Bounds("form-title")
				target, _ := app.Bounds("buttons")
				x, y := source.X+10, source.Y+10
				app.PointerDown(x, y)
				app.PointerMove(x+8, y)
				state, active := app.DragState()
				if !active || state.Target != "" || state.Accepted {
					t.Fatalf("source card accepted its own drag: %+v, active=%t", state, active)
				}
				if panel.Opacity == previous || panel.Opacity == nil || *panel.Opacity >= .8 {
					t.Fatal("drag did not fade the entire source card")
				}
				x, y = target.X+target.W/2, target.Y+target.H/2
				app.PointerMove(x, y)
				state, active = app.DragState()
				if !active || state.Target != "buttons" || !state.Accepted {
					t.Fatalf("expected accepting buttons card, got %+v", state)
				}
				if finish == "drop" {
					app.PointerUp(x, y)
				} else {
					app.KeyDown(KeyEscape, false)
				}
				if _, active := app.DragState(); active {
					t.Fatal("finished drag remained active")
				}
				if panel.Opacity != previous || original != .8 {
					t.Fatal("drag did not restore the original opacity pointer and value")
				}
				wantFirst := "buttons"
				if finish == "drop" {
					wantFirst = "form"
				}
				if first := paintChildren(app, "cards")[0].ID; first != wantFirst {
					t.Fatalf("first card = %q, want %q", first, wantFirst)
				}
			})
		}
	}
}

func TestGalleryTransformedPanelControls(t *testing.T) {
	app, _ := FlexGallery(NeutralLight())
	view := Rect{W: 772, H: 636}
	if err := app.Layout(view); err != nil {
		t.Fatal(err)
	}
	app.ReducedMotion = true
	if err := app.ScrollTo("body", 0, 1e6); err != nil {
		t.Fatal(err)
	}
	app.StepEffects()
	panel := byID(app, "effects-transform")
	original := panel.Bounds
	activate(app, byID(app, "effects-tilt"))
	app.StepEffects()
	button := byID(app, "effects-transform-click")
	box, _ := app.Bounds(button.ID)
	app.PointerDown(box.X+box.W/2, box.Y+box.H/2)
	app.PointerUp(box.X+box.W/2, box.Y+box.H/2)
	if button.Text != "It still works!" || panel.Bounds != original {
		t.Fatal("gallery transform lost interaction or affected layout")
	}
	slider := byID(app, "effects-transform-slider")
	b := worldBounds(app, slider)
	x, y := panel.Transform.Point(worldBounds(app, panel), b.X+8+.75*(b.W-16), b.Y+b.H/2)
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	// Screen bounds are axis-aligned, so the point lands within a step of 75.
	if slider.Value < 73 || slider.Value > 77 {
		t.Fatal("transformed gallery slider", slider.Value)
	}
}

func TestNativeFlexLayoutStableAcrossResizeFrames(t *testing.T) {
	r, _ := gpuRoutingRenderer(t, 772, 636, 1, NeutralDark())
	app, _ := FlexGallery(NeutralDark())
	app.MeasureWidget = r.MeasureWidget
	type geometry struct {
		bounds Rect
		x, y   float64
	}
	for _, viewport := range []Rect{{W: 420, H: 636}, {W: 421, H: 637}, {W: 1200, H: 800}, {W: 360, H: 360}, {W: 772, H: 636}} {
		layoutAt(t, app, viewport.W, viewport.H)
		focusWidget(app, byID(app, "list"), true)
		_ = app.ScrollTo("body", 0, 100)
		_ = app.ScrollTo("list", 0, 100)
		want := make(map[string]geometry)
		for _, w := range allWidgets(app) {
			want[w.ID] = geometry{w.Bounds, w.ScrollX, w.ScrollY}
		}
		for frame := 0; frame < 30; frame++ {
			layoutAt(t, app, viewport.W, viewport.H)
			for _, w := range allWidgets(app) {
				if got := (geometry{w.Bounds, w.ScrollX, w.ScrollY}); got != want[w.ID] {
					t.Fatalf("%s moved on frame %d at %+v: %+v, want %+v", w.ID, frame, viewport, got, want[w.ID])
				}
			}
		}
	}
}

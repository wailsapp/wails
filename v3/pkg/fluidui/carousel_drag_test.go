package fluidui

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

func TestCarouselDragReleaseKeepsSettling(t *testing.T) {
	ui := carouselFixture(t, nil)
	ui.PointerDown(260, 150)
	ui.AnimationTime = .05
	ui.PointerMove(230, 150)
	ui.StepEffects()
	ui.AnimationTime = .1
	ui.PointerMove(190, 150)
	ui.StepEffects()
	before := ui.byID["first"].Bounds
	ui.PointerUp(190, 150)
	if ui.byID["carousel"].carouselMotion == nil {
		t.Fatal("mouse release snapped instead of retaining a settling trajectory")
	}
	if ui.byID["first"].Bounds != before {
		t.Fatal("release teleported painted slide geometry")
	}
}

func TestCarouselDragButtonSuppressesClick(t *testing.T) {
	ui := carouselFixture(t, nil)
	button := &Widget{ID: "button", Kind: ButtonKind, Parent: "first", Bounds: Rect{40, 60, 180, 40}, Flex: &FlexStyle{AlignSelf: AlignStretch}}
	addWidget(t, ui, button)
	clicks := 0
	button.OnEvent = func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}
	ui.PointerDown(200, 140)
	ui.PointerUp(200, 140)
	if clicks != 1 {
		t.Fatal("ordinary button click was swallowed")
	}
	ui.PointerDown(200, 140)
	ui.AnimationTime = .05
	ui.PointerMove(170, 140)
	ui.StepEffects()
	ui.AnimationTime = .1
	ui.PointerMove(130, 140)
	ui.StepEffects()
	ui.PointerUp(130, 140)
	if clicks != 1 || ui.byID["carousel"].Carousel.Index != 1 {
		t.Fatalf("button drag clicks=%d index=%d; want one original click and next snap", clicks, ui.byID["carousel"].Carousel.Index)
	}
}

func carouselDragButtonFixture(t *testing.T) (*UI, *Widget) {
	t.Helper()
	ui := carouselFixture(t, nil)
	button := &Widget{ID: "button", Kind: ButtonKind, Parent: "first", Bounds: Rect{40, 60, 180, 40}, Flex: &FlexStyle{AlignSelf: AlignStretch}}
	addWidget(t, ui, button)
	return ui, button
}

func TestCarouselDragPreservesOwnedPointerGestures(t *testing.T) {
	for _, owner := range []string{"button", "slide", "carousel", "ancestor"} {
		t.Run(owner, func(t *testing.T) {
			ui, button := carouselDragButtonFixture(t)
			target := button
			switch owner {
			case "slide":
				target = ui.byID["first"]
			case "carousel":
				target = ui.byID["carousel"]
			case "ancestor":
				target = &Widget{ID: "ancestor", Kind: ScrollAreaKind, Bounds: Rect{W: 500, H: 400}}
				addWidget(t, ui, target)
				ui.byID["carousel"].Parent = target.ID
			}
			var phases []PointerPhase
			target.OnPointer = func(e PointerEvent) bool { phases = append(phases, e.Phase); return true }
			ui.PointerDown(200, 140)
			ui.PointerMove(150, 140)
			ui.PointerUp(150, 140)
			if ui.carouselDrag != nil || ui.byID["carousel"].carouselMotion != nil || !reflect.DeepEqual(phases, []PointerPhase{PointerPress, PointerMove, PointerRelease}) {
				t.Fatalf("custom-owned gesture was stolen: phases=%v", phases)
			}
		})
	}
	for _, kind := range []Kind{InputKind, TextareaKind, SliderKind} {
		t.Run(string(kind), func(t *testing.T) {
			ui := carouselFixture(t, nil)
			control := &Widget{ID: "editor", Kind: kind, Parent: "first", Bounds: Rect{40, 60, 180, 40}, Text: "editable", Max: 100, Step: 1}
			addWidget(t, ui, control)
			ui.PointerDown(200, 140)
			ui.PointerMove(150, 140)
			if ui.carouselDrag != nil {
				t.Fatal("editor/slider gesture became carousel drag")
			}
			ui.PointerUp(150, 140)
		})
	}
	ui, button := carouselDragButtonFixture(t)
	button.Draggable = true
	ui.PointerDown(200, 140)
	ui.PointerMove(160, 140)
	if _, active := ui.DragState(); !active || ui.carouselDrag != nil {
		t.Fatal("drag-and-drop was stolen")
	}
}

func TestCarouselDragPendingButtonCancellationPreventsStaleClicks(t *testing.T) {
	mutations := map[string]func(*UI, *Widget){
		"resize":          func(ui *UI, _ *Widget) { ui.byID["carousel"].Bounds.W += 30; _ = ui.Layout(Rect{W: 500, H: 400}) },
		"jump":            func(ui *UI, _ *Widget) { _ = ui.SetCarouselIndex("carousel", 0) },
		"focus":           func(ui *UI, _ *Widget) { ui.FocusWidget("carousel") },
		"cancel":          func(ui *UI, _ *Widget) { ui.CancelPointer() },
		"cross-axis":      func(ui *UI, _ *Widget) { ui.PointerMove(198, 160) },
		"remove-button":   func(ui *UI, b *Widget) { _ = ui.Remove(b.ID) },
		"disabled-button": func(_ *UI, b *Widget) { b.Disabled = true },
		"reparent-button": func(_ *UI, b *Widget) { b.Parent = "second" },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			ui, button := carouselDragButtonFixture(t)
			clicks := 0
			button.OnEvent = func(e Event) {
				if e.Type == Click {
					clicks++
				}
			}
			ui.PointerDown(200, 140)
			if ui.carouselDrag == nil || ui.captured != button.ID {
				t.Fatal("button did not retain ordinary pending capture")
			}
			mutate(ui, button)
			ui.PointerUp(200, 140)
			if clicks != 0 || ui.carouselDrag != nil || ui.captured != "" || ui.byID["carousel"].Carousel.Index != 0 {
				t.Fatalf("cancelled button gesture leaked: clicks=%d capture=%s", clicks, ui.captured)
			}
		})
	}
}

func TestCarouselDragCancelCallbackCanRemoveOwner(t *testing.T) {
	ui, button := carouselDragButtonFixture(t)
	ui.PointerDown(200, 140)
	// Ownership may change after press. Cancelling still obeys pointer callbacks.
	cancels := 0
	button.OnPointer = func(e PointerEvent) bool {
		if e.Phase == PointerCancel {
			cancels++
			_ = ui.Remove("carousel")
		}
		return true
	}
	ui.PointerMove(160, 140)
	ui.PointerUp(160, 140)
	if cancels != 1 || ui.byID["carousel"] != nil || ui.carouselDrag != nil {
		t.Fatal("capture-cancel callback was not respected")
	}
}

func TestCarouselDragTransformedAxesAndReducedMotion(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, global := range []bool{false, true} {
			t.Run(fmt.Sprintf("vertical=%t/global=%t", vertical, global), func(t *testing.T) {
				ui := carouselFixture(t, &CarouselOptions{Vertical: vertical, ReducedMotion: !global})
				ui.ReducedMotion = global
				owner := ui.byID["carousel"]
				owner.Transform = &Transform{Rotation: .3, ScaleX: 1.4, ScaleY: .8, OriginX: .5, OriginY: .5}
				ui.StepEffects()
				point := func(x, y float64) (float64, float64) { return owner.Transform.Point(owner.Bounds, x, y) }
				x, y := point(260, 150)
				ui.PointerDown(x, y)
				if ui.carouselDrag == nil {
					t.Fatal("transformed viewport missed press")
				}
				ui.AnimationTime = .05
				lx, ly := 190., 150.
				if vertical {
					lx, ly = 260, 80
				}
				x, y = point(lx, ly)
				ui.PointerMove(x, y)
				slide := ui.byID["first"]
				got := slide.Bounds.X
				if vertical {
					got = slide.Bounds.Y
				}
				if math.Abs(got+70) > 1e-8 || owner.carouselMotion != nil {
					t.Fatalf("reduced transformed drag offset=%g", got)
				}
				ui.PointerUp(x, y)
				if owner.Carousel.Index != 1 || owner.carouselMotion != nil {
					t.Fatal("reduced drag did not settle immediately")
				}
				for frame := 1; frame < 5; frame++ {
					stepCarouselSeconds(ui, .05+float64(frame)/60)
				}
				if ui.StepEffects() {
					t.Fatal("reduced drag kept invalidating")
				}
			})
		}
	}
}

func TestCarouselDragHeldAndSettledBecomeIdle(t *testing.T) {
	ui := carouselFixture(t, nil)
	ui.PointerDown(260, 150)
	ui.AnimationTime = .05
	ui.PointerMove(230, 150)
	for frame := 4; frame < 300; frame++ {
		stepCarouselSeconds(ui, float64(frame)/60)
	}
	if ui.carouselDrag == nil || ui.StepEffects() {
		t.Fatal("stationary held drag did not become idle")
	}
	ui.PointerUp(230, 150)
	for frame := 300; frame < 600; frame++ {
		stepCarouselSeconds(ui, float64(frame)/60)
	}
	if ui.carouselDrag != nil || ui.byID["carousel"].carouselMotion != nil || ui.StepEffects() {
		t.Fatal("released drag did not settle and become idle")
	}
}

func TestCarouselDragClockDiscontinuitiesDoNotInventVelocity(t *testing.T) {
	for _, clock := range []float64{0, math.NaN(), math.Inf(1)} {
		t.Run(fmt.Sprint(clock), func(t *testing.T) {
			ui := carouselFixture(t, nil)
			ui.AnimationTime = .1
			ui.PointerDown(260, 150)
			ui.AnimationTime = .15
			ui.PointerMove(240, 150)
			ui.AnimationTime = clock
			ui.PointerMove(230, 150)
			if force := ui.carouselDrag.force(clock); force != 0 {
				t.Fatalf("invalid or rewound sample produced force %g", force)
			}
			ui.PointerUp(230, 150)
			if ui.byID["carousel"].Carousel.Index != 0 || !finite(ui.byID["first"].Bounds.X) {
				t.Fatal("clock discontinuity changed selection or poisoned geometry")
			}
			for frame := 1; frame < 180; frame++ {
				stepCarouselSeconds(ui, 1+float64(frame)/60)
			}
			if ui.byID["carousel"].carouselMotion != nil {
				t.Fatal("clock recovery failed to settle")
			}
		})
	}
	ui := carouselFixture(t, nil)
	ui.PointerDown(260, 150)
	ui.AnimationTime = .05
	ui.PointerMove(230, 150)
	stepCarouselSeconds(ui, 36000)
	ui.PointerUp(230, 150)
	if ui.carouselDrag != nil || ui.byID["carousel"].carouselMotion != nil || ui.byID["carousel"].Carousel.Index != 0 {
		t.Fatal("long suspension retained a stale drag")
	}
}

func TestCarouselDragSameClockHasNoMomentum(t *testing.T) {
	ui := carouselFixture(t, nil)
	ui.PointerDown(260, 150)
	ui.PointerMove(230, 150)
	ui.PointerUp(230, 150)
	if ui.byID["carousel"].Carousel.Index != 0 {
		t.Fatal("zero elapsed time invented release momentum")
	}
}

func TestCarouselDragSingularTransformCancelsFiniteGesture(t *testing.T) {
	for _, place := range []string{"owner", "ancestor", "focus-callback"} {
		t.Run(place, func(t *testing.T) {
			ui := carouselFixture(t, nil)
			owner := ui.byID["carousel"]
			target := owner
			if place == "ancestor" {
				target = &Widget{ID: "ancestor", Kind: ScrollAreaKind, Bounds: Rect{W: 500, H: 400}}
				addWidget(t, ui, target)
				owner.Parent = target.ID
			}
			events := 0
			ui.OnEvent = func(e Event) {
				if e.Type == Click || e.Type == Change {
					events++
				}
			}
			singular := func() { target.Transform = &Transform{ScaleX: 1e-13} }
			if place == "focus-callback" {
				owner.OnEvent = func(e Event) {
					if e.Type == Focus {
						singular()
					}
				}
			}
			ui.PointerDown(260, 150)
			if place != "focus-callback" {
				singular()
			}
			ui.PointerMove(230, 150)
			ui.PointerUp(230, 150)
			if ui.carouselDrag != nil || owner.carouselMotion != nil || owner.Carousel.Index != 0 || events != 0 {
				t.Fatal("singular input mapping retained/activated gesture")
			}
			for _, w := range ui.widgets {
				if !finite(w.Bounds.X) || !finite(w.Bounds.Y) || !finite(w.Bounds.W) || !finite(w.Bounds.H) {
					t.Fatalf("singular mapping poisoned %s bounds: %+v", w.ID, w.Bounds)
				}
			}
		})
	}
}

func TestCarouselDragIdleGeometryCancellationInvalidates(t *testing.T) {
	ui := carouselFixture(t, nil)
	ui.PointerDown(260, 150)
	ui.AnimationTime = .05
	ui.PointerMove(230, 150)
	for frame := 4; frame < 300; frame++ {
		stepCarouselSeconds(ui, float64(frame)/60)
	}
	if ui.StepEffects() {
		t.Fatal("fixture has not reached held idle")
	}
	ui.byID["carousel"].Bounds.W += 20
	if !ui.StepEffects() {
		t.Fatal("restoring stale held geometry did not request repaint")
	}
	if ui.carouselDrag != nil || ui.byID["first"].Bounds.X != 0 {
		t.Fatal("stale held geometry was not restored")
	}
}

func TestCarouselDragNavigationMeasuresAfterCancelCallback(t *testing.T) {
	ui, button := carouselDragButtonFixture(t)
	ui.PointerDown(200, 140)
	button.OnPointer = func(e PointerEvent) bool {
		if e.Phase == PointerCancel {
			ui.byID["carousel"].Bounds.W = 400
			addWidget(t, ui, &Widget{ID: "fourth", Kind: FlexKind, Parent: "carousel"})
		}
		return true
	}
	if err := ui.ScrollCarouselTo("carousel", 3); err != nil {
		t.Fatal(err)
	}
	if ui.byID["carousel"].Carousel.Index != 3 {
		t.Fatal("navigation clamped against geometry preceding cancellation callback")
	}
}

func TestCarouselDragFocusCancellationRevalidatesNestedTarget(t *testing.T) {
	for _, mode := range []string{"remove-owner", "replace-owner", "remove-target", "replace-target", "redirect"} {
		t.Run(mode, func(t *testing.T) {
			ui, button := carouselDragButtonFixture(t)
			inner := &Widget{ID: "inner", Kind: CarouselKind, Parent: "second", Bounds: Rect{10, 10, 200, 120}}
			addWidget(t, ui, inner)
			for _, id := range []string{"inner-first", "inner-last"} {
				addWidget(t, ui, &Widget{ID: id, Kind: FlexKind, Parent: inner.ID})
			}
			target := &Widget{ID: "inner-target", Kind: ButtonKind, Parent: "inner-last", Bounds: Rect{10, 10, 80, 32}}
			addWidget(t, ui, target)
			addWidget(t, ui, &Widget{ID: "outside", Kind: ButtonKind, Bounds: Rect{400, 300, 80, 32}})
			_ = ui.Layout(Rect{W: 500, H: 400})
			ui.PointerDown(200, 140)
			cancels := 0
			button.OnPointer = func(e PointerEvent) bool {
				if e.Phase == PointerCancel {
					cancels++
					switch mode {
					case "remove-owner", "replace-owner":
						_ = ui.Remove(inner.ID)
						if mode == "replace-owner" {
							addWidget(t, ui, &Widget{ID: inner.ID, Kind: CarouselKind, Bounds: Rect{W: 200, H: 120}})
						}
					case "remove-target", "replace-target":
						_ = ui.Remove(target.ID)
						if mode == "replace-target" {
							addWidget(t, ui, &Widget{ID: target.ID, Kind: ButtonKind, Bounds: Rect{400, 300, 80, 32}})
						}
					case "redirect":
						ui.FocusWidget("outside")
					}
				}
				return true
			}
			if ui.FocusWidget(target.ID) {
				t.Fatal("focus request survived cancellation removing/replacing/redirecting its original target")
			}
			if cancels != 1 || ui.carouselDrag != nil || inner.Carousel.Index != 0 || ui.focused == target.ID {
				t.Fatalf("cancel callback left stale nested traversal/focus: cancels=%d inner=%d focus=%q", cancels, inner.Carousel.Index, ui.focused)
			}
			if mode == "redirect" && ui.focused != "outside" {
				t.Fatal("cancellation callback focus redirect was overwritten")
			}
		})
	}
}

func TestCarouselDragLayoutRemeasuresAfterCancelCallback(t *testing.T) {
	ui, button := carouselDragButtonFixture(t)
	ui.PointerDown(200, 140)
	button.OnPointer = func(e PointerEvent) bool {
		if e.Phase == PointerCancel {
			ui.byID["carousel"].Bounds.W = 400
			addWidget(t, ui, &Widget{ID: "fourth", Kind: FlexKind, Parent: "carousel"})
		}
		return true
	}
	ui.byID["carousel"].Bounds.W = 350 // Invalidate the pending gesture during layout.
	_ = ui.Layout(Rect{W: 500, H: 400})
	if ui.carouselDrag != nil || ui.byID["first"].Bounds.W != 400 || ui.byID["fourth"].Bounds != (Rect{1248, 0, 400, 180}) {
		t.Fatalf("layout retained pre-callback geometry: first=%+v fourth=%+v", ui.byID["first"].Bounds, ui.byID["fourth"].Bounds)
	}
}

func TestCarouselDragAncestorFocusCancelsBeforeCollectingPath(t *testing.T) {
	for _, replace := range []bool{false, true} {
		t.Run(fmt.Sprint(replace), func(t *testing.T) {
			ui := carouselFixture(t, nil)
			addWidget(t, ui, &Widget{ID: "inner", Kind: CarouselKind, Parent: "first", Bounds: Rect{10, 60, 200, 100}})
			addWidget(t, ui, &Widget{ID: "inner-slide", Kind: FlexKind, Parent: "inner"})
			pressed := &Widget{ID: "inner-button", Kind: ButtonKind, Parent: "inner-slide", Bounds: Rect{10, 10, 120, 40}}
			target := &Widget{ID: "outer-target", Kind: ButtonKind, Parent: "second", Bounds: Rect{10, 10, 100, 32}}
			addWidget(t, ui, pressed)
			addWidget(t, ui, target)
			_ = ui.Layout(Rect{W: 500, H: 400})
			bounds := ui.worldBounds(pressed)
			ui.PointerDown(bounds.X+20, bounds.Y+20)
			if ui.carouselDrag == nil || ui.carouselDrag.owner != "inner" {
				t.Fatal("fixture did not capture nested gesture")
			}
			cancels := 0
			pressed.OnPointer = func(e PointerEvent) bool {
				if e.Phase == PointerCancel {
					cancels++
					_ = ui.Remove(target.ID)
					if replace {
						addWidget(t, ui, &Widget{ID: target.ID, Kind: ButtonKind, Bounds: Rect{400, 300, 100, 32}})
					}
				}
				return true
			}
			if ui.FocusWidget(target.ID) {
				t.Fatal("ancestor reveal focused removed/replaced target after nested cancel")
			}
			if cancels != 1 || ui.carouselDrag != nil || ui.focused == target.ID || ui.byID["carousel"].Carousel.Index != 0 {
				t.Fatalf("nested cancellation occurred after ancestor traversal: cancels=%d focus=%s", cancels, ui.focused)
			}
		})
	}
}

func TestCarouselDragCancellationPreservesCallbackNavigation(t *testing.T) {
	for _, mode := range []string{"escape", "layout"} {
		t.Run(mode, func(t *testing.T) {
			ui, button := carouselDragButtonFixture(t)
			ui.PointerDown(200, 140)
			cancels := 0
			button.OnPointer = func(e PointerEvent) bool {
				if e.Phase == PointerCancel {
					cancels++
					_ = ui.ScrollCarouselTo("carousel", 1)
				}
				return true
			}
			if mode == "escape" {
				ui.KeyDown(KeyEscape, false)
			} else {
				ui.byID["carousel"].Bounds.W = 350
				_ = ui.Layout(Rect{W: 500, H: 400})
			}
			owner := ui.byID["carousel"]
			if cancels != 1 || owner.carouselMotion == nil || owner.Carousel.Index != 1 || ui.carouselDrag != nil {
				t.Fatalf("cancellation erased callback navigation: cancels=%d motion=%v index=%d", cancels, owner.carouselMotion, owner.Carousel.Index)
			}
			before := ui.byID["first"].Bounds.X
			stepCarouselSeconds(ui, .1)
			if ui.byID["first"].Bounds.X >= before {
				t.Fatal("callback navigation did not advance")
			}
		})
	}
}

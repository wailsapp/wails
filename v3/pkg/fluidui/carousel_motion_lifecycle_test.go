package fluidui

import (
	"fmt"
	"math"
	"testing"
)

func TestCarouselMotionStartsAtPaintedPosition(t *testing.T) {
	ui := carouselFixture(t, nil)
	before := ui.byID["first"].Bounds
	if err := ui.CarouselNext("carousel"); err != nil {
		t.Fatal(err)
	}
	if ui.byID["carousel"].Carousel.Index != 1 {
		t.Fatal("selection did not change immediately")
	}
	if got := ui.byID["first"].Bounds; got != before {
		t.Fatalf("navigation jumped before animation clock advanced: got %+v, want %+v", got, before)
	}
}

func stepCarouselSeconds(ui *UI, seconds float64) bool {
	ui.AnimationTime = seconds
	return ui.StepEffects()
}

func TestCarouselMotionCadenceAndSettling(t *testing.T) {
	var halfway float64
	for _, hz := range []int{30, 60, 120} {
		t.Run(fmt.Sprint(hz), func(t *testing.T) {
			ui := carouselFixture(t, nil)
			_ = ui.CarouselNext("carousel")
			for frame := 1; frame <= hz/2; frame++ {
				stepCarouselSeconds(ui, float64(frame)/float64(hz))
			}
			got := ui.byID["first"].Bounds.X
			if hz == 30 {
				halfway = got
			} else if math.Abs(got-halfway) > 1e-8 {
				t.Fatalf("cadence position=%g, want %g", got, halfway)
			}
			if got >= 0 || got <= -316 {
				t.Fatalf("expected intermediate position, got %g", got)
			}
			before := ui.byID["first"].Bounds
			ui.StepEffects()
			if ui.byID["first"].Bounds != before {
				t.Fatal("same animation time advanced physics twice")
			}
			for frame := hz/2 + 1; frame <= hz*5; frame++ {
				stepCarouselSeconds(ui, float64(frame)/float64(hz))
			}
			if ui.byID["carousel"].carouselMotion != nil || ui.byID["second"].Bounds.X != 0 {
				t.Fatal("motion did not settle at exact selected snap")
			}
			if stepCarouselSeconds(ui, 6) {
				t.Fatal("settled carousel kept invalidating")
			}
		})
	}
}

func TestCarouselMotionImmediateInterruptions(t *testing.T) {
	for _, mode := range []string{"same-index", "local-reduced", "global-reduced", "same-focus", "new-focus", "root-focus"} {
		t.Run(mode, func(t *testing.T) {
			ui := carouselFixture(t, nil)
			addWidget(t, ui, &Widget{ID: "input", Kind: InputKind, Parent: "first", Bounds: Rect{W: 100, H: 36}, Text: "kept"})
			addWidget(t, ui, &Widget{ID: "last", Kind: ButtonKind, Parent: "third", Bounds: Rect{W: 100, H: 36}})
			ui.FocusWidget("input")
			focusEvents := 0
			ui.byID["input"].OnEvent = func(e Event) {
				if e.Type == Focus || e.Type == Blur {
					focusEvents++
				}
			}
			_ = ui.CarouselNext("carousel")
			stepCarouselSeconds(ui, .05)
			w := ui.byID["carousel"]
			wantIndex := 1
			switch mode {
			case "same-index":
				_ = ui.SetCarouselIndex(w.ID, 1)
			case "local-reduced":
				w.Carousel.ReducedMotion = true
				ui.StepEffects()
			case "global-reduced":
				ui.ReducedMotion = true
				ui.StepEffects()
			case "same-focus":
				if !ui.FocusWidget("input") {
					t.Fatal("same focus rejected")
				}
				wantIndex = 0
			case "new-focus":
				if !ui.FocusWidget("last") {
					t.Fatal("new focus rejected")
				}
				wantIndex = 2
			case "root-focus":
				if !ui.FocusWidget(w.ID) {
					t.Fatal("root focus rejected")
				}
			}
			if w.carouselMotion != nil || w.Carousel.Index != wantIndex {
				t.Fatalf("interruption left motion=%+v index=%d", w.carouselMotion, w.Carousel.Index)
			}
			want := -316 * float64(wantIndex)
			if ui.byID["first"].Bounds.X != want {
				t.Fatalf("interruption position=%g want %g", ui.byID["first"].Bounds.X, want)
			}
			if mode == "same-focus" && focusEvents != 0 {
				t.Fatal("same focus generated duplicate blur/focus events")
			}
			if ui.byID["input"].Text != "kept" {
				t.Fatal("interruption lost input state")
			}
			if mode == "local-reduced" || mode == "global-reduced" {
				_ = ui.CarouselPrevious(w.ID)
				if w.carouselMotion != nil || ui.byID["first"].Bounds.X != 0 {
					t.Fatal("reduced motion started another spring")
				}
			}
		})
	}
}

func TestCarouselMotionClockDiscontinuities(t *testing.T) {
	for _, invalid := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		ui := carouselFixture(t, nil)
		ui.AnimationTime = invalid
		_ = ui.CarouselNext("carousel")
		if ui.byID["carousel"].carouselMotion != nil || ui.byID["second"].Bounds.X != 0 {
			t.Fatal("invalid clock seeded a trajectory")
		}
		ui.AnimationTime = 0
		_ = ui.CarouselPrevious("carousel")
		stepCarouselSeconds(ui, .1)
		if !finite(ui.byID["first"].Bounds.X) || ui.byID["carousel"].carouselMotion == nil {
			t.Fatal("valid clock could not recover")
		}
	}
	ui := carouselFixture(t, nil)
	_ = ui.CarouselNext("carousel")
	stepCarouselSeconds(ui, .2)
	before := ui.byID["first"].Bounds
	stepCarouselSeconds(ui, .1)
	if ui.byID["first"].Bounds != before {
		t.Fatal("rewind jumped the painted position")
	}
	stepCarouselSeconds(ui, 36000)
	if ui.byID["carousel"].carouselMotion != nil || ui.byID["second"].Bounds.X != 0 {
		t.Fatal("long pause did not settle")
	}
}

func TestCarouselMotionReflowCancelsTrajectory(t *testing.T) {
	mutations := map[string]func(*UI){
		"resize":   func(ui *UI) { ui.byID["carousel"].Bounds.W = 200 },
		"vertical": func(ui *UI) { ui.byID["carousel"].Carousel.Vertical = true },
		"gap":      func(ui *UI) { ui.byID["carousel"].Carousel.Gap = 32 },
		"basis":    func(ui *UI) { ui.byID["first"].Flex = &FlexStyle{Basis: Percent(50)} },
		"hidden":   func(ui *UI) { ui.byID["first"].Hidden = true },
		"remove":   func(ui *UI) { _ = ui.Remove("first") },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			ui := carouselFixture(t, nil)
			_ = ui.CarouselNext("carousel")
			stepCarouselSeconds(ui, .1)
			mutate(ui)
			_ = ui.Layout(Rect{W: 500, H: 400})
			w := ui.byID["carousel"]
			if w.carouselMotion != nil {
				t.Fatal("changed geometry retained old trajectory")
			}
			g := ui.carouselGeometry(w)
			if got := ui.carouselOffset(w, g); got != g.offset(w.Carousel.Index, 0) {
				t.Fatal("reflow did not use selected snap")
			}
		})
	}
}

func TestCarouselMotionDragStartsAtPaintedPosition(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprint(vertical), func(t *testing.T) {
			ui := carouselFixture(t, &CarouselOptions{Vertical: vertical})
			_ = ui.CarouselNext("carousel")
			stepCarouselSeconds(ui, .1)
			before := ui.byID["first"].Bounds
			ui.PointerDown(260, 150)
			drag := ui.carouselDrag
			if drag == nil || ui.byID["first"].Bounds != before {
				t.Fatal("grabbing motion teleported painted geometry")
			}
			target := drag.motion.target
			x, y := 230., 150.
			if vertical {
				x, y = 260, 120
			}
			ui.PointerMove(x, y)
			if math.Abs(drag.motion.target-target+30) > 1e-8 {
				t.Fatal("pointer delta did not retarget the grabbed spring")
			}
			stepCarouselSeconds(ui, .15)
			before = ui.byID["first"].Bounds
			ui.PointerUp(x, y)
			if ui.carouselDrag != nil || ui.byID["carousel"].carouselMotion == nil || ui.byID["first"].Bounds != before {
				t.Fatal("release teleported geometry or lost settling")
			}
		})
	}
}

func TestCarouselMotionOwnsSlidePresentation(t *testing.T) {
	ui := carouselFixture(t, nil)
	ui.Motion = DefaultMotion()
	ui.StepEffects()
	_ = ui.CarouselNext("carousel")
	stepCarouselSeconds(ui, .1)
	slide := ui.byID["first"]
	if ui.presentationBounds(slide) != slide.Bounds {
		t.Fatal("generic layout effect retweened spring geometry")
	}
	owner := ui.byID["carousel"]
	if ui.layoutTransition(owner).Duration == 0 || ui.layoutTransition(ui.byID["first-label"]).Duration == 0 {
		t.Fatal("carousel suppressed owner/descendant transitions")
	}
	_ = ui.SetCarouselIndex(owner.ID, 1)
	ui.StepEffects()
	if ui.presentationBounds(slide) != slide.Bounds {
		t.Fatal("immediate interruption retweened slide geometry")
	}
}

func TestCarouselMotionSameFocusKeepsKeyboardHooks(t *testing.T) {
	ui := carouselFixture(t, nil)
	button := &Widget{ID: "button", Parent: "first", Kind: ButtonKind, Bounds: Rect{W: 100, H: 36}, Tooltip: "Help"}
	addWidget(t, ui, button)
	ui.setFocus(button, false)
	_ = ui.CarouselNext("carousel")
	events := 0
	button.OnEvent = func(e Event) {
		if e.Type == Focus || e.Type == Blur {
			events++
		}
	}
	if !ui.FocusWidget(button.ID) || !ui.focusVisible || events != 0 {
		t.Fatalf("same-ID focus lost keyboard hooks or repeated events: visible=%t events=%d", ui.focusVisible, events)
	}
	if ui.tooltipOwner() != button {
		t.Fatal("same-ID keyboard focus did not restore tooltip ownership")
	}
}

func TestCarouselMotionPopupDismissalFollowsPaintedVisibility(t *testing.T) {
	for _, jump := range []bool{false, true} {
		t.Run(fmt.Sprint(jump), func(t *testing.T) {
			ui := carouselFixture(t, nil)
			trigger := &Widget{ID: "menu", Parent: "first", Kind: DropdownKind, Bounds: Rect{W: 100, H: 36}, Options: []SelectOption{{Value: "one", Label: "One"}}}
			addWidget(t, ui, trigger)
			_ = ui.OpenMenu(trigger.ID)
			changes, closed := 0, 0
			ui.OnEvent = func(e Event) {
				if e.ID == "carousel" && e.Type == Change {
					changes++
				}
				if e.ID == trigger.ID && e.Type == OpenChange && e.Value == false {
					closed++
				}
			}
			_ = ui.CarouselNext("carousel")
			if ui.selectMenu == nil || closed != 0 || changes != 1 {
				t.Fatal("selected index dismissed a still-visible popup")
			}
			stepCarouselSeconds(ui, .05)
			if ui.selectMenu == nil || ui.byID["carousel"].carouselMotion == nil {
				t.Fatal("visible popup cancelled spring or closed early")
			}
			if jump {
				_ = ui.SetCarouselIndex("carousel", 1)
			} else {
				for frame := 4; frame < 240; frame++ {
					stepCarouselSeconds(ui, float64(frame)/60)
				}
			}
			if ui.selectMenu != nil || closed != 1 || changes != 1 || ui.focused != "carousel" {
				t.Fatalf("offscreen popup cleanup: closed=%d changes=%d focus=%q", closed, changes, ui.focused)
			}
		})
	}
}

func TestCarouselMotionCallbackSkipsRemovedOrReplacedOwners(t *testing.T) {
	for _, replace := range []bool{false, true} {
		t.Run(fmt.Sprint(replace), func(t *testing.T) {
			ui := carouselFixture(t, nil)
			addWidget(t, ui, &Widget{ID: "other", Kind: CarouselKind, Bounds: Rect{400, 60, 300, 180}})
			for _, id := range []string{"other-first", "other-last"} {
				addWidget(t, ui, &Widget{ID: id, Parent: "other", Kind: FlexKind})
			}
			_ = ui.Layout(Rect{W: 760, H: 400})
			trigger := &Widget{ID: "menu", Parent: "first", Kind: DropdownKind, Bounds: Rect{W: 100, H: 36}, Options: []SelectOption{{Value: "one", Label: "One"}}}
			addWidget(t, ui, trigger)
			_ = ui.OpenMenu(trigger.ID)
			_ = ui.CarouselNext("carousel")
			_ = ui.CarouselNext("other")
			old := ui.byID["other"]
			oldMotion := old.carouselMotion
			last := oldMotion.last
			closed := 0
			trigger.OnEvent = func(e Event) {
				if e.Type == OpenChange && e.Value == false {
					closed++
					_ = ui.Remove("other")
					if replace {
						addWidget(t, ui, &Widget{ID: "other", Kind: CarouselKind, Bounds: Rect{400, 60, 300, 180}})
					}
				}
			}
			stepCarouselSeconds(ui, 2) // long-pause snap closes first popup before visiting other.
			if closed != 1 || oldMotion.last != last {
				t.Fatalf("removed owner stepped after callback: closed=%d last=%g", closed, oldMotion.last)
			}
			if current := ui.byID["other"]; replace && (current == old || current.carouselMotion != nil) {
				t.Fatal("replacement inherited stale motion")
			}
		})
	}
}

func TestCarouselMotionNavigationCallbackRedirectAndClone(t *testing.T) {
	ui := carouselFixture(t, nil)
	w := ui.byID["carousel"]
	changes := 0
	w.OnEvent = func(e Event) {
		if e.Type == Change {
			changes++
			if e.Value.(CarouselState).Index == 1 {
				_ = ui.SetCarouselIndex(w.ID, 2)
			}
		}
	}
	_ = ui.CarouselNext(w.ID)
	if changes != 2 || w.Carousel.Index != 2 || w.carouselMotion != nil || ui.byID["third"].Bounds.X != 0 {
		t.Fatal("callback redirect was overwritten by motion")
	}
	w.OnEvent = nil
	_ = ui.CarouselPrevious(w.ID)
	copy := cloneEditWidget(w)
	if copy.carouselMotion == nil || copy.carouselMotion == w.carouselMotion {
		t.Fatal("edit clone shares mutable spring")
	}
	original := *w.carouselMotion
	copy.carouselMotion.advance(.2, false)
	if w.carouselMotion.location != original.location || w.carouselMotion.last != original.last {
		t.Fatal("staged edit mutated live motion")
	}
	if err := ui.Remove(w.ID); err != nil {
		t.Fatal(err)
	}
	if stepCarouselSeconds(ui, 2) {
		t.Fatal("removed carousel kept invalidating")
	}
}

func TestCarouselMotionNestedTracksAdvanceOnce(t *testing.T) {
	ui := carouselFixture(t, nil)
	inner := &Widget{ID: "inner", Parent: "second", Kind: CarouselKind, Bounds: Rect{10, 10, 200, 120}}
	addWidget(t, ui, inner)
	for _, id := range []string{"inner-first", "inner-last"} {
		addWidget(t, ui, &Widget{ID: id, Parent: inner.ID, Kind: FlexKind})
	}
	_ = ui.Layout(Rect{W: 500, H: 400})
	_ = ui.CarouselNext("carousel")
	_ = ui.CarouselNext(inner.ID)
	stepCarouselSeconds(ui, .1)
	outer := ui.byID["carousel"].carouselMotion
	if outer == nil || inner.carouselMotion == nil {
		t.Fatal("nested layout cancelled independent track")
	}
	// Both springs share normalised physics despite different track extents.
	if math.Abs(outer.painted/316-inner.carouselMotion.painted/216) > 1e-8 {
		t.Fatal("nested track advanced a different number of physics steps")
	}
	before := ui.byID["inner-first"].Bounds
	ui.StepEffects()
	if ui.byID["inner-first"].Bounds != before {
		t.Fatal("repeated nested step advanced track")
	}
}

package fluidui

import (
	"math"
	"testing"
)

func carouselFixture(t *testing.T, options *CarouselOptions) *UI {
	t.Helper()
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "carousel", Kind: CarouselKind, Bounds: Rect{60, 60, 300, 180}, Carousel: options})
	for _, id := range []string{"first", "second", "third"} {
		addWidget(t, ui, &Widget{ID: id, Parent: "carousel", Kind: FlexKind})
		addWidget(t, ui, &Widget{ID: id + "-label", Parent: id, Kind: LabelKind, Text: id, Bounds: Rect{W: 100, H: 24}})
	}
	if err := ui.Layout(Rect{W: 500, H: 400}); err != nil {
		t.Fatal(err)
	}
	return ui
}

func TestCarouselSelectionControlsAndEvents(t *testing.T) {
	ui := carouselFixture(t, nil)
	previous, next := ui.byID["carousel::previous"], ui.byID["carousel::next"]
	if !previous.Disabled || next.Disabled {
		t.Fatal("first slide must disable Previous and enable Next")
	}
	var changes []CarouselState
	ui.OnEvent = func(e Event) {
		if e.ID == "carousel" && e.Type == Change {
			changes = append(changes, e.Value.(CarouselState))
		}
	}
	b := ui.worldBounds(next)
	ui.PointerDown(b.X+16, b.Y+16)
	ui.PointerUp(b.X+16, b.Y+16)
	state, err := ui.CarouselState("carousel")
	if err != nil || state.Index != 1 || state.Count != 3 || !state.CanPrevious || !state.CanNext {
		t.Fatalf("next button did not select middle slide: %+v, %v", state, err)
	}
	if err := ui.SetCarouselIndex("carousel", 99); err != nil {
		t.Fatal(err)
	}
	if !next.Disabled || previous.Disabled || ui.focused != "carousel" {
		t.Fatal("last slide did not update controls and move focus off disabled Next")
	}
	_ = ui.CarouselNext("carousel")
	if len(changes) != 2 || changes[1].Index != 2 {
		t.Fatalf("changes should occur only on selection: %+v", changes)
	}
	_ = ui.CarouselPrevious("carousel")
	if ui.byID["carousel"].Carousel.Index != 1 {
		t.Fatal("Previous did not navigate back")
	}
}

func TestCarouselLoopEmptyAndHiddenSlides(t *testing.T) {
	ui := carouselFixture(t, &CarouselOptions{Loop: true})
	_ = ui.CarouselPrevious("carousel")
	state, _ := ui.CarouselState("carousel")
	if state.Index != 2 || !state.CanPrevious || !state.CanNext {
		t.Fatalf("loop previous from first: %+v", state)
	}
	_ = ui.CarouselNext("carousel")
	if ui.byID["carousel"].Carousel.Index != 0 {
		t.Fatal("loop next from last did not wrap")
	}
	ui.byID["second"].Hidden = true
	_ = ui.SetCarouselIndex("carousel", 1)
	if !ui.carouselAvailable(ui.byID["third-label"]) || ui.carouselAvailable(ui.byID["second-label"]) {
		t.Fatal("hidden slide remained in navigation sequence")
	}
	ui.byID["first"].Hidden, ui.byID["third"].Hidden = true, true
	_ = ui.SetCarouselIndex("carousel", -5)
	state, _ = ui.CarouselState("carousel")
	if state != (CarouselState{Index: 0, Count: 0}) {
		t.Fatalf("empty carousel must disable both controls: %+v", state)
	}
	if _, err := ui.CarouselState("first"); err == nil {
		t.Fatal("non-carousel accepted by state API")
	}
	if err := ui.CarouselNext("missing"); err == nil {
		t.Fatal("missing carousel accepted by navigation API")
	}
}

func TestCarouselLayoutResizePreservesChildState(t *testing.T) {
	ui := carouselFixture(t, &CarouselOptions{Gap: 24})
	addWidget(t, ui, &Widget{ID: "input", Parent: "second", Kind: InputKind, Text: "retained", Bounds: Rect{W: 100, H: 36}})
	_ = ui.SetCarouselIndex("carousel", 1)
	for _, size := range []Rect{{W: 260, H: 150}, {W: 400, H: 240}, {W: 180, H: 100}} {
		ui.byID["carousel"].Bounds.W, ui.byID["carousel"].Bounds.H = size.W, size.H
		if err := ui.Layout(Rect{W: 700, H: 500}); err != nil {
			t.Fatal(err)
		}
		if got := ui.byID["second"].Bounds; got != size {
			t.Fatalf("selected slide did not fill resized viewport: %+v != %+v", got, size)
		}
		if got := ui.byID["first"].Bounds.X; got != -(size.W + 24) {
			t.Fatalf("wrong previous slide offset after resizing: %v", got)
		}
		if ui.byID["input"].Text != "retained" {
			t.Fatal("resizing replaced child state")
		}
	}
}

func TestCarouselKeyboardRetainsInputEditingAndRevealsOffscreenSlides(t *testing.T) {
	ui := carouselFixture(t, &CarouselOptions{ReducedMotion: true})
	addWidget(t, ui, &Widget{ID: "first-input", Parent: "first", Kind: InputKind, Text: "abc", Bounds: Rect{W: 120, H: 36}})
	addWidget(t, ui, &Widget{ID: "second-input", Parent: "second", Kind: InputKind, Text: "def", Bounds: Rect{W: 120, H: 36}})
	_ = ui.Layout(Rect{W: 500, H: 400})
	input := ui.byID["first-input"]
	ui.setFocus(input, true)
	ui.KeyDown(KeyLeft, false)
	if input.cursor != 2 || ui.byID["carousel"].Carousel.Index != 0 {
		t.Fatal("carousel stole cursor movement from text input")
	}
	if !ui.tabStop(ui.byID["second-input"]) {
		t.Fatal("off-screen slide input was excluded from keyboard reveal")
	}
	_ = ui.CarouselNext("carousel")
	if ui.focused != "carousel" || !ui.tabStop(input) || !ui.tabStop(ui.byID["second-input"]) {
		t.Fatal("slide change did not transfer focus away from outgoing slide")
	}
	ui.KeyDown(KeyEnd, false)
	if ui.byID["carousel"].Carousel.Index != 2 {
		t.Fatal("End did not select final slide")
	}
	ui.KeyDown(KeyHome, false)
	ui.KeyDown(KeyRight, false)
	if ui.byID["carousel"].Carousel.Index != 1 {
		t.Fatal("carousel did not respond to Home and Right")
	}
}

func TestCarouselSwipeThresholdCancellationAndBoundaries(t *testing.T) {
	ui := carouselFixture(t, &CarouselOptions{ReducedMotion: true})
	ui.PointerDown(260, 150)
	ui.PointerMove(235, 150)
	if ui.byID["first"].Bounds.X != -25 {
		t.Fatal("slide did not follow active pointer")
	}
	ui.AnimationTime = .3 // Held release has no residual velocity.
	ui.PointerUp(235, 150)
	if ui.byID["carousel"].Carousel.Index != 0 || ui.byID["first"].Bounds.X != 0 {
		t.Fatal("short swipe did not snap back")
	}
	ui.PointerDown(260, 150)
	ui.AnimationTime = .35
	ui.PointerMove(150, 150)
	ui.PointerUp(150, 150)
	if ui.byID["carousel"].Carousel.Index != 1 || ui.byID["second"].Bounds.X != 0 {
		t.Fatal("long swipe did not select next slide")
	}
	ui.PointerDown(160, 150)
	ui.PointerMove(280, 150)
	ui.CancelPointer()
	ui.PointerUp(280, 150)
	if ui.byID["carousel"].Carousel.Index != 1 || ui.byID["second"].Bounds.X != 0 {
		t.Fatal("cancelled swipe changed index or retained translation")
	}
	_ = ui.SetCarouselIndex("carousel", 0)
	ui.PointerDown(160, 150)
	ui.PointerMove(400, 150)
	ui.PointerUp(400, 150)
	if ui.byID["carousel"].Carousel.Index != 0 {
		t.Fatal("non-looping swipe escaped start boundary")
	}
}

func TestCarouselVerticalSwipeAndArrowKeys(t *testing.T) {
	ui := carouselFixture(t, &CarouselOptions{Vertical: true, Loop: true, ReducedMotion: true})
	ui.PointerDown(160, 200)
	ui.PointerMove(160, 100)
	ui.PointerUp(160, 100)
	if ui.byID["carousel"].Carousel.Index != 1 || ui.byID["second"].Bounds.Y != 0 {
		t.Fatal("vertical swipe did not select next slide")
	}
	ui.KeyDown(KeyUp, false)
	if ui.byID["carousel"].Carousel.Index != 0 {
		t.Fatal("vertical Up did not select previous slide")
	}
	ui.KeyDown(KeyLeft, false)
	if ui.byID["carousel"].Carousel.Index != 0 {
		t.Fatal("horizontal key navigated vertical carousel")
	}
	b := ui.byID["carousel::next"].Bounds
	if b != (Rect{134, 196, 32, 32}) {
		t.Fatalf("vertical navigation button placement: %+v", b)
	}
}

func TestCarouselProgrammaticNavigationInterruptsSwipe(t *testing.T) {
	ui := carouselFixture(t, nil)
	ui.PointerDown(260, 150)
	ui.PointerMove(150, 150)
	_ = ui.SetCarouselIndex("carousel", 2)
	ui.PointerUp(150, 150)
	if ui.carouselDrag != nil || ui.byID["carousel"].Carousel.Index != 2 || ui.byID["third"].Bounds.X != 0 {
		t.Fatal("programmatic selection retained stale swipe capture or translation")
	}
	ui.PointerDown(260, 150)
	ui.PointerMove(330, 150)
	ui.KeyDown(KeyEscape, false)
	ui.PointerUp(330, 150)
	if ui.carouselDrag != nil || ui.byID["carousel"].Carousel.Index != 2 || ui.byID["third"].Bounds.X != 0 {
		t.Fatal("Escape did not cancel swipe")
	}
}

func TestCarouselDoesNotStealChildControlsOrDrags(t *testing.T) {
	ui := carouselFixture(t, nil)
	addWidget(t, ui, &Widget{ID: "button", Kind: ButtonKind, Parent: "first", Bounds: Rect{W: 120, H: 36}, Text: "Click"})
	addWidget(t, ui, &Widget{ID: "drag-source", Kind: LabelKind, Parent: "first", Bounds: Rect{W: 120, H: 36}, Text: "Drag", Draggable: true, DragType: "text", DragData: "payload"})
	_ = ui.Layout(Rect{W: 500, H: 400})
	clicked := false
	ui.byID["button"].OnEvent = func(e Event) { clicked = clicked || e.Type == Click }
	b := ui.worldBounds(ui.byID["button"])
	ui.PointerDown(b.X+5, b.Y+5)
	ui.PointerUp(b.X+5, b.Y+5)
	if !clicked || ui.carouselDrag != nil {
		t.Fatal("carousel swallowed a child button click")
	}
	b = ui.worldBounds(ui.byID["drag-source"])
	ui.PointerDown(b.X+5, b.Y+5)
	ui.PointerMove(b.X+20, b.Y+5)
	if _, active := ui.DragState(); !active || ui.carouselDrag != nil {
		t.Fatal("carousel swallowed widget drag-and-drop")
	}
	ui.CancelPointer()
}

func TestCarouselRejectsInactiveAndClippedChildHits(t *testing.T) {
	ui := carouselFixture(t, nil)
	// This input deliberately extends past the slide viewport. Its visible part
	// remains interactive while the clipped part cannot receive input.
	addWidget(t, ui, &Widget{ID: "wide-input", Kind: InputKind, Parent: "first", Bounds: Rect{W: 500, H: 36}, Flex: &FlexStyle{Shrink: 0, Width: Px(500), Height: Px(36)}})
	addWidget(t, ui, &Widget{ID: "offscreen-input", Kind: InputKind, Parent: "second", Bounds: Rect{W: 100, H: 36}})
	_ = ui.Layout(Rect{W: 700, H: 400})
	w := ui.byID["wide-input"]
	b := ui.worldBounds(w)
	if !ui.pointVisible(w, 350, b.Y+5) || ui.pointVisible(w, 400, b.Y+5) {
		t.Fatal("carousel clipping did not constrain child pointer visibility")
	}
	w = ui.byID["offscreen-input"]
	b = ui.worldBounds(w)
	if ui.available(w) || ui.hit(b.X+5, b.Y+5) == w {
		t.Fatal("inactive slide received pointer input")
	}
}

func TestCarouselOptionValidation(t *testing.T) {
	for _, options := range []*CarouselOptions{{Gap: -1}, {Gap: math.NaN()}, {Gap: math.Inf(1)}, {Index: -1}} {
		ui := NewUI()
		if err := ui.Add(&Widget{ID: "bad", Kind: CarouselKind, Carousel: options}); err == nil {
			t.Fatalf("invalid options accepted: %+v", options)
		}
	}
}

func TestCarouselNavigationDismissesOutgoingSelectAndMenu(t *testing.T) {
	for _, kind := range []Kind{SelectKind, DropdownKind} {
		t.Run(string(kind), func(t *testing.T) {
			ui := carouselFixture(t, &CarouselOptions{ReducedMotion: true})
			trigger := &Widget{ID: "chooser", Kind: kind, Parent: "first", Choice: "kept", Options: []SelectOption{{Value: "kept", Label: "Kept"}, {Value: "other", Label: "Other"}}, Bounds: Rect{W: 160, H: 36}}
			addWidget(t, ui, trigger)
			closed := 0
			trigger.OnEvent = func(e Event) {
				if e.Type == OpenChange && e.Value == false {
					closed++
				}
			}
			ui.openSelect(trigger)
			_ = ui.CarouselNext("carousel")
			if ui.selectMenu != nil || closed != 1 || trigger.Choice != "kept" || ui.focused != "carousel" {
				t.Fatalf("outgoing popup not dismissed cleanly: menu=%+v closed=%d choice=%q focus=%q", ui.selectMenu, closed, trigger.Choice, ui.focused)
			}
		})
	}
}

func addCarouselPopup(t *testing.T, ui *UI, id string) {
	t.Helper()
	addWidget(t, ui, &Widget{ID: id, Kind: PopoverKind, Bounds: Rect{380, 20, 200, 160}})
	addWidget(t, ui, &Widget{ID: id + "-button", Kind: ButtonKind, Parent: id, Bounds: Rect{12, 12, 100, 36}, Text: "Continue"})
}

func TestCarouselNavigationDismissesOutgoingPortalChain(t *testing.T) {
	ui := carouselFixture(t, &CarouselOptions{ReducedMotion: true})
	addWidget(t, ui, &Widget{ID: "trigger", Kind: ButtonKind, Parent: "first", Trigger: "popover", Bounds: Rect{W: 100, H: 36}})
	addCarouselPopup(t, ui, "unrelated")
	addCarouselPopup(t, ui, "popover")
	addCarouselPopup(t, ui, "nested")
	_ = ui.OpenOverlay("unrelated")
	ui.setFocus(ui.byID["trigger"], true)
	_ = ui.OpenOverlay("popover")
	_ = ui.OpenOverlay("nested")
	if ui.focused != "nested-button" {
		t.Fatal("fixture did not focus nested portal")
	}
	var closed []string
	ui.OnEvent = func(e Event) {
		if e.Type == OpenChange && e.Value == false {
			closed = append(closed, e.ID)
		}
	}
	_ = ui.CarouselNext("carousel")
	if ui.byID["popover"].Open || ui.byID["nested"].Open || ui.byID["unrelated"].Open {
		t.Fatal("navigation must close the outgoing portal chain without reopening a dismissed popover")
	}
	if len(closed) != 2 || closed[0] != "nested" || closed[1] != "popover" || ui.focused != "carousel" {
		t.Fatalf("wrong closing order or focus: closed=%v focus=%q", closed, ui.focused)
	}
}

func TestCarouselNavigationPreservesUnrelatedPopupAndFocus(t *testing.T) {
	ui := carouselFixture(t, &CarouselOptions{ReducedMotion: true})
	addWidget(t, ui, &Widget{ID: "trigger", Kind: ButtonKind, Parent: "first", Bounds: Rect{W: 100, H: 36}})
	addWidget(t, ui, &Widget{ID: "outside", Kind: ButtonKind, Bounds: Rect{400, 300, 100, 36}})
	addCarouselPopup(t, ui, "outgoing")
	addCarouselPopup(t, ui, "unrelated")
	addWidget(t, ui, &Widget{ID: "unrelated-select", Kind: SelectKind, Parent: "unrelated", Options: []SelectOption{{Label: "One", Value: "one"}}, Bounds: Rect{12, 70, 100, 36}})
	ui.setFocus(ui.byID["trigger"], true)
	_ = ui.OpenOverlay("outgoing")
	ui.setFocus(ui.byID["outside"], true)
	_ = ui.OpenOverlay("unrelated")
	_ = ui.OpenSelect("unrelated-select")
	_ = ui.CarouselNext("carousel")
	if ui.byID["outgoing"].Open || !ui.byID["unrelated"].Open || ui.selectMenu == nil || ui.selectMenu.owner != "unrelated-select" || ui.focused != "unrelated-select" {
		t.Fatalf("navigation disturbed unrelated popup state: outgoing=%v unrelated=%v menu=%+v focus=%q", ui.byID["outgoing"].Open, ui.byID["unrelated"].Open, ui.selectMenu, ui.focused)
	}
}

func TestCarouselKeyboardNavigationDismissesParentedPopover(t *testing.T) {
	ui := carouselFixture(t, &CarouselOptions{ReducedMotion: true})
	addWidget(t, ui, &Widget{ID: "parented-popup", Kind: PopoverKind, Parent: "first", Bounds: Rect{20, 20, 200, 100}})
	_ = ui.OpenOverlay("parented-popup")
	ui.setFocus(ui.byID["carousel"], true)
	ui.KeyDown(KeyRight, false)
	if ui.byID["parented-popup"].Open || ui.focused != "carousel" || ui.byID["carousel"].Carousel.Index != 1 {
		t.Fatal("keyboard navigation left outgoing parented popover open or lost focus")
	}
}

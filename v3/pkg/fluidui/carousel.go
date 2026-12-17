package fluidui

import (
	"fmt"
)

// CarouselOptions configures a carousel's direct children as retained slides.
// Bounds describes the clipped slide viewport. The standard 32px navigation
// buttons sit 16px outside it; reserve 48px on either side in surrounding layout.
// Gap defaults to 16 logical pixels. A slide's FlexStyle.Basis controls its slot
// size including the gap; auto fills the viewport. Percent(50) fits two slides.
// Index is a zero-based snap position; contained ends may combine several slides.
// Slides retain their widget state when navigation or resizing moves them.
// Mouse drags use a spring with velocity-based settling. Navigation buttons,
// keys and ScrollCarouselTo animate unless ReducedMotion is set locally or on UI.
// Reduced motion tracks pointer moves and settles immediately. Autoplay is absent.
type CarouselOptions struct {
	Vertical, Loop, HideControls bool
	ReducedMotion                bool
	Gap                          float64
	Index                        int
	Align                        CarouselAlign
}

// CarouselState describes the current snap index, snap count and navigation
// availability. Count may be less than the number of slides when several fit.
// Carousel Change events carry this value after the selected slide changes.
type CarouselState struct {
	Index, Count         int
	CanPrevious, CanNext bool
}

func carouselGap(w *Widget) float64 {
	if w.Carousel.Gap == 0 {
		return 16
	}
	return w.Carousel.Gap
}

func validateCarousel(w *Widget) error {
	if w.Carousel != nil && (!finite(w.Carousel.Gap) || w.Carousel.Gap < 0 || w.Carousel.Index < 0) {
		return fmt.Errorf("carousel requires finite non-negative Gap and Index")
	}
	if w.Carousel != nil && w.Carousel.Align > CarouselEnd {
		return fmt.Errorf("carousel requires a valid Align")
	}
	return nil
}

func (ui *UI) initCarousel(w *Widget) error {
	if w.Carousel == nil {
		w.Carousel = &CarouselOptions{}
	}
	for _, direction := range []int{-1, 1} {
		label := "Next slide"
		if direction < 0 {
			label = "Previous slide"
		}
		step := direction
		button := &Widget{ID: carouselControlID(w, step), Parent: w.ID, Kind: ButtonKind, Text: label, Variant: Outline,
			Bounds: Rect{W: 32, H: 32}, Hidden: w.Carousel.HideControls}
		button.OnEvent = func(e Event) {
			if e.Type == Click {
				_ = ui.scrollCarouselTo(w.ID, w.Carousel.Index+step, -step)
			}
		}
		if err := ui.Add(button); err != nil {
			return err
		}
	}
	return nil
}

func carouselControlID(w *Widget, direction int) string {
	if direction < 0 {
		return w.ID + "::previous"
	}
	return w.ID + "::next"
}

func (ui *UI) carouselControl(w *Widget) bool {
	p := ui.byID[w.Parent]
	return p != nil && p.Kind == CarouselKind && (w.ID == carouselControlID(p, -1) || w.ID == carouselControlID(p, 1))
}

func (ui *UI) carouselSlides(w *Widget) []*Widget {
	var slides []*Widget
	for _, child := range ui.children(w.ID) {
		if !child.Hidden && !ui.carouselControl(child) {
			slides = append(slides, child)
		}
	}
	return slides
}

func carouselIndex(index, count int, loop bool) int {
	if count <= 0 {
		return 0
	}
	if loop {
		return (index%count + count) % count
	}
	return min(max(0, index), count-1)
}

func (ui *UI) carouselState(w *Widget) CarouselState {
	return carouselStateFor(w, ui.carouselGeometry(w))
}

func carouselStateFor(w *Widget, g carouselGeometry) CarouselState {
	count := len(g.snaps)
	index := carouselIndex(w.Carousel.Index, count, g.loop)
	loop := g.loop && count > 1
	return CarouselState{index, count, index > 0 || loop, index < count-1 || loop}
}

func (ui *UI) carouselWidget(id string) (*Widget, error) {
	w := ui.byID[id]
	if w == nil || w.Kind != CarouselKind {
		return nil, fmt.Errorf("%q is not a carousel", id)
	}
	return w, nil
}

// CarouselState returns a carousel's current snap index and navigation bounds.
func (ui *UI) CarouselState(id string) (CarouselState, error) {
	w, err := ui.carouselWidget(id)
	if err != nil {
		return CarouselState{}, err
	}
	return ui.carouselState(w), nil
}

// SetCarouselIndex selects a snap position, clamping at either end unless the
// carousel can loop. Short content falls back to contained scrolling.
// Focus in an outgoing slide moves to the carousel so hidden controls cannot
// retain keyboard input. A focused navigation button remains focused if enabled.
// Menus and overlays opened from an outgoing slide are dismissed.
func (ui *UI) SetCarouselIndex(id string, index int) error {
	w, err := ui.carouselWidget(id)
	if err != nil {
		return err
	}
	if ui.carouselGestureWithin(w) {
		ui.cancelCarouselPointer()
		if ui.byID[id] != w {
			return nil
		}
	}
	previous := ui.carouselState(w).Index
	ui.moveCarousel(w, index)
	ui.finishCarouselNavigation(w, previous)
	return nil
}

// moveCarousel commits layout without firing callbacks or transferring focus.
// Focus navigation can reveal nested carousels before publishing any changes.

func (ui *UI) dismissCarouselPopups(carousel *Widget) {
	focus, keyboard := ui.byID[ui.focused], ui.focusVisible
	affectedFocus := ui.carouselPopupInactive(focus, carousel)
	var closing []*Widget
	for _, id := range ui.overlays {
		if popup := ui.byID[id]; ui.carouselPopupInactive(popup, carousel) {
			closing = append(closing, popup)
		}
	}
	if ui.selectMenu != nil && ui.carouselPopupInactive(ui.byID[ui.selectMenu.owner], carousel) {
		ui.CloseSelect()
	}
	if ui.byID[carousel.ID] != carousel {
		return
	}
	// Close inner portals first. CloseOverlay also handles ordinary parented
	// descendants, so already-closed entries in this snapshot are harmless.
	for i := len(closing) - 1; i >= 0; i-- {
		if ui.byID[closing[i].ID] == closing[i] {
			_ = ui.CloseOverlay(closing[i].ID)
		}
	}
	// Closing may clear an unavailable return target. Preserve another available
	// target chosen by a callback, but retain the carousel fallback for portals.
	current := ui.byID[ui.focused]
	if ui.byID[carousel.ID] != carousel || (current != nil && current != focus && ui.available(current)) {
		return
	}
	if affectedFocus && ui.available(carousel) {
		ui.setFocus(carousel, keyboard)
	} else if !affectedFocus && focus != nil && ui.available(focus) {
		ui.setFocus(focus, keyboard)
	}
}

// Reflow can move a visible neighbour offscreen without changing the snap index.
// Reconcile only after the entire layout is stable, so popup/focus callbacks
// never observe a partially resized nested carousel tree.
func (ui *UI) reconcileCarouselLayout() {
	for _, w := range append([]*Widget(nil), ui.widgets...) {
		if w == nil || w.Kind != CarouselKind || ui.byID[w.ID] != w {
			continue
		}
		ui.dismissCarouselPopups(w)
		if ui.byID[w.ID] != w {
			continue
		}
		focused := ui.byID[ui.focused]
		if focused != nil && ui.descendant(focused, w.ID) && !ui.available(focused) && ui.available(w) {
			ui.setFocus(w, ui.focusVisible)
		}
	}
}

// Portals need not be parented to their trigger. OpenOverlay records its actual
// return-focus target, allowing ownership to follow nested portals without
// closing an unrelated overlay that happens to share a potential trigger.
func (ui *UI) carouselPopupInactive(w, carousel *Widget) bool {
	for steps := 0; w != nil && steps <= len(ui.widgets); w, steps = ui.portalOwner(w), steps+1 {
		if ui.descendant(w, carousel.ID) && !ui.carouselAvailable(w) {
			return true
		}
	}
	return false
}

// CarouselNext animates to the next snap, respecting the configured end behaviour.
func (ui *UI) CarouselNext(id string) error {
	state, err := ui.CarouselState(id)
	if err != nil {
		return err
	}
	return ui.scrollCarouselTo(id, state.Index+1, -1)
}

// CarouselPrevious animates to the previous snap.
func (ui *UI) CarouselPrevious(id string) error {
	state, err := ui.CarouselState(id)
	if err != nil {
		return err
	}
	return ui.scrollCarouselTo(id, state.Index-1, 1)
}

func (ui *UI) layoutCarousel(w *Widget) {
	ui.layoutCarouselGeometry(w, ui.carouselGeometry(w))
}

func (ui *UI) layoutCarouselGeometry(w *Widget, g carouselGeometry) {
	if drag := ui.carouselDrag; drag != nil && drag.owner == w.ID && !ui.carouselDragMatches(w, drag) {
		// This layout restores the selected slide, so cancellation needs no
		// recursive layout and leaves the stale pointer-up without a click target.
		w.carouselMotion = nil
		ui.discardCarouselDrag(drag)
		if ui.byID[w.ID] != w {
			return
		}
		// PointerCancel callbacks may have changed the still-retained owner.
		g = ui.carouselGeometry(w)
	}
	w.Carousel.Index = carouselIndex(w.Carousel.Index, len(g.snaps), g.loop)
	offset := ui.carouselOffset(w, g)
	if drag := ui.carouselDrag; drag != nil && drag.owner == w.ID {
		offset = ui.carouselDragOffset(w, drag)
	}
	positions := g.positions(offset)
	for index, slide := range g.slides {
		slide.Bounds = Rect{W: w.Bounds.W, H: w.Bounds.H}
		if w.Carousel.Vertical {
			slide.Bounds.Y, slide.Bounds.H = positions[index], g.sizes[index]-g.gap
		} else {
			slide.Bounds.X, slide.Bounds.W = positions[index], g.sizes[index]-g.gap
			if g.rtl {
				slide.Bounds.X = w.Bounds.W - slide.Bounds.X - slide.Bounds.W
			}
		}
		if isFlexContainer(slide) {
			ui.layoutFlex(slide)
		} else {
			ui.layoutRoot(slide, Rect{W: slide.Bounds.W, H: slide.Bounds.H}, false)
		}
	}
	ui.layoutCarouselControls(w, carouselStateFor(w, g))
}

func (ui *UI) layoutCarouselControls(w *Widget, state CarouselState) {
	for _, direction := range []int{-1, 1} {
		button := ui.byID[carouselControlID(w, direction)]
		if button == nil {
			continue
		}
		button.Hidden = w.Carousel.HideControls
		button.Disabled = !state.CanNext
		position := w.Bounds.W + 16
		if direction < 0 {
			button.Disabled = !state.CanPrevious
			position = -48
		}
		button.Bounds = Rect{position, (w.Bounds.H - 32) / 2, 32, 32}
		if ui.carouselRTL(w) {
			button.Bounds.X = w.Bounds.W - button.Bounds.X - button.Bounds.W
		}
		if w.Carousel.Vertical {
			if direction > 0 {
				position = w.Bounds.H + 16
			}
			button.Bounds = Rect{(w.Bounds.W - 32) / 2, position, 32, 32}
		}
	}
}

// Visible slides participate in interaction. During a swipe capture remains
// with the carousel even as neighbouring slides enter the viewport.
func (ui *UI) carouselAvailable(w *Widget) bool {
	for child, depth := w, 0; child != nil && depth <= len(ui.widgets); depth++ {
		parent := ui.parentOf(child)
		if parent != nil && parent.Kind == CarouselKind && !ui.carouselControl(child) {
			if !carouselSlideVisible(parent, child) {
				return false
			}
		}
		child = parent
	}
	return true
}

func (ui *UI) carouselPointVisible(w *Widget, x, y float64) bool {
	for child, depth := w, 0; child != nil && depth <= len(ui.widgets); depth++ {
		if isOverlay(child) || sharedMorphActive(child) {
			break
		}
		parent := ui.parentOf(child)
		if parent != nil && parent.Kind == CarouselKind && !ui.carouselControl(child) && !ui.containsPoint(parent, x, y) {
			return false
		}
		child = parent
	}
	return true
}

func (ui *UI) drawCarousel(r *Renderer, w *Widget) {
	bounds := ui.worldBounds(w)
	if ui.focused == w.ID && ui.focusVisible {
		r.Border(bounds.Inset(-3), 3, 3, r.Theme.Ring)
	}
	r.clip(bounds, 0, func() {
		for _, slide := range ui.carouselSlides(w) {
			b := ui.worldBounds(slide)
			if b.X < bounds.X+bounds.W && b.X+b.W > bounds.X && b.Y < bounds.Y+bounds.H && b.Y+b.H > bounds.Y {
				ui.drawNode(r, slide)
			}
		}
	})
	for _, direction := range []int{-1, 1} {
		if button := ui.byID[carouselControlID(w, direction)]; button != nil && !button.Hidden {
			ui.drawCarouselButton(r, w, button, direction)
		}
	}
}

func (ui *UI) drawCarouselButton(r *Renderer, owner, button *Widget, direction int) {
	b := ui.worldBounds(button)
	if ui.carouselRTL(owner) {
		direction = -direction
	}
	state := State{Hovered: ui.hover == button.ID, Focused: ui.focused == button.ID && ui.focusVisible, Disabled: !ui.enabled(button)}
	r.clip(b.Inset(-8), 0, func() {
		if ui.skinPart(r, &PartPaint{Kind: PartCarouselButton, Bounds: b, State: state, NavDelta: direction, Vertical: owner.Carousel.Vertical}) {
			return
		}
		r.control(b, 16, state, func() {
			r.shadowXs(b, 16, !r.Theme.Dark)
			background, border := r.outlineButtonColors(state)
			r.box(b, 16, background, border)
			// Lucide ArrowLeft/ArrowRight, rotated for the vertical orientation.
			points := [][2]float64{{12, 19}, {5, 12}, {12, 5}}
			shaft := [][2]float64{{5, 12}, {19, 12}}
			transform := func(points [][2]float64) {
				for i := range points {
					x, y := points[i][0], points[i][1]
					if direction > 0 {
						x = 24 - x
					}
					if owner.Carousel.Vertical {
						x, y = 24-y, x
					}
					points[i] = [2]float64{b.X + 8 + x*2/3, b.Y + 8 + y*2/3}
				}
			}
			transform(points)
			transform(shaft)
			r.line(points, 4./3, r.Theme.Foreground)
			r.line(shaft, 4./3, r.Theme.Foreground)
		})
	})
}

func (ui *UI) carouselKey(key Key) bool {
	if ui.carouselDrag != nil && key == KeyEscape {
		ui.cancelCarouselPointer()
		return true
	}
	for w, depth := ui.byID[ui.focused], 0; w != nil && depth <= len(ui.widgets); w, depth = ui.byID[w.Parent], depth+1 {
		if w.Kind != CarouselKind {
			continue
		}
		previous, next := KeyLeft, KeyRight
		if w.Carousel.Vertical {
			previous, next = KeyUp, KeyDown
		} else if ui.carouselRTL(w) {
			previous, next = KeyRight, KeyLeft
		}
		index := w.Carousel.Index
		switch key {
		case previous:
			index--
		case next:
			index++
		case KeyHome:
			index = 0
		case KeyEnd:
			index = ui.carouselState(w).Count - 1
		default:
			return false
		}
		ui.focusVisible = true
		direction := 0
		if key == previous {
			direction = 1
		}
		if key == next {
			direction = -1
		}
		_ = ui.scrollCarouselTo(w.ID, index, direction)
		return true
	}
	return false
}

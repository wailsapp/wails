package fluidui

import "slices"

type carouselFocusTarget struct {
	owner, slide *Widget
}

type carouselFocusChange struct {
	owner *Widget
	state CarouselState
}

func (ui *UI) carouselFocusTargets(w *Widget) []carouselFocusTarget {
	var targets []carouselFocusTarget
	for child, depth := w, 0; child != nil && depth <= len(ui.widgets); depth++ {
		if isOverlay(child) {
			break
		}
		parent := ui.byID[child.Parent]
		if parent != nil && parent.Kind == CarouselKind && !ui.carouselControl(child) {
			targets = append(targets, carouselFocusTarget{parent, child})
		}
		child = parent
	}
	return targets
}

// Capture cancellation can invoke application code. Complete it before collecting
// the nested reveal path, then keep that layout-only phase free of callbacks.
func (ui *UI) prepareCarouselFocus(w *Widget) bool {
	drag := ui.carouselDrag
	if drag == nil {
		return true
	}
	owns := ui.carouselGestureWithin(w)
	for _, target := range ui.carouselFocusTargets(w) {
		owns = owns || ui.carouselGestureWithin(target.owner)
	}
	if !owns {
		return true
	}
	focused := ui.focused
	ui.cancelCarouselPointer()
	return ui.byID[w.ID] == w && ui.focusAvailable(w) && ui.focused == focused
}

// Reveal from the outermost carousel inward. Each outer layout may resize a
// nested carousel, so measure its snap registry only after that layout finishes.
// No callbacks run while the tree is only partially revealed.
func (ui *UI) revealCarouselFocus(w *Widget) []carouselFocusChange {
	targets := ui.carouselFocusTargets(w)
	var changed []carouselFocusChange
	for i := len(targets) - 1; i >= 0; i-- {
		target := targets[i]
		g := ui.carouselGeometry(target.owner)
		slide := slices.Index(g.slides, target.slide)
		if slide < 0 {
			continue
		}
		// Contained ends merge leading/trailing slides into their end snaps.
		// A loop retains one snap for each physical slide.
		index := carouselIndex(slide-g.trimStart, len(g.snaps), false)
		if ui.moveCarousel(target.owner, index) {
			changed = append(changed, carouselFocusChange{target.owner, ui.carouselState(target.owner)})
		}
	}
	return changed
}

func (ui *UI) publishCarouselFocus(changed []carouselFocusChange) {
	for _, change := range changed {
		carousel := change.owner
		if ui.byID[carousel.ID] != carousel || ui.carouselState(carousel) != change.state {
			continue
		}
		ui.dismissCarouselPopups(carousel)
		if ui.byID[carousel.ID] == carousel && ui.carouselState(carousel) == change.state {
			ui.emit(carousel, Change, change.state)
		}
	}
}

// moveCarousel commits layout without firing callbacks or transferring focus.
// Callers cancel pointer capture before collecting geometry or focus paths.
// Nested focus reveal finishes every layout before publishing changes.
func (ui *UI) moveCarousel(w *Widget, index int) bool {
	w.carouselMotion = nil
	g := ui.carouselGeometry(w)
	old := carouselStateFor(w, g).Index
	w.Carousel.Index = carouselIndex(index, len(g.snaps), g.loop)
	ui.layoutCarouselGeometry(w, g)
	return old != w.Carousel.Index
}

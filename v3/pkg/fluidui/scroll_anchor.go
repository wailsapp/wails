package fluidui

type resizeScrollAnchor struct {
	viewport, content *Widget
	y, offsetY        float64
}

func (ui *UI) captureResizeScrollAnchors() []resizeScrollAnchor {
	var anchors []resizeScrollAnchor
	for _, w := range ui.widgets {
		if w.Kind != ScrollAreaKind || w.ScrollArea == nil || !w.ScrollArea.AnchorOnResize || w.ScrollY == 0 || !ui.visible(w) {
			continue
		}
		view := ui.scrollViewport(w)
		if child := ui.visibleScrollAnchor(w, view, 0); child != nil {
			// Logical offset excludes rubber-band presentation, as in MessageScroller.
			y := ui.worldBounds(child).Y - view.Y + scrollVisualOffset(w).Y - w.ScrollY
			anchors = append(anchors, resizeScrollAnchor{w, child, y, w.ScrollY})
		}
	}
	return anchors
}

// Descend through visible wrappers, but keep nested viewports as a single
// anchor: their independent scroll position must not move their outer page.
func (ui *UI) visibleScrollAnchor(parent *Widget, view Rect, depth int) *Widget {
	if depth > len(ui.widgets) {
		return nil
	}
	for _, child := range ui.children(parent.ID) {
		if !ui.visible(child) || isOverlay(child) || !ui.resizableAvailable(child) || !ui.carouselAvailable(child) {
			continue
		}
		b := ui.worldBounds(child)
		if b.W <= 0 || b.H <= 0 || b.X+b.W <= view.X || b.X >= view.X+view.W || b.Y+b.H <= view.Y || b.Y >= view.Y+view.H {
			continue
		}
		if child.Kind != ScrollAreaKind {
			if inner := ui.visibleScrollAnchor(child, view, depth+1); inner != nil {
				return inner
			}
		}
		return child
	}
	return nil
}

func (ui *UI) restoreResizeScrollAnchors(anchors []resizeScrollAnchor) {
	for _, anchor := range anchors {
		w, child := anchor.viewport, anchor.content
		if ui.byID[w.ID] != w || ui.byID[child.ID] != child || !ui.visible(child) || !ui.descendant(child, w.ID) {
			continue
		}
		limits := ui.scrollLimits(w)
		// An explicit scroll from a layout callback takes priority over anchoring.
		if w.ScrollY != clamp(anchor.offsetY, 0, limits.Y) {
			continue
		}
		view := ui.scrollViewport(w)
		y := ui.worldBounds(child).Y - view.Y + scrollVisualOffset(w).Y - anchor.y
		previous := ScrollOffset{w.ScrollX, w.ScrollY}
		w.ScrollY = clamp(y, 0, limits.Y)
		if m := w.scrollMotion; m != nil {
			// Shift the destination by the same amount; reflow must not cancel a
			// gesture or replace its velocity with a programmatic scroll.
			m.y.target += w.ScrollY - previous.Y
		}
		ui.clampScroll(w)
		ui.publishScroll(w, previous)
	}
}

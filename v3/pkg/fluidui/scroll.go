package fluidui

import (
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
)

// ScrollOffset is expressed in logical content pixels.
type ScrollOffset struct{ X, Y float64 }

type scrollDrag struct {
	owner      string
	horizontal bool
	offset     float64
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func validateScrollArea(w *Widget) error {
	if err := validateScrollOptions(w); err != nil {
		return err
	}
	for _, v := range []float64{w.Bounds.W, w.Bounds.H, w.ContentWidth, w.ContentHeight, w.ScrollX, w.ScrollY} {
		if !finite(v) || v < 0 {
			return fmt.Errorf("scroll area sizes and offsets must be finite and nonnegative")
		}
	}
	if w.Bounds.W <= 2 || w.Bounds.H <= 2 {
		return fmt.Errorf("scroll area requires positive content bounds")
	}
	return nil
}

func scrollInset(w *Widget) float64 {
	if w.Variant == Outline {
		return 1
	}
	return 0
}

func (ui *UI) scrollViewport(w *Widget) Rect { return ui.worldBounds(w).Inset(scrollInset(w)) }

func (ui *UI) scrollExtent(w *Widget) (float64, float64) {
	if w.component != nil && w.component.unscrolled {
		view := ui.scrollViewport(w)
		return view.W, view.H
	}
	width, height := w.ContentWidth, w.ContentHeight
	for _, child := range ui.children(w.ID) {
		if !child.Hidden && !isOverlay(child) {
			width = max(width, child.Bounds.X+child.Bounds.W)
			height = max(height, child.Bounds.Y+child.Bounds.H+w.scrollTail)
		}
	}
	view := ui.scrollViewport(w)
	return max(width, view.W), max(height, view.H)
}

// ScrollTo scrolls the scroll area id to x, y. Call it with 0, 0 to bring a page
// back to the top when the user navigates to another item, since the area keeps its
// offset otherwise. ScrollToSmooth animates the same move. The offset is clamped to
// the content bounds, and Scroll is emitted after the state updates. Child hit
// testing and rendering use the same offsets.
func (ui *UI) ScrollTo(id string, x, y float64) error {
	return ui.scrollTo(id, x, y, nil)
}

func (ui *UI) scrollTo(id string, x, y float64, reveal *TouchActivation) error {
	w := ui.byID[id]
	if w == nil || w.Kind != ScrollAreaKind {
		return fmt.Errorf("unknown scroll area %q", id)
	}
	if !finite(x) || !finite(y) {
		return fmt.Errorf("scroll offsets must be finite")
	}
	limits := ui.scrollLimits(w)
	previous := ScrollOffset{w.ScrollX, w.ScrollY}
	w.ScrollX, w.ScrollY = clamp(x, 0, limits.X), clamp(y, 0, limits.Y)
	if m := w.scrollMotion; m != nil {
		*m = scrollMotion{x: scrollAxis{target: w.ScrollX}, y: scrollAxis{target: w.ScrollY}, published: m.published, visual: m.visual}
	}
	if ui.scrollGesture != nil && ui.scrollGesture.owner == id {
		ui.cancelScrollGesture()
	}
	if reveal != nil {
		reveal.didFocusReveal()
	}
	// Application scroll callbacks cannot inherit core reveal authorization.
	activation := ui.touchActivation
	ui.touchActivation = nil
	defer func() { ui.touchActivation = activation }()
	ui.publishScroll(w, previous)
	return nil
}

// Wheel takes logical pixel deltas: positive values scroll right/down. Discrete
// input eases towards its target; call StepScroll from the application's update.
// Use HandleScroll for precise gestures and explicit release/momentum phases.
func (ui *UI) Wheel(x, y, dx, dy float64) {
	ui.HandleScroll(ScrollInput{X: x, Y: y, DeltaX: dx, DeltaY: dy})
}

// boolIndex is 1 for true, for what is kept by axis.
func boolIndex(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (ui *UI) scrollBar(w *Widget, horizontal bool) (Rect, Rect, bool) {
	view := ui.scrollViewport(w)
	width, height := ui.scrollExtent(w)
	style := ui.scrollbarStyle(w)
	band := style.barWidth()
	bar := Rect{view.X + view.W - band, view.Y, band, view.H}
	viewport, extent, offset := view.H, height, w.ScrollY
	if horizontal {
		bar = Rect{view.X, view.Y + view.H - band, view.W, band}
		viewport, extent, offset = view.W, width, w.ScrollX
	}
	if extent <= viewport || ui.heldScrollbars[w][boolIndex(horizontal)] {
		return Rect{}, Rect{}, false
	}
	if horizontal && height > view.H {
		bar.W -= band
	}
	if !horizontal && width > view.W {
		bar.H -= band
	}
	track := bar.H - 2
	if horizontal {
		track = bar.W - 2
	}
	// Past an end the thumb shrinks by what is showing beyond the content, as NSScroller's
	// knob does: (visible - overhang) / total. The offset stays at its limit meanwhile, so
	// the thumb stays against the end it reached.
	size := min(track, max(scrollbarMinThumb, (viewport-scrollOverhang(w, horizontal))/extent*track))
	position := clamp(offset/(extent-viewport), 0, 1) * max(0, track-size)
	thick := style.thickness(ui.scrollBarHot(w, bar))
	edge := 1.0 // (from the bar's outer edge: visible bars as they always were)
	if style.Mode == ScrollbarsOverlay {
		edge = scrollbarInset
	}
	thumb := Rect{bar.X + bar.W - edge - thick, bar.Y + 1 + position, thick, size}
	if horizontal {
		thumb = Rect{bar.X + 1 + position, bar.Y + bar.H - edge - thick, size, thick}
	}
	return bar, thumb, true
}

// scrollOverhang is how far past its content scroll area w shows, along one axis.
func scrollOverhang(w *Widget, horizontal bool) float64 {
	m := w.scrollMotion
	if m == nil {
		return 0
	}
	if horizontal {
		return math.Abs(m.x.over)
	}
	return math.Abs(m.y.over)
}

// scrollBarHot reports whether the pointer is over a bar of scroll area w, or drags it.
func (ui *UI) scrollBarHot(w *Widget, bar Rect) bool {
	if d := ui.scrollDrag; d != nil {
		return d.owner == w.ID
	}
	if !ui.hasPointer {
		return false
	}
	x, y := ui.inputPoint(w, ui.pointerX, ui.pointerY)
	return bar.Contains(x, y)
}

func (ui *UI) drawScrollBars(r *Renderer, w *Widget) {
	style := ui.scrollbarStyle(w)
	alpha := ui.scrollbarAlpha(w, style)
	if alpha <= 0 {
		return
	}
	thumbColor, trackColor := style.colors(r.Theme)
	if alpha < 1 {
		thumbColor = paintcolor.WithOpacity(thumbColor, alpha)
		if trackColor != nil {
			trackColor = paintcolor.WithOpacity(trackColor, alpha)
		}
	}
	for _, horizontal := range []bool{false, true} {
		if bar, thumb, ok := ui.scrollBar(w, horizontal); ok {
			if style.Mode == ScrollbarsOverlay && trackColor != nil && ui.scrollBarHot(w, bar) {
				r.Fill(bar, 0, trackColor)
			}
			// Bound the transparent layer to the thumb instead of allocating and
			// compositing the full remaining canvas for every scrollbar each frame.
			bounds := Rect{math.Floor(thumb.X) - 1, math.Floor(thumb.Y) - 1, math.Ceil(thumb.W) + 2, math.Ceil(thumb.H) + 2}
			r.clip(bounds, 0, func() {
				r.composited(1, func() {
					if !ui.skinPart(r, &PartPaint{Kind: PartScrollThumb, Bounds: thumb, Vertical: !horizontal}) {
						r.Fill(thumb, min(thumb.W, thumb.H)/2, thumbColor)
					}
				})
			})
		}
	}
}

func (ui *UI) scrollPointerDown(x, y float64) bool {
	order := ui.paintOrder()
	for i := len(order) - 1; i >= 0; i-- {
		w := order[i]
		if w.Kind != ScrollAreaKind || !ui.available(w) || !ui.pointVisible(w, x, y) {
			continue
		}
		lx, ly := ui.inputPoint(w, x, y)
		for _, horizontal := range []bool{false, true} {
			bar, thumb, ok := ui.scrollBar(w, horizontal)
			if !ok || !bar.Contains(lx, ly) {
				continue
			}
			position, start, size := ly, thumb.Y, thumb.H
			if horizontal {
				position, start, size = lx, thumb.X, thumb.W
			}
			offset := position - start
			if !thumb.Contains(lx, ly) {
				offset = size / 2
			}
			ui.scrollDrag = &scrollDrag{w.ID, horizontal, offset}
			ui.captured = ""
			ui.setFocus(w, false)
			ui.dragScroll(x, y)
			return true
		}
	}
	return false
}

func (ui *UI) dragScroll(x, y float64) {
	d := ui.scrollDrag
	w := ui.byID[d.owner]
	if !ui.available(w) {
		ui.scrollDrag = nil
		return
	}
	bar, thumb, ok := ui.scrollBar(w, d.horizontal)
	if !ok {
		return
	}
	view := ui.scrollViewport(w)
	width, height := ui.scrollExtent(w)
	x, y = ui.inputPoint(w, x, y)
	position, start, track, viewport, extent := y, bar.Y+1, bar.H-2-thumb.H, view.H, height
	if d.horizontal {
		position, start, track, viewport, extent = x, bar.X+1, bar.W-2-thumb.W, view.W, width
	}
	if track <= 0 {
		return
	}
	value := clamp((position-start-d.offset)/track, 0, 1) * (extent - viewport)
	if d.horizontal {
		_ = ui.ScrollTo(w.ID, value, w.ScrollY)
	} else {
		_ = ui.ScrollTo(w.ID, w.ScrollX, value)
	}
}

func (ui *UI) scrollKey(w *Widget, key Key, shift bool) {
	view := ui.scrollViewport(w)
	width, height := ui.scrollExtent(w)
	x, y := w.ScrollX, w.ScrollY
	if m := w.scrollMotion; m != nil {
		x, y = m.x.target, m.y.target
	}
	switch key {
	case KeyDown:
		y += 40
	case KeyUp:
		y -= 40
	case KeyLeft:
		x -= 40
	case KeyRight:
		x += 40
	case KeyPageDown:
		y += view.H
	case KeyPageUp:
		y -= view.H
	case KeySpace:
		if shift {
			y -= view.H
		} else {
			y += view.H
		}
	case KeyHome:
		x, y = 0, 0
	case KeyEnd:
		x, y = width-view.W, height-view.H
	}
	_ = ui.ScrollToSmooth(w.ID, x, y)
}

// revealDelta moves the nearest edge into view. A target spanning both edges
// already covers the viewport; alternating edge alignment would oscillate.
func revealDelta(start, size, viewStart, viewSize float64) float64 {
	before, after := start < viewStart, start+size > viewStart+viewSize
	if before == after {
		return 0
	}
	if (before && size <= viewSize) || (after && size > viewSize) {
		return start - viewStart
	}
	return start + size - viewStart - viewSize
}

// Reveal scrolls the areas around a widget until it is in view, leaving focus where
// it is. It reports whether there is such a widget.
func (ui *UI) Reveal(id string) bool {
	w := ui.byID[id]
	if w == nil {
		return false
	}
	ui.scrollIntoView(w)
	return true
}

func (ui *UI) scrollIntoView(w *Widget) {
	if isOverlay(w) {
		return
	}
	for p, depth := ui.byID[w.Parent], 0; p != nil && depth < len(ui.widgets); p, depth = ui.byID[p.Parent], depth+1 {
		if isOverlay(p) {
			break
		}
		if p.Kind != ScrollAreaKind {
			continue
		}
		view := ui.scrollViewport(p)
		b := ui.scrollRevealBounds(w, p, view)
		x := p.ScrollX + revealDelta(b.X, b.W, view.X, view.W)
		y := p.ScrollY + revealDelta(b.Y, b.H, view.Y, view.H)
		_ = ui.scrollTo(p.ID, x, y, ui.touchActivation.focusReveal(w))
	}
}

// scrollRevealBounds includes focus decoration while preferring the control
// body when the viewport cannot fit both. Geometry is local to this scroller.
func (ui *UI) scrollRevealBounds(w, p *Widget, view Rect) Rect {
	b := ui.worldBounds(w)
	if w.Kind == CalendarKind {
		b = ui.calendarFocusBounds(w, b)
	}
	matrix := ui.widgetMatrix(w, p)
	body := transformedBounds(b, matrix)
	if ui.focusVisible && ui.focused == w.ID {
		// Built-in indicators extend up to four logical pixels outside the
		// target. Expand before transforming so scaled rings also fit.
		b = b.Inset(-4)
	}
	b = transformedBounds(b, matrix)
	// In a tight viewport prefer a fully visible control body over its ring.
	if b.W > view.W && body.W <= view.W {
		b.X, b.W = body.X, body.W
	}
	if b.H > view.H && body.H <= view.H {
		b.Y, b.H = body.Y, body.H
	}
	return b
}

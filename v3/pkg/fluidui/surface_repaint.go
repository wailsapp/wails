package fluidui

import (
	"image/color"
	"math"
)

// Repainting the rectangle of one embedded surface.
//
// A page shown in an embedded surface changes every frame while the interface around it
// does not (it scrolls, animates, plays). A frame that draws the whole interface again to
// change the pixels of one rectangle spends its time on text and boxes whose pixels are
// already where they should be.
//
// With TrackInk on, a full draw (DrawPrepared) measures the ink of every widget it draws: the
// rectangle that widget and what it holds covered. DrawSurface then repaints, on the
// picture of that draw, the rectangle of an embedded surface: it clears it to the
// background, as a full draw starts with, and walks the tree drawing in the same order the
// widgets whose ink reaches the rectangle, within a clip of it. A pixel of the rectangle is
// drawn by the same draws, in the same order, as in a full draw, so it ends up the same
// (VerifyPartial in stage.Stage compares them).
//
// That holds when the interface is what it was in the full draw (the host's side of the
// contract: see stage.Stage.PartialSurface), when nothing is painted above the tree (overlays,
// menus, a tooltip, a drag), when no draw read the target (glass), and when a widget draws
// only where its ink was measured: within its bounds, or wherever it drew in the full draw.

// surfaceNote is what a full draw learned about an embedded surface.
type surfaceNote struct {
	bounds Rect    // the world bounds it was painted in
	scale  float64 // the renderer's scale
}

type surfaceRepaint struct {
	track    bool            // TrackInk: measure the ink of the widgets a full draw draws
	ink      map[string]Rect // the ink of each widget (with its children's) in the last full draw
	notes    map[string]surfaceNote
	complete bool          // the last full draw measured ink all the way
	above    bool          // the last full draw painted something above the tree: overlays, menus, a tooltip, a drag
	reads    bool          // the last full draw read the target
	partial  *partialPaint // set while DrawSurface walks the tree
	// the wheel input of a frame: how many HandleScroll calls an embedded surface took
	// and how many went elsewhere (see TakeSurfaceInput)
	surfaceHits, surfaceWheels, otherWheels int
	// Update: the step hook of the widget it just ran reported only its surface's content
	// changing; whether the changes the last Update found were all of that kind.
	stepSurface, surfaceOnly bool
}

// TrackInk makes the full draws that follow measure the ink of the widgets they draw, which
// DrawSurface needs. It costs a measure per widget and draw.
func (ui *UI) TrackInk(on bool) { ui.repaint.track = on }

func (s *surfaceRepaint) begin() {
	if s.partial != nil {
		return
	}
	clear(s.ink)
	clear(s.notes)
	s.complete, s.above = false, true // (until the draw has been seen to the end)
}

func (s *surfaceRepaint) end(r *Renderer, above bool) {
	if s.partial != nil {
		return
	}
	s.above = above
	s.reads = r.readsTarget()
	s.complete = s.track && r.canInk()
}

// paintsAboveTree reports whether the draw that just ended painted anything over the tree:
// what the walk of DrawSurface does not paint again.
func (ui *UI) paintsAboveTree() bool {
	return ui.hasSharedMorphs() || ui.elementPick != nil || len(ui.overlays) > 0 || len(ui.guides()) > 0 || len(ui.exiting) > 0 || len(ui.menuExits) > 0 || ui.selectMenu != nil ||
		ui.drag != nil && ui.drag.active || ui.settle != nil || ui.shownTooltip != "" || ui.tooltipOwner() != nil
}

// noteSurface records, as the tree paints an embedded surface, where it was drawn.
func (ui *UI) noteSurface(r *Renderer, w *Widget) {
	if w.component == nil || !w.component.surface || ui.repaint.partial != nil {
		return
	}
	if ui.repaint.notes == nil {
		ui.repaint.notes = map[string]surfaceNote{}
	}
	// (w is drawControl's copy of the widget, its Bounds already the world's)
	ui.repaint.notes[w.ID] = surfaceNote{bounds: w.Bounds, scale: r.scale}
}

// SurfaceHits counts the input (wheel, pointer, key, text) that embedded surfaces took: a host
// that sees it grow across a call that dispatches input knows the surface took it, and what
// the interface shows did not change by it (the surface took it instead).
func (ui *UI) SurfaceHits() int { return ui.repaint.surfaceHits }

// TakeSurfaceInput reports whether the wheel input handled since the last call went to
// embedded surfaces alone: the interface did not change by it, the surfaces did.
func (ui *UI) TakeSurfaceInput() bool {
	only := ui.repaint.surfaceWheels > 0 && ui.repaint.otherWheels == 0
	ui.repaint.surfaceWheels, ui.repaint.otherWheels = 0, 0
	return only
}

// CanDrawSurface reports whether DrawSurface can draw the embedded surface id on the picture
// the last full draw left.
func (ui *UI) CanDrawSurface(r *Renderer, id string) bool { return ui.SurfaceBlocker(r, id) == "" }

// SurfaceBlocker says why DrawSurface cannot draw the embedded surface id now (empty: it can).
func (ui *UI) SurfaceBlocker(r *Renderer, id string) string {
	w := ui.byID[id]
	switch {
	case r == nil || !r.GPU() || !r.canInk():
		return "the renderer cannot measure ink"
	case w == nil || w.component == nil || !w.component.surface:
		return "not an embedded surface"
	case !ui.repaint.track || !ui.repaint.complete:
		return "no full draw measured the widgets' ink"
	case ui.repaint.reads:
		return "a draw read the target"
	case ui.repaint.above || ui.paintsAboveTree():
		return "overlays, menus, a tooltip or a drag are over the tree"
	}
	note, ok := ui.repaint.notes[id]
	switch {
	case !ok:
		return "the last full draw did not paint it"
	case note.scale != r.scale:
		return "the renderer's scale changed"
	case !ui.paintVisible(w):
		return "it is hidden"
	case ui.worldBounds(w) != note.bounds:
		return "it moved"
	}
	if ink, ok := ui.repaint.ink[id]; !ok || ink.W <= 0 || ink.H <= 0 {
		return "it drew nothing"
	}
	return ""
}

// SurfaceRegion is the rectangle (logical, on whole pixels) DrawSurface repaints for the
// surface: its ink in the last full draw, grown to whole pixels, within the target.
func (ui *UI) SurfaceRegion(r *Renderer, id string) Rect {
	ink := ui.repaint.ink[id]
	s := r.scale
	x0, y0 := math.Max(0, math.Floor(ink.X*s)), math.Max(0, math.Floor(ink.Y*s))
	x1, y1 := math.Min(float64(r.width), math.Ceil((ink.X+ink.W)*s)), math.Min(float64(r.height), math.Ceil((ink.Y+ink.H)*s))
	return Rect{X: x0 / s, Y: y0 / s, W: (x1 - x0) / s, H: (y1 - y0) / s}
}

// DrawSurface repaints the rectangle of the embedded surface id on the picture of the last
// full draw (DrawPrepared), which the renderer must still hold: no Clear in between. It
// reports false, having drawn nothing, when SurfaceBlocker names a reason.
func (ui *UI) DrawSurface(r *Renderer, id string) bool {
	if ui.SurfaceBlocker(r, id) != "" {
		return false
	}
	if ui.StepEffects() {
		return false // (something is animating: the interface changes)
	}
	ui.prepareTextPresentation(r, ui.Viewport.W)
	p := &partialPaint{target: ui.byID[id], region: ui.SurfaceRegion(r, id)}
	if p.region.W <= 0 || p.region.H <= 0 {
		return false
	}
	r.clearRegion(p.region)
	return r.limit(p.region, func() {
		ui.repaint.partial = p
		defer func() { ui.repaint.partial = nil }()
		ui.drawTree(r, "")
	}) && p.reached
}

// partialPaint is the walk of DrawSurface.
type partialPaint struct {
	target  *Widget
	region  Rect
	reached bool // the surface has been drawn
}

// allow reports whether the walk draws widget w: when its ink in the last full draw
// reached the region.
func (p *partialPaint) allow(ui *UI, w *Widget) bool {
	ink, ok := ui.repaint.ink[w.ID]
	if !ok || !rectsOverlap(ink, p.region) {
		return false
	}
	if w == p.target {
		p.reached = true
	}
	return true
}

// noteInk ends the measure of widget w's ink and records it.
func (ui *UI) noteInk(r *Renderer, w *Widget) {
	ink := r.inkEnd()
	if ink.W <= 0 || ink.H <= 0 {
		return
	}
	if ui.repaint.ink == nil {
		ui.repaint.ink = map[string]Rect{}
	}
	if old, ok := ui.repaint.ink[w.ID]; ok {
		x0, y0 := math.Min(old.X, ink.X), math.Min(old.Y, ink.Y)
		x1, y1 := math.Max(old.X+old.W, ink.X+ink.W), math.Max(old.Y+old.H, ink.Y+ink.H)
		ink = Rect{x0, y0, x1 - x0, y1 - y0}
	}
	ui.repaint.ink[w.ID] = ink
}

// inkBegin starts measuring the ink of a widget; inkEnd ends it and returns the rectangle.
func (r *Renderer) inkBegin() {
	if b, ok := r.gpu.(interface{ InkBegin() }); ok {
		b.InkBegin()
	}
}

func (r *Renderer) inkEnd() Rect {
	if b, ok := r.gpu.(interface{ InkEnd() Rect }); ok {
		return b.InkEnd()
	}
	return Rect{}
}

// canInk reports whether the renderer measures ink, clips a repaint and clears a region.
func (r *Renderer) canInk() bool {
	if r.gpu == nil {
		return false
	}
	_, a := r.gpu.(interface{ InkBegin() })
	_, b := r.gpu.(interface{ Limit(Rect, func()) })
	_, c := r.gpu.(interface{ ClearRegion(Rect, color.Color) })
	_, d := r.gpu.(interface{ ReadsTarget() bool })
	return a && b && c && d
}

func (r *Renderer) readsTarget() bool {
	b, ok := r.gpu.(interface{ ReadsTarget() bool })
	return !ok || b.ReadsTarget()
}

// limit draws within b only, portals included, and reports whether the renderer can.
func (r *Renderer) limit(b Rect, draw func()) bool {
	l, ok := r.gpu.(interface{ Limit(Rect, func()) })
	if !ok {
		return false
	}
	l.Limit(b, draw)
	return true
}

// clearRegion replaces the pixels of b with the theme's background, as Clear does.
func (r *Renderer) clearRegion(b Rect) {
	if c, ok := r.gpu.(interface{ ClearRegion(Rect, color.Color) }); ok {
		c.ClearRegion(b, r.Theme.Background)
	}
}

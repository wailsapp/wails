package fluidui

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

const (
	dragPictureLift    = .03 // how much larger it is once lifted
	dragPictureOpacity = .92
	dragPictureBlur    = 24.
	dragPictureInk     = 70 // the shadow's alpha
)

// dragPicture is what a Widget.DragPicture drag shows: taken once, so that what happens
// to the widget during the drag does not happen to the picture.
type dragPicture struct {
	layer, owner *Renderer
	size         Rect    // on the screen, as it was picked up
	grabX, grabY float64 // where in it the pointer took hold
	lift         tween
	shown        Rect // where it was last drawn
}

// paintDragPicture takes the picture on the first frame and shows it under the pointer.
// It reports false if there is nothing to show, for the preview to fall back on.
func (ui *UI) paintDragPicture(r *Renderer, source *Widget, event DragEvent) bool {
	d := ui.drag
	picture := &d.picture
	if picture.owner != r || !picture.layer.open() {
		w := ui.byID[source.DragPicture]
		if w == nil || !ui.takeDragPicture(r, w, event) {
			return false
		}
	}
	scale := 1 + dragPictureLift*picture.lift.value
	size := picture.size
	b := Rect{event.X - picture.grabX*scale, event.Y - picture.grabY*scale, size.W * scale, size.H * scale}
	picture.shown = b
	opacity := dragPictureOpacity
	if source.DragOpacity != nil {
		opacity = *source.DragOpacity
	}
	ui.clipDragContainer(r, event, func() {
		r.clip(b.Inset(-dragPaintBleed), 0, func() {
			shadow := color.NRGBA{A: uint8(dragPictureInk * picture.lift.value)}
			r.Shadow(b, r.Theme.Corner(RadiusMD), dragPictureBlur, shadow)
			r.WithOpacity(opacity, func() { _ = r.drawLayer(b, picture.layer, ImageFill, 0) })
		})
	})
	return true
}

// takeDragPicture draws a widget as it is laid out, whatever is moving or fading it, at
// the top left of a layer of its own.
func (ui *UI) takeDragPicture(r *Renderer, w *Widget, event DragEvent) bool {
	ui.endDragSettle() // the layer is about to hold something else
	screen := ui.laidOutScreenBounds(w)
	if screen.W <= 0 || screen.H <= 0 || !finite(screen.W) || !finite(screen.H) {
		return false
	}
	// Without its effects it is where layout put it, at full strength.
	bounds, opacity, effects := w.Bounds, w.Opacity, w.effects
	w.Opacity, w.effects = nil, nil
	partial, track := ui.repaint.partial, ui.repaint.track
	ui.repaint.partial, ui.repaint.track = nil, false
	defer func() {
		w.Bounds, w.Opacity, w.effects = bounds, opacity, effects
		ui.repaint.partial, ui.repaint.track = partial, track
	}()
	world := ui.worldBounds(w)
	// At its own size: it is scaled to the screen size as it is drawn, so a zoomed-in
	// canvas carries a slightly softer picture.
	layer, err := r.layer("drag-picture", int(math.Ceil(world.W*r.scale)), int(math.Ceil(world.H*r.scale)))
	if err != nil {
		return false
	}
	layer.Clear()
	// The layer's origin is the widget's corner, wherever its parent is.
	w.Bounds.X -= world.X
	w.Bounds.Y -= world.Y
	ui.takingPicture = true
	ui.drawNode(layer, w)
	ui.takingPicture = false
	layer.Flush()

	picture := &ui.drag.picture
	picture.layer, picture.owner, picture.size = layer, r, screen
	picture.grabX = min(max(event.StartX-screen.X, 0), screen.W)
	picture.grabY = min(max(event.StartY-screen.Y, 0), screen.H)
	picture.lift.step(0, ui.AnimationTime, Transition{})
	return true
}

// stepDragPicture lifts the picture. It is settled at once under reduced motion.
func (ui *UI) stepDragPicture() bool {
	if ui.drag == nil || !ui.drag.active || !ui.drag.picture.lift.initialized {
		return false
	}
	timing := Transition{Spring: &animations.Spring{Stiffness: 520, Damping: 32, Mass: .8, RestDelta: .001, RestSpeed: .01}}
	if ui.ReducedMotion {
		timing = Transition{}
	}
	// Its first step only sets it off, and a pointer at rest brings no other frame.
	return ui.drag.picture.lift.step(1, ui.AnimationTime, timing) || ui.drag.picture.lift.value < 1
}

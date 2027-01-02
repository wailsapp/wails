package fluidui

import (
	"io/fs"
	"math"
	"slices"
	"time"
)

const FilesDropType = "Files"

const (
	DragStart EventType = "drag-start"
	DragEnter EventType = "drag-enter"
	DragOver  EventType = "drag-over"
	DragLeave EventType = "drag-leave"
	Drop      EventType = "drop"
	DragEnd   EventType = "drag-end"
)

// DragEvent carries logical screen coordinates and application-owned data.
// Desktop file drops expose only the dropped files through Files. The receiving
// application decides whether to copy, move, reorder or read the payload.
type DragEvent struct {
	Source, Target, DataType string
	Data                     any
	Files                    fs.FS
	X, Y                     float64
	// Modifiers are the keys held at the last pointer move, as far as the host
	// reports them through SetPointerModifiers.
	Modifiers Modifiers
	// StartX/StartY retain the original press point, before the drag threshold.
	StartX, StartY               float64
	Accepted, Dropped, Cancelled bool
}

// dragPaintBleed is how far a drag preview may paint beyond its bounds.
const dragPaintBleed = 32.

type dragSession struct {
	event            DragEvent
	startX, startY   float64
	active, keyboard bool
	// secondary is a drag of a secondary press held down: its release ends it, and
	// one with no drag opens the context menu the press would have.
	secondary  bool
	lastScroll time.Time
	picture    dragPicture
}

func (ui *UI) prepareDrag(w *Widget, x, y float64) {
	if w == nil || !w.Draggable {
		return
	}
	typeName, data := w.DragType, w.DragData
	if typeName == "" {
		typeName = "text/plain"
	}
	if data == nil {
		data = w.Text
	}
	ui.drag = &dragSession{event: DragEvent{Source: w.ID, DataType: typeName, Data: data, X: x, Y: y, StartX: x, StartY: y}, startX: x, startY: y}
}

// DragState returns the current active drag. Pending presses are not drags until
// the pointer travels four logical pixels, so an ordinary click remains a click.
func (ui *UI) DragState() (DragEvent, bool) {
	if ui.drag == nil || !ui.drag.active {
		return DragEvent{}, false
	}
	return ui.drag.event, true
}

func (ui *UI) startDrag(d *dragSession) {
	d.active = true
	d.lastScroll = time.Now()
	ui.captured = ""
	ui.resizing = false
	ui.emit(ui.byID[d.event.Source], DragStart, d.event)
}

func (ui *UI) acceptsDrop(w *Widget, event DragEvent) bool {
	if !ui.available(w) || ui.descendant(w, event.Source) && !(w.DropOnSelf && w.ID == event.Source) ||
		(!slices.Contains(w.DropTypes, event.DataType) && !slices.Contains(w.DropTypes, "*")) {
		return false
	}
	if container, restricted := ui.dragContainer(event); restricted && (!ui.available(container) || !ui.descendant(w, container.ID)) {
		return false
	}
	event.Target, event.Accepted = w.ID, true
	return w.CanDrop == nil || w.CanDrop(event)
}

func (ui *UI) dropTarget(event DragEvent) *Widget {
	if !ui.dragPointWithin(event) {
		return nil
	}
	order := ui.paintOrder()
	var solid *Widget
	for i := len(order) - 1; i >= 0; i-- {
		w := order[i]
		// Past a panel, only what holds it can take the drop.
		if solid != nil && !ui.descendant(solid, w.ID) {
			continue
		}
		if ui.containsPoint(w, event.X, event.Y) && ui.pointVisible(w, event.X, event.Y) && ui.acceptsDrop(w, event) && ui.available(w) {
			return w
		}
		if solid == nil && w.component != nil && w.component.solid && ui.available(w) && ui.pointVisible(w, event.X, event.Y) && ui.contentPointVisible(w, event.X, event.Y) && ui.containsPoint(w, event.X, event.Y) {
			solid = w
		}
	}
	return nil
}

func (ui *UI) setDragTarget(d *dragSession, target *Widget) {
	id := ""
	if target != nil {
		id = target.ID
	}
	if d.event.Target != id {
		previous := ui.byID[d.event.Target]
		old := d.event
		d.event.Target, d.event.Accepted = id, target != nil
		if previous != nil {
			ui.emit(previous, DragLeave, old)
		}
		if ui.drag != d {
			return
		}
		if target != nil {
			ui.emit(target, DragEnter, d.event)
		}
	}
	if target != nil && ui.drag == d {
		ui.emit(target, DragOver, d.event)
	}
}

func (ui *UI) dragPointerMove(x, y float64) bool {
	d := ui.drag
	if d == nil || d.keyboard {
		return false
	}
	if !ui.available(ui.byID[d.event.Source]) {
		ui.CancelDrag()
		return true
	}
	d.event.X, d.event.Y, d.event.Modifiers = x, y, ui.pointerModifiers
	if !d.active {
		if math.Hypot(x-d.startX, y-d.startY) < 4 {
			return false
		}
		ui.startDrag(d)
		if ui.drag != d {
			return true
		}
	}
	ui.autoScrollDrag(d)
	if ui.drag != d {
		return true
	}
	target := ui.dropTarget(d.event)
	if ui.drag == d {
		ui.setDragTarget(d, target)
	}
	return true
}

// AccessibilitySettling reports that the widget tree is between two states: a
// pointer drag is under way, or panels are on their way somewhere. A host need not
// publish every frame of that to assistive technology, whose next snapshot, when
// the tree settles, says the same thing. Publishing a large tree to the platform
// costs more than drawing it.
func (ui *UI) AccessibilitySettling() bool {
	_, dragging := ui.DragState()
	return dragging || ui.AnimationTime < ui.accessibilityHold
}

// SetPointerModifiers tells the UI which modifier keys are held, so that a drag can
// answer to one pressed or released while the pointer rests. It reports whether a
// drag took any notice, and so needs a repaint.
func (ui *UI) SetPointerModifiers(mods Modifiers) bool {
	if ui.pointerModifiers == mods {
		return false
	}
	ui.pointerModifiers = mods
	d := ui.drag
	if d == nil || !d.active || d.keyboard {
		return false
	}
	d.event.Modifiers = mods
	ui.setDragTarget(d, ui.dropTarget(d.event))
	return true
}

func (ui *UI) finishDrag(cancelled bool) {
	d := ui.drag
	if d == nil {
		return
	}
	ui.drag = nil
	ui.captured = ""
	if !d.active {
		return
	}
	event := d.event
	event.Cancelled = cancelled
	picture := ""
	if source := ui.byID[event.Source]; source != nil {
		picture = source.DragPicture
	}
	defer ui.beginDragSettle(d, picture)
	target := ui.byID[event.Target]
	event.Accepted = !cancelled && ui.acceptsDrop(target, event)
	if !d.keyboard && !ui.dragPointWithin(event) {
		event.Accepted = false
	}
	event.Dropped = event.Accepted
	if event.Dropped {
		ui.emit(target, Drop, event)
	}
	if target != nil {
		ui.emit(target, DragLeave, event)
	}
	if source := ui.byID[event.Source]; source != nil {
		ui.emit(source, DragEnd, event)
	}
	// The pointer is over whatever the drop left there, and that is no reason to
	// explain it: a tooltip waits for the next move.
	ui.suppressTooltips()
}

// CancelDrag interrupts capture without a drop or a click. Escape, focus loss,
// hiding/disabling a source and opening an overlay use the same cancellation.
func (ui *UI) CancelDrag() { ui.finishDrag(true) }

// DropFiles delivers a native desktop file drop to the deepest accepting,
// visible target. It does not enumerate or read files on the application's behalf.
func (ui *UI) DropFiles(x, y float64, files fs.FS) bool {
	if files == nil || !finite(x) || !finite(y) {
		return false
	}
	ui.CancelDrag()
	event := DragEvent{DataType: FilesDropType, Files: files, X: x, Y: y}
	target := ui.dropTarget(event)
	if target == nil {
		return false
	}
	event.Target, event.Accepted, event.Dropped = target.ID, true, true
	ui.emit(target, Drop, event)
	return true
}

func dragScrollSpeed(position, start, size float64) float64 {
	zone := min(24, size/4)
	if zone <= 0 {
		return 0
	}
	if position < start+zone {
		return -360 * clamp((start+zone-position)/zone, 0, 1)
	}
	if position > start+size-zone {
		return 360 * clamp((position-start-size+zone)/zone, 0, 1)
	}
	return 0
}

func (ui *UI) autoScrollDrag(d *dragSession) {
	now := time.Now()
	elapsed := min(.05, now.Sub(d.lastScroll).Seconds())
	d.lastScroll = now
	if source := ui.byID[d.event.Source]; source != nil && source.dragResizes {
		return
	}
	if !ui.dragPointWithin(d.event) {
		return
	}
	container, restricted := ui.dragContainer(d.event)
	order := ui.paintOrder()
	for i := len(order) - 1; i >= 0; i-- {
		w := order[i]
		if w.Kind != ScrollAreaKind || !ui.available(w) || !ui.pointVisible(w, d.event.X, d.event.Y) {
			continue
		}
		view := transformedBounds(ui.dragViewport(w), ui.widgetMatrix(w, nil).inverted())
		if !ui.dragViewport(w).Contains(d.event.X, d.event.Y) {
			continue
		}
		if restricted {
			if !ui.descendant(w, container.ID) {
				continue
			}
			view = transformedBounds(ui.dragViewport(w), ui.widgetMatrix(w, nil).inverted())
		}
		px, py := ui.inputPoint(w, d.event.X, d.event.Y)
		if !view.Contains(px, py) {
			continue
		}
		dx, dy := elapsed*dragScrollSpeed(px, view.X, view.W), elapsed*dragScrollSpeed(py, view.Y, view.H)
		if w.component != nil && w.component.edgePan != nil {
			if w.component.edgePan(dx, dy) {
				return
			}
			continue
		}
		x, y := w.ScrollX, w.ScrollY
		_ = ui.ScrollTo(w.ID, x+dx, y+dy)
		if ui.drag != d || x != w.ScrollX || y != w.ScrollY {
			return
		}
	}
}

func (ui *UI) dragKey(key Key, shift bool) bool {
	d := ui.drag
	if d != nil && d.active {
		if key == KeyEscape {
			ui.CancelDrag()
			return true
		}
		if !d.keyboard {
			return false
		}
		if !ui.available(ui.byID[d.event.Source]) {
			ui.CancelDrag()
			return true
		}
		switch key {
		case KeyEnter, KeySpace:
			ui.finishDrag(false)
		case KeyTab, KeyLeft, KeyRight, KeyUp, KeyDown:
			ui.nextDragTarget(d, shift || key == KeyLeft || key == KeyUp)
		}
		return true
	}
	// Space picks up what the keyboard reached. A press that gave focus to a control has
	// no need of it, and leaves Space to the application.
	w := ui.byID[ui.focused]
	if key != KeySpace || !ui.available(w) || !w.Draggable || ui.pressFocused == ui.focused && !ui.focusVisible {
		return false
	}
	b := ui.screenBounds(w)
	ui.prepareDrag(w, b.X+b.W/2, b.Y+b.H/2)
	d = ui.drag
	d.keyboard = true
	ui.startDrag(d)
	return true
}

func (ui *UI) nextDragTarget(d *dragSession, reverse bool) {
	var target *Widget
	if source := ui.byID[d.event.Source]; source != nil && source.DragNextTarget != nil {
		id := source.DragNextTarget(reverse)
		target = ui.byID[id]
		if id == "" || ui.drag != d || !ui.acceptsDrop(target, d.event) {
			return
		}
	} else {
		var targets []*Widget
		index := -1
		for _, w := range ui.focusOrder() {
			if ui.acceptsDrop(w, d.event) {
				if w.ID == d.event.Target {
					index = len(targets)
				}
				targets = append(targets, w)
			}
		}
		if len(targets) == 0 {
			ui.setDragTarget(d, nil)
			return
		}
		direction := 1
		if reverse {
			direction = -1
			if index < 0 {
				index = 0
			}
		}
		target = targets[(index+direction+len(targets))%len(targets)]
	}
	if ui.drag != d {
		return
	}
	ui.scrollIntoView(target)
	if ui.drag != d {
		return
	}
	b := ui.screenBounds(target)
	d.event.X, d.event.Y = b.X+b.W/2, b.Y+b.H/2
	ui.setDragTarget(d, target)
}

func (ui *UI) drawDrag(r *Renderer) {
	event, active := ui.DragState()
	if !active {
		return
	}
	ui.prepareDragSnapshot(r, event)
	if target := ui.byID[event.Target]; ui.available(target) {
		b := ui.worldBounds(target).Inset(2)
		draw := func() {
			ui.paintDropTarget(r, target, event, b)
		}
		ui.clipDragContainer(r, event, func() {
			ui.clipDropHighlight(r, target, func() { ui.composeScreenWidget(r, target, draw) })
		})
	}
	if ui.drag.keyboard {
		return
	}
	if source := ui.byID[event.Source]; source != nil {
		if source.DragPicture != "" && ui.paintDragPicture(r, source, event) {
			return
		}
		b := Rect{event.X + 12, event.Y + 12, min(240, max(100, source.Bounds.W)), 36}
		if source.DragBounds != nil {
			b = source.DragBounds(event)
			if b.W <= 0 || b.H <= 0 {
				return
			}
			for _, value := range [...]float64{b.X - dragPaintBleed, b.Y - dragPaintBleed, b.W + 2*dragPaintBleed, b.H + 2*dragPaintBleed, b.X + b.W + dragPaintBleed, b.Y + b.H + dragPaintBleed} {
				if !finite(value) || math.Abs(value) > math.MaxFloat32 {
					return
				}
			}
		}
		value := .65
		if source.DragOpacity != nil {
			value = *source.DragOpacity
		}
		// Bound the temporary layer to the preview, including its shadow.
		ui.clipDragContainer(r, event, func() {
			r.clip(b.Inset(-dragPaintBleed), 0, func() {
				r.WithOpacity(value, func() {
					if source.DragPaint != nil {
						source.DragPaint(r, b)
					} else {
						r.Button(b, source.Text, Outline, State{})
					}
				})
			})
		})
	}
}

func (ui *UI) dragContainer(event DragEvent) (*Widget, bool) {
	if source := ui.byID[event.Source]; source != nil && source.DragWithin != "" {
		return ui.byID[source.DragWithin], true
	}
	return nil, false
}

func (ui *UI) dragPointWithin(event DragEvent) bool {
	if ui.Viewport.W > 0 && ui.Viewport.H > 0 && !ui.Viewport.Contains(event.X, event.Y) {
		return false
	}
	container, restricted := ui.dragContainer(event)
	return !restricted || (ui.available(container) && ui.pointVisible(container, event.X, event.Y) && ui.contentPointVisible(container, event.X, event.Y) && ui.containsPoint(container, event.X, event.Y))
}

func (ui *UI) clipDragContainer(r *Renderer, event DragEvent, draw func()) {
	container, restricted := ui.dragContainer(event)
	if !restricted {
		draw()
		return
	}
	if !ui.available(container) {
		return
	}
	bounds, radius := ui.worldBounds(container), 0.
	if container.Kind == ScrollAreaKind {
		bounds, radius = ui.scrollViewport(container), max(0, r.Theme.Corner(RadiusMD)-scrollInset(container))
	}
	ui.clipDropHighlight(r, container, func() {
		if glassSurface(container) {
			radius = glassRadius(bounds, *container.Glass)
		}
		r.clipMapped(bounds, radius, ui.widgetMatrix(container, nil), draw)
	})
}

// dragViewport intersects a container with the window and every ancestor that
// clips its content. Edge scrolling follows the currently visible edge.
func (ui *UI) dragViewport(w *Widget) Rect {
	if w == nil {
		return Rect{}
	}
	view := ui.worldBounds(w)
	if w.Kind == ScrollAreaKind {
		view = ui.scrollViewport(w)
	}
	view = transformedBounds(view, ui.widgetMatrix(w, nil))
	intersect := func(bounds Rect) {
		x, y := max(view.X, bounds.X), max(view.Y, bounds.Y)
		view = Rect{x, y, max(0, min(view.X+view.W, bounds.X+bounds.W)-x), max(0, min(view.Y+view.H, bounds.Y+bounds.H)-y)}
	}
	ui.dragAncestorClips(w, 0, func(owner *Widget, bounds Rect, _ float64) {
		intersect(transformedBounds(bounds, ui.widgetMatrix(owner, nil)))
	})
	if ui.Viewport.W > 0 && ui.Viewport.H > 0 {
		intersect(ui.Viewport)
	}
	return view
}

// Highlights follow the same clipping boundaries as the target's painted
// content. Popup portals escape older ancestor clips; their own nested scrolling
// and panel clips still apply.
func (ui *UI) clipDropHighlight(r *Renderer, target *Widget, draw func()) {
	ui.dragAncestorClips(target, r.Theme.Corner(RadiusMD), func(owner *Widget, bounds Rect, radius float64) {
		inside := draw
		draw = func() { r.clipMapped(bounds, radius, ui.widgetMatrix(owner, nil), inside) }
	})
	draw()
}

func (ui *UI) dragAncestorClips(target *Widget, cornerRadius float64, clip func(*Widget, Rect, float64)) {
	for child, depth := target, 0; child != nil && depth < len(ui.widgets); depth++ {
		if isOverlay(child) || sharedMorphActive(child) {
			break
		}
		parent := ui.parentOf(child)
		if parent == nil {
			break
		}
		if glassSurface(parent) {
			bounds := ui.worldBounds(parent)
			clip(parent, bounds, glassRadius(bounds, *parent.Glass))
		}
		switch parent.Kind {
		case CollapsibleContentKind:
			clip(parent, ui.worldBounds(parent), 0)
		case ScrollAreaKind:
			if !ui.dialogScrollStill(parent) {
				clip(parent, ui.scrollViewport(parent), max(0, cornerRadius-scrollInset(parent)))
			}
		case CarouselKind:
			if !ui.carouselControl(child) {
				clip(parent, ui.worldBounds(parent), 0)
			}
		case ResizableKind:
			clip(parent, ui.worldBounds(parent), 0)
			if child.Kind != resizableHandleKind {
				clip(parent, ui.worldBounds(child), 0)
			}
		}
		child = parent
	}
}

func (ui *UI) prepareDragSnapshot(r *Renderer, event DragEvent) {
	source := ui.byID[event.Source]
	if source != nil && source.component != nil && source.component.dragSnapshot != nil {
		source.component.dragSnapshot(r)
	}
}
func (ui *UI) paintDropTarget(r *Renderer, target *Widget, event DragEvent, b Rect) {
	if target.component != nil && target.component.dropPaint != nil {
		target.component.dropPaint(r, target, event)
		return
	}
	if ui.skinPart(r, &PartPaint{Kind: PartDropTarget, Bounds: b.Inset(2)}) {
		return
	}
	r.Fill(b.Inset(2), r.Theme.Corner(RadiusSM), alpha(r.Theme.Ring, .12))
	r.Border(b.Inset(2), r.Theme.Corner(RadiusSM), 2, r.Theme.Ring)
}

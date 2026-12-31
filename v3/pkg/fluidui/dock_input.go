package fluidui

import (
	"fmt"
	"math"
	"slices"
	"time"
)

// dockDoublePress is how close two presses on a header must be to count as one
// double press, in time and in logical pixels.
const (
	dockDoublePress     = 350 * time.Millisecond
	dockDoublePressSlop = 8.
)

// dockIntent is what releasing the pointer here would do.
type dockIntent struct {
	kind   dockIntentKind
	target DockTarget
	float  Rect // fractions of the workspace
}

type dockIntentKind uint8

const (
	dockIntentNone dockIntentKind = iota // includes a panel's own slot, a no-op
	dockIntentDock
	dockIntentFloat
)

func (v *dockView) dragSource(widget *Widget, panel, group string) {
	widget.Draggable, widget.DragType, widget.DragWithin = true, v.root.ID+"::dock", v.root.ID
	opaque := 1.
	widget.DragOpacity = &opaque
	widget.DragBounds = v.ghostBounds
	widget.DragPaint = v.paintGhost
	if widget.component == nil {
		widget.component = &componentHooks{}
	}
	widget.component.dragSnapshot = v.captureGhost
	widget.OnEvent = func(event Event) {
		switch event.Type {
		case DragStart:
			v.startDrag(panel, group)
		case DragEnd:
			v.finishDrag(event.Value.(DragEvent))
		}
	}
}

func (v *dockView) startDrag(panel, group string) {
	v.lastPress = dockPress{} // a press that became a drag was not half a double press
	v.endFlight()
	v.startArrangement()
	v.startGhost(panel, group)
	var err error
	if panel != "" {
		v.drag, err = v.workspace.BeginTabDrag(panel)
	} else {
		v.drag, err = v.workspace.BeginGroupDrag(group)
	}
	if err != nil {
		v.ui.emit(v.root, DockError, err)
		v.ui.CancelDrag()
		return
	}
	v.ghost.floating = v.wholeFloat(v.drag)
}

// wholeFloat reports a drag that moves an entire floating group. The float itself
// follows the pointer, content and all, so it needs no card.
func (v *dockView) wholeFloat(d *DockDrag) bool {
	group := dockGroup(&v.workspace.layout, d.group)
	if group == nil || len(group.Tabs) != len(d.panels) {
		return false
	}
	return slices.ContainsFunc(v.workspace.layout.Floating, func(f DockFloat) bool { return f.Group.ID == d.group })
}

func (v *dockView) finishDrag(event DragEvent) {
	session := v.drag
	defer func() {
		v.drag, v.preview, v.tabInsertion, v.dropLabel = nil, Rect{}, Rect{}, ""
		v.ghost = dockGhost{}
	}()
	if session == nil {
		return
	}
	card := v.cardBounds(event)
	session.Cancel()
	v.drag = nil
	v.endArrangement()
	if v.handedOff {
		v.handedOff = false
		return
	}
	if !event.Cancelled && !event.Dropped && !v.ui.Viewport.Contains(event.X, event.Y) && v.tearOut(session) {
		return
	}
	v.flyBack(card, session)
}

// tearOut gives a drag released outside the window to the window manager.
func (v *dockView) tearOut(session *DockDrag) bool {
	actions := v.workspace.WindowActions
	if actions == nil || actions.Detach == nil || !v.workspace.canDetach(session.panels) {
		return false
	}
	group := dockGroup(&v.workspace.layout, session.group)
	var err error
	if len(session.panels) > 1 && group != nil && len(group.Tabs) == len(session.panels) && actions.DetachGroup != nil {
		err = actions.DetachGroup(session.group, DockWindowWorkspace)
	} else {
		err = actions.Detach(session.panels[0], DockWindowWorkspace)
	}
	if err != nil {
		v.ui.emit(v.root, DockError, fmt.Errorf("open panel in a window: %w", err))
		return false
	}
	return true
}

func (v *dockView) dropEvent(event Event) {
	if v.geometryDrag != nil {
		v.geometryDrop(event)
		return
	}
	if v.drag == nil || event.Type != DragOver && event.Type != Drop && event.Type != DragLeave {
		return
	}
	if event.Type == DragLeave {
		v.ghost.strip = false
		v.clearArrangementTarget()
		return
	}
	drag := event.Value.(DragEvent)
	bounds := v.ui.worldBounds(v.root)
	intent := v.dropIntent(bounds, drag)
	v.followInStrip(drag)
	if event.Type == Drop {
		v.applyIntent(intent, bounds)
		if intent.kind == dockIntentNone || v.arrangement == nil || v.drag.candidate == nil {
			if err := v.drag.failure; err != nil {
				v.ui.emit(v.root, DockError, fmt.Errorf("drop panel: %w", err))
			}
			return
		}
		v.commitArrangement(drag)
		return
	}
	v.wantIntent(intent, bounds)
}

// dropIntent resolves the pointer. Shift floats wherever it is; a float stays a
// float away from a tab bar, gap or panel edge; anything else docks.
func (v *dockView) dropIntent(bounds Rect, drag DragEvent) dockIntent {
	floating := v.ghost.floating
	if drag.Modifiers.Shift && !floating {
		return dockIntent{kind: dockIntentFloat, float: v.floatDrop(bounds, drag)}
	}
	moving := ""
	if floating {
		moving = v.drag.group
	}
	target, _, valid := v.workspace.dropTarget(bounds, drag.X, drag.Y, moving)
	if !floating {
		target, valid = v.arrangementDropTarget(bounds, drag.X, drag.Y)
	} else if valid {
		target = v.titlebarEdgeTarget(target, drag.X, drag.Y)
	}
	if out := v.revealedAt(drag.X, drag.Y); out != "" {
		target, valid = DockTarget{Node: out, Edge: DockCenter, Index: -1}, true
	}
	if !valid {
		if floating {
			return dockIntent{kind: dockIntentFloat, float: v.floatDrop(bounds, drag)}
		}
		return dockIntent{}
	}
	target = v.refineTabTarget(target, drag)
	if v.ownSlot(target) {
		return dockIntent{}
	}
	return dockIntent{kind: dockIntentDock, target: target}
}

// ownSlot is a drop that would leave the panel where it is, which changes nothing:
// someone who picks a panel up and thinks better of it has not asked for a move.
// Reordering within a tab strip has an index and is not one of these.
func (v *dockView) ownSlot(target DockTarget) bool {
	if target.Node != v.drag.group {
		return false
	}
	group := dockGroup(&v.workspace.layout, v.drag.group)
	if group != nil && len(group.Tabs) == len(v.drag.panels) {
		return true
	}
	return (target.Edge == DockCenter || target.Edge == "") && target.Index < 0
}

// floatDrop is where a float would land, as fractions of the workspace.
func (v *dockView) floatDrop(bounds Rect, drag DragEvent) Rect {
	g := &v.ghost
	card := Rect{X: g.origin.X + drag.X - g.startX, Y: g.origin.Y + drag.Y - g.startY, W: g.origin.W, H: g.origin.H}
	if !g.floating {
		scale := v.floatScale()
		card.W, card.H = g.origin.W*scale, g.origin.H*scale
		card.X = drag.X - (g.startX-g.origin.X)*scale
		card.Y = drag.Y - (g.startY-g.origin.Y)*scale
	}
	card.W, card.H = min(card.W, bounds.W), min(card.H, bounds.H)
	card.X = max(bounds.X, min(card.X, bounds.X+bounds.W-card.W))
	card.Y = max(bounds.Y, min(card.Y, bounds.Y+bounds.H-card.H))
	return Rect{X: (card.X - bounds.X) / bounds.W, Y: (card.Y - bounds.Y) / bounds.H, W: card.W / bounds.W, H: card.H / bounds.H}
}

// floatScale fits a dragged panel inside the size a new float starts at.
func (v *dockView) floatScale() float64 {
	o := v.ghost.origin
	return min(1, dockFloatWidth/max(1, o.W), dockFloatHeight/max(1, o.H))
}

// wantIntent makes room for a new target once it has settled. Floats and tab
// reordering answer at once, since nothing else in the layout moves for them.
func (v *dockView) wantIntent(intent dockIntent, bounds Rect) {
	a := v.arrangement
	if a == nil {
		return
	}
	if intent != a.pending || !a.waiting {
		a.pending, a.since, a.waiting = intent, v.ui.AnimationTime, intent != a.applied
	}
	if !a.waiting {
		return
	}
	if intent.kind == dockIntentFloat || v.ghost.strip || v.workspace.DropSettle <= 0 {
		v.applyIntent(intent, bounds)
	}
}

// applyIntent stages a target and rearranges the layout around it.
func (v *dockView) applyIntent(intent dockIntent, bounds Rect) {
	a := v.arrangement
	if a == nil || v.drag == nil {
		return
	}
	a.waiting, a.applied = false, intent
	v.drag.failure = nil
	switch intent.kind {
	case dockIntentNone:
		v.clearArrangementTarget()
	case dockIntentFloat:
		if candidate := v.drag.candidate; candidate != nil && a.valid && a.target.Node == "" && len(candidate.Floating) > 0 {
			candidate.Floating[len(candidate.Floating)-1].Bounds = intent.float
			v.layout()
			return
		}
		if err := v.drag.PreviewFloat(intent.float); err != nil {
			v.drag.failure = err
			v.clearArrangementTarget()
			return
		}
		a.target, a.valid = DockTarget{}, true
		v.dropLabel = ""
		if !v.ghost.floating {
			v.dropLabel = "Float"
		}
		v.updateArrangement()
		if v.motion != nil && v.ghost.floating {
			delete(v.motion.groups, v.drag.group)
		}
	case dockIntentDock:
		preview, err := v.drag.PreviewTarget(intent.target, bounds)
		if err != nil {
			v.drag.failure = err
			v.clearArrangementTarget()
			return
		}
		v.preview, a.target, a.valid = preview, intent.target, true
		v.dropLabel = ""
		if v.joinsGroup(intent.target) {
			v.dropLabel = "Add as tab"
		}
		v.updateArrangement()
		if v.motion != nil && v.ghost.floating {
			delete(v.motion.groups, v.drag.group)
		}
	}
}

func (v *dockView) joinsGroup(target DockTarget) bool {
	return (target.Edge == DockCenter || target.Edge == "") && target.Node != v.drag.group
}

// stepArrangement applies a target the pointer has rested on.
func (v *dockView) stepArrangement() bool {
	arranged := v.updateArrangement()
	a := v.arrangement
	if a == nil || !a.waiting {
		return arranged
	}
	if v.ui.AnimationTime-a.since < v.workspace.DropSettle.Seconds() {
		return true
	}
	v.applyIntent(a.pending, v.ui.worldBounds(v.root))
	return true
}

// followInStrip keeps a tab under the pointer while it stays in its own strip.
// Beyond the strip the panel lifts off as a card.
func (v *dockView) followInStrip(drag DragEvent) {
	g := &v.ghost
	if g.panel == "" || g.floating {
		g.strip = false
		return
	}
	group := dockGroup(&v.workspace.layout, g.group)
	root := v.groups[g.group]
	if group == nil || root == nil || len(group.Tabs) < 2 {
		g.strip = false
		return
	}
	list := v.arrangementBounds(v.ui.byID[root.ID+"::list"])
	g.strip = list.Contains(drag.X, drag.Y)
	if !g.strip {
		return
	}
	tab := v.panels[g.panel].trigger
	tab.Bounds.X = max(0, min(list.W-tab.Bounds.W, drag.X-g.tabGrab-list.X))
	tab.Opacity = nil
}

// Tab bars supply measured gap positions, including compact and themed tabs.
func (v *dockView) refineTabTarget(target DockTarget, drag DragEvent) DockTarget {
	v.tabInsertion = Rect{}
	group := v.groups[target.Node]
	if group == nil || target.Edge != DockCenter && target.Edge != "" || !v.tabsShowing(target.Node) {
		return target
	}
	list := v.ui.byID[group.ID+"::list"]
	bar := v.arrangementBounds(list)
	if !bar.Contains(drag.X, drag.Y) {
		return target
	}
	target.Index = 0
	x := bar.X + 3
	for _, id := range dockGroup(&v.workspace.layout, target.Node).Tabs {
		b := v.arrangementBounds(v.panels[id].trigger)
		if drag.X >= b.X+b.W/2 {
			target.Index++
			x = b.X + b.W
		}
	}
	v.tabInsertion = Rect{X: x - 1, Y: bar.Y + 4, W: 2, H: max(0, bar.H-8)}
	return target
}

// headerPress turns a double press on a header into Redock on a float, and
// Maximize on a docked group. Buttons in the header keep their own presses.
func (v *dockView) headerPress(phase pointerPhase, x, y float64) bool {
	if phase != pointerDown {
		return false
	}
	hit := v.ui.hit(x, y)
	if hit == nil || v.isHeaderControl(hit) || !v.inHeader(hit) {
		return false
	}
	id := v.headerGroup(hit)
	now := time.Now()
	last := v.lastPress
	v.lastPress = dockPress{group: id, at: now, x: x, y: y}
	if id == "" || last.group != id || now.Sub(last.at) > dockDoublePress || math.Hypot(x-last.x, y-last.y) > dockDoublePressSlop {
		return false
	}
	v.lastPress = dockPress{}
	group := dockGroup(&v.workspace.layout, id)
	var err error
	if v.workspace.Floating(group.Active) {
		err = v.workspace.Redock(group.Active)
	} else {
		err = v.workspace.ToggleMaximize(id)
	}
	if err != nil {
		v.ui.emit(v.root, DockError, err)
	}
	return true
}

package fluidui

import (
	"fmt"
	"slices"
)

// Drop zones stay in their pre-drag positions: moving a neighbouring panel must
// not turn a stationary pointer into a different docking command.
type dockArrangement struct {
	layout   *DockLayout
	target   DockTarget
	valid    bool
	viewport Rect
	bounds   map[string]Rect
	// pending is under the pointer, waiting to settle; applied has been staged.
	pending, applied dockIntent
	since            float64
	waiting          bool
}

func (v *dockView) startArrangement() {
	a := &dockArrangement{viewport: v.ui.worldBounds(v.root), bounds: map[string]Rect{}}
	for _, root := range v.groups {
		list := v.ui.byID[root.ID+"::list"]
		a.bounds[list.ID] = v.ui.worldBounds(list)
	}
	for _, panel := range v.panels {
		a.bounds[panel.trigger.ID] = v.ui.worldBounds(panel.trigger)
	}
	v.arrangement = a
}

func (v *dockView) arrangementBounds(w *Widget) Rect {
	if a := v.arrangement; a != nil && a.viewport == v.ui.worldBounds(v.root) {
		if b, ok := a.bounds[w.ID]; ok {
			return b
		}
	}
	return v.ui.worldBounds(w)
}

func (v *dockView) arrangementDropTarget(bounds Rect, x, y float64) (DockTarget, bool) {
	if v.arrangement != nil {
		target, _, valid := v.workspace.DropTarget(bounds, x, y)
		return v.titlebarEdgeTarget(target, x, y), valid
	}
	return v.presentedDropTarget(bounds, x, y)
}

func (v *dockView) presentedLayout() DockLayout {
	if a := v.arrangement; a != nil && a.layout != nil {
		return *a.layout
	}
	return v.workspace.layout
}

func (v *dockView) updateArrangement() bool {
	a, d := v.arrangement, v.drag
	if a == nil || d == nil || d.revision != v.workspace.revision || !v.ghost.ready || a.layout == d.candidate {
		return false
	}
	next := v.workspace.layout
	if d.candidate != nil {
		next = *d.candidate
	}
	v.beginMotion(next, DockMoved)
	a.layout = d.candidate
	v.layout()
	return true
}

func (v *dockView) clearArrangementTarget() {
	v.preview, v.tabInsertion, v.dropLabel = Rect{}, Rect{}, ""
	if v.drag != nil {
		v.drag.candidate = nil
	}
	if v.arrangement != nil {
		v.arrangement.valid = false
	}
	v.updateArrangement()
}

func (v *dockView) endArrangement() {
	if v.arrangement == nil {
		return
	}
	v.beginMotion(v.workspace.layout, DockMoved)
	v.arrangement = nil
	v.layout()
}

// The source is represented by its pointer ghost and a destination outline.
// Keep its widgets alive but unpainted so capture is not cancelled.
func (v *dockView) layoutDragSource(id string, root *Widget) bool {
	if v.arrangement == nil || v.arrangement.layout == nil {
		return false
	}
	if v.drag == nil || v.drag.group != id || v.ghost.floating {
		return false
	}
	if len(dockGroup(&v.workspace.layout, id).Tabs) != len(v.drag.panels) {
		return false
	}
	zero := 0.
	root.Hidden, root.Opacity = false, &zero
	// The frame's layout pass has just put the header's controls back in the flow,
	// and the card paints this header.
	v.layoutGroupControls(id, v.ghost.origin)
	return true
}

func (v *dockView) layoutArrangementTabs(id string, progress float64) {
	root := v.groups[id]
	original := dockGroup(&v.workspace.layout, id)
	for _, panel := range original.Tabs {
		v.panels[panel].trigger.Opacity = nil
	}
	if a := v.arrangement; a != nil && a.layout != nil {
		if group := dockGroup(a.layout, id); group != nil {
			v.arrangeTabs(root, group)
		}
	}
	v.animateTabs(id, progress)
}

func (v *dockView) arrangeTabs(root *Widget, group *DockNode) {
	bar := v.ui.byID[root.ID+"::list"]
	x := v.tabStart(bar)
	width := max(0, (root.Bounds.W-bar.Flex.Padding.Right-x-3)/float64(len(group.Tabs)))
	for _, id := range group.Tabs {
		tab := v.panels[id].trigger
		w := v.tabWidth(tab, width)
		// Incoming tabs reserve a slot; their retained widgets stay in the
		// original group until release, preserving input capture and focus.
		if tab.Group == root.ID {
			tab.Bounds.X, tab.Bounds.W = x, w
			v.layoutTabClose(tab)
		}
		x += w - v.tabOverlap()
	}
	if v.drag != nil && !v.ghost.strip && !v.ghost.floating {
		zero := 0.
		for _, id := range v.drag.panels {
			v.panels[id].trigger.Opacity = &zero
		}
	}
}

func (v *dockView) layoutArrangementPreview(g DockGeometry) {
	if v.arrangement == nil || v.arrangement.layout == nil || v.drag == nil {
		return
	}
	group := dockLocate(v.arrangement.layout, v.drag.panels[0])
	b := g.Nodes[group.ID]
	root := v.ui.worldBounds(v.root)
	b.X, b.Y = b.X+root.X, b.Y+root.Y
	v.preview = b
}

func (v *dockView) arrangementActive(id string) string {
	original := dockGroup(&v.workspace.layout, id)
	if a := v.arrangement; a != nil && a.layout != nil {
		if group := dockGroup(a.layout, id); group != nil && slices.Contains(original.Tabs, group.Active) {
			return group.Active
		}
	}
	return original.Active
}

// The trailing title-bar controls are not tab-insertion slots. At the right
// border they should split, just like the same edge below the title bar.
func (v *dockView) titlebarEdgeTarget(target DockTarget, x, y float64) DockTarget {
	root := v.groups[target.Node]
	if root == nil || target.Edge != DockCenter {
		return target
	}
	if _, folded := v.placed.Strips[target.Node]; folded {
		return target
	}
	for _, floating := range v.workspace.layout.Floating {
		if floating.Group.ID == target.Node {
			return target
		}
	}
	bar := v.arrangementBounds(v.ui.byID[root.ID+"::list"])
	if bar.Contains(x, y) && x >= bar.X+bar.W-min(24, bar.W*.12) {
		target.Edge, target.Index = DockRight, -1
	}
	return target
}

type dockLanding struct {
	group  string
	bounds Rect
	panels []string
}

func (v *dockView) commitArrangement(drag DragEvent) {
	session := v.drag
	root := v.ui.worldBounds(v.root)
	b := v.preview
	b.X, b.Y = b.X-root.X, b.Y-root.Y
	destination := dockLocate(session.candidate, session.panels[0]).ID
	alone := len(dockGroup(session.candidate, destination).Tabs) == len(session.panels)
	floating := v.ghost.floating
	joined := v.dropLabel == "Add as tab"
	card := v.cardBounds(drag)
	if !floating && b.W > 0 {
		v.landing = &dockLanding{destination, b, session.panels}
	}
	defer func() { v.landing = nil }()
	v.drag, v.preview, v.tabInsertion, v.dropLabel = nil, Rect{}, Rect{}, ""
	v.arrangement = nil
	if err := session.Commit(); err != nil {
		v.ui.emit(v.root, DockError, fmt.Errorf("drop panel: %w", err))
		v.layout()
		return
	}
	if floating {
		return
	}
	if joined || !alone {
		v.startFlight(card, b, "", true)
		return
	}
	v.startFlight(card, b, destination, false)
}

func (v *dockView) applyLanding(m *dockMotion) {
	if landing := v.landing; landing != nil {
		m.groups[landing.group] = landing.bounds
		for _, id := range landing.panels {
			delete(m.tabs, id)
		}
	}
}

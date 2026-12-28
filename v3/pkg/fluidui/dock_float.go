package fluidui

import (
	"fmt"
	"slices"
)

// Floats start at most this size, in logical pixels, stepping by the offset so
// that a stack of them shows every header.
const (
	dockFloatWidth   = 560.
	dockFloatHeight  = 400.
	dockFloatLeast   = 280.
	dockFloatCascade = 24.
)

// dockOrigin records where panels are leaving from, before they leave. A group
// that floats again keeps the way back it already has.
func dockOrigin(layout *DockLayout, source *DockNode, panels []string) *DockOrigin {
	group := dockGroup(layout, source.ID)
	for _, floating := range layout.Floating {
		if floating.Group.ID != group.ID {
			continue
		}
		if len(panels) == len(group.Tabs) {
			return cloneDockOrigin(floating.Origin)
		}
		return &DockOrigin{Target: group.ID, Edge: DockCenter, Index: slices.Index(group.Tabs, panels[0])}
	}
	if len(panels) != len(group.Tabs) {
		return &DockOrigin{Target: group.ID, Edge: DockCenter, Index: slices.Index(group.Tabs, panels[0])}
	}
	parent := dockParent(layout.Root, group.ID)
	if parent == nil {
		return nil
	}
	origin := &DockOrigin{Target: parent.First.ID, Edge: DockRight, Ratio: parent.Ratio, FirstSize: parent.FirstSize, SecondSize: parent.SecondSize}
	if parent.Axis == DockVertical {
		origin.Edge = DockBottom
	}
	if parent.First.ID == group.ID {
		origin.Target, origin.Edge = parent.Second.ID, DockLeft
		if parent.Axis == DockVertical {
			origin.Edge = DockTop
		}
	}
	return origin
}

// freeFloatBounds places a new float near its panel, clear of the floats there.
func (w *DockWorkspace) freeFloatBounds(layout *DockLayout, source *DockNode) Rect {
	viewport := Rect{W: 1000, H: 700}
	if w.view != nil && w.view.root.Bounds.W > 0 && w.view.root.Bounds.H > 0 {
		viewport = Rect{W: w.view.root.Bounds.W, H: w.view.root.Bounds.H}
	}
	near := Rect{W: dockFloatWidth, H: dockFloatHeight}
	if g, err := w.with(*layout).Geometry(viewport); err == nil {
		if b, ok := g.Nodes[source.ID]; ok {
			near = b
		}
		if strip, ok := g.Strips[source.ID]; ok {
			near = strip.Panel
		}
	}
	width := min(viewport.W, max(dockFloatLeast, min(dockFloatWidth, near.W)))
	height := min(viewport.H, max(dockFloatLeast, min(dockFloatHeight, near.H)))
	step := dockFloatCascade * float64(len(layout.Floating)+1)
	x := max(0, min(viewport.W-width, near.X+step))
	y := max(0, min(viewport.H-height, near.Y+step))
	return Rect{X: x / viewport.W, Y: y / viewport.H, W: width / viewport.W, H: height / viewport.H}
}

// Floating reports whether a panel is in a floating group.
func (w *DockWorkspace) Floating(panel string) bool {
	return slices.ContainsFunc(w.layout.Floating, func(f DockFloat) bool { return slices.Contains(f.Group.Tabs, panel) })
}

// Redock returns a panel's floating group to where it floated from. If that place
// has gone, the group docks beside the layout. The content stays mounted.
func (w *DockWorkspace) Redock(panel string) error {
	layout := w.Layout()
	index := slices.IndexFunc(layout.Floating, func(f DockFloat) bool { return slices.Contains(f.Group.Tabs, panel) })
	if index < 0 {
		return fmt.Errorf("dock panel %q is not floating", panel)
	}
	floating := layout.Floating[index]
	layout.Floating = slices.Delete(layout.Floating, index, index+1)
	group := floating.Group
	target := DockTarget{Edge: DockRight, Index: -1}
	origin := floating.Origin
	if origin != nil {
		center := origin.Edge == "" || origin.Edge == DockCenter
		if node := dockGroup(&layout, origin.Target); node != nil && (center && node.Axis == "" || !center && dockFind(layout.Root, node.ID) != nil) {
			target = DockTarget{Node: node.ID, Edge: origin.Edge, Index: origin.Index}
			if center {
				target.Index = min(origin.Index, len(node.Tabs))
			}
		} else {
			origin = nil
		}
	}
	if layout.Root == nil {
		layout.Root = group
	} else if err := w.insert(&layout, group, target); err != nil {
		return err
	}
	if origin != nil {
		if parent := dockParent(layout.Root, group.ID); parent != nil && origin.Ratio > 0 {
			parent.Ratio, parent.FirstSize, parent.SecondSize = origin.Ratio, origin.FirstSize, origin.SecondSize
		}
	}
	return w.commit(layout, DockMoved, group.Tabs)
}

// ToggleFloat floats a docked panel's whole group, or redocks a floating one.
func (w *DockWorkspace) ToggleFloat(panel string) error {
	if w.Floating(panel) {
		return w.Redock(panel)
	}
	group := dockLocate(&w.layout, panel)
	if group == nil {
		return fmt.Errorf("dock panel %q is not visible", panel)
	}
	return w.FloatGroup(group.ID, Rect{})
}

// SetTabClose shows or hides the close button on tabs, which no function depends
// on: Close is always in the panel's menu.
func (w *DockWorkspace) SetTabClose(enabled bool) {
	w.TabClose = enabled
	if w.view != nil {
		w.view.layout()
	}
}

// SetBare draws panels without tab strips or frames, for a workspace that has
// been zoomed down to one panel and is the whole screen.
func (w *DockWorkspace) SetBare(bare bool) {
	w.bare = bare
	if w.view != nil {
		w.view.sync()
	}
}

// SetHeaderControls shows or hides each group's menu and pinned buttons, for a workspace
// that only presents its panels, as a screen before a document is open does.
func (w *DockWorkspace) SetHeaderControls(on bool) {
	w.noControls = !on
	if w.view != nil {
		w.view.layout()
	}
}

// ContentBounds is where a panel's content ends up in a workspace at bounds, in
// the same coordinates, ignoring any transition still running. An auto-hidden
// panel's is where it comes out to.
func (w *DockWorkspace) ContentBounds(panel string, bounds Rect) (Rect, bool) {
	// What is on screen: while a panel is dragged, the layout the drop would make,
	// which the panels already show, so that their content is laid out to it.
	layout := w.layout
	if w.view != nil {
		layout = w.view.presentedLayout()
		if drag := w.view.geometryDrag; drag != nil && drag.revision == w.revision {
			layout = drag.next
		}
	}
	shown := w.with(layout)
	group := dockLocate(&shown.layout, panel)
	if group == nil || bounds.W <= 0 || bounds.H <= 0 {
		return Rect{}, false
	}
	g, err := shown.Geometry(bounds)
	if err != nil {
		return Rect{}, false
	}
	b, ok := g.Nodes[group.ID]
	if !ok {
		return Rect{}, false
	}
	// Content keeps the panel's size at rest, so that coming out asks nothing of it.
	if strip, ok := g.Strips[group.ID]; ok {
		b = strip.Panel
	}
	if !w.bare {
		title := min(w.title(), b.H)
		b.Y, b.H = b.Y+title, b.H-title
		if w.view != nil {
			b = b.Inset(min(w.view.contentPadding(panel), min(b.W, b.H)/2))
		}
	}
	return b, true
}

// floatKey moves or resizes a float from the keyboard, with the focus anywhere in
// its header: Alt and an arrow moves it, Alt, Shift and an arrow resizes it.
func (v *dockView) floatKey(focused *Widget, key Key, mods Modifiers) bool {
	dx, dy := dockKeyDelta(key, .02)
	if !mods.Alt || dx == 0 && dy == 0 {
		return false
	}
	for _, floating := range v.workspace.layout.Floating {
		if !v.ui.descendant(focused, v.groupID(floating.Group.ID)) || !v.inHeader(focused) {
			continue
		}
		kind := "move"
		if mods.Shift {
			kind = "resize"
		}
		b := v.floatGestureBounds(floating, kind, dx, dy, v.root.Bounds)
		if err := v.workspace.ResizeFloat(floating.Group.ID, b); err != nil {
			v.ui.emit(v.root, DockError, err)
		}
		return true
	}
	return false
}

// inHeader reports whether a widget belongs to a group's header: its tab strip
// or the controls around it, rather than the panel's content.
func (v *dockView) inHeader(w *Widget) bool {
	for ; w != nil; w = w.parent {
		if w.Kind == TabsListKind {
			return true
		}
		if w.Kind == TabsContentKind {
			return false
		}
		if w.Kind == TabsKind {
			return false
		}
		if v.isHeaderControl(w) {
			return true
		}
	}
	return false
}

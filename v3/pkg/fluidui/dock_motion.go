package fluidui

// Motion is presentation state only. The committed tree and persisted ratios
// change once per operation; pointer hit testing follows the displayed bounds.
type dockMotion struct {
	start, duration float64
	viewport        Rect
	groups          map[string]Rect
	tabs            map[string]dockTabOrigin
	dividers        map[string]Rect
}
type dockTabOrigin struct {
	group  string
	bounds Rect
}

func (v *dockView) beginMotion(next DockLayout, kind DockEventKind) {
	if kind == DockSelected {
		return
	}
	if v.ui.ReducedMotion || v.workspace.ReducedMotion || v.workspace.AnimationDuration <= 0 || v.instant || kind == DockResized {
		v.motion = nil
		return
	}
	// An interrupted transition continues from the last displayed rectangles.
	m := &dockMotion{start: v.ui.AnimationTime, duration: v.workspace.AnimationDuration.Seconds(), viewport: v.ui.worldBounds(v.root), groups: map[string]Rect{}, tabs: map[string]dockTabOrigin{}, dividers: map[string]Rect{}}
	v.ui.accessibilityHold = max(v.ui.accessibilityHold, m.start+m.duration)
	for _, group := range dockGroups(next) {
		old := v.groups[group.ID]
		if old == nil || old.Hidden || old.Bounds.W <= 0 {
			if source := dockLocate(&v.workspace.layout, group.Active); source != nil {
				old = v.groups[source.ID]
			}
		}
		if old != nil && !old.Hidden && old.Bounds.W > 0 && (old.Opacity == nil || *old.Opacity > 0) {
			m.groups[group.ID] = old.Bounds
			// A group at rest is its strip, whatever size its panel is.
			if _, folded := v.placed.Strips[group.ID]; folded && v.revealShown(group.ID) <= 0 {
				m.groups[group.ID] = v.placed.Nodes[group.ID]
			}
		}
	}
	for id, panel := range v.panels {
		if v.ui.visible(panel.trigger) {
			m.tabs[id] = dockTabOrigin{panel.trigger.Group, panel.trigger.Bounds}
		}
	}
	for id, divider := range v.dividers {
		if !divider.Hidden {
			m.dividers[id] = divider.Bounds
		}
	}
	v.applyLanding(m)
	if len(m.groups) == 0 {
		v.motion = nil
		return
	}
	v.motion = m
}

func (v *dockView) motionProgress() float64 {
	m := v.motion
	if m == nil {
		return 1
	}
	if v.ui.ReducedMotion || v.workspace.ReducedMotion || v.workspace.AnimationDuration <= 0 || m.viewport != v.ui.worldBounds(v.root) || v.geometryDrag != nil {
		v.motion = nil
		return 1
	}
	progress := max(0, min(1, (v.ui.AnimationTime-m.start)/m.duration))
	if progress >= 1 {
		v.motion = nil
		return 1
	}
	return dockEase(progress)
}

func (v *dockView) stepMotion() bool {
	arranged := v.stepArrangement()
	ghost := v.stepGhost()
	flight := v.stepFlight()
	revealed := v.stepReveal()
	if v.motion == nil {
		return arranged || ghost || flight || revealed
	}
	v.layout()
	// Repaint the final sample too, then let the on-demand host return to idle.
	return true
}

// dockEase starts at once and settles without overshoot, as a critically damped
// spring does: nine tenths of the way in half the time.
func dockEase(progress float64) float64 {
	remaining := 1 - progress
	remaining *= remaining
	return 1 - remaining*remaining
}

func dockBlendRect(from, to Rect, progress float64) Rect {
	return Rect{from.X + (to.X-from.X)*progress, from.Y + (to.Y-from.Y)*progress, from.W + (to.W-from.W)*progress, from.H + (to.H-from.H)*progress}
}

func (v *dockView) motionBounds(id string, target Rect, progress float64) Rect {
	if m := v.motion; m != nil {
		if origin, ok := m.groups[id]; ok {
			return dockBlendRect(origin, target, progress)
		}
	}
	return target
}
func (v *dockView) animateTabs(group string, progress float64) {
	m := v.motion
	if m == nil {
		return
	}
	for _, id := range dockGroup(&v.workspace.layout, group).Tabs {
		tab := v.panels[id].trigger
		if old, ok := m.tabs[id]; ok && old.group == tab.Group {
			tab.Bounds = dockBlendRect(old.bounds, tab.Bounds, progress)
		}
	}
}
func (v *dockView) animateDividers(progress float64) {
	m := v.motion
	if m == nil {
		return
	}
	for id, divider := range v.dividers {
		if from, ok := m.dividers[id]; ok && !divider.Hidden {
			divider.Bounds = dockBlendRect(from, divider.Bounds, progress)
		}
	}
}

// During a transition, drop onto the panel under the pointer, rather than its
// eventual destination. The proposed layout still uses committed geometry.
func (v *dockView) presentedDropTarget(bounds Rect, x, y float64) (DockTarget, bool) {
	target, _, valid := v.workspace.DropTarget(bounds, x, y)
	if v.motion == nil || !bounds.Contains(x, y) {
		return target, valid
	}
	hit := v.ui.hit(x, y)
	for id, group := range v.groups {
		if !v.ui.descendant(hit, group.ID) {
			continue
		}
		b := v.ui.worldBounds(group)
		for _, floating := range v.workspace.layout.Floating {
			if floating.Group.ID == id {
				return DockTarget{Node: id, Edge: DockCenter, Index: -1}, true
			}
		}
		edge := dockEdgeAt(bounds, x, y, min(12, min(bounds.W, bounds.H)*.1))
		overTabs := (edge == DockLeft || edge == DockRight) && y < b.Y+v.workspace.title()
		if edge != DockCenter && !overTabs {
			return target, valid
		}
		if y < b.Y+v.workspace.title() {
			return DockTarget{Node: id, Edge: DockCenter, Index: -1}, true
		}
		return DockTarget{Node: id, Edge: dockEdgeAt(b, x, y, min(b.W, b.H)*dockEdgeBand), Index: -1}, true
	}
	return target, valid
}

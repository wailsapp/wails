package fluidui

// A group's strip holds its tabs, a panel's own header row, its toolbar, and its menu.
// A panel alone in its group needs no tab to be told from the others: it is named by a
// title, or by what its header row holds.

const dockHeaderSuffix = "::header"

// dockHeaderRoom is what a header row keeps beside tabs, for a drop-down or a few controls.
const dockHeaderRoom = 150.

// dockHeaderLeast is the narrowest a header row is shown.
const dockHeaderLeast = 40.

// PanelHeaderID is the ID of the row a panel with a Header has in its group's strip,
// for the application to add its controls to, or "" for a panel without one or before
// Mount. The row is a flex row as tall as the strip; it moves with the panel.
func (w *DockWorkspace) PanelHeaderID(panel string) string {
	if w.view == nil || !w.panels[panel].Header {
		return ""
	}
	trigger := w.view.panels[panel].trigger
	if trigger == nil {
		return ""
	}
	return trigger.ID + dockHeaderSuffix
}

// headerSlot is a panel's row in the strip. It takes no presses itself, so the strip
// under its empty part is still the group's to drag; what the application puts in it is
// a header control, which a press works rather than moving the panel.
func (v *dockView) headerSlot(triggerID string) Element {
	e := idNewFlex(triggerID+dockHeaderSuffix, FlexStyle{Position: Absolute, Direction: Row, Gap: 4, AlignItems: AlignCenter, Order: 4000})
	e.Widget.Hidden = true
	e.Widget.component = &componentHooks{clip: true}
	return e
}

// solo is whether a group shows its one panel by a title, not a tab.
func (v *dockView) solo(group *DockNode) bool {
	return v.chrome != nil && v.chrome.Title != nil && group != nil && len(group.Tabs) == 1
}

// soloHeader is whether a group's one panel is named by its header row alone.
func (v *dockView) soloHeader(group *DockNode) bool {
	return v.solo(group) && v.workspace.panels[group.Tabs[0]].Header
}

// layoutHeaderSlot shows the chosen panel's row from x to limit, and hides the others.
func (v *dockView) layoutHeaderSlot(id string, x, _, limit float64) {
	group := dockGroup(&v.workspace.layout, id)
	root := v.groups[id]
	if group == nil || root == nil {
		return
	}
	list := v.ui.byID[root.ID+"::list"]
	for _, panel := range group.Tabs {
		trigger := v.panels[panel].trigger
		if trigger == nil {
			continue
		}
		slot := v.ui.byID[trigger.ID+dockHeaderSuffix]
		if slot == nil {
			continue
		}
		slot.Hidden = panel != root.Tabs.Value || v.workspace.bare || list.Hidden
		if slot.Hidden {
			continue
		}
		start := x + 4
		if v.soloHeader(group) {
			start = x
		}
		b := Rect{X: start, Y: 0, W: max(0, limit-start), H: list.Bounds.H}
		if b.W < dockHeaderLeast {
			slot.Hidden = true // too little room to show anything whole: tabs come first
			continue
		}
		if slot.Bounds != b {
			slot.Bounds = b
			slot.Flex.Width, slot.Flex.Height = Px(b.W), Px(b.H)
		}
		v.ui.layoutFlex(slot)
	}
}

// headerSlotEnd is where the chosen panel's row ends, or 0 with none showing.
func (v *dockView) headerSlotEnd(id string) float64 {
	group := dockGroup(&v.workspace.layout, id)
	if group == nil {
		return 0
	}
	if trigger := v.panels[group.Active].trigger; trigger != nil {
		if slot := v.ui.byID[trigger.ID+dockHeaderSuffix]; slot != nil && !slot.Hidden {
			return slot.Bounds.X + slot.Bounds.W
		}
	}
	return 0
}

// inHeaderSlot is whether w is in a panel's header row: the application's control,
// which a press works, not a press on the strip.
func (v *dockView) inHeaderSlot(w *Widget) bool {
	for ; w != nil; w = w.parent {
		if len(w.ID) > len(dockHeaderSuffix) && w.ID[len(w.ID)-len(dockHeaderSuffix):] == dockHeaderSuffix {
			return true
		}
		if w.Kind == TabsListKind {
			return false
		}
	}
	return false
}

// secondaryDrag readies a drag of a header held with the secondary button: anywhere on
// it, over its tabs and its own controls too, which the primary button works. A tab
// held drags that panel; the rest of the strip, its group.
func (v *dockView) secondaryDrag(target *Widget, x, y float64) bool {
	if target == nil || !v.inHeader(target) || v.workspace.bare {
		return false
	}
	id := v.headerGroup(target)
	group := dockGroup(&v.workspace.layout, id)
	if group == nil || v.workspace.groupFixed(group) {
		return false
	}
	source := v.ui.byID[v.groups[id].ID+"::list"]
	for _, panel := range group.Tabs {
		if trigger := v.panels[panel].trigger; trigger == target && len(group.Tabs) > 1 {
			source = trigger
		}
	}
	if source == nil || !source.Draggable {
		return false
	}
	v.ui.prepareDrag(source, x, y)
	return v.ui.drag != nil
}

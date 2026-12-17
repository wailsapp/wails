package fluidui

import "fmt"

// BeginNativeDragAt starts a host-owned tab or whole-group drag at logical UI
// coordinates. Only a tab or unoccupied title-bar space can initiate it; close,
// add, tab-list and other controls retain their ordinary click behaviour. The
// native host owns capture, cancellation and delivery to other windows.
func (w *DockWorkspace) BeginNativeDragAt(x, y float64) (*DockDrag, error) {
	v := w.view
	if v == nil || !finite(x) || !finite(y) {
		return nil, fmt.Errorf("workspace is not mounted or pointer is invalid")
	}
	if v.ui.selectMenu != nil {
		return nil, fmt.Errorf("a menu is open")
	}
	drag, err := v.nativeDragAt(x, y)
	if err != nil {
		return nil, err
	}
	v.handedOff = v.drag != nil
	// GTK and other native hosts will cancel their widget pointer sequence when
	// the OS takes capture. Keep this session separate from v.drag so that input
	// cancellation cannot accidentally cancel an accepted native payload.
	v.ui.CancelPointer()
	if drag.revision != w.revision || w.view != v {
		drag.Cancel()
		return nil, fmt.Errorf("workspace changed while starting native drag")
	}
	return drag, nil
}

// CanLeaveAt reports whether the drag pressed at a point may leave the window. A
// panel with content and no Recreate cannot be rebuilt in another one, so its drag
// stays in the workspace, and flies back if released outside.
func (w *DockWorkspace) CanLeaveAt(x, y float64) bool {
	v := w.view
	if v == nil {
		return false
	}
	if v.drag != nil {
		return w.canDetach(v.drag.panels)
	}
	drag, err := v.nativeDragAt(x, y)
	if err != nil {
		return false
	}
	defer drag.Cancel()
	return w.canDetach(drag.panels)
}

// nativeDragAt starts from a drag already under way, whose press may no longer be
// over its tab, or else from what is under the pointer.
func (v *dockView) nativeDragAt(x, y float64) (*DockDrag, error) {
	w := v.workspace
	if d := v.drag; d != nil {
		group := dockGroup(&w.layout, d.group)
		if group != nil && len(group.Tabs) == len(d.panels) {
			return w.BeginGroupDrag(d.group)
		}
		return w.BeginTabDrag(d.panels[0])
	}
	hit := v.ui.hit(x, y)
	if hit == nil || !v.ui.available(hit) {
		return nil, fmt.Errorf("pointer is not on a workspace title bar")
	}
	for id, panel := range v.panels {
		if hit == panel.trigger {
			return w.BeginTabDrag(id)
		}
	}
	for id, group := range v.groups {
		if hit.ID == group.ID+"::list" {
			return w.BeginGroupDrag(id)
		}
	}
	return nil, fmt.Errorf("pointer is not on a tab or empty title bar")
}

// PanelIDs returns the source panel order. The copy remains safe to retain after
// cancellation, but CommitTo still rejects a cancelled or stale source session.
func (d *DockDrag) PanelIDs() []string {
	if d == nil {
		return nil
	}
	return append([]string(nil), d.panels...)
}

// PreviewTransfer resolves and highlights a native drag destination. The host
// calls it on drag motion, clears it on leave, then uses the returned target in
// CommitTo on release. Coordinates and returned bounds are in this UI's space.
func (w *DockWorkspace) PreviewTransfer(drag *DockDrag, x, y float64) (DockTarget, Rect, error) {
	w.ClearTransferPreview()
	if drag == nil || drag.closed || drag.revision != drag.workspace.revision || w.view == nil {
		return DockTarget{}, Rect{}, fmt.Errorf("native drag is stale or destination is unmounted")
	}
	v := w.view
	bounds := v.ui.worldBounds(v.root)
	target, _, valid := w.DropTarget(bounds, x, y)
	if !valid {
		return DockTarget{}, Rect{}, fmt.Errorf("pointer is outside docking targets")
	}
	target = v.titlebarEdgeTarget(target, x, y)
	target = v.refineTabTarget(target, DragEvent{X: x, Y: y})
	var preview Rect
	if drag.workspace == w {
		var err error
		preview, err = drag.PreviewTarget(target, bounds)
		if err != nil {
			return DockTarget{}, Rect{}, err
		}
	} else {
		plan, err := drag.workspace.planTransfer(w, drag.panels, target)
		if err != nil {
			return DockTarget{}, Rect{}, err
		}
		for _, id := range drag.panels {
			p := drag.workspace.panels[id]
			if p.Content.Widget != nil && p.Recreate == nil {
				return DockTarget{}, Rect{}, fmt.Errorf("panel %q does not support native-window transfer", id)
			}
		}
		geometry, err := plan.destination.Geometry(bounds)
		if err != nil {
			return DockTarget{}, Rect{}, err
		}
		preview = geometry.Nodes[dockLocate(&plan.destination.layout, drag.panels[0]).ID]
	}
	v.transferPreview.Bounds = Rect{X: preview.X - bounds.X, Y: preview.Y - bounds.Y, W: preview.W, H: preview.H}
	v.transferPreview.Flex.Left, v.transferPreview.Flex.Top = Px(preview.X-bounds.X), Px(preview.Y-bounds.Y)
	v.transferPreview.Flex.Width, v.transferPreview.Flex.Height = Px(preview.W), Px(preview.H)
	v.transferPreview.Hidden = false
	return target, preview, nil
}

// ClearTransferPreview clears a native drop highlight without changing layout.
func (w *DockWorkspace) ClearTransferPreview() {
	if w.view != nil && w.view.transferPreview != nil {
		w.view.transferPreview.Hidden = true
		w.view.tabInsertion = Rect{}
	}
}

// CommitTo finishes a host-owned drag. A successful cross-window transaction
// recreates views from their panel factories; a same-workspace drop retains the
// existing controls. Failed creation leaves the source available for recovery.
func (d *DockDrag) CommitTo(destination *DockWorkspace, target DockTarget) error {
	if d == nil || d.closed || d.revision != d.workspace.revision || destination == nil {
		return fmt.Errorf("native drag is cancelled or stale")
	}
	destination.ClearTransferPreview()
	if destination == d.workspace {
		if destination.view == nil {
			return fmt.Errorf("native drag destination is unmounted")
		}
		if _, err := d.PreviewTarget(target, destination.view.ui.worldBounds(destination.view.root)); err != nil {
			return err
		}
		return d.Commit()
	}
	if err := d.workspace.TransferPanels(destination, d.panels, target); err != nil {
		return err
	}
	d.Cancel()
	return nil
}

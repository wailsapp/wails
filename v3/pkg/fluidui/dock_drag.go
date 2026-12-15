package fluidui

import (
	"fmt"
	"slices"
)

// DockDrag stages a move without changing the live model. The input host owns
// capture and calls Cancel on Escape, focus loss or pointer cancellation. A drop
// outside the workspace clears the candidate. Concurrent model edits invalidate
// the session rather than overwriting newer state on release.
type DockDrag struct {
	workspace *DockWorkspace
	revision  uint64
	initial   DockLayout
	panels    []string
	group     string
	candidate *DockLayout
	// serial is the trial's node counter, so that nodes the drop created keep
	// their IDs and the next operation cannot issue them again.
	serial uint64
	closed bool
	// failure is why the latest target could not be staged.
	failure error
}

func (w *DockWorkspace) BeginTabDrag(panel string) (*DockDrag, error) {
	group := dockLocate(&w.layout, panel)
	if group == nil {
		return nil, fmt.Errorf("dock panel %q is not visible", panel)
	}
	if w.panels[panel].Fixed {
		return nil, fmt.Errorf("dock panel %q is fixed in place", panel)
	}
	return &DockDrag{workspace: w, revision: w.revision, initial: w.Layout(), panels: []string{panel}, group: group.ID}, nil
}

func (w *DockWorkspace) BeginGroupDrag(id string) (*DockDrag, error) {
	group := dockGroup(&w.layout, id)
	if group == nil || group.Axis != "" {
		return nil, fmt.Errorf("unknown dock group %q", id)
	}
	if w.groupFixed(group) {
		return nil, fmt.Errorf("dock group %q holds a panel fixed in place", id)
	}
	return &DockDrag{workspace: w, revision: w.revision, initial: w.Layout(), panels: append([]string(nil), group.Tabs...), group: id}, nil
}

func (d *DockDrag) trial() (*DockWorkspace, error) {
	d.candidate = nil
	if d.closed || d.revision != d.workspace.revision {
		return nil, fmt.Errorf("dock drag is closed or its model changed")
	}
	trial := d.workspace.with(cloneDockLayout(d.initial))
	return trial, nil
}

// PreviewDrop stages the position under the pointer. Bounds is the host's
// logical workspace rectangle. It returns the visual target rectangle.
func (d *DockDrag) PreviewDrop(bounds Rect, x, y float64) (Rect, error) {
	trial, err := d.trial()
	if err != nil {
		return Rect{}, err
	}
	target, _, ok := trial.DropTarget(bounds, x, y)
	if !ok {
		return Rect{}, fmt.Errorf("pointer is outside docking targets")
	}
	return d.stageDrop(trial, target, bounds)
}

// PreviewTarget allows hosts with measured tab strips to supply an exact gap
// index. The resulting preview uses the proposed layout's minimum-size rules.
func (d *DockDrag) PreviewTarget(target DockTarget, bounds Rect) (Rect, error) {
	trial, err := d.trial()
	if err != nil {
		return Rect{}, err
	}
	return d.stageDrop(trial, target, bounds)
}

func (d *DockDrag) stageDrop(trial *DockWorkspace, target DockTarget, bounds Rect) (Rect, error) {
	// Tab-strip hit tests produce an insertion gap before removal; Dock's
	// contract uses the final index after removal.
	if target.Node == d.group && (target.Edge == DockCenter || target.Edge == "") && target.Index >= 0 {
		source := dockGroup(&trial.layout, d.group)
		removedBefore := 0
		for i, id := range source.Tabs {
			if i < target.Index && slices.Contains(d.panels, id) {
				removedBefore++
			}
		}
		target.Index -= removedBefore
	}
	source := dockGroup(&trial.layout, d.group)
	if err := trial.move(source, d.panels, target); err != nil {
		return Rect{}, err
	}
	geometry, err := trial.Geometry(bounds)
	if err != nil {
		return Rect{}, err
	}
	d.candidate, d.serial = &trial.layout, trial.serial
	return geometry.Nodes[dockLocate(&trial.layout, d.panels[0]).ID], nil
}

// PreviewFloat stages an in-app floating destination in normalized coordinates.
func (d *DockDrag) PreviewFloat(bounds Rect) error {
	trial, err := d.trial()
	if err != nil {
		return err
	}
	source := dockGroup(&trial.layout, d.group)
	if err := trial.float(source, d.panels, bounds); err != nil {
		return err
	}
	d.candidate, d.serial = &trial.layout, trial.serial
	return nil
}

func (d *DockDrag) Preview() (DockLayout, bool) {
	if d.closed || d.candidate == nil || d.revision != d.workspace.revision {
		return DockLayout{}, false
	}
	return cloneDockLayout(*d.candidate), true
}

func (d *DockDrag) Commit() error {
	if d.closed || d.candidate == nil || d.revision != d.workspace.revision {
		d.Cancel()
		return fmt.Errorf("dock drag has no current drop candidate")
	}
	layout := *d.candidate
	d.Cancel()
	d.workspace.serial = max(d.workspace.serial, d.serial)
	return d.workspace.commit(layout, DockMoved, d.panels)
}

func (d *DockDrag) Cancel() {
	d.closed, d.candidate = true, nil
}

// groupFixed is whether a group holds a panel that is fixed in place, which moving the
// group would move.
func (w *DockWorkspace) groupFixed(group *DockNode) bool {
	for _, id := range group.Tabs {
		if w.panels[id].Fixed {
			return true
		}
	}
	return false
}

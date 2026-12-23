package fluidui

import (
	"fmt"
	"maps"
	"slices"
)

// DockContent is a view built for a native-window transfer. Recreate must return
// detached Elements without changing either UI. Mounted may add controllers
// below Element and restore their state after registration. It must only modify
// this newly created subtree. The workspace then restores ComponentState for
// each recreated subtree automatically; factories need not copy widget state.
// Keep descendant IDs stable and use StateProvider for controller-owned state.
// An error rolls back all destination additions;
// the original panel remains mounted and its workspace remains unchanged.
// Allocate UI-owned resources in Mounted so removal can dispose them on failure.
type DockContent struct {
	Element Element
	Mounted func() error
}

type dockTransfer struct {
	source, destination *DockWorkspace
	group               *DockNode
	panels              []string
}

// planTransfer validates both models without creating views or changing state.
func (w *DockWorkspace) planTransfer(destination *DockWorkspace, panels []string, target DockTarget) (*dockTransfer, error) {
	if destination == nil || destination == w || len(panels) == 0 {
		return nil, fmt.Errorf("transfer requires distinct workspaces and at least one panel")
	}
	source := &DockWorkspace{panels: maps.Clone(w.panels), layout: w.Layout(), serial: w.serial}
	dest := &DockWorkspace{panels: maps.Clone(destination.panels), layout: destination.Layout(), serial: destination.serial}
	for _, id := range panels {
		panel, ok := source.panels[id]
		if !ok {
			return nil, fmt.Errorf("unknown or repeated transfer panel %q", id)
		}
		if dest.panels[id].ID != "" {
			return nil, fmt.Errorf("destination already owns panel %q", id)
		}
		delete(source.panels, id)
		dest.panels[id] = panel
		if pins, ok := source.layout.Pins[id]; ok {
			delete(source.layout.Pins, id)
			if dest.layout.Pins == nil {
				dest.layout.Pins = make(map[string][]string)
			}
			dest.layout.Pins[id] = pins
		}
	}
	active := panels[0]
	if group := dockLocate(&w.layout, active); group != nil && slices.Contains(panels, group.Active) {
		active = group.Active
	}
	dockDetach(&source.layout, panels)
	for i := len(source.layout.Hidden) - 1; i >= 0; i-- {
		hidden := &source.layout.Hidden[i]
		hidden.Group = dockRemove(hidden.Group, panels)
		if hidden.Group == nil {
			source.layout.Hidden = slices.Delete(source.layout.Hidden, i, i+1)
			continue
		}
		hidden.TabOrder = slices.DeleteFunc(hidden.TabOrder, func(id string) bool { return slices.Contains(panels, id) })
	}
	dockRepairFrame(&source.layout)
	group := &DockNode{ID: dest.nodeID(&dest.layout), Tabs: slices.Clone(panels), Active: active}
	visible := slices.DeleteFunc(slices.Clone(panels), func(id string) bool { return dockLocate(&w.layout, id) == nil })
	if len(visible) > 0 {
		shown := &DockNode{ID: group.ID, Tabs: visible, Active: active}
		if !slices.Contains(visible, active) {
			shown.Active = visible[0]
		}
		if err := dest.insert(&dest.layout, shown, target); err != nil {
			return nil, err
		}
	} else if !validDockEdge(target.Edge) || target.Node != "" && dockGroup(&dest.layout, target.Node) == nil {
		return nil, fmt.Errorf("invalid destination for hidden panels")
	}
	for _, hidden := range w.layout.Hidden {
		closed := slices.DeleteFunc(slices.Clone(hidden.Group.Tabs), func(id string) bool { return !slices.Contains(panels, id) })
		if len(closed) == 0 {
			continue
		}
		selected := hidden.Group.Active
		if !slices.Contains(closed, selected) {
			selected = closed[0]
		}
		origin := target.Node
		if len(visible) > 0 {
			origin = dockLocate(&dest.layout, visible[0]).ID
		}
		edge := target.Edge
		if node := dockGroup(&dest.layout, origin); node != nil && node.Axis != "" && (edge == DockCenter || edge == "") {
			edge = DockRight
		}
		dest.layout.Hidden = append(dest.layout.Hidden, DockHidden{
			Group:  &DockNode{ID: dest.nodeID(&dest.layout), Tabs: closed, Active: selected},
			Target: origin, Origin: origin, Edge: edge, Index: max(0, target.Index),
			TabOrder: slices.DeleteFunc(slices.Clone(hidden.TabOrder), func(id string) bool { return dest.panels[id].ID == "" }),
		})
	}
	if err := source.validate(source.layout); err != nil {
		return nil, err
	}
	if err := dest.validate(dest.layout); err != nil {
		return nil, err
	}
	return &dockTransfer{source: source, destination: dest, group: group, panels: slices.Clone(panels)}, nil
}

// TransferPanels moves panel ownership to another workspace. The destination
// selects the transferred group; hidden panels in the request remain closed.
// Mounted workspaces must belong to different UIs and each nonempty panel must
// supply Recreate. Existing same-workspace moves use Dock or DockGroup and retain
// the original controls. Both workspaces publish DockTransferred after success.
// Calls, including factories and callbacks, belong to the shared UI goroutine.
func (w *DockWorkspace) TransferPanels(destination *DockWorkspace, panels []string, target DockTarget) error {
	plan, err := w.planTransfer(destination, panels, target)
	if err != nil {
		return err
	}
	if (w.view == nil) != (destination.view == nil) {
		return fmt.Errorf("both transfer workspaces must be mounted, or both unmounted")
	}
	if w.view != nil && w.view.ui == destination.view.ui {
		return fmt.Errorf("native transfer requires separate UIs; use Dock within one workspace")
	}
	sourceRevision, destinationRevision := w.revision, destination.revision
	sourceView, destinationView := w.view, destination.view
	var rollback func()
	if sourceView != nil {
		for _, id := range panels {
			p := w.panels[id]
			if p.Content.Widget != nil && p.Recreate == nil {
				return fmt.Errorf("panel %q does not support native-window transfer", id)
			}
		}
		rollback, err = destinationView.mountTransferred(plan, sourceView.ui)
		if err != nil {
			return err
		}
		if w.revision != sourceRevision || destination.revision != destinationRevision || w.view != sourceView || destination.view != destinationView {
			rollback()
			return fmt.Errorf("workspace changed while preparing transfer")
		}
	}
	// Publish both ownership registries before any removal hooks or application
	// notifications run. Destination creation has completed, so source cleanup
	// cannot lose content because a new native view failed to initialise.
	w.panels, w.layout, w.serial = plan.source.panels, plan.source.layout, plan.source.serial
	destination.panels, destination.layout, destination.serial = plan.destination.panels, plan.destination.layout, plan.destination.serial
	w.revision++
	destination.revision++
	sourceRevision, destinationRevision = w.revision, destination.revision
	if sourceView != nil {
		sourceView.retireTransferred(panels)
		if w.view == sourceView {
			sourceView.sync()
		}
		if destination.view == destinationView {
			destinationView.sync()
		}
	}
	if w.OnEvent != nil && w.revision == sourceRevision {
		w.OnEvent(DockEvent{Kind: DockTransferred, PanelIDs: slices.Clone(panels), Layout: w.Layout()})
	}
	if destination.OnEvent != nil && destination.revision == destinationRevision {
		destination.OnEvent(DockEvent{Kind: DockTransferred, PanelIDs: slices.Clone(panels), Layout: destination.Layout()})
	}
	return nil
}

func (v *dockView) mountTransferred(plan *dockTransfer, source *UI) (func(), error) {
	owned := make(map[*Widget]bool, len(source.widgets)+len(v.ui.widgets))
	for _, widget := range source.widgets {
		owned[widget] = true
	}
	for _, widget := range v.ui.widgets {
		owned[widget] = true
	}
	contents := make([]DockContent, 0, len(plan.panels))
	states := make([]ComponentState, 0, len(plan.panels))
	for _, id := range plan.panels {
		panel := plan.destination.panels[id]
		state := ComponentState{}
		if panel.Content.Widget != nil {
			var err error
			state, err = source.CaptureComponentState(panel.Content.Widget.ID)
			if err != nil {
				return nil, err
			}
		}
		states = append(states, state)
		content := DockContent{}
		if panel.Recreate != nil {
			var err error
			content, err = panel.Recreate(v.ui)
			if err != nil {
				return nil, fmt.Errorf("recreate panel %q: %w", id, err)
			}
			if content.Element.Widget != nil {
				content.Element, err = detachedDockElement(content.Element, owned, make(map[*Widget]bool))
				if err != nil {
					return nil, fmt.Errorf("recreate panel %q: %w", id, err)
				}
			}
		}
		panel.Content = content.Element
		plan.destination.panels[id] = panel
		contents = append(contents, content)
	}
	before := maps.Clone(v.ui.byID)
	groups, panels, dividers := maps.Clone(v.groups), maps.Clone(v.panels), maps.Clone(v.dividers)
	rollback := func() {
		// Initializers may add generated child widgets. Remove every new root,
		// including a partially initialised controller, through normal disposal.
		for _, widget := range append([]*Widget(nil), v.ui.widgets...) {
			if before[widget.ID] == nil && v.ui.byID[widget.ID] == widget && (widget.Parent == "" || before[widget.Parent] != nil) {
				_ = v.ui.Remove(widget.ID)
			}
		}
		v.groups, v.panels, v.dividers = groups, panels, dividers
	}
	group := v.groupElementWithPanels(plan.group, true, plan.destination.panels)
	group.Widget.Hidden = true
	if err := v.ui.AddTree(group); err != nil {
		rollback()
		return nil, err
	}
	id := v.groupID(plan.group.ID)
	v.groups[plan.group.ID] = v.ui.byID[id]
	for _, panel := range plan.panels {
		v.panels[panel] = dockPanelWidgets{trigger: v.ui.byID[id+"::tab:"+panel], content: v.ui.byID[id+"::panel:"+panel]}
	}
	if err := v.prepare(plan.destination.layout); err != nil {
		rollback()
		return nil, err
	}
	for i, content := range contents {
		if content.Mounted != nil {
			if err := content.Mounted(); err != nil {
				rollback()
				return nil, fmt.Errorf("initialise transferred panel: %w", err)
			}
		}
		if states[i].root != "" {
			if content.Element.Widget == nil {
				rollback()
				return nil, fmt.Errorf("recreated panel %q has no content", plan.panels[i])
			}
			if err := v.ui.RestoreComponentState(content.Element.Widget.ID, states[i]); err != nil {
				rollback()
				return nil, err
			}
		}
	}
	return rollback, nil
}

// Resolve compound constructors once, checking all returned widgets before any
// registration can overwrite Parent, selection or lifecycle on a live source.
func detachedDockElement(element Element, owned, seen map[*Widget]bool) (Element, error) {
	if element.Widget != nil && owned[element.Widget] {
		return Element{}, fmt.Errorf("factory returned a mounted widget %q", element.Widget.ID)
	}
	element = element.built()
	if element.Widget == nil {
		return element, nil
	}
	if owned[element.Widget] || seen[element.Widget] {
		return Element{}, fmt.Errorf("factory returned a mounted or repeated widget %q", element.Widget.ID)
	}
	seen[element.Widget] = true
	element.Children = slices.Clone(element.Children)
	for i, child := range element.Children {
		var err error
		element.Children[i], err = detachedDockElement(child, owned, seen)
		if err != nil {
			return Element{}, err
		}
	}
	return element, nil
}

func (v *dockView) retireTransferred(panels []string) {
	var retiring []string
	for _, id := range panels {
		widgets := v.panels[id]
		delete(v.panels, id)
		if widgets.trigger != nil {
			retiring = append(retiring, widgets.trigger.ID+"::tabx", widgets.trigger.ID)
		}
		if widgets.content != nil {
			retiring = append(retiring, widgets.content.ID)
		}
	}
	for _, id := range retiring {
		if v.ui.byID[id] != nil {
			_ = v.ui.Remove(id)
		}
	}
}

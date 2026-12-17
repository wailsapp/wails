package fluidui

import (
	"fmt"
	"slices"
)

type DockEdge string

const (
	DockCenter DockEdge = "center"
	DockLeft   DockEdge = "left"
	DockRight  DockEdge = "right"
	DockTop    DockEdge = "top"
	DockBottom DockEdge = "bottom"
)

// DockTarget refers to a docked node or floating group. Center inserts tabs;
// edges split a docked node. Empty Node means the whole root (or empty workspace).
// Index is the final insertion index; -1 appends. It is ignored for edge drops.
type DockTarget struct {
	Node  string
	Edge  DockEdge
	Index int
}

func validDockEdge(edge DockEdge) bool {
	return edge == "" || edge == DockCenter || edge == DockLeft || edge == DockRight || edge == DockTop || edge == DockBottom
}

func dockGroup(layout *DockLayout, id string) *DockNode {
	if node := dockFind(layout.Root, id); node != nil {
		return node
	}
	for _, floating := range layout.Floating {
		if floating.Group.ID == id {
			return floating.Group
		}
	}
	return nil
}

func dockPanelGroup(node *DockNode, panel string) *DockNode {
	if node == nil || slices.Contains(node.Tabs, panel) {
		return node
	}
	if found := dockPanelGroup(node.First, panel); found != nil {
		return found
	}
	return dockPanelGroup(node.Second, panel)
}

func dockLocate(layout *DockLayout, panel string) *DockNode {
	if group := dockPanelGroup(layout.Root, panel); group != nil {
		return group
	}
	for _, floating := range layout.Floating {
		if slices.Contains(floating.Group.Tabs, panel) {
			return floating.Group
		}
	}
	return nil
}

// nodeID issues an ID unused by the layout and by detached nodes on their way
// back into it.
func (w *DockWorkspace) nodeID(layout *DockLayout, detached ...*DockNode) string {
	for {
		w.serial++
		id := fmt.Sprintf("dock-%d", w.serial)
		if dockGroup(layout, id) != nil || slices.ContainsFunc(detached, func(node *DockNode) bool { return dockFind(node, id) != nil }) {
			continue
		}
		used := slices.ContainsFunc(layout.Hidden, func(h DockHidden) bool { return h.Group.ID == id })
		if !used {
			return id
		}
	}
}

// dockRemove prunes empty groups and unary splits without replacing survivors.
func dockRemove(node *DockNode, panels []string) *DockNode {
	if node == nil {
		return nil
	}
	if node.Axis != "" {
		node.First, node.Second = dockRemove(node.First, panels), dockRemove(node.Second, panels)
		if node.First == nil {
			return node.Second
		}
		if node.Second == nil {
			return node.First
		}
		return node
	}
	old := slices.Index(node.Tabs, node.Active)
	node.Tabs = slices.DeleteFunc(node.Tabs, func(id string) bool { return slices.Contains(panels, id) })
	if len(node.Tabs) == 0 {
		return nil
	}
	if !slices.Contains(node.Tabs, node.Active) {
		node.Active = node.Tabs[min(old, len(node.Tabs)-1)]
	}
	return node
}

func dockDetach(layout *DockLayout, panels []string) {
	layout.Root = dockRemove(layout.Root, panels)
	for i := len(layout.Floating) - 1; i >= 0; i-- {
		layout.Floating[i].Group = dockRemove(layout.Floating[i].Group, panels)
		if layout.Floating[i].Group == nil {
			layout.Floating = slices.Delete(layout.Floating, i, i+1)
		}
	}
}

func dockRepairFrame(layout *DockLayout) {
	if dockFind(layout.Root, layout.Frame) == nil {
		layout.Frame = ""
	}
	if dockFind(layout.Root, layout.PreviousFrame) == nil {
		layout.PreviousFrame = ""
	}
}

func dockReplace(node **DockNode, id string, replacement *DockNode) bool {
	if *node == nil {
		return false
	}
	if (*node).ID == id {
		*node = replacement
		return true
	}
	return dockReplace(&(*node).First, id, replacement) || dockReplace(&(*node).Second, id, replacement)
}

func (w *DockWorkspace) insert(layout *DockLayout, group *DockNode, target DockTarget) error {
	if !validDockEdge(target.Edge) {
		return fmt.Errorf("unknown docking edge %q", target.Edge)
	}
	if layout.Root == nil && target.Node == "" {
		layout.Root = group
		return nil
	}
	if target.Node == "" {
		target.Node = layout.Root.ID
	}
	node := dockGroup(layout, target.Node)
	if node == nil {
		return fmt.Errorf("unknown docking target %q", target.Node)
	}
	if target.Edge == DockCenter || target.Edge == "" {
		if node.Axis != "" || target.Index < -1 || target.Index > len(node.Tabs) {
			return fmt.Errorf("centre docking requires a tab group and valid index")
		}
		index := target.Index
		if index == -1 {
			index = len(node.Tabs)
		}
		node.Tabs = slices.Insert(node.Tabs, index, group.Tabs...)
		node.Active = group.Active
		return nil
	}
	if dockFind(layout.Root, target.Node) == nil {
		return fmt.Errorf("edge docking requires a docked target")
	}
	axis, before := DockHorizontal, false
	switch target.Edge {
	case DockLeft:
		before = true
	case DockRight:
	case DockTop:
		axis, before = DockVertical, true
	case DockBottom:
		axis = DockVertical
	default:
		return fmt.Errorf("unknown docking edge %q", target.Edge)
	}
	split := &DockNode{ID: w.nodeID(layout, group), Axis: axis, Ratio: .5, First: node, Second: group}
	if before {
		split.First, split.Second = split.Second, split.First
	}
	// A panel keeps the width, or height, it had where it came from, as long as that
	// leaves the panel beside it the larger part: a narrow tree stays narrow rather
	// than taking half of what it is dropped beside.
	if size, extent := w.keptSize(group, target.Node, axis); size > 0 && extent > 0 && size < extent/2 {
		available := max(1, extent-dockDividerSize)
		if before {
			split.FirstSize, split.Ratio = size, size/available
		} else {
			split.SecondSize, split.Ratio = size, 1-size/available
		}
	}
	dockReplace(&layout.Root, target.Node, split)
	return nil
}

// Dock moves one visible tab. Index is interpreted after removal for reorders.
func (w *DockWorkspace) Dock(panel string, target DockTarget) error {
	group := dockLocate(&w.layout, panel)
	if group == nil {
		return fmt.Errorf("dock panel %q is not visible", panel)
	}
	return w.move(group, []string{panel}, target)
}

func (w *DockWorkspace) DockGroup(id string, target DockTarget) error {
	group := dockGroup(&w.layout, id)
	if group == nil || group.Axis != "" {
		return fmt.Errorf("unknown dock group %q", id)
	}
	return w.move(group, group.Tabs, target)
}

func (w *DockWorkspace) move(source *DockNode, panels []string, target DockTarget) error {
	layout := w.Layout()
	if target.Node == source.ID && len(panels) == len(source.Tabs) {
		return nil
	}
	group := dockPart(&layout, w, source, panels)
	// Detaching an entire root child can collapse the old root split.
	if layout.Root != nil && target.Node == layout.Root.ID && target.Edge != "" && target.Edge != DockCenter {
		target.Node = ""
	}
	// Likewise, any target split containing the source may collapse: the drop
	// then lands beside what survives of that split.
	if node := dockGroup(&layout, target.Node); node != nil && node.Axis != "" {
		survivor := dockRemove(cloneDockNode(node), panels)
		if survivor == nil {
			return nil
		}
		target.Node = survivor.ID
	}
	dockDetach(&layout, panels)
	if err := w.insert(&layout, group, target); err != nil {
		return err
	}
	dockRepairFrame(&layout)
	return w.commit(layout, DockMoved, panels)
}

func (w *DockWorkspace) Select(panel string) error {
	layout := w.Layout()
	group := dockLocate(&layout, panel)
	if group == nil {
		return fmt.Errorf("dock panel %q is not visible", panel)
	}
	group.Active = panel
	dockRaiseFloat(&layout, group.ID)
	if layout.Frame != "" && dockPanelGroup(dockFind(layout.Root, layout.Frame), panel) == nil && dockPanelGroup(layout.Root, panel) != nil {
		layout.Frame, layout.PreviousFrame = "", ""
	}
	return w.commit(layout, DockSelected, []string{panel})
}

func dockRaiseFloat(layout *DockLayout, id string) {
	for i, floating := range layout.Floating {
		if floating.Group.ID == id {
			copy(layout.Floating[i:], layout.Floating[i+1:])
			layout.Floating[len(layout.Floating)-1] = floating
			return
		}
	}
}

// Float tears a tab out into an in-app window. FloatGroup moves the entire group.
// Bounds are fractions of the workspace. A zero Rect floats it near where it was,
// clear of other floats. Redock returns it to where it came from.
func (w *DockWorkspace) Float(panel string, bounds Rect) error {
	group := dockLocate(&w.layout, panel)
	if group == nil {
		return fmt.Errorf("dock panel %q is not visible", panel)
	}
	return w.float(group, []string{panel}, bounds)
}

func (w *DockWorkspace) FloatGroup(id string, bounds Rect) error {
	group := dockGroup(&w.layout, id)
	if group == nil || group.Axis != "" {
		return fmt.Errorf("unknown dock group %q", id)
	}
	return w.float(group, group.Tabs, bounds)
}

// dockPart is the group some of a group's tabs make when they leave it. All of them
// are the same group, with its ID and its auto-hide; fewer are a new one.
func dockPart(layout *DockLayout, w *DockWorkspace, source *DockNode, panels []string) *DockNode {
	group := &DockNode{ID: source.ID, Tabs: slices.Clone(panels), Active: panels[0], AutoHide: source.AutoHide}
	if slices.Contains(panels, source.Active) {
		group.Active = source.Active
	}
	if len(panels) != len(source.Tabs) {
		group.ID, group.AutoHide = w.nodeID(layout), false
	}
	return group
}

func (w *DockWorkspace) float(source *DockNode, panels []string, bounds Rect) error {
	layout := w.Layout()
	if bounds == (Rect{}) {
		bounds = w.freeFloatBounds(&layout, source)
	}
	if err := validDockFloat(bounds); err != nil {
		return err
	}
	group := dockPart(&layout, w, source, panels)
	origin := dockOrigin(&layout, source, panels)
	dockDetach(&layout, panels)
	layout.Floating = append(layout.Floating, DockFloat{Group: group, Bounds: bounds, Origin: origin})
	dockRepairFrame(&layout)
	return w.commit(layout, DockMoved, panels)
}

func (w *DockWorkspace) ResizeFloat(id string, bounds Rect) error {
	layout := w.Layout()
	for i := range layout.Floating {
		if layout.Floating[i].Group.ID == id {
			layout.Floating[i].Bounds = bounds
			layout.Floating[i].PreviousBounds = nil
			return w.commit(layout, DockResized, layout.Floating[i].Group.Tabs)
		}
	}
	return fmt.Errorf("unknown floating group %q", id)
}

func (w *DockWorkspace) ResizeSplit(id string, ratio float64) error {
	layout := w.Layout()
	node := dockFind(layout.Root, id)
	if node == nil || node.Axis == "" {
		return fmt.Errorf("unknown dock split %q", id)
	}
	node.Ratio = ratio
	if w.view != nil && w.view.root.Bounds.W > 0 {
		viewport := Rect{W: w.view.root.Bounds.W, H: w.view.root.Bounds.H}
		if g, err := w.with(layout).Geometry(viewport); err == nil {
			extent := g.Nodes[id].W
			if node.Axis == DockVertical {
				extent = g.Nodes[id].H
			}
			dockSizeSplit(node, max(1, extent-dockDividerSize))
		}
	}
	return w.commit(layout, DockResized, nil)
}

func (w *DockWorkspace) Hide(panel string) error {
	group := dockLocate(&w.layout, panel)
	if group == nil {
		return fmt.Errorf("dock panel %q is not visible", panel)
	}
	return w.hide(group, []string{panel})
}

func (w *DockWorkspace) Close(panel string) error {
	if w.panels[panel].Unclosable {
		return fmt.Errorf("dock panel %q cannot be closed", panel)
	}
	return w.Hide(panel)
}

// CloseGroup closes every closable tab in a group in one transaction. Protected
// tabs stay open. Closed content is retained and each tab can be reopened alone.
func (w *DockWorkspace) CloseGroup(id string) error {
	group := dockGroup(&w.layout, id)
	if group == nil || group.Axis != "" {
		return fmt.Errorf("unknown dock group %q", id)
	}
	var panels []string
	for _, panel := range group.Tabs {
		if !w.panels[panel].Unclosable {
			panels = append(panels, panel)
		}
	}
	if len(panels) == 0 {
		return fmt.Errorf("dock group %q has no closable tabs", id)
	}
	return w.hide(group, panels)
}

func (w *DockWorkspace) hide(source *DockNode, panels []string) error {
	layout := w.Layout()
	group := dockGroup(&layout, source.ID)
	hidden := DockHidden{Group: &DockNode{ID: group.ID, Tabs: slices.Clone(panels), Active: panels[0], AutoHide: group.AutoHide}, Origin: group.ID, TabOrder: slices.Clone(group.Tabs), Index: slices.Index(group.Tabs, panels[0])}
	if slices.Contains(panels, group.Active) {
		hidden.Group.Active = group.Active
	}
	// A group may already have closed tabs, or may itself have been restored.
	// Carry that shared origin through subsequent close/reopen operations.
	for _, old := range layout.Hidden {
		if old.Target == group.ID && old.Origin != "" && (old.Edge == "" || old.Edge == DockCenter) {
			hidden.Origin = old.Origin
			hidden.TabOrder = dockMergeTabOrder(hidden.TabOrder, old.TabOrder)
		}
	}
	if len(group.Tabs) > len(panels) {
		hidden.Target = group.ID
		hidden.Group.ID = w.nodeID(&layout)
	} else if parent := dockParent(layout.Root, group.ID); parent != nil {
		hidden.Target, hidden.Edge, hidden.Ratio = parent.First.ID, DockRight, parent.Ratio
		if parent.Axis == DockVertical {
			hidden.Edge = DockBottom
		}
		if parent.First.ID == group.ID {
			hidden.Target, hidden.Edge = parent.Second.ID, DockLeft
			if parent.Axis == DockVertical {
				hidden.Edge = DockTop
			}
		}
	}
	for _, floating := range layout.Floating {
		if floating.Group.ID == group.ID {
			bounds := floating.Bounds
			hidden.Bounds, hidden.PreviousBounds, hidden.FloatOrigin = &bounds, floating.PreviousBounds, floating.Origin
		}
	}
	for i := range layout.Hidden {
		old := &layout.Hidden[i]
		if old.Origin == hidden.Origin {
			old.Target, old.Edge, old.Ratio = hidden.Target, hidden.Edge, hidden.Ratio
			old.Bounds, old.PreviousBounds, old.FloatOrigin = hidden.Bounds, hidden.PreviousBounds, hidden.FloatOrigin
			old.TabOrder = slices.Clone(hidden.TabOrder)
		}
	}
	dockDetach(&layout, panels)
	layout.Hidden = append(layout.Hidden, hidden)
	dockRepairFrame(&layout)
	return w.commit(layout, DockHiddenEvent, panels)
}

// dockMergeTabOrder keeps the live ordering and inserts already closed tabs at
// their former neighbour, so reopening in a different order remains predictable.
func dockMergeTabOrder(current, previous []string) []string {
	result := slices.Clone(current)
	for i, panel := range previous {
		if slices.Contains(result, panel) {
			continue
		}
		at := len(result)
		for _, next := range previous[i+1:] {
			if index := slices.Index(result, next); index >= 0 {
				at = index
				break
			}
		}
		result = slices.Insert(result, at, panel)
	}
	return result
}

func dockReopenIndex(tabs, order []string, panel string, fallback int) int {
	index := slices.Index(order, panel)
	if index < 0 {
		return min(fallback, len(tabs))
	}
	for i, id := range tabs {
		if next := slices.Index(order, id); next > index {
			return i
		}
	}
	return len(tabs)
}

// Reopen restores one closed tab, retaining its controls and original tab order.
func (w *DockWorkspace) Reopen(panel string) error {
	layout := w.Layout()
	for i, hidden := range layout.Hidden {
		if !slices.Contains(hidden.Group.Tabs, panel) {
			continue
		}
		group := &DockNode{ID: hidden.Group.ID, Tabs: []string{panel}, Active: panel, AutoHide: hidden.Group.AutoHide}
		origin := hidden.Origin
		if origin == "" {
			origin = hidden.Group.ID
		}
		if len(hidden.Group.Tabs) == 1 {
			layout.Hidden = slices.Delete(layout.Hidden, i, i+1)
		} else {
			group.ID = w.nodeID(&layout)
			if len(hidden.TabOrder) == 0 {
				hidden.TabOrder = slices.Clone(hidden.Group.Tabs)
			}
			layout.Hidden[i].Group = dockRemove(layout.Hidden[i].Group, []string{panel})
			layout.Hidden[i].Origin = origin
		}
		target := DockTarget{Edge: DockRight, Index: -1}
		if hidden.Edge != "" && hidden.Edge != DockCenter {
			target.Edge = hidden.Edge
		}
		if node := dockGroup(&layout, hidden.Target); node != nil && (hidden.Edge == "" || hidden.Edge == DockCenter || dockFind(layout.Root, node.ID) != nil) {
			target = DockTarget{Node: node.ID, Edge: hidden.Edge, Index: dockReopenIndex(node.Tabs, hidden.TabOrder, panel, hidden.Index)}
		} else if hidden.Bounds != nil {
			layout.Floating = append(layout.Floating, DockFloat{Group: group, Bounds: *hidden.Bounds, PreviousBounds: hidden.PreviousBounds, Origin: hidden.FloatOrigin})
		}
		if dockLocate(&layout, panel) == nil {
			if err := w.insert(&layout, group, target); err != nil {
				return err
			}
			if target.Edge != "" && target.Edge != DockCenter && hidden.Ratio > 0 && target.Node != "" {
				if parent := dockParent(layout.Root, group.ID); parent != nil {
					parent.Ratio = hidden.Ratio
				}
			}
		}
		restored := dockLocate(&layout, panel)
		for j := range layout.Hidden {
			other := &layout.Hidden[j]
			if other.Origin == origin {
				other.Target, other.Edge, other.Ratio = restored.ID, DockCenter, 0
				other.TabOrder = slices.Clone(hidden.TabOrder)
			}
		}
		// The requested tab must be visible even if another group was maximised.
		if layout.Frame != "" && dockPanelGroup(dockFind(layout.Root, layout.Frame), panel) == nil && dockPanelGroup(layout.Root, panel) != nil {
			layout.Frame, layout.PreviousFrame = "", ""
		}
		return w.commit(layout, DockReopened, []string{panel})
	}
	return fmt.Errorf("dock panel %q is not hidden", panel)
}

func dockParent(node *DockNode, id string) *DockNode {
	if node == nil || node.Axis == "" {
		return nil
	}
	if node.First.ID == id || node.Second.ID == id {
		return node
	}
	if parent := dockParent(node.First, id); parent != nil {
		return parent
	}
	return dockParent(node.Second, id)
}

// Frame zooms the layout to a docked group or split. Empty means overview.
// Floating groups remain above this framing and are not camera targets.
func (w *DockWorkspace) Frame(id string) error {
	layout := w.Layout()
	layout.Frame, layout.PreviousFrame = id, ""
	return w.commit(layout, DockNavigated, nil)
}

func (w *DockWorkspace) ToggleMaximize(id string) error {
	layout := w.Layout()
	for i := range layout.Floating {
		floating := &layout.Floating[i]
		if floating.Group.ID != id {
			continue
		}
		if floating.PreviousBounds == nil {
			previous := floating.Bounds
			floating.PreviousBounds = &previous
			floating.Bounds = Rect{W: 1, H: 1}
		} else {
			floating.Bounds = *floating.PreviousBounds
			floating.PreviousBounds = nil
		}
		dockRaiseFloat(&layout, id)
		return w.commit(layout, DockNavigated, nil)
	}
	if layout.Frame == id {
		layout.Frame, layout.PreviousFrame = layout.PreviousFrame, ""
	} else {
		layout.PreviousFrame, layout.Frame = layout.Frame, id
	}
	return w.commit(layout, DockNavigated, nil)
}

func (w *DockWorkspace) StepOut() error {
	parent := dockParent(w.layout.Root, w.layout.Frame)
	id := ""
	if parent != nil && parent != w.layout.Root {
		id = parent.ID
	}
	return w.Frame(id)
}

// SetTitle renames a panel's tab, as a document panel does for the file it shows.
func (w *DockWorkspace) SetTitle(panel, title string) error {
	p, ok := w.panels[panel]
	if !ok {
		return fmt.Errorf("dock panel %q does not exist", panel)
	}
	if p.Title == title {
		return nil
	}
	p.Title = title
	w.panels[panel] = p
	if id := w.PanelTabID(panel); id != "" {
		if tab := w.view.ui.byID[id]; tab != nil {
			tab.Text = title
		}
		// The strip is laid out again only when its group changes shape: say it has.
		if group := dockLocate(&w.layout, panel); group != nil {
			delete(w.view.shapes, group.ID)
		}
	}
	return nil
}

// keptSize is the size along axis that group's panels had before this change, and the
// size of the target they are put beside, or zeros where either is not known: before
// the workspace is laid out, or for panels that were not showing.
func (w *DockWorkspace) keptSize(group *DockNode, target string, axis DockAxis) (size, extent float64) {
	if w.shown.W <= 0 || w.shown.H <= 0 || len(group.Tabs) == 0 {
		return 0, 0
	}
	g, err := w.Geometry(w.shown)
	if err != nil {
		return 0, 0
	}
	from := dockLocate(&w.layout, group.Tabs[0])
	if from == nil {
		return 0, 0
	}
	b, ok := g.Nodes[from.ID]
	if !ok {
		return 0, 0
	}
	t, ok := g.Nodes[target]
	if !ok {
		if w.layout.Root == nil {
			return 0, 0
		}
		t = g.Nodes[w.layout.Root.ID]
	}
	if axis == DockVertical {
		return b.H, t.H
	}
	return b.W, t.W
}

package workspaces

import (
	"fmt"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// centerLeast is the width the middle of the workspace keeps, whatever the side
// columns ask for, while the window has that much to give.
const centerLeast = 360

// floatLeast is a width a float may always have, if the area does.
const floatLeast = 320

// commit shows the state in the dock, in one transaction.
func (w *Workspace) commit() error {
	w.projecting = true
	defer func() { w.projecting = false }()
	w.setMotion()
	return w.dock.RestoreLayout(w.project(w.state))
}

// project writes a state as a dock layout: the splits and groups that have something
// showing, with everything else set aside and remembered in the state.
func (w *Workspace) project(s State) fluidui.DockLayout {
	layout := fluidui.DockLayout{Version: 1, Pins: s.Pins}
	alias := map[string]string{}
	show := func(id string) bool { return w.shown(s, id) }
	layout.Root = w.projectNode(s, s.Root, alias, show)
	for _, f := range s.Floating {
		tabs := floatingTabs(f.Root, show)
		if len(tabs) == 0 {
			continue
		}
		active := activeTab(f.Root, tabs)
		layout.Floating = append(layout.Floating, fluidui.DockFloat{Group: &fluidui.DockNode{ID: f.Root.ID, Tabs: tabs, Active: active, AutoHide: f.Root.AutoHide}, Bounds: w.toFraction(f.Bounds), PreviousBounds: f.Maximized, Origin: f.Origin})
	}
	var anchor string
	if first := firstGroup(layout.Root); first != nil {
		anchor = first.ID
	}
	for _, r := range roots(&s) {
		walk(r, func(n *LayoutNode) {
			for _, id := range n.Tabs {
				if show(id) {
					continue
				}
				entry := fluidui.DockHidden{Group: &fluidui.DockNode{ID: "hidden:" + id, Tabs: []string{id}, Active: id}, Target: anchor, Edge: fluidui.DockRight, Unlisted: w.withdrawn[id]}
				if len(visibleTabs(n, show)) > 0 && r == s.Root {
					entry.Target, entry.Edge = n.ID, fluidui.DockCenter
				}
				layout.Hidden = append(layout.Hidden, entry)
			}
		})
	}
	dockID := func(id string) string {
		if to, ok := alias[id]; ok {
			return to
		}
		return id
	}
	inTree := func(id string) bool { return id != "" && dockNodeIn(layout.Root, id) }
	if len(s.ZoomPath) > 0 {
		if frame := dockID(s.ZoomPath[len(s.ZoomPath)-1]); inTree(frame) {
			layout.Frame = frame
			if len(s.ZoomPath) > 1 {
				if previous := dockID(s.ZoomPath[len(s.ZoomPath)-2]); inTree(previous) {
					layout.PreviousFrame = previous
				}
			}
		}
	}
	return layout
}

func (w *Workspace) shown(s State, id string) bool {
	index := slices.IndexFunc(s.Panels, func(p PanelState) bool { return p.ID == id })
	return index >= 0 && s.Panels[index].Visible && !w.withdrawn[id]
}

func (w *Workspace) projectNode(s State, n *LayoutNode, alias map[string]string, show func(string) bool) *fluidui.DockNode {
	if n == nil {
		return nil
	}
	if len(n.Children) == 0 {
		tabs := visibleTabs(n, show)
		if len(tabs) == 0 {
			return nil
		}
		return &fluidui.DockNode{ID: n.ID, Tabs: tabs, Active: activeTab(n, tabs), AutoHide: n.AutoHide}
	}
	var kids []*fluidui.DockNode
	var sizes []float64
	var sources []string
	for i, child := range n.Children {
		if kid := w.projectNode(s, child, alias, show); kid != nil {
			kids, sizes, sources = append(kids, kid), append(sizes, n.Sizes[i]), append(sources, child.ID)
		}
	}
	if len(kids) == 0 {
		return nil
	}
	if len(kids) == 1 {
		alias[n.ID] = kids[0].ID
		return kids[0]
	}
	axis := fluidui.DockHorizontal
	if n.Vertical {
		axis = fluidui.DockVertical
	}
	split := foldSplit(n.ID, axis, kids, sizes, sources, s.Widths, 0)
	if len(kids) == 2 && (n.FirstSize > 0 || n.SecondSize > 0) {
		split.FirstSize, split.SecondSize = n.FirstSize, n.SecondSize
	}
	return split
}

// foldSplit nests a run of children into two-part splits, each ratio being its first
// child's share of what is left, so that every size on a saved layout survives.
// Side columns keep their width in pixels as the window changes.
func foldSplit(id string, axis fluidui.DockAxis, kids []*fluidui.DockNode, sizes []float64, sources []string, widths map[Side]float64, depth int) *fluidui.DockNode {
	if len(kids) == 1 {
		return kids[0]
	}
	total := 0.
	for _, size := range sizes {
		total += size
	}
	name := id
	if depth > 0 {
		name = fmt.Sprintf("%s#%d", id, depth)
	}
	split := &fluidui.DockNode{ID: name, Axis: axis, Ratio: max(.001, min(.999, sizes[0]/total)), First: kids[0], Second: foldSplit(id, axis, kids[1:], sizes[1:], sources[1:], widths, depth+1)}
	if sources[0] == "left-stack" {
		split.FirstSize = widths[Left]
	}
	if len(kids) == 2 && sources[1] == "right-stack" {
		split.SecondSize = widths[Right]
	}
	return split
}

func firstGroup(node *fluidui.DockNode) *fluidui.DockNode {
	for node != nil && node.Axis != "" {
		node = node.First
	}
	return node
}

func dockNodeIn(node *fluidui.DockNode, id string) bool {
	return node != nil && (node.ID == id || dockNodeIn(node.First, id) || dockNodeIn(node.Second, id))
}

func activeTab(n *LayoutNode, tabs []string) string {
	if slices.Contains(tabs, n.Active) {
		return n.Active
	}
	return tabs[0]
}

// floatingTabs reads a float's tabs. An older snapshot may have a split there.
func floatingTabs(root *LayoutNode, show func(string) bool) []string {
	var tabs []string
	walk(root, func(n *LayoutNode) { tabs = append(tabs, visibleTabs(n, show)...) })
	return tabs
}

func (w *Workspace) area() fluidui.Rect {
	if w.bounds.W > 0 && w.bounds.H > 0 {
		return fluidui.Rect{W: w.bounds.W, H: w.bounds.H}
	}
	return fluidui.Rect{W: 1200, H: 800}
}

// floatShare is the most of the area a float is given, so that it stays a panel over the
// work rather than a second window covering it.
const floatShare = .75

func (w *Workspace) toFraction(b fluidui.Rect) fluidui.Rect {
	area := w.area()
	b.W, b.H = min(b.W, max(area.W*floatShare, min(area.W, floatLeast))), min(b.H, area.H)
	b.X, b.Y = max(0, min(b.X, area.W-b.W)), max(0, min(b.Y, area.H-b.H))
	return fluidui.Rect{X: b.X / area.W, Y: b.Y / area.H, W: b.W / area.W, H: b.H / area.H}
}

// dockChanged takes in what the person did in the dock. The state goes on saying
// where hidden and withdrawn panels belong, which the dock's own layout does not.
func (w *Workspace) dockChanged(event fluidui.DockEvent) {
	if w.projecting {
		return
	}
	s := w.Snapshot()
	var settle bool
	switch event.Kind {
	case fluidui.DockHiddenEvent, fluidui.DockReopened:
		for i, p := range s.Panels {
			if slices.Contains(event.PanelIDs, p.ID) {
				s.Panels[i].Visible = event.Kind == fluidui.DockReopened
			}
		}
		s.ZoomPath, settle = nil, true
	case fluidui.DockSelected:
		for _, id := range event.PanelIDs {
			if group := findPanel(&s, id); group != nil {
				group.Active = id
			}
		}
	case fluidui.DockNavigated:
		s.ZoomPath = nil
		if frame := event.Layout.Frame; frame != "" {
			if event.Layout.PreviousFrame != "" {
				s.ZoomPath = append(s.ZoomPath, event.Layout.PreviousFrame)
			}
			s.ZoomPath = append(s.ZoomPath, frame)
		}
		w.readFloats(&s, event.Layout)
	case fluidui.DockPinned:
		s.Pins = event.Layout.Pins
	default:
		w.readLayout(&s, event.Layout)
	}
	w.state = s
	if settle {
		if err := w.commit(); err != nil && w.app.OnEvent != nil {
			w.app.OnEvent(fluidui.Event{ID: w.id, Type: fluidui.DockError, Value: err})
		}
	}
	w.changed()
}

// readLayout replaces the tree with the dock's, and puts what is not showing back.
func (w *Workspace) readLayout(s *State, layout fluidui.DockLayout) {
	old := cloneState(*s)
	s.Root = treeNode(layout.Root)
	s.Pins = layout.Pins
	w.readFloats(s, layout)
	s.ZoomPath = nil
	if layout.Frame != "" {
		s.ZoomPath = []string{layout.Frame}
	}
	for _, r := range roots(&old) {
		walk(r, func(n *LayoutNode) {
			for _, id := range n.Tabs {
				if !w.shown(old, id) {
					w.replaceHidden(s, n, id)
				}
			}
		})
	}
	// A column pulled by hand keeps the width it was given.
	if s.Root != nil && len(s.Root.Children) == 2 {
		if size := s.Root.FirstSize; size > 0 {
			s.Widths[Left] = size
		}
		if last := s.Root.Children[1]; last.SecondSize > 0 {
			s.Widths[Right] = last.SecondSize
		}
	}
}

func (w *Workspace) readFloats(s *State, layout fluidui.DockLayout) {
	area := w.area()
	s.Floating = nil
	for _, f := range layout.Floating {
		b := fluidui.Rect{X: f.Bounds.X * area.W, Y: f.Bounds.Y * area.H, W: f.Bounds.W * area.W, H: f.Bounds.H * area.H}
		s.Floating = append(s.Floating, FloatingGroup{Root: &LayoutNode{ID: f.Group.ID, Tabs: slices.Clone(f.Group.Tabs), Active: f.Group.Active, AutoHide: f.Group.AutoHide}, Bounds: b, Origin: f.Origin, Maximized: f.PreviousBounds})
	}
}

// replaceHidden returns a panel that is not showing to its group, or beside the
// layout when the person has moved that group's last visible tab somewhere else.
func (w *Workspace) replaceHidden(s *State, from *LayoutNode, id string) {
	if group := findNode(s, from.ID); group != nil && len(group.Children) == 0 {
		group.Tabs = append(group.Tabs, id)
		return
	}
	leaf := &LayoutNode{ID: from.ID, Tabs: []string{id}, Active: id, AutoHide: from.AutoHide}
	if s.Root == nil {
		s.Root = leaf
		return
	}
	s.Root = &LayoutNode{ID: w.nextID(), Children: []*LayoutNode{s.Root, leaf}, Sizes: []float64{4, 1}}
}

func treeNode(node *fluidui.DockNode) *LayoutNode {
	if node == nil {
		return nil
	}
	if node.Axis == "" {
		return &LayoutNode{ID: node.ID, Tabs: slices.Clone(node.Tabs), Active: node.Active, AutoHide: node.AutoHide}
	}
	return &LayoutNode{ID: node.ID, Vertical: node.Axis == fluidui.DockVertical, Children: []*LayoutNode{treeNode(node.First), treeNode(node.Second)},
		Sizes: []float64{node.Ratio, 1 - node.Ratio}, FirstSize: node.FirstSize, SecondSize: node.SecondSize}
}

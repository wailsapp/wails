package workspaces

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Dock moves a panel to a target panel's tab group. Center appends a tab;
// Left/Right/Top/Bottom split the target group along that edge. An empty target
// splits the entire docked layout, making an outer-edge drop unambiguous.
func (w *Workspace) Dock(panelID, targetID string, side Side) error {
	if w.panelIndex(panelID) < 0 {
		return fmt.Errorf("unknown workspace panel %q", panelID)
	}
	if side != Center && side != Left && side != Right && side != Top && side != Bottom {
		return fmt.Errorf("invalid dock edge %q", side)
	}
	if panelID == targetID {
		return nil
	}
	s := w.Snapshot()
	if targetID != "" && findPanel(&s, targetID) == nil {
		return fmt.Errorf("unknown dock target %q", targetID)
	}
	incoming := w.detachedTab(&s, panelID)
	target := s.Root
	if targetID != "" {
		target = findPanel(&s, targetID)
	}
	if target == nil {
		s.Root = incoming
	} else if side == Center {
		if len(target.Children) > 0 {
			return fmt.Errorf("tab docking requires a panel target")
		}
		target.Tabs = append(target.Tabs, panelID)
		target.Active = panelID
	} else {
		w.insertSplit(&s, target, incoming, side)
	}
	for i, p := range s.Panels {
		if p.ID == panelID {
			s.Panels[i].Visible = true
			if p.Side != Center && (side == Left || side == Right) {
				s.Panels[i].Side = side
			}
		}
	}
	return w.Restore(s)
}
func (w *Workspace) insertSplit(s *State, target, incoming *LayoutNode, side Side) {
	children := []*LayoutNode{target, incoming}
	if side == Left || side == Top {
		children[0], children[1] = incoming, target
	}
	next := &LayoutNode{ID: w.nextID(), Vertical: side == Top || side == Bottom, Children: children, Sizes: []float64{1, 1}}
	replace(s, target.ID, next)
}

// Move retains the original side-column API. It places each side's panels in
// registration order for legacy layouts; custom layouts keep their other splits.
func (w *Workspace) Move(panelID string, side Side) error {
	if side != Left && side != Right {
		return fmt.Errorf("dock target must be left or right")
	}
	s := w.Snapshot()
	for i, p := range s.Panels {
		if p.ID == panelID {
			if p.Side == Center {
				return fmt.Errorf("center panel cannot be moved with Move; use Dock")
			}
			s.Panels[i].Side, s.Panels[i].Visible = side, true
			if legacyLayout(s) {
				s.Root = legacyTree(s)
				s.ZoomPath = nil
			} else {
				return w.Dock(panelID, "", side)
			}
			return w.Restore(s)
		}
	}
	return fmt.Errorf("unknown workspace panel %q", panelID)
}

// SetAvailable withdraws a panel that does not apply at the moment: it leaves both
// the layout and the tray, and keeps its place for when it returns. Unlike
// SetVisible this is not the user's choice, so it is not part of the saved state.
func (w *Workspace) SetAvailable(panelID string, available bool) error {
	if w.panelIndex(panelID) < 0 {
		return fmt.Errorf("unknown workspace panel %q", panelID)
	}
	if w.withdrawn[panelID] != available {
		return nil
	}
	if available {
		delete(w.withdrawn, panelID)
	} else {
		w.withdrawn[panelID] = true
	}
	if err := w.commit(); err != nil {
		return err
	}
	if w.OnLayout != nil {
		w.OnLayout()
	}
	return nil
}

// SetAvailability makes exactly the panels in available available and withdraws the
// rest, with one layout for all of them, where SetAvailable lays out once for each.
func (w *Workspace) SetAvailability(available []string) error {
	for _, id := range available {
		if w.panelIndex(id) < 0 {
			return fmt.Errorf("unknown workspace panel %q", id)
		}
	}
	changed := false
	for _, p := range w.panels {
		want := slices.Contains(available, p.ID)
		if w.withdrawn[p.ID] != want {
			continue
		}
		changed = true
		if want {
			delete(w.withdrawn, p.ID)
		} else {
			w.withdrawn[p.ID] = true
		}
	}
	if !changed {
		return nil
	}
	if err := w.commit(); err != nil {
		return err
	}
	if w.OnLayout != nil {
		w.OnLayout()
	}
	return nil
}

// SetAutoHide turns auto-hide on or off for the tab group a panel is in: at rest the
// group is a strip with its panel menu on it, and its neighbours have the space. It
// comes out over them when the pointer rests on the strip or the focus moves in, at
// the size it had. The person has the same switch in the panel's menu. A floating
// group has no neighbours to give way to, so it is refused.
func (w *Workspace) SetAutoHide(panelID string, on bool) error {
	s := w.Snapshot()
	group := findPanel(&s, panelID)
	if group == nil {
		return fmt.Errorf("unknown workspace panel %q", panelID)
	}
	if slices.ContainsFunc(s.Floating, func(f FloatingGroup) bool { return f.Root.ID == group.ID }) {
		return fmt.Errorf("workspace panel %q is floating", panelID)
	}
	if group.AutoHide == on {
		return nil
	}
	group.AutoHide = on
	return w.Restore(s)
}

// AutoHide reports whether a panel's tab group is set to auto-hide.
func (w *Workspace) AutoHide(panelID string) bool {
	group := findPanel(&w.state, panelID)
	return group != nil && group.AutoHide
}

// Activate selects an existing tab without moving or remounting any content. One in
// an auto-hidden group comes out for a moment, having been asked for.
func (w *Workspace) Activate(panelID string) error {
	s := w.Snapshot()
	group := findPanel(&s, panelID)
	if group == nil {
		return fmt.Errorf("unknown workspace panel %q", panelID)
	}
	group.Active = panelID
	for i, p := range s.Panels {
		if p.ID == panelID {
			s.Panels[i].Visible = true
		}
	}
	if err := w.Restore(s); err != nil {
		return err
	}
	if w.dock.AutoHide(panelID) {
		return w.dock.Reveal(panelID)
	}
	return nil
}

// Reveal brings an auto-hidden panel out for a moment, leaving the layout as it is.
func (w *Workspace) Reveal(panelID string) error { return w.dock.Reveal(panelID) }

// Showing reports whether a panel is on screen, as opposed to behind another tab.
func (w *Workspace) Showing(panelID string) bool {
	if !w.visible(panelID) {
		return false
	}
	group := findPanel(&w.state, panelID)
	return group != nil && group.Active == panelID
}

// Reorder places a panel at a zero-based index in its existing tab group.
func (w *Workspace) Reorder(panelID string, index int) error {
	s := w.Snapshot()
	group := findPanel(&s, panelID)
	if group == nil || index < 0 || index >= len(group.Tabs) {
		return fmt.Errorf("invalid tab reorder")
	}
	old := slices.Index(group.Tabs, panelID)
	group.Tabs = slices.Delete(group.Tabs, old, old+1)
	group.Tabs = slices.Insert(group.Tabs, index, panelID)
	return w.Restore(s)
}
func (w *Workspace) SetVisible(panelID string, visible bool) error {
	s := w.Snapshot()
	for i, p := range s.Panels {
		if p.ID == panelID {
			if p.Visible == visible {
				return nil
			}
			s.Panels[i].Visible = visible
			s.ZoomPath = nil
			if visible {
				if n := findPanel(&s, panelID); n != nil {
					n.Active = panelID
				}
			}
			return w.Restore(s)
		}
	}
	return fmt.Errorf("unknown workspace panel %q", panelID)
}

// Float detaches one panel into an independently movable/resizable window.
func (w *Workspace) Float(panelID string, bounds fluidui.Rect) error {
	if w.panelIndex(panelID) < 0 {
		return fmt.Errorf("unknown workspace panel %q", panelID)
	}
	s := w.Snapshot()
	incoming := w.detachedTab(&s, panelID)
	s.Floating = append(s.Floating, FloatingGroup{Root: incoming, Bounds: bounds})
	for i, p := range s.Panels {
		if p.ID == panelID {
			s.Panels[i].Visible = true
		}
	}
	return w.Restore(s)
}

// Zoom expands a panel's tab group. ZoomGroup also accepts split node IDs,
// allowing a nested workspace to be expanded before zooming one of its panels.
func (w *Workspace) Zoom(panelID string) error {
	group := findPanel(&w.state, panelID)
	if group == nil {
		return fmt.Errorf("unknown workspace panel %q", panelID)
	}
	return w.ZoomGroup(group.ID)
}
func (w *Workspace) ZoomGroup(nodeID string) error {
	target := findNode(&w.state, nodeID)
	if target == nil || !visibleNode(target, w.visible) {
		return fmt.Errorf("unknown or hidden zoom group %q", nodeID)
	}
	s := w.Snapshot()
	if len(s.ZoomPath) > 0 {
		last := s.ZoomPath[len(s.ZoomPath)-1]
		if last == nodeID {
			return w.Unzoom()
		}
		ancestor := findNode(&s, last)
		inside := false
		walk(ancestor, func(n *LayoutNode) { inside = inside || n.ID == nodeID })
		if !inside {
			s.ZoomPath = nil
		}
	}
	s.ZoomPath = append(s.ZoomPath, nodeID)
	return w.Restore(s)
}

// Unzoom exits exactly one level, restoring its retained split sizes.
func (w *Workspace) Unzoom() error {
	if len(w.state.ZoomPath) == 0 {
		return nil
	}
	s := w.Snapshot()
	s.ZoomPath = s.ZoomPath[:len(s.ZoomPath)-1]
	return w.Restore(s)
}

// SetBare draws panels with no tab strip or frame, for a zoomed panel that is the
// whole screen rather than part of a workspace.
func (w *Workspace) SetBare(bare bool) error {
	if w.bare == bare {
		return nil
	}
	w.bare = bare
	w.dock.SetBare(bare)
	if w.outer.W <= 0 {
		return nil
	}
	return w.Layout(w.outer)
}

// SetHeaderControls shows or hides the panels' menus and pinned buttons.
func (w *Workspace) SetHeaderControls(on bool) error {
	w.dock.SetHeaderControls(on)
	if w.outer.W <= 0 {
		return nil
	}
	return w.Layout(w.outer)
}

// HandleKey routes Escape after the UI has handled open menus and active drags.
func (w *Workspace) HandleKey(key fluidui.Key, _ fluidui.Modifiers) bool {
	if key == fluidui.KeyEscape && len(w.state.ZoomPath) > 0 {
		_ = w.Unzoom()
		return true
	}
	return false
}

// FloatGroup detaches a complete tab group or nested split without flattening
// its children. Use a LayoutNode ID from Snapshot.
func (w *Workspace) FloatGroup(nodeID string, bounds fluidui.Rect) error {
	s := w.Snapshot()
	node := findNode(&s, nodeID)
	if node == nil || len(node.Children) > 0 {
		return fmt.Errorf("unknown workspace tab group %q", nodeID)
	}
	takeNode(&s, nodeID)
	s.Floating = append(s.Floating, FloatingGroup{Root: node, Bounds: bounds})
	s.ZoomPath = nil
	return w.Restore(s)
}

// HandleEvent used to carry the workspace's own chrome. The dock takes its events
// directly now, so a host's routing finds nothing here to do.
func (w *Workspace) HandleEvent(fluidui.Event) bool { return false }

func takeNode(s *State, id string) {
	s.Root = removeNode(s.Root, id)
	fs := s.Floating[:0]
	for _, f := range s.Floating {
		f.Root = removeNode(f.Root, id)
		if f.Root != nil {
			fs = append(fs, f)
		}
	}
	s.Floating = fs
}
func removeNode(n *LayoutNode, id string) *LayoutNode {
	if n == nil || n.ID == id {
		return nil
	}
	if len(n.Children) == 0 {
		return n
	}
	children, sizes := []*LayoutNode{}, []float64{}
	for i, c := range n.Children {
		if next := removeNode(c, id); next != nil {
			children = append(children, next)
			sizes = append(sizes, n.Sizes[i])
		}
	}
	n.Children, n.Sizes = children, sizes
	if len(children) == 0 {
		return nil
	}
	if len(children) == 1 {
		return children[0]
	}
	return n
}

func legacyLayout(s State) bool {
	if len(s.Floating) > 0 {
		return false
	}
	legacy := true
	walk(s.Root, func(n *LayoutNode) {
		if strings.HasPrefix(n.ID, "node-") || strings.HasPrefix(n.ID, "dock-") || len(n.Tabs) > 1 {
			legacy = false
		}
	})
	return legacy
}

func (w *Workspace) detachedTab(s *State, id string) *LayoutNode {
	group := findPanel(s, id)
	nodeID, autoHide := group.ID, group.AutoHide
	if len(group.Tabs) > 1 {
		nodeID, autoHide = w.nextID(), false
	}
	detach(s, id)
	return &LayoutNode{ID: nodeID, Tabs: []string{id}, Active: id, AutoHide: autoHide}
}

// Redock returns a floating panel to where it was docked from, as its menu's Dock does.
func (w *Workspace) Redock(panelID string) error { return w.dock.Redock(panelID) }

// Floats are the floating groups on show, by the panels in them, with where each is
// drawn on the screen.
func (w *Workspace) Floats() map[string]fluidui.Rect {
	floats := map[string]fluidui.Rect{}
	if len(w.state.Floating) == 0 {
		return floats
	}
	g, err := w.dock.Geometry(w.bounds)
	if err != nil {
		return floats
	}
	for _, f := range w.state.Floating {
		frame, ok := g.Nodes[f.Root.ID]
		if !ok {
			continue
		}
		for _, id := range floatingTabs(f.Root, w.visible) {
			floats[id] = frame
		}
	}
	return floats
}

package workspaces

import (
	"fmt"
	"slices"
)

func cloneNode(n *LayoutNode) *LayoutNode {
	if n == nil {
		return nil
	}
	c := *n
	c.Tabs = append([]string(nil), n.Tabs...)
	c.Sizes = append([]float64(nil), n.Sizes...)
	c.Children = make([]*LayoutNode, len(n.Children))
	for i, k := range n.Children {
		c.Children[i] = cloneNode(k)
	}
	return &c
}

// legacyTree makes the default arrangement. A Bottom panel sits under the centre
// one, so the side columns keep their full height.
func legacyTree(s State) *LayoutNode {
	root := &LayoutNode{ID: "columns"}
	for _, side := range []Side{Left, Center, Right} {
		node := &LayoutNode{ID: string(side) + "-stack", Vertical: true}
		for _, p := range s.Panels {
			if p.Side == side || side == Center && p.Side == Bottom {
				node.Children = append(node.Children, &LayoutNode{ID: "group:" + p.ID, Tabs: []string{p.ID}, Active: p.ID})
				node.Sizes = append(node.Sizes, s.Shares[p.ID])
			}
		}
		if len(node.Children) > 0 {
			root.Children = append(root.Children, node)
			size := s.Widths[side]
			if side == Center {
				size = 656
			}
			root.Sizes = append(root.Sizes, size)
		}
	}
	return root
}

// tabBeside moves a panel out of its own group and into another panel's.
func tabBeside(root *LayoutNode, panel, beside string) {
	var target *LayoutNode
	walk(root, func(n *LayoutNode) {
		if slices.Contains(n.Tabs, beside) {
			target = n
		}
	})
	if target == nil {
		return
	}
	walk(root, func(n *LayoutNode) {
		for i, child := range n.Children {
			if slices.Equal(child.Tabs, []string{panel}) {
				n.Children = slices.Delete(n.Children, i, i+1)
				n.Sizes = slices.Delete(n.Sizes, i, i+1)
				target.Tabs = append(target.Tabs, panel)
				return
			}
		}
	})
}
func walk(n *LayoutNode, visit func(*LayoutNode)) {
	if n == nil {
		return
	}
	visit(n)
	for _, c := range n.Children {
		walk(c, visit)
	}
}
func roots(s *State) []*LayoutNode {
	r := []*LayoutNode{}
	if s.Root != nil {
		r = append(r, s.Root)
	}
	for _, f := range s.Floating {
		r = append(r, f.Root)
	}
	return r
}
func findNode(s *State, id string) *LayoutNode {
	var found *LayoutNode
	for _, r := range roots(s) {
		walk(r, func(n *LayoutNode) {
			if n.ID == id {
				found = n
			}
		})
	}
	return found
}
func findPanel(s *State, id string) *LayoutNode {
	var found *LayoutNode
	for _, r := range roots(s) {
		walk(r, func(n *LayoutNode) {
			if slices.Contains(n.Tabs, id) {
				found = n
			}
		})
	}
	return found
}
func removePanel(n *LayoutNode, id string) *LayoutNode {
	if n == nil {
		return nil
	}
	if len(n.Children) == 0 {
		if index := slices.Index(n.Tabs, id); index >= 0 {
			n.Tabs = slices.Delete(n.Tabs, index, index+1)
			if n.Active == id {
				n.Active = ""
				if len(n.Tabs) > 0 {
					n.Active = n.Tabs[min(index, len(n.Tabs)-1)]
				}
			}
		}
		if len(n.Tabs) == 0 {
			return nil
		}
		return n
	}
	children, sizes := []*LayoutNode{}, []float64{}
	for i, c := range n.Children {
		if next := removePanel(c, id); next != nil {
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
func detach(s *State, id string) {
	s.Root = removePanel(s.Root, id)
	floating := s.Floating[:0]
	for _, f := range s.Floating {
		f.Root = removePanel(f.Root, id)
		if f.Root != nil {
			floating = append(floating, f)
		}
	}
	s.Floating = floating
	s.ZoomPath = nil
}
func replaceNode(n *LayoutNode, id string, next *LayoutNode) *LayoutNode {
	if n == nil {
		return nil
	}
	if n.ID == id {
		return next
	}
	for i, c := range n.Children {
		n.Children[i] = replaceNode(c, id, next)
	}
	return n
}
func replace(s *State, id string, next *LayoutNode) {
	s.Root = replaceNode(s.Root, id, next)
	for i := range s.Floating {
		s.Floating[i].Root = replaceNode(s.Floating[i].Root, id, next)
	}
}
func validateTree(s State, known map[string]bool) error {
	ids, panels, visited := map[string]bool{}, map[string]bool{}, map[*LayoutNode]bool{}
	var validate func(*LayoutNode, int) error
	validate = func(n *LayoutNode, depth int) error {
		if n == nil || visited[n] || depth > 128 || n.ID == "" || ids[n.ID] {
			return fmt.Errorf("invalid, duplicate or cyclic workspace node")
		}
		visited[n] = true
		ids[n.ID] = true
		if len(n.Children) == 0 {
			if len(n.Tabs) == 0 || !slices.Contains(n.Tabs, n.Active) || len(n.Sizes) > 0 {
				return fmt.Errorf("invalid tab group %q", n.ID)
			}
			for _, id := range n.Tabs {
				if !known[id] || panels[id] {
					return fmt.Errorf("invalid or duplicated tab %q", id)
				}
				panels[id] = true
			}
			return nil
		}
		if len(n.Tabs) > 0 || n.Active != "" || len(n.Sizes) != len(n.Children) || n.AutoHide {
			return fmt.Errorf("invalid split %q", n.ID)
		}
		for i, c := range n.Children {
			if !finite(n.Sizes[i]) || n.Sizes[i] <= 0 || n.Sizes[i] > 1e6 {
				return fmt.Errorf("invalid split share")
			}
			if err := validate(c, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	for _, r := range roots(&s) {
		if err := validate(r, 0); err != nil {
			return err
		}
	}
	for _, f := range s.Floating {
		b := f.Bounds
		for _, v := range []float64{b.X, b.Y, b.W, b.H} {
			if !finite(v) {
				return fmt.Errorf("invalid floating bounds")
			}
		}
		if b.W < 80 || b.H < 60 {
			return fmt.Errorf("floating bounds are too small")
		}
	}
	if len(panels) != len(known) {
		return fmt.Errorf("layout must contain every registered panel")
	}
	for _, id := range s.ZoomPath {
		if !ids[id] {
			return fmt.Errorf("unknown zoom node %q", id)
		}
	}
	return nil
}
func visibleTabs(n *LayoutNode, visible func(string) bool) []string {
	var out []string
	for _, id := range n.Tabs {
		if visible(id) {
			out = append(out, id)
		}
	}
	return out
}
func visibleNode(n *LayoutNode, visible func(string) bool) bool {
	if n == nil {
		return false
	}
	if len(visibleTabs(n, visible)) > 0 {
		return true
	}
	for _, c := range n.Children {
		if visibleNode(c, visible) {
			return true
		}
	}
	return false
}

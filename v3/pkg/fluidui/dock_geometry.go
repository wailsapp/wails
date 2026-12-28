package fluidui

import (
	"fmt"
	"math"
)

const dockDividerSize = 6.
const dockTitleHeight = 36.

// dockStripSize is how thick an auto-hidden group is at rest: room for the control
// on it, in the frame every panel has.
const dockStripSize = 28.

// Pointer bands, as fractions of a panel's smaller side. A docked panel splits on
// the wider one. A float passes over panels, so only the narrow one catches it.
const (
	dockEdgeBand      = .28
	dockFloatEdgeBand = .14
)

func (w *DockWorkspace) title() float64 {
	if w.titleHeight > 0 {
		return w.titleHeight
	}
	return dockTitleHeight
}

// DockGeometry uses logical UI coordinates. Floating is ordered back to front.
// Nodes contains only the currently framed subtree and visible floating groups.
// An auto-hidden group is at rest here, its strip in Nodes. Strips says how it
// comes out.
type DockGeometry struct {
	Bounds   Rect
	Nodes    map[string]Rect
	Groups   []string
	Floating []string
	Dividers []DockDivider
	Strips   map[string]DockStrip
}

// DockStrip is an auto-hidden group at rest. Edge is the side of the panel the strip
// stays on, away from the neighbours it gave its space to, and the panel comes out
// from there to Panel, over them. Panel is the size the group has when it is not hidden.
type DockStrip struct {
	Edge  DockEdge
	Panel Rect
	// split holds the size Panel comes from, in the child on one side of it.
	split string
	first bool
}

type DockDivider struct {
	Node   string
	Axis   DockAxis
	Bounds Rect
}

// Geometry respects panel minimum sizes when space permits. When the viewport
// cannot fit those minima, space is shared proportionally instead of producing
// negative bounds or pushing controls outside the workspace. Stored ratios stay
// unchanged, so expanding the window restores the requested layout.
func (w *DockWorkspace) Geometry(bounds Rect) (DockGeometry, error) {
	g := DockGeometry{Bounds: bounds, Nodes: make(map[string]Rect), Strips: make(map[string]DockStrip)}
	if !finite(bounds.X) || !finite(bounds.Y) || !finite(bounds.W) || !finite(bounds.H) || !finite(bounds.X+bounds.W) || !finite(bounds.Y+bounds.H) || bounds.W <= 0 || bounds.H <= 0 {
		return g, fmt.Errorf("dock viewport must be finite and positive")
	}
	root := w.layout.Root
	if w.layout.Frame != "" {
		root = dockFind(root, w.layout.Frame)
	}
	w.layoutDockNode(&g, root, bounds, dockFold{})
	w.placeStrips(&g, bounds)
	for _, floating := range w.layout.Floating {
		b := floating.Bounds
		b = Rect{bounds.X + b.X*bounds.W, bounds.Y + b.Y*bounds.H, b.W * bounds.W, b.H * bounds.H}
		mw, mh := w.minimum(floating.Group)
		b.W, b.H = min(bounds.W, max(b.W, mw)), min(bounds.H, max(b.H, mh))
		b.X, b.Y = min(b.X, bounds.X+bounds.W-b.W), min(b.Y, bounds.Y+bounds.H-b.H)
		g.Nodes[floating.Group.ID] = b
		g.Floating = append(g.Floating, floating.Group.ID)
	}
	return g, nil
}

func (w *DockWorkspace) minimum(node *DockNode) (float64, float64) {
	if node == nil {
		return 0, 0
	}
	if node.Axis != "" {
		aw, ah := w.minimum(node.First)
		bw, bh := w.minimum(node.Second)
		if node.Axis == DockHorizontal {
			return min(math.MaxFloat64, aw+bw+dockDividerSize), max(ah, bh)
		}
		return max(aw, bw), min(math.MaxFloat64, ah+bh+dockDividerSize)
	}
	width, height := 120., 64.
	for _, id := range node.Tabs {
		panel := w.panels[id]
		width, height = max(width, panel.MinWidth), max(height, panel.MinHeight+w.title())
	}
	return width, height
}

// dockFolded reports a node with nothing left showing at rest.
func dockFolded(node *DockNode) bool {
	if node.Axis == "" {
		return node.AutoHide
	}
	return dockFolded(node.First) && dockFolded(node.Second)
}

// resting is minimum with auto-hidden groups as strips. It is the whole size of a
// node that has folded.
func (w *DockWorkspace) resting(node *DockNode) (float64, float64) {
	if node == nil {
		return 0, 0
	}
	if node.Axis == "" {
		if node.AutoHide {
			return dockStripSize, dockStripSize
		}
		return w.minimum(node)
	}
	aw, ah := w.resting(node.First)
	bw, bh := w.resting(node.Second)
	if node.Axis == DockHorizontal {
		return aw + bw + dockDividerSize, max(ah, bh)
	}
	return max(aw, bw), ah + bh + dockDividerSize
}

// dockFold is what a folded node has from the split that took its space. Everything
// inside it comes out the same way, sized by that split.
type dockFold struct {
	edge  DockEdge
	split string
	first bool
}

func (f dockFold) folded() bool { return f.edge != "" }

func (w *DockWorkspace) layoutDockNode(g *DockGeometry, node *DockNode, bounds Rect, fold dockFold) {
	if node == nil {
		return
	}
	g.Nodes[node.ID] = bounds
	if node.Axis == "" {
		g.Groups = append(g.Groups, node.ID)
		if fold.folded() {
			g.Strips[node.ID] = DockStrip{Edge: fold.edge, split: fold.split, first: fold.first}
		}
		return
	}
	aw, ah := w.resting(node.First)
	bw, bh := w.resting(node.Second)
	extent, low, high := bounds.W, aw, bw
	lowEdge, highEdge := DockLeft, DockRight
	if node.Axis == DockVertical {
		extent, low, high = bounds.H, ah, bh
		lowEdge, highEdge = DockTop, DockBottom
	}
	gap := min(dockDividerSize, extent*.1)
	available := max(0, extent-gap)
	firstFolded, secondFolded := dockFolded(node.First), dockFolded(node.Second)
	// Two strips side by side sit against the ends of the split, with nothing in
	// the middle when the whole workspace has folded. Crosswise they share its length.
	both := firstFolded && secondFolded
	packed := both && (!fold.folded() || fold.edge == lowEdge || fold.edge == highEdge)
	share := available * node.Ratio
	if low+high > available {
		scale := max(low, high)
		share = available * (low / scale) / (low/scale + high/scale)
	} else {
		switch {
		case packed, firstFolded && !secondFolded:
			share = low
		case secondFolded && !firstFolded:
			share = available - high
		case node.FirstSize > 0:
			share = node.FirstSize
		case node.SecondSize > 0:
			share = available - node.SecondSize
		}
		share = max(low, min(share, available-high))
	}
	first, second, divider := bounds, bounds, bounds
	if node.Axis == DockHorizontal {
		first.W = share
		divider.X, divider.W = bounds.X+share, gap
		second.X, second.W = divider.X+gap, available-share
		if packed {
			second.W = min(high, second.W)
			second.X = bounds.X + bounds.W - second.W
		}
	} else {
		first.H = share
		divider.Y, divider.H = bounds.Y+share, gap
		second.Y, second.H = divider.Y+gap, available-share
		if packed {
			second.H = min(high, second.H)
			second.Y = bounds.Y + bounds.H - second.H
		}
	}
	// A strip is not resized: the panel's own edge is, when it is out.
	if !firstFolded && !secondFolded {
		g.Dividers = append(g.Dividers, DockDivider{Node: node.ID, Axis: node.Axis, Bounds: divider})
	}
	foldFirst, foldSecond := fold, fold
	switch {
	case both && fold.folded():
	case both:
		foldFirst = dockFold{lowEdge, node.ID, true}
		foldSecond = dockFold{highEdge, node.ID, false}
	case firstFolded:
		foldFirst = dockFold{lowEdge, node.ID, true}
	case secondFolded:
		foldSecond = dockFold{highEdge, node.ID, false}
	}
	w.layoutDockNode(g, node.First, first, foldFirst)
	w.layoutDockNode(g, node.Second, second, foldSecond)
}

// unfolded is the same layout with nothing auto-hidden: where everything is when
// it is not, which is the size each group keeps for when it comes out.
func (w *DockWorkspace) unfolded(bounds Rect) DockGeometry {
	layout := w.layout
	layout.Root = cloneDockNode(layout.Root)
	var clear func(*DockNode)
	clear = func(node *DockNode) {
		if node != nil {
			node.AutoHide = false
			clear(node.First)
			clear(node.Second)
		}
	}
	clear(layout.Root)
	g, err := w.with(layout).Geometry(bounds)
	if err != nil {
		return DockGeometry{Nodes: map[string]Rect{}}
	}
	return g
}

// placeStrips gives each strip the panel that comes out of it: from the strip's outer
// side, as long as the group is, and no further than the workspace.
func (w *DockWorkspace) placeStrips(g *DockGeometry, bounds Rect) {
	if len(g.Strips) == 0 {
		return
	}
	full := w.unfolded(bounds)
	for id, strip := range g.Strips {
		s, f := g.Nodes[id], full.Nodes[id]
		panel := s
		panel.W, panel.H = max(s.W, f.W), max(s.H, f.H)
		if strip.Edge == DockRight {
			panel.X = s.X + s.W - panel.W
		}
		if strip.Edge == DockBottom {
			panel.Y = s.Y + s.H - panel.H
		}
		panel.W, panel.H = min(panel.W, bounds.W), min(panel.H, bounds.H)
		panel.X = max(bounds.X, min(panel.X, bounds.X+bounds.W-panel.W))
		panel.Y = max(bounds.Y, min(panel.Y, bounds.Y+bounds.H-panel.H))
		strip.Panel = panel
		g.Strips[id] = strip
	}
}

// DropTarget resolves the visible destination at a logical pointer position.
// Floating groups take precedence, then the outer frame, divider seams, panel
// edges and centres. Preview uses the same bounds that determine the target.
func (w *DockWorkspace) DropTarget(bounds Rect, x, y float64) (DockTarget, Rect, bool) {
	return w.dropTarget(bounds, x, y, "")
}

// dropTarget is DropTarget for a drag of floating group moving, which stays
// afloat over the middle of a panel, and is never its own target.
func (w *DockWorkspace) dropTarget(bounds Rect, x, y float64, moving string) (DockTarget, Rect, bool) {
	g, err := w.Geometry(bounds)
	if err != nil || !finite(x) || !finite(y) || !bounds.Contains(x, y) {
		return DockTarget{}, Rect{}, false
	}
	for i := len(g.Floating) - 1; i >= 0; i-- {
		id := g.Floating[i]
		if b := g.Nodes[id]; id != moving && b.Contains(x, y) {
			return w.tabTarget(id, b, x, y), b, true
		}
	}
	root := w.layout.Root
	if w.layout.Frame != "" {
		root = dockFind(root, w.layout.Frame)
	}
	if root == nil {
		return DockTarget{Index: -1}, bounds, true
	}
	// A strip is too thin to split: anything dropped on it joins the group.
	for id := range g.Strips {
		if b := g.Nodes[id]; id != moving && b.Contains(x, y) {
			return DockTarget{Node: id, Edge: DockCenter, Index: -1}, b, true
		}
	}
	if edge := dockEdgeAt(bounds, x, y, min(12, min(bounds.W, bounds.H)*.1)); edge != DockCenter {
		// A tab strip runs to the window's sides, and over it a drop is among the tabs.
		if edge == DockTop || edge == DockBottom || !w.overTabStrip(g, x, y) {
			return DockTarget{Node: root.ID, Edge: edge, Index: -1}, dockHalf(bounds, edge), true
		}
	}
	for _, divider := range g.Dividers {
		if !divider.Bounds.Inset(-3).Contains(x, y) || w.overTabStrip(g, x, y) {
			continue
		}
		node := dockFind(root, divider.Node)
		edge := DockRight
		if divider.Axis == DockVertical {
			edge = DockBottom
		}
		b := g.Nodes[node.First.ID]
		return DockTarget{Node: node.First.ID, Edge: edge, Index: -1}, dockHalf(b, edge), true
	}
	for _, id := range g.Groups {
		b := g.Nodes[id]
		if !b.Contains(x, y) {
			continue
		}
		if y < b.Y+w.title() {
			return w.tabTarget(id, b, x, y), b, true
		}
		band := dockEdgeBand
		if moving != "" {
			band = dockFloatEdgeBand
		}
		edge := dockEdgeAt(b, x, y, min(b.W, b.H)*band)
		if edge == DockCenter && moving != "" {
			break
		}
		return DockTarget{Node: id, Edge: edge, Index: -1}, dockHalf(b, edge), true
	}
	return DockTarget{}, Rect{}, false
}

// overTabStrip reports whether a point is on a group's strip of tabs.
func (w *DockWorkspace) overTabStrip(g DockGeometry, x, y float64) bool {
	for _, id := range g.Groups {
		if b := g.Nodes[id]; b.Contains(x, y) && y < b.Y+w.title() {
			return true
		}
	}
	return false
}

func (w *DockWorkspace) tabTarget(id string, bounds Rect, x, y float64) DockTarget {
	index := -1
	if group := dockGroup(&w.layout, id); group != nil && y < bounds.Y+w.title() {
		width := bounds.W / float64(len(group.Tabs))
		index = min(len(group.Tabs), max(0, int(math.Round((x-bounds.X)/width))))
	}
	return DockTarget{Node: id, Edge: DockCenter, Index: index}
}

func dockEdgeAt(b Rect, x, y, band float64) DockEdge {
	edge, distance := DockCenter, band
	for _, candidate := range []struct {
		edge DockEdge
		d    float64
	}{{DockLeft, x - b.X}, {DockRight, b.X + b.W - x}, {DockTop, y - b.Y}, {DockBottom, b.Y + b.H - y}} {
		if candidate.d < distance {
			edge, distance = candidate.edge, candidate.d
		}
	}
	return edge
}

func dockHalf(b Rect, edge DockEdge) Rect {
	switch edge {
	case DockLeft:
		b.W /= 2
	case DockRight:
		b.W /= 2
		b.X += b.W
	case DockTop:
		b.H /= 2
	case DockBottom:
		b.H /= 2
		b.Y += b.H
	}
	return b
}

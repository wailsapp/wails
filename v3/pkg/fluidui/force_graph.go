package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"sort"
)

// ForceGraphKind is a retained force-directed relationship graph. Nodes and
// edges are application-owned values; positions are derived deterministically
// from them and retain stable IDs across data updates.
const ForceGraphKind Kind = "force-graph"

const (
	graphSide          = 480.0
	graphNodeDefault   = 18.0
	graphEdgeDefault   = 1.5
	graphMinZoom       = .35
	graphMaxZoom       = 4.0
	graphMaxNodes      = 512
	graphMaxEdges      = 4096
	graphPadding       = 28.0
	graphGoldenAngle   = 2.399963229728653
	graphLabelFontSize = 10.0
)

// ForceGraphNode is one application-owned node. ID must be nonempty and unique.
// Label defaults to ID. Group selects a palette colour; Color overrides it.
// Radius is in unscaled layout units (0 uses ForceGraphProps.NodeRadius).
type ForceGraphNode struct {
	ID, Label, Group string
	Color            color.NRGBA
	Radius           float64
}

// ForceGraphEdge connects two node IDs. ID and Label are optional. Weight
// scales the spring strength (0 uses 1); Width overrides the edge stroke width.
type ForceGraphEdge struct {
	ID, From, To, Label string
	Weight              float64
	Color               color.NRGBA
	Width               float64
}

// ForceGraphProps configures a relationship graph. Label and Description are
// used for the accessible group name and instructions. Colors optionally
// overrides the theme chart palette used for groups. HideLabels removes node
// labels while retaining the accessible name and hover/selection labels.
//
// Pointer: drag empty space to pan; scroll over the graph to zoom around the
// pointer; click a node to select it. Keyboard: arrows move selection to the
// nearest node in that direction, Home/End jump to an end, Enter/Space
// activates the selected node, and Escape clears selection or resets the view.
type ForceGraphProps struct {
	Nodes       []ForceGraphNode
	Edges       []ForceGraphEdge
	Selected    string
	Label       string
	Description string
	NodeRadius  float64
	EdgeWidth   float64
	Colors      []color.NRGBA
	HideLabels  bool
	MinZoom     float64
	MaxZoom     float64
	OnSelect    func(string)
	OnActivate  func(string)
}

// ForceGraphOptions is the retained data and interaction state of a graph.
// Applications should use NewForceGraph and its setters instead of mutating
// this value directly. Options and slices must not be mutated during Draw.
type ForceGraphOptions struct {
	Nodes       []ForceGraphNode
	Edges       []ForceGraphEdge
	Selected    string
	Label       string
	Description string
	NodeRadius  float64
	EdgeWidth   float64
	Colors      []color.NRGBA
	HideLabels  bool
	MinZoom     float64
	MaxZoom     float64

	positions              map[string]graphPoint
	nodeIndex              map[string]int
	sortedIDs              []string
	world                  Rect
	initialized            bool
	signature              uint64
	hover                  string
	dragging               bool
	dragX, dragY           float64
	dragStartX, dragStartY float64
	dragMoved              bool
	zoom, panX, panY       float64
	onSelect, onActivate   func(string)
	sync                   func()
}

type graphPoint struct{ X, Y float64 }

// ForceGraphState is a detached snapshot of the graph's retained state.
type ForceGraphState struct {
	Nodes, Edges int
	Selected     string
	Hovered      string
	Zoom         float64
	PanX, PanY   float64
	CanZoomIn    bool
	CanZoomOut   bool
}

// ForceGraphPosition is a node's layout position in graph-world coordinates.
type ForceGraphPosition struct {
	ID   string
	X, Y float64
}

// ForceGraph retains a graph component and its controller methods. All methods
// belong on the UI goroutine. The Element mounts the graph in a normal layout.
type ForceGraph struct {
	Element     Element
	root        *Widget
	options     *ForceGraphOptions
	accessLabel string
}

// NewForceGraph creates a graph element. Initial data is validated and laid out
// when the element is added; invalid data makes AddTree return an error.
func NewForceGraph(id string, props ForceGraphProps) *ForceGraph {
	g := &ForceGraph{options: &ForceGraphOptions{}}
	g.options.Nodes = slices.Clone(props.Nodes)
	g.options.Edges = slices.Clone(props.Edges)
	g.options.Selected = props.Selected
	g.options.Label = props.Label
	g.options.Description = props.Description
	g.options.NodeRadius = props.NodeRadius
	g.options.EdgeWidth = props.EdgeWidth
	g.options.Colors = slices.Clone(props.Colors)
	g.options.HideLabels = props.HideLabels
	g.options.MinZoom = props.MinZoom
	g.options.MaxZoom = props.MaxZoom
	g.options.onSelect = props.OnSelect
	g.options.onActivate = props.OnActivate
	g.options.zoom = 1
	g.options.sync = g.syncAccessibility
	g.root = &Widget{ID: id, Kind: ForceGraphKind, Graph: g.options}
	g.Element = Element{Widget: g.root}
	g.syncAccessibility()
	return g
}

// Root returns the graph's widget for advanced configuration.
func (g *ForceGraph) Root() *Widget { return g.root }

// Selected returns the retained node ID, or empty.
func (g *ForceGraph) Selected() string { return g.options.Selected }

// State returns the current selection, hover, data size and view transform.
func (g *ForceGraph) State() ForceGraphState {
	name := g.options.Selected
	return ForceGraphState{
		Nodes: len(g.options.Nodes), Edges: len(g.options.Edges),
		Selected: name, Hovered: g.options.hover,
		Zoom: g.options.zoom, PanX: g.options.panX, PanY: g.options.panY,
		CanZoomIn:  g.options.zoom < g.options.maxZoom()-1e-9,
		CanZoomOut: g.options.zoom > g.options.minZoom()+1e-9,
	}
}

// Positions returns the deterministic layout positions in stable ID order.
func (g *ForceGraph) Positions() []ForceGraphPosition {
	g.options.ensureLayout()
	ids := g.options.nodeIDs()
	positions := make([]ForceGraphPosition, 0, len(ids))
	for _, id := range ids {
		if point, ok := g.options.positions[id]; ok {
			positions = append(positions, ForceGraphPosition{ID: id, X: point.X, Y: point.Y})
		}
	}
	return positions
}

// NodeRect returns a node's painted circle in the graph's local coordinate
// space (relative to Root().Bounds). It returns false for an unknown node or
// before the graph has been laid out.
func (g *ForceGraph) NodeRect(id string) (Rect, bool) {
	g.options.ensureLayout()
	point, ok := g.options.positions[id]
	if !ok {
		return Rect{}, false
	}
	view := g.options.view(g.root.Bounds)
	node, _ := g.options.node(id)
	radius := g.options.nodeScreenRadius(node, view.scale)
	return Rect{view.cx + point.X*view.scale - radius, view.cy + point.Y*view.scale - radius, radius * 2, radius * 2}, true
}

// SetSelected selects a node without moving focus. Empty clears selection.
// OnSelect is invoked only when the retained selection changes.
func (g *ForceGraph) SetSelected(id string) error {
	if id != "" {
		if _, ok := g.options.node(id); !ok {
			return fmt.Errorf("unknown graph node %q", id)
		}
	}
	g.options.selectNode(id)
	return nil
}

// ResetView restores the initial fitted pan and zoom.
func (g *ForceGraph) ResetView() {
	g.options.zoom, g.options.panX, g.options.panY = 1, 0, 0
}

// SetData atomically replaces nodes and edges. Invalid input leaves the current
// graph unchanged. Selection is retained by ID when still present; positions
// for retained IDs seed the stable layout so updates do not jump arbitrarily.
func (g *ForceGraph) SetData(nodes []ForceGraphNode, edges []ForceGraphEdge) error {
	candidate := *g.options
	candidate.Nodes = slices.Clone(nodes)
	candidate.Edges = slices.Clone(edges)
	candidate.rebuildNodeIndex()
	if candidate.Selected != "" {
		if _, ok := candidate.node(candidate.Selected); !ok {
			candidate.Selected = ""
		}
	}
	if err := normalizeForceGraph(&candidate); err != nil {
		return err
	}
	signature := graphSignature(candidate.Nodes, candidate.Edges)
	if signature == g.options.signature && g.options.initialized {
		candidate.positions, candidate.world = g.options.positions, g.options.world
	} else {
		candidate.positions, candidate.world = layoutForceGraph(candidate.Nodes, candidate.Edges, g.options.positions)
	}
	candidate.initialized = true
	candidate.signature = signature
	candidate.hover = ""
	candidate.dragging = false
	candidate.sync, candidate.onSelect, candidate.onActivate = g.options.sync, g.options.onSelect, g.options.onActivate
	*g.options = candidate
	g.root.Graph = g.options
	g.syncAccessibility()
	return nil
}

func (g *ForceGraph) syncAccessibility() {
	if g.root == nil {
		return
	}
	label := g.options.Label
	if label == "" {
		label = "Relationship graph"
	}
	if node, ok := g.options.node(g.options.Selected); ok {
		label += ", " + graphNodeLabel(node) + " selected"
	} else {
		label += fmt.Sprintf(", %d nodes, %d edges", len(g.options.Nodes), len(g.options.Edges))
	}
	description := g.options.Description
	if description == "" {
		description = "Use the arrow keys to move between nodes, Enter to activate, Escape to clear selection, drag to pan, and scroll to zoom."
	}
	g.accessLabel = label
	g.root.Text = label
	g.root.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &g.accessLabel, Description: description}
}

func normalizeForceGraph(o *ForceGraphOptions) error {
	if len(o.Nodes) > graphMaxNodes || len(o.Edges) > graphMaxEdges {
		return fmt.Errorf("force graph supports at most %d nodes and %d edges", graphMaxNodes, graphMaxEdges)
	}
	if o.NodeRadius == 0 {
		o.NodeRadius = graphNodeDefault
	}
	if o.EdgeWidth == 0 {
		o.EdgeWidth = graphEdgeDefault
	}
	if !finite(o.NodeRadius) || o.NodeRadius <= 0 || !finite(o.EdgeWidth) || o.EdgeWidth <= 0 {
		return fmt.Errorf("force graph radii and edge widths must be finite and positive")
	}
	if o.MinZoom == 0 {
		o.MinZoom = graphMinZoom
	}
	if o.MaxZoom == 0 {
		o.MaxZoom = graphMaxZoom
	}
	if !finite(o.MinZoom) || !finite(o.MaxZoom) || o.MinZoom <= 0 || o.MaxZoom < o.MinZoom {
		return fmt.Errorf("force graph zoom bounds must be finite and ordered")
	}
	ids := make(map[string]bool, len(o.Nodes))
	for i := range o.Nodes {
		node := &o.Nodes[i]
		if node.ID == "" || ids[node.ID] {
			return fmt.Errorf("force graph node IDs must be nonempty and unique: %q", node.ID)
		}
		ids[node.ID] = true
		if node.Label == "" {
			node.Label = node.ID
		}
		if node.Radius == 0 {
			node.Radius = o.NodeRadius
		}
		if !finite(node.Radius) || node.Radius <= 0 {
			return fmt.Errorf("force graph node radius must be finite and positive")
		}
	}
	for i := range o.Edges {
		edge := &o.Edges[i]
		if !ids[edge.From] || !ids[edge.To] {
			return fmt.Errorf("force graph edge %q references an unknown node", edge.ID)
		}
		if edge.Weight == 0 {
			edge.Weight = 1
		}
		if !finite(edge.Weight) || edge.Weight <= 0 {
			return fmt.Errorf("force graph edge weight must be finite and positive")
		}
		edge.Weight = clamp(edge.Weight, .1, 10)
		if edge.Width == 0 {
			edge.Width = o.EdgeWidth
		}
		if !finite(edge.Width) || edge.Width <= 0 {
			return fmt.Errorf("force graph edge width must be finite and positive")
		}
	}
	if o.Selected != "" && !ids[o.Selected] {
		return fmt.Errorf("force graph selection is outside the dataset")
	}
	o.rebuildNodeIndex()
	return nil
}

func (o *ForceGraphOptions) rebuildNodeIndex() {
	o.nodeIndex = make(map[string]int, len(o.Nodes))
	o.sortedIDs = make([]string, len(o.Nodes))
	for i, node := range o.Nodes {
		o.nodeIndex[node.ID] = i
		o.sortedIDs[i] = node.ID
	}
	sort.Strings(o.sortedIDs)
}

func (o *ForceGraphOptions) ensureNodeIndex() {
	if len(o.nodeIndex) != len(o.Nodes) || len(o.sortedIDs) != len(o.Nodes) {
		o.rebuildNodeIndex()
	}
}

func (o *ForceGraphOptions) ensureLayout() {
	o.ensureNodeIndex()
	if o.zoom == 0 {
		o.zoom = 1
	}
	if o.initialized {
		return
	}
	o.positions, o.world = layoutForceGraph(o.Nodes, o.Edges, nil)
	o.signature = graphSignature(o.Nodes, o.Edges)
	o.initialized = true
}

func (o *ForceGraphOptions) node(id string) (ForceGraphNode, bool) {
	o.ensureNodeIndex()
	if index, ok := o.nodeIndex[id]; ok && index < len(o.Nodes) && o.Nodes[index].ID == id {
		return o.Nodes[index], true
	}
	return ForceGraphNode{}, false
}

// nodeIDs returns the cached sorted IDs. Callers must not modify the slice.
func (o *ForceGraphOptions) nodeIDs() []string {
	o.ensureLayout()
	return o.sortedIDs
}

func (o *ForceGraphOptions) selectNode(id string) {
	if o.Selected == id {
		return
	}
	o.Selected = id
	if o.sync != nil {
		o.sync()
	}
	if o.onSelect != nil {
		o.onSelect(id)
	}
}

func (o *ForceGraphOptions) minZoom() float64 {
	return max(o.MinZoom, .01)
}

func (o *ForceGraphOptions) maxZoom() float64 {
	return max(o.MaxZoom, o.minZoom())
}

type graphView struct{ scale, cx, cy float64 }

func (o *ForceGraphOptions) view(b Rect) graphView {
	o.ensureLayout()
	width, height := max(o.world.W, 160), max(o.world.H, 160)
	fit := min(max(1, b.W-2*graphPadding)/width, max(1, b.H-2*graphPadding)/height)
	if !finite(fit) || fit <= 0 {
		fit = 1
	}
	fit = min(fit, 3)
	scale := fit * o.zoom
	if !finite(scale) || scale <= 0 {
		scale = 1
	}
	return graphView{scale: scale, cx: b.X + b.W/2 + o.panX, cy: b.Y + b.H/2 + o.panY}
}

func (o *ForceGraphOptions) nodeScreenRadius(node ForceGraphNode, scale float64) float64 {
	radius := node.Radius
	if radius <= 0 {
		radius = o.NodeRadius
	}
	return clamp(radius*scale, 3, 40)
}

func (o *ForceGraphOptions) nodeAt(b Rect, x, y float64) string {
	view := o.view(b)
	best, bestDistance := "", math.Inf(1)
	for _, id := range o.nodeIDs() {
		point := o.positions[id]
		node := o.Nodes[o.nodeIndex[id]]
		sx, sy := view.cx+point.X*view.scale, view.cy+point.Y*view.scale
		distance := math.Hypot(x-sx, y-sy)
		if distance <= max(o.nodeScreenRadius(node, view.scale), 9) && distance < bestDistance {
			best, bestDistance = id, distance
		}
	}
	return best
}

func (o *ForceGraphOptions) clampPan(b Rect) {
	view := o.view(b)
	limitX := max(0, b.W/2+o.world.W*view.scale/2-32)
	limitY := max(0, b.H/2+o.world.H*view.scale/2-32)
	o.panX, o.panY = clamp(o.panX, -limitX, limitX), clamp(o.panY, -limitY, limitY)
}

func (o *ForceGraphOptions) zoomAt(b Rect, x, y, delta float64) {
	if delta == 0 {
		return
	}
	before := o.view(b)
	o.zoom = clamp(o.zoom*math.Exp(-delta*.0015), o.minZoom(), o.maxZoom())
	after := o.view(b)
	// Keep the graph point under the pointer fixed while zooming.
	worldX, worldY := (x-before.cx)/before.scale, (y-before.cy)/before.scale
	o.panX = x - worldX*after.scale - (b.X + b.W/2)
	o.panY = y - worldY*after.scale - (b.Y + b.H/2)
	o.clampPan(b)
}

func (o *ForceGraphOptions) reveal(b Rect, id string) {
	point, ok := o.positions[id]
	if !ok || b.W <= 0 || b.H <= 0 {
		return
	}
	view := o.view(b)
	x, y := view.cx+point.X*view.scale, view.cy+point.Y*view.scale
	const margin = 40.0
	if x < b.X+margin || x > b.X+b.W-margin || y < b.Y+margin || y > b.Y+b.H-margin {
		o.panX += b.X + b.W/2 - x
		o.panY += b.Y + b.H/2 - y
		o.clampPan(b)
	}
}

func (o *ForceGraphOptions) moveSelection(key Key) string {
	ids := o.nodeIDs()
	if len(ids) == 0 {
		return ""
	}
	current, ok := o.positions[o.Selected]
	if !ok {
		if key == KeyLeft || key == KeyUp {
			return ids[len(ids)-1]
		}
		return ids[0]
	}
	best, bestScore := "", math.Inf(1)
	for _, id := range ids {
		if id == o.Selected {
			continue
		}
		point := o.positions[id]
		dx, dy := point.X-current.X, point.Y-current.Y
		var primary, cross float64
		switch key {
		case KeyLeft:
			primary, cross = -dx, math.Abs(dy)
		case KeyRight:
			primary, cross = dx, math.Abs(dy)
		case KeyUp:
			primary, cross = -dy, math.Abs(dx)
		case KeyDown:
			primary, cross = dy, math.Abs(dx)
		}
		if primary <= .001 {
			continue
		}
		score := cross/primary + math.Hypot(dx, dy)*1e-4
		if score < bestScore {
			best, bestScore = id, score
		}
	}
	if best == "" {
		index := slices.Index(ids, o.Selected)
		if key == KeyLeft || key == KeyUp {
			index--
		} else {
			index++
		}
		best = ids[(index+len(ids))%len(ids)]
	}
	return best
}

func graphSignature(nodes []ForceGraphNode, edges []ForceGraphEdge) uint64 {
	hash := uint64(14695981039346656037)
	write := func(value string) {
		for i := 0; i < len(value); i++ {
			hash ^= uint64(value[i])
			hash *= 1099511628211
		}
		hash ^= 0xff
		hash *= 1099511628211
	}
	ids := make([]string, len(nodes))
	for i, node := range nodes {
		ids[i] = node.ID
	}
	sort.Strings(ids)
	for _, id := range ids {
		write(id)
	}
	sorted := slices.Clone(edges)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].From != sorted[j].From {
			return sorted[i].From < sorted[j].From
		}
		if sorted[i].To != sorted[j].To {
			return sorted[i].To < sorted[j].To
		}
		if sorted[i].ID != sorted[j].ID {
			return sorted[i].ID < sorted[j].ID
		}
		return sorted[i].Weight < sorted[j].Weight
	})
	for _, edge := range sorted {
		write(edge.From)
		write(edge.To)
		write(fmt.Sprintf("%.9g", edge.Weight))
	}
	return hash
}

func layoutForceGraph(nodes []ForceGraphNode, edges []ForceGraphEdge, seed map[string]graphPoint) (map[string]graphPoint, Rect) {
	positions := make(map[string]graphPoint, len(nodes))
	if len(nodes) == 0 {
		return positions, Rect{}
	}
	order := make([]int, len(nodes))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool { return nodes[order[i]].ID < nodes[order[j]].ID })
	index := make(map[string]int, len(nodes))
	x, y := make([]float64, len(nodes)), make([]float64, len(nodes))
	for slot, nodeIndex := range order {
		id := nodes[nodeIndex].ID
		index[id] = slot
		if point, ok := seed[id]; ok {
			x[slot], y[slot] = point.X, point.Y
			continue
		}
		angle := float64(slot) * graphGoldenAngle
		radius := graphSide * .42 * math.Sqrt((float64(slot)+.5)/float64(len(nodes)))
		x[slot], y[slot] = radius*math.Cos(angle), radius*math.Sin(angle)
	}

	type spring struct {
		a, b   int
		weight float64
	}
	springs := make([]spring, 0, len(edges))
	for _, edge := range edges {
		a, okA := index[edge.From]
		b, okB := index[edge.To]
		if !okA || !okB || a == b {
			continue
		}
		springs = append(springs, spring{a, b, clamp(edge.Weight, .1, 10)})
	}
	sort.Slice(springs, func(i, j int) bool {
		if springs[i].a != springs[j].a {
			return springs[i].a < springs[j].a
		}
		return springs[i].b < springs[j].b
	})

	count := len(nodes)
	k := .85 * math.Sqrt(graphSide*graphSide/float64(count))
	temperature := graphSide * .12
	iterations := 220
	switch {
	case count > 400:
		iterations = 60
	case count > 240:
		iterations = 90
	case count > 80:
		iterations = 140
	}
	dispX, dispY := make([]float64, count), make([]float64, count)
	for iteration := 0; iteration < iterations; iteration++ {
		for i := range dispX {
			dispX[i], dispY[i] = 0, 0
		}
		for i := 0; i < count; i++ {
			for j := i + 1; j < count; j++ {
				dx, dy := x[i]-x[j], y[i]-y[j]
				distanceSquared := dx*dx + dy*dy
				if distanceSquared < 1e-6 {
					angle := float64(i*31+j*17) * .7
					dx, dy = math.Cos(angle), math.Sin(angle)
					distanceSquared = 1
				}
				distance := math.Sqrt(distanceSquared)
				force := k * k / distance
				ux, uy := dx/distance, dy/distance
				dispX[i] += ux * force
				dispY[i] += uy * force
				dispX[j] -= ux * force
				dispY[j] -= uy * force
			}
		}
		for _, edge := range springs {
			dx, dy := x[edge.a]-x[edge.b], y[edge.a]-y[edge.b]
			distance := math.Hypot(dx, dy)
			if distance < 1e-6 {
				continue
			}
			force := distance * distance / k * edge.weight
			ux, uy := dx/distance, dy/distance
			dispX[edge.a] -= ux * force
			dispY[edge.a] -= uy * force
			dispX[edge.b] += ux * force
			dispY[edge.b] += uy * force
		}
		for i := 0; i < count; i++ {
			dispX[i] -= x[i] * .04
			dispY[i] -= y[i] * .04
			distance := math.Hypot(dispX[i], dispY[i])
			if distance < 1e-9 {
				continue
			}
			step := min(distance, temperature)
			x[i] += dispX[i] / distance * step
			y[i] += dispY[i] / distance * step
		}
		temperature *= .94
		if temperature < .5 {
			break
		}
	}

	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for i := 0; i < count; i++ {
		minX, minY = min(minX, x[i]), min(minY, y[i])
		maxX, maxY = max(maxX, x[i]), max(maxY, y[i])
	}
	centerX, centerY := (minX+maxX)/2, (minY+maxY)/2
	for slot, nodeIndex := range order {
		x[slot], y[slot] = x[slot]-centerX, y[slot]-centerY
		positions[nodes[nodeIndex].ID] = graphPoint{x[slot], y[slot]}
	}
	return positions, Rect{X: minX - centerX, Y: minY - centerY, W: max(1, maxX-minX), H: max(1, maxY-minY)}
}

func graphNodeLabel(node ForceGraphNode) string {
	if node.Label != "" {
		return node.Label
	}
	return node.ID
}

func graphNodeColor(o *ForceGraphOptions, theme Theme, node ForceGraphNode, groups map[string]int) color.NRGBA {
	if node.Color.A != 0 {
		return node.Color
	}
	palette := o.Colors
	if len(palette) == 0 {
		palette = theme.Chart[:]
	}
	index, ok := groups[node.Group]
	if !ok {
		index = 0
	}
	return palette[index%len(palette)]
}

func validateForceGraph(w *Widget) error {
	if w.Graph == nil {
		return fmt.Errorf("force graph requires ForceGraphOptions")
	}
	if err := normalizeForceGraph(w.Graph); err != nil {
		return err
	}
	// Public queries may have laid out unnormalised constructor data before
	// the graph was mounted. Rebuild once with the validated defaults.
	w.Graph.initialized = false
	w.Graph.ensureLayout()
	return nil
}

func (ui *UI) drawForceGraph(r *Renderer, w *Widget, s State) {
	r.ForceGraph(w.Bounds, w.Graph, s)
}

// ForceGraph draws a graph and its frame directly. Use a ForceGraphKind widget
// for pointer, wheel, focus and keyboard behaviour.
func (r *Renderer) ForceGraph(b Rect, o *ForceGraphOptions, s State) {
	if o == nil || b.W <= 0 || b.H <= 0 {
		return
	}
	o.ensureLayout()
	radius := r.Theme.Corner(RadiusMD)
	r.Fill(b, radius, r.Theme.Card)
	if s.Focused {
		r.Border(b.Inset(-3), radius+3, 3, alpha(r.Theme.Ring, .55))
	}
	r.Border(b, radius, 1, r.Theme.Border)
	r.clip(b, radius, func() { r.forceGraphContent(b, o) })
}

func (r *Renderer) forceGraphContent(b Rect, o *ForceGraphOptions) {
	if len(o.Nodes) == 0 {
		r.Text(Rect{b.X + 16, b.Y + b.H/2 - 10, b.W - 32, 20}, "No relationships", 13, 400, r.Theme.MutedForeground, true)
		return
	}
	view := o.view(b)
	screen := func(point graphPoint) (float64, float64) {
		return view.cx + point.X*view.scale, view.cy + point.Y*view.scale
	}
	selectedNode, _ := o.node(o.Selected)
	hoverNode, _ := o.node(o.hover)

	for _, edge := range o.Edges {
		from, fromOK := o.positions[edge.From]
		to, toOK := o.positions[edge.To]
		if !fromOK || !toOK {
			continue
		}
		x1, y1 := screen(from)
		x2, y2 := screen(to)
		fromNode := o.Nodes[o.nodeIndex[edge.From]]
		toNode := o.Nodes[o.nodeIndex[edge.To]]
		dx, dy := x2-x1, y2-y1
		length := math.Hypot(dx, dy)
		if length < 1e-6 {
			continue
		}
		ux, uy := dx/length, dy/length
		startRadius := o.nodeScreenRadius(fromNode, view.scale)
		endRadius := o.nodeScreenRadius(toNode, view.scale)
		x1, y1 = x1+ux*startRadius, y1+uy*startRadius
		x2, y2 = x2-ux*(endRadius+2), y2-uy*(endRadius+2)
		var ink color.Color = edge.Color
		if edge.Color.A == 0 {
			ink = alpha(r.Theme.MutedForeground, .45)
		}
		width := edge.Width
		if width <= 0 {
			width = o.EdgeWidth
		}
		if edge.From == o.Selected || edge.To == o.Selected {
			ink = alpha(r.Theme.Primary, .85)
			width *= 1.6
		} else if edge.From == o.hover || edge.To == o.hover {
			ink = alpha(r.Theme.MutedForeground, .9)
			width *= 1.3
		}
		width = clamp(width*view.scale, .7, 5)
		r.Polygon(graphLineQuad(x1, y1, x2, y2, width), ink)
		arrowSize := clamp(width*2.8, 6, 12)
		if math.Hypot(x2-x1, y2-y1) < arrowSize+1 {
			continue
		}
		baseX, baseY := x2-ux*arrowSize, y2-uy*arrowSize
		wingX, wingY := -uy*arrowSize*.58, ux*arrowSize*.58
		r.Polygon([][2]float64{{x2, y2}, {baseX + wingX, baseY + wingY}, {baseX - wingX, baseY - wingY}}, ink)
	}

	groups := make(map[string]int, len(o.Nodes))
	for _, node := range o.Nodes {
		groups[node.Group] = 0
	}
	names := make([]string, 0, len(groups))
	for name := range groups {
		names = append(names, name)
	}
	sort.Strings(names)
	for index, name := range names {
		groups[name] = index
	}
	ids := o.nodeIDs()
	for _, id := range ids {
		node := o.Nodes[o.nodeIndex[id]]
		point := o.positions[id]
		x, y := screen(point)
		nodeRadius := o.nodeScreenRadius(node, view.scale)
		ink := graphNodeColor(o, r.Theme, node, groups)
		if id == o.Selected {
			ink = mixColor(ink, r.Theme.Primary, .28)
		} else if id == o.hover {
			ink = mixColor(ink, r.Theme.Foreground, .16)
		}
		box := Rect{x - nodeRadius, y - nodeRadius, nodeRadius * 2, nodeRadius * 2}
		r.Fill(box, nodeRadius, ink)
		edge := alpha(r.Theme.Background, .7)
		if id == o.Selected {
			edge = r.Theme.Ring
		} else if id == o.hover {
			edge = r.Theme.Foreground
		}
		r.Border(box.Inset(1), max(0, nodeRadius-1), 1.5, edge)
		if !o.HideLabels || id == o.Selected || id == o.hover {
			label := graphNodeLabel(node)
			labelBox := Rect{x - nodeRadius*2, y + nodeRadius + 2, nodeRadius * 4, graphLabelFontSize + 4}
			if labelBox.W > 8 {
				r.Text(labelBox, label, graphLabelFontSize, 500, r.Theme.Foreground, true)
			}
		}
	}
	if b.H > 80 {
		hint := "Drag to pan · Scroll to zoom · Arrows select"
		r.Text(Rect{b.X + 12, b.Y + b.H - 22, b.W - 24, 14}, hint, 10, 400, r.Theme.MutedForeground, false)
	}
	if o.Selected != "" {
		label := graphNodeLabel(selectedNode)
		if selectedNode.Group != "" {
			label += " · " + selectedNode.Group
		}
		r.Text(Rect{b.X + 12, b.Y + 10, b.W - 24, 18}, label, 12, 600, r.Theme.Foreground, false)
	} else if o.hover != "" {
		label := graphNodeLabel(hoverNode)
		if hoverNode.Group != "" {
			label += " · " + hoverNode.Group
		}
		r.Text(Rect{b.X + 12, b.Y + 10, b.W - 24, 18}, label, 12, 500, r.Theme.MutedForeground, false)
	}
}

func graphLineQuad(x1, y1, x2, y2, width float64) [][2]float64 {
	dx, dy := x2-x1, y2-y1
	length := math.Hypot(dx, dy)
	if length < 1e-9 {
		return nil
	}
	nx, ny := -dy/length*width/2, dx/length*width/2
	return [][2]float64{
		{x1 + nx, y1 + ny}, {x2 + nx, y2 + ny},
		{x2 - nx, y2 - ny}, {x1 - nx, y1 - ny},
	}
}

func (ui *UI) graphPointerDown(w *Widget, x, y float64) bool {
	if w == nil || w.Kind != ForceGraphKind || w.Graph == nil {
		return false
	}
	o := w.Graph
	b := ui.worldBounds(w)
	screenX, screenY := x, y
	x, y = ui.inputPoint(w, x, y)
	o.dragging, o.dragMoved = false, false
	if id := o.nodeAt(b, x, y); id != "" {
		o.hover = id
		o.selectNode(id)
		return true
	}
	o.dragging, o.dragX, o.dragY = true, screenX, screenY
	o.dragStartX, o.dragStartY, o.dragMoved = screenX, screenY, false
	return true
}

func (ui *UI) graphPointerMove(x, y float64) {
	for _, w := range ui.widgets {
		if w.Kind != ForceGraphKind || w.Graph == nil {
			continue
		}
		o := w.Graph
		o.hover = ""
		if !ui.available(w) {
			continue
		}
		b := ui.worldBounds(w)
		if ui.captured == w.ID && o.dragging {
			if math.Hypot(x-o.dragStartX, y-o.dragStartY) > 4 {
				o.dragMoved = true
			}
			dx, dy := ui.inputVector(w, x-o.dragX, y-o.dragY)
			o.panX, o.panY = o.panX+dx, o.panY+dy
			o.dragX, o.dragY = x, y
			o.clampPan(b)
			continue
		}
		if ui.hover != w.ID {
			continue
		}
		px, py := ui.inputPoint(w, x, y)
		o.hover = o.nodeAt(b, px, py)
	}
}

func (ui *UI) graphPointerUp(w *Widget, x, y float64) {
	if w == nil || w.Kind != ForceGraphKind || w.Graph == nil {
		return
	}
	if w.Graph.dragging && !w.Graph.dragMoved {
		w.Graph.selectNode("")
	}
	w.Graph.dragging, w.Graph.dragMoved = false, false
}

func (ui *UI) graphWheel(w *Widget, x, y, dx, dy float64) bool {
	if w == nil || w.Kind != ForceGraphKind || w.Graph == nil {
		return false
	}
	if dy == 0 {
		return false
	}
	x, y = ui.inputPoint(w, x, y)
	before := w.Graph.zoom
	w.Graph.zoomAt(ui.worldBounds(w), x, y, dy)
	return w.Graph.zoom != before
}

func (ui *UI) graphKey(w *Widget, key Key, mods Modifiers) bool {
	if w == nil || w.Kind != ForceGraphKind || w.Graph == nil || mods.Control || mods.Meta || mods.Alt {
		return false
	}
	o := w.Graph
	ids := o.nodeIDs()
	if len(ids) == 0 {
		return false
	}
	switch key {
	case KeyLeft, KeyRight, KeyUp, KeyDown:
		id := o.moveSelection(key)
		if id == "" {
			return false
		}
		o.selectNode(id)
		o.reveal(ui.worldBounds(w), id)
		return true
	case KeyHome:
		o.selectNode(ids[0])
		o.reveal(ui.worldBounds(w), ids[0])
		return true
	case KeyEnd:
		o.selectNode(ids[len(ids)-1])
		o.reveal(ui.worldBounds(w), ids[len(ids)-1])
		return true
	case KeyEnter, KeySpace:
		if o.Selected != "" && o.onActivate != nil {
			o.onActivate(o.Selected)
		}
		return o.Selected != ""
	case KeyEscape:
		if o.Selected != "" {
			o.selectNode("")
		} else {
			o.zoom, o.panX, o.panY = 1, 0, 0
		}
		return true
	}
	return false
}

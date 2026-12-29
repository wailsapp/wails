package flow

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// Layout is a layered graph drawing, the method of Sugiyama, Tagawa and Toda ("Methods
// for Visual Understanding of Hierarchical System Structures", 1981):
//
//  1. Cycles are broken by turning back edges round, found with a depth-first search as
//     in Gansner, Koutsofios, North and Vo ("A Technique for Drawing Directed Graphs",
//     1993).
//  2. Nodes go in layers by longest path from the sources.
//  3. An edge that passes over a layer gets a dummy vertex there, so every edge joins
//     neighbouring layers.
//  4. Each layer is ordered to reduce crossings, with the weighted median and transpose
//     heuristics of Gansner et al. and the barycentre of Sugiyama et al. See
//     layout_order.go.
//  5. Coordinates across the flow come from Brandes and Köpf ("Fast and Simple Horizontal
//     Coordinate Assignment", 2001), which keeps long edges straight. See
//     layout_coordinates.go.
//  6. Edges are routed through their dummies. Step edges get a track of their own in the
//     gap between two layers, in the spirit of Sander ("Layout of Directed Hypergraphs
//     with Orthogonal Hyperedges", 2003).
//
// The parts of a graph that are not connected are laid out alone and stacked. Everything
// is in terms of the IDs of nodes and edges and never of the order they were given in, so
// the same graph has the same layout.

// LayoutDirection is the way a layout's edges run.
type LayoutDirection string

const (
	LayoutLeftToRight LayoutDirection = "left-to-right"
	LayoutTopToBottom LayoutDirection = "top-to-bottom"
)

// Spacing of a layout that does not choose its own.
const (
	DefaultLayerSpacing = 64.0
	DefaultNodeSpacing  = 32.0
	DefaultEdgeSpacing  = 16.0
)

// LayoutOptions configures Layout. A zero value lays out left to right with the default
// spacing.
type LayoutOptions struct {
	Direction LayoutDirection
	// LayerSpacing is the clear space between neighbouring layers, measured from the
	// biggest node in each. A gap grows if the edges through it need more room.
	LayerSpacing float64
	// NodeSpacing is the clear space between neighbouring nodes in a layer.
	NodeSpacing float64
	// EdgeSpacing is the clear space around an edge passing through a layer, and
	// between the tracks of step edges in a gap.
	EdgeSpacing float64
	// NodeDimensions is the size of a node that has none, as a canvas's defaults are.
	NodeDimensions Dimensions
	// EdgeType is how an edge that has no type will be drawn, as a canvas's default
	// edge type is. Step edges are given tracks, which other edges have no use for.
	EdgeType EdgeType
}

// LayoutResult is a graph with its layout.
type LayoutResult struct {
	// Nodes is the nodes given, in that order, with Position set and SourcePosition
	// and TargetPosition facing along the flow.
	Nodes []Node
	// Edges is the edges given, in that order, with Waypoints set, and SourcePosition
	// and TargetPosition for those that run against the flow.
	Edges []Edge
	// Layers is the IDs of the nodes of each layer, in the order they were placed.
	Layers [][]string
	// Bounds is the box around the nodes and their edges.
	Bounds Rect
	// Crossings is how many times edges cross, counting edges between the same two
	// nodes as one.
	Crossings int
}

// Layout places a directed graph of any shape in layers. Node sizes come from Dimensions,
// so measured nodes are spaced by their real size. Nodes and edges that are hidden, and
// edges to nodes that are not there, are returned as they were and take no space. The
// slices given are not changed.
//
// The routes it returns go around every node but their own, as long as the nodes stay
// where they were put. Explicit handles are where an edge ends, but they do not affect
// the order of a layer.
//
// A few hundred nodes take milliseconds. The cost follows the number of layers edges pass
// over, so a dense graph of that size can take a good part of a second: BenchmarkLayout
// has figures. Keep a graph that big off the UI goroutine.
func Layout(nodes []Node, edges []Edge, options LayoutOptions) LayoutResult {
	options = options.settled()
	result := LayoutResult{Nodes: slices.Clone(nodes), Edges: slices.Clone(edges)}
	for i := range result.Edges {
		result.Edges[i].Waypoints = slices.Clone(result.Edges[i].Waypoints)
	}
	across := 0.
	for _, part := range layoutParts(nodes, edges) {
		g := newLayered(part, nodes, edges, options)
		g.removeCycles()
		g.assignLayers()
		g.insertDummies()
		g.reduceCrossings()
		g.assignCoordinates()
		g.assignTracks()
		g.placeLayers()
		across += g.write(&result, across) + 2*options.NodeSpacing
	}
	return result
}

func (o LayoutOptions) settled() LayoutOptions {
	if o.Direction != LayoutTopToBottom {
		o.Direction = LayoutLeftToRight
	}
	if !(o.LayerSpacing > 0) || !finite(o.LayerSpacing) {
		o.LayerSpacing = DefaultLayerSpacing
	}
	if !(o.NodeSpacing > 0) || !finite(o.NodeSpacing) {
		o.NodeSpacing = DefaultNodeSpacing
	}
	if !(o.EdgeSpacing > 0) || !finite(o.EdgeSpacing) {
		o.EdgeSpacing = DefaultEdgeSpacing
	}
	return o
}

func (o LayoutOptions) horizontal() bool { return o.Direction == LayoutLeftToRight }

func (o LayoutOptions) stepped(edge Edge) bool {
	edgeType := edge.Type
	if edgeType == "" {
		edgeType = o.EdgeType
	}
	return edgeType == EdgeStep || edgeType == EdgeSmoothStep
}

// layoutLink is an edge between two different vertices of a part.
type layoutLink struct{ from, to, edge int }

// layoutLoop is an edge from a vertex to itself.
type layoutLoop struct{ vertex, edge int }

// layoutPart is a connected part of the graph, in the order of its IDs. Links and loops
// are in terms of positions in nodes.
type layoutPart struct {
	nodes []int
	links []layoutLink
	loops []layoutLoop
}

// layoutParts splits the graph up. Sorting by ID here is what makes the rest of the
// layout blind to the order the graph was given in.
func layoutParts(nodes []Node, edges []Edge) []layoutPart {
	order := make([]int, 0, len(nodes))
	for i := range nodes {
		if !nodes[i].Hidden {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(nodes[a].ID, nodes[b].ID) })
	vertex := make(map[string]int, len(order))
	for i, index := range order {
		vertex[nodes[index].ID] = i
	}
	links := make([]int, 0, len(edges))
	for i := range edges {
		_, source := vertex[edges[i].Source]
		_, target := vertex[edges[i].Target]
		if source && target && !edges[i].Hidden {
			links = append(links, i)
		}
	}
	slices.SortStableFunc(links, func(a, b int) int {
		return cmp.Or(cmp.Compare(edges[a].ID, edges[b].ID), cmp.Compare(edges[a].Source, edges[b].Source), cmp.Compare(edges[a].Target, edges[b].Target))
	})
	parent := make([]int, len(order))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(v int) int {
		if parent[v] != v {
			parent[v] = find(parent[v])
		}
		return parent[v]
	}
	for _, link := range links {
		a, b := find(vertex[edges[link].Source]), find(vertex[edges[link].Target])
		parent[max(a, b)] = min(a, b)
	}
	partOf := make([]int, len(order))
	var parts []layoutPart
	inPart := make([]int, len(order))
	for v, index := range order {
		root := find(v)
		if root == v {
			partOf[v] = len(parts)
			parts = append(parts, layoutPart{})
		} else {
			partOf[v] = partOf[root]
		}
		part := &parts[partOf[v]]
		inPart[v] = len(part.nodes)
		part.nodes = append(part.nodes, index)
	}
	for _, link := range links {
		source, target := vertex[edges[link].Source], vertex[edges[link].Target]
		part := &parts[partOf[source]]
		if source == target {
			part.loops = append(part.loops, layoutLoop{inPart[source], link})
		} else {
			part.links = append(part.links, layoutLink{inPart[source], inPart[target], link})
		}
	}
	return parts
}

// layoutChain is the vertices one or more edges run through, down the layers. An edge
// that runs against the flow has its target at the start of the chain.
type layoutChain struct {
	path    []int
	edges   []int
	stepped bool
	tracks  []int // the track of each section of the path, or -1 for a straight one
}

// layered is a part of the graph as the layout works on it. Its vertices are the part's
// nodes, and after them the dummies that carry long edges through layers. "Along" is the
// way the edges run and "across" the other way, so that the direction of the flow matters
// only when the result is written.
type layered struct {
	part    layoutPart
	nodes   []Node
	edges   []Edge
	options LayoutOptions

	along, across []float64 // the size of each vertex each way
	real          int       // how many vertices are nodes
	up, down      [][]int   // each vertex's neighbours in the layers before and after it
	layer         []int
	chains        []layoutChain
	layers        [][]int
	position      []int     // each vertex's place in its layer
	centre        []float64 // each vertex's coordinate across the flow
	crossings     int
	trackCount    []int     // how many tracks each gap has
	bandStart     []float64 // where each layer starts along the flow
	bandEnd       []float64
}

func newLayered(part layoutPart, nodes []Node, edges []Edge, options LayoutOptions) *layered {
	g := &layered{part: part, nodes: nodes, edges: edges, options: options, real: len(part.nodes)}
	g.along, g.across = make([]float64, g.real), make([]float64, g.real)
	for v, index := range part.nodes {
		size := nodes[index].Dimensions(options.NodeDimensions)
		g.along[v], g.across[v] = size.Width, size.Height
		if !options.horizontal() {
			g.along[v], g.across[v] = size.Height, size.Width
		}
	}
	return g
}

// removeCycles makes the links into chains, turning round any that a depth-first search
// finds pointing back at a vertex it is still inside. The search starts from the sources,
// so that a graph runs from them if it can. Links between the same two vertices, once
// turned, share a chain.
func (g *layered) removeCycles() {
	links := g.part.links
	out := make([][]int, g.real)
	entering := make([]int, g.real)
	for i, link := range links {
		out[link.from] = append(out[link.from], i)
		entering[link.to]++
	}
	reversed := make([]bool, len(links))
	const (
		unseen = iota
		inside
		finished
	)
	state := make([]uint8, g.real)
	var visit func(int)
	visit = func(v int) {
		state[v] = inside
		for _, link := range out[v] {
			switch to := links[link].to; state[to] {
			case unseen:
				visit(to)
			case inside:
				reversed[link] = true
			}
		}
		state[v] = finished
	}
	for v := range g.real {
		if state[v] == unseen && entering[v] == 0 {
			visit(v)
		}
	}
	for v := range g.real {
		if state[v] == unseen {
			visit(v)
		}
	}
	chains := make(map[[2]int]int, len(links))
	for i, link := range links {
		from, to := link.from, link.to
		if reversed[i] {
			from, to = to, from
		}
		chain, known := chains[[2]int{from, to}]
		if !known {
			chain = len(g.chains)
			chains[[2]int{from, to}] = chain
			g.chains = append(g.chains, layoutChain{path: []int{from, to}, stepped: g.options.stepped(g.edges[link.edge])})
		}
		g.chains[chain].edges = append(g.chains[chain].edges, link.edge)
	}
}

// assignLayers puts each vertex one layer past the deepest thing before it. A source
// then moves up to just before the first thing it feeds, which shortens its edges and
// leaves the longest paths as they are.
func (g *layered) assignLayers() {
	g.layer = make([]int, g.real)
	out := make([][]int, g.real)
	waiting := make([]int, g.real)
	for _, chain := range g.chains {
		from, to := chain.path[0], chain.path[1]
		out[from] = append(out[from], to)
		waiting[to]++
	}
	sources := make([]bool, g.real)
	queue := make([]int, 0, g.real)
	for v := range g.real {
		if waiting[v] == 0 {
			sources[v] = true
			queue = append(queue, v)
		}
	}
	for i := 0; i < len(queue); i++ {
		for _, to := range out[queue[i]] {
			g.layer[to] = max(g.layer[to], g.layer[queue[i]]+1)
			if waiting[to]--; waiting[to] == 0 {
				queue = append(queue, to)
			}
		}
	}
	for v := range g.real {
		if !sources[v] || len(out[v]) == 0 {
			continue
		}
		first := math.MaxInt
		for _, to := range out[v] {
			first = min(first, g.layer[to])
		}
		g.layer[v] = first - 1
	}
}

// insertDummies makes every chain step one layer at a time.
func (g *layered) insertDummies() {
	g.up, g.down = make([][]int, g.real), make([][]int, g.real)
	for c := range g.chains {
		chain := &g.chains[c]
		from, to := chain.path[0], chain.path[1]
		path := []int{from}
		for l := g.layer[from] + 1; l < g.layer[to]; l++ {
			dummy := len(g.layer)
			g.layer = append(g.layer, l)
			g.along, g.across = append(g.along, 0), append(g.across, 0)
			g.up, g.down = append(g.up, nil), append(g.down, nil)
			path = append(path, dummy)
		}
		chain.path = append(path, to)
		for i := 1; i < len(chain.path); i++ {
			a, b := chain.path[i-1], chain.path[i]
			g.down[a] = append(g.down[a], b)
			g.up[b] = append(g.up[b], a)
		}
	}
	count := 0
	for _, l := range g.layer {
		count = max(count, l+1)
	}
	g.layers = make([][]int, count)
	g.position = make([]int, len(g.layer))
}

// dummy reports whether a vertex carries an edge rather than being a node.
func (g *layered) dummy(v int) bool { return v >= g.real }

// separation is how far apart the centres of two neighbours in a layer must be.
func (g *layered) separation(a, b int) float64 {
	gap := g.options.NodeSpacing
	if g.dummy(a) || g.dummy(b) {
		gap = g.options.EdgeSpacing
	}
	return (g.across[a]+g.across[b])/2 + gap
}

// assignTracks shares out each gap between layers among the step edges that turn in it.
// Sections from vertices that go to exactly the same vertices share a track: a single bus
// says all of them feed all of those, which is true, and a fan out of one vertex or into
// one is the simplest case of that. Tracks whose sections would otherwise overlap are put
// in the order that crosses least.
func (g *layered) assignTracks() {
	g.trackCount = make([]int, max(len(g.layers)-1, 0))
	type section struct{ chain, index int }
	sections := make([][]section, len(g.trackCount))
	targets := make(map[int][]int, len(g.layer))
	for c := range g.chains {
		chain := &g.chains[c]
		chain.tracks = make([]int, len(chain.path)-1)
		for i := range chain.tracks {
			a, b := chain.path[i], chain.path[i+1]
			chain.tracks[i] = -1
			// A straight section has no track, and still counts: where it passes the
			// bus it is one of the things joined to it.
			targets[a] = append(targets[a], b)
			if chain.stepped && g.centre[a] != g.centre[b] {
				sections[g.layer[a]] = append(sections[g.layer[a]], section{c, i})
			}
		}
	}
	for gap, list := range sections {
		var buses []*trackBus
		byTargets := make(map[string]*trackBus, len(list))
		for _, s := range list {
			path := g.chains[s.chain].path
			a, b := path[s.index], path[s.index+1]
			slices.Sort(targets[a])
			key := fmt.Sprint(targets[a])
			bus := byTargets[key]
			if bus == nil {
				bus = &trackBus{low: math.Inf(1), high: math.Inf(-1), track: -1}
				byTargets[key] = bus
				buses = append(buses, bus)
			}
			bus.add(g.centre[a], g.centre[b])
			bus.sections = append(bus.sections, [2]int{s.chain, s.index})
		}
		g.trackCount[gap] = placeTracks(buses)
		for _, bus := range buses {
			for _, s := range bus.sections {
				g.chains[s[0]].tracks[s[1]] = bus.track
			}
		}
	}
}

// trackBus is the sections of a gap that share a track.
type trackBus struct {
	low, high    float64
	before, past []float64 // where its sections come from and go to
	sections     [][2]int
	track        int
	blockers     int
	follows      []*trackBus
}

func (b *trackBus) add(from, to float64) {
	b.before, b.past = append(b.before, from), append(b.past, to)
	b.low, b.high = min(b.low, from, to), max(b.high, from, to)
}

func (b *trackBus) overlaps(other *trackBus) bool { return b.low <= other.high && other.low <= b.high }

// crossingsBefore counts what crosses if b's track comes before other's: other's sections
// run past b's track on their way in, and b's past other's on their way out.
func (b *trackBus) crossingsBefore(other *trackBus) int {
	count := 0
	for _, x := range other.before {
		if b.low < x && x < b.high {
			count++
		}
	}
	for _, x := range b.past {
		if other.low < x && x < other.high {
			count++
		}
	}
	return count
}

// placeTracks gives each bus a track and returns how many there are. It goes through the
// buses in the order that crosses least, and puts each on the first track past those of
// the buses it overlaps. A cycle of preferences is broken at the first bus left.
func placeTracks(buses []*trackBus) int {
	for i, a := range buses {
		for _, b := range buses[i+1:] {
			if !a.overlaps(b) {
				continue
			}
			forward, backward := a.crossingsBefore(b), b.crossingsBefore(a)
			first, second := a, b
			if backward < forward || backward == forward && (b.low < a.low || b.low == a.low && b.high < a.high) {
				first, second = b, a
			}
			first.follows = append(first.follows, second)
			second.blockers++
		}
	}
	tracks, placed := 0, 0
	for placed < len(buses) {
		var next *trackBus
		for _, bus := range buses {
			if bus.track < 0 && (next == nil || next.blockers > 0 && bus.blockers == 0) {
				next = bus
			}
		}
		track := 0
		for _, bus := range buses {
			if bus.track >= 0 && bus.overlaps(next) {
				track = max(track, bus.track+1)
			}
		}
		next.track = track
		tracks = max(tracks, track+1)
		placed++
		for _, follower := range next.follows {
			follower.blockers--
		}
	}
	return tracks
}

// placeLayers places the layers along the flow, each as thick as its biggest node.
func (g *layered) placeLayers() {
	g.bandStart, g.bandEnd = make([]float64, len(g.layers)), make([]float64, len(g.layers))
	at := 0.
	for l, layer := range g.layers {
		thickness := 0.
		for _, v := range layer {
			thickness = max(thickness, g.along[v])
		}
		g.bandStart[l], g.bandEnd[l] = at, at+thickness
		at += thickness
		if l < len(g.trackCount) {
			at += max(g.options.LayerSpacing, float64(g.trackCount[l]+1)*g.options.EdgeSpacing)
		}
	}
}

// waypoints is the route of a chain, from its first vertex to its last, in terms of
// (along, across). It leaves out its two ends, and any point on a straight run.
func (g *layered) waypoints(chain *layoutChain) [][2]float64 {
	var points [][2]float64
	last := len(chain.path) - 1
	for i, v := range chain.path {
		// Every vertex holds its line to the edge of its layer, past whatever is beside
		// it. A node reaches that edge by itself if it is the biggest in the layer.
		if l := g.layer[v]; i > 0 && g.along[v] < g.bandEnd[l]-g.bandStart[l] {
			points = append(points, [2]float64{g.bandStart[l], g.centre[v]})
		}
		if l := g.layer[v]; i < last && g.along[v] < g.bandEnd[l]-g.bandStart[l] {
			points = append(points, [2]float64{g.bandEnd[l], g.centre[v]})
		}
		if i == last || chain.tracks[i] < 0 {
			continue
		}
		l := g.layer[v]
		gap := g.bandStart[l+1] - g.bandEnd[l]
		at := g.bandEnd[l] + gap*float64(chain.tracks[i]+1)/float64(g.trackCount[l]+1)
		points = append(points, [2]float64{at, g.centre[v]}, [2]float64{at, g.centre[chain.path[i+1]]})
	}
	previous, end := g.centre[chain.path[0]], g.centre[chain.path[last]]
	kept := points[:0]
	for i, point := range points {
		next := end
		if i+1 < len(points) {
			next = points[i+1][1]
		}
		if previous == point[1] && point[1] == next {
			continue
		}
		kept = append(kept, point)
		previous = point[1]
	}
	return kept
}

// write puts the part in the result, starting at a coordinate across the flow, and
// returns how much room it took that way.
func (g *layered) write(result *LayoutResult, offset float64) float64 {
	horizontal := g.options.horizontal()
	point := func(along, across float64) XYPosition {
		if horizontal {
			return XYPosition{X: along, Y: across + offset}
		}
		return XYPosition{X: across + offset, Y: along}
	}
	sourceSide, targetSide := PositionRight, PositionLeft
	if !horizontal {
		sourceSide, targetSide = PositionBottom, PositionTop
	}
	extent := 0.
	for v, index := range g.part.nodes {
		l := g.layer[v]
		node := &result.Nodes[index]
		node.Position = point((g.bandStart[l]+g.bandEnd[l]-g.along[v])/2, g.centre[v]-g.across[v]/2)
		node.SourcePosition, node.TargetPosition = sourceSide, targetSide
		result.Bounds = result.Bounds.Union(node.Rect(g.options.NodeDimensions))
		extent = max(extent, g.centre[v]+g.across[v]/2)
	}
	for c := range g.chains {
		chain := &g.chains[c]
		route := g.waypoints(chain)
		first := g.nodes[g.part.nodes[chain.path[0]]].ID
		for _, e := range chain.edges {
			edge := &result.Edges[e]
			edge.Waypoints, edge.SourcePosition, edge.TargetPosition = nil, "", ""
			for _, p := range route {
				edge.Waypoints = append(edge.Waypoints, point(p[0], p[1]))
				result.Bounds = growRect(result.Bounds, point(p[0], p[1]))
				extent = max(extent, p[1])
			}
			if edge.Source != first {
				slices.Reverse(edge.Waypoints)
				edge.SourcePosition, edge.TargetPosition = targetSide, sourceSide
			}
		}
	}
	for _, loop := range g.part.loops {
		edge := &result.Edges[loop.edge]
		edge.Waypoints, edge.SourcePosition, edge.TargetPosition = g.loop(result.Nodes[g.part.nodes[loop.vertex]]), "", ""
		for _, p := range edge.Waypoints {
			result.Bounds = growRect(result.Bounds, p)
		}
		extent = max(extent, g.centre[loop.vertex]+g.across[loop.vertex]/2+g.loopReach())
	}
	for l, layer := range g.layers {
		if len(result.Layers) <= l {
			result.Layers = append(result.Layers, nil)
		}
		for _, v := range layer {
			if !g.dummy(v) {
				result.Layers[l] = append(result.Layers[l], g.nodes[g.part.nodes[v]].ID)
			}
		}
	}
	result.Crossings += g.crossings
	return extent
}

// loopReach is how far a self-loop stands off its node. It stays inside the space kept
// around every node, so it cannot touch another.
func (g *layered) loopReach() float64 {
	return min(g.options.EdgeSpacing, g.options.NodeSpacing/2, g.options.LayerSpacing/2)
}

// loop is the route of a self-loop: out of the source side, past the node and back round
// to the target side.
func (g *layered) loop(node Node) []XYPosition {
	reach := g.loopReach()
	box := node.Rect(g.options.NodeDimensions)
	far, near := box.Right()+reach, box.X-reach
	beyond := box.Bottom() + reach
	if g.options.horizontal() {
		middle := box.Y + box.Height/2
		return []XYPosition{{X: far, Y: middle}, {X: far, Y: beyond}, {X: near, Y: beyond}, {X: near, Y: middle}}
	}
	middle := box.X + box.Width/2
	top := box.Y - reach
	return []XYPosition{{X: middle, Y: beyond}, {X: far, Y: beyond}, {X: far, Y: top}, {X: middle, Y: top}}
}

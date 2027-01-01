package flow

import (
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"slices"
	"testing"
)

func graph(pairs ...string) ([]Node, []Edge) {
	seen := map[string]bool{}
	var nodes []Node
	var edges []Edge
	add := func(id string) {
		if !seen[id] {
			seen[id] = true
			nodes = append(nodes, Node{ID: id, Width: 100, Height: 40})
		}
	}
	for _, pair := range pairs {
		source, target := pair[:1], pair[len(pair)-1:]
		add(source)
		add(target)
		edges = append(edges, Edge{ID: pair, Source: source, Target: target})
	}
	return nodes, edges
}

func randomGraph(seed int64, count, links int, cyclic bool) ([]Node, []Edge) {
	random := rand.New(rand.NewSource(seed))
	nodes := make([]Node, count)
	for i := range nodes {
		nodes[i] = Node{ID: fmt.Sprintf("n%03d", i), Width: 60 + float64(random.Intn(120)), Height: 30 + float64(random.Intn(60))}
	}
	edges := make([]Edge, 0, links)
	for i := range links {
		a, b := random.Intn(count), random.Intn(count)
		if !cyclic && a > b {
			a, b = b, a
		}
		if a == b {
			continue
		}
		edges = append(edges, Edge{ID: fmt.Sprintf("e%03d", i), Source: nodes[a].ID, Target: nodes[b].ID})
	}
	return nodes, edges
}

func layerOf(result LayoutResult) map[string]int {
	layer := map[string]int{}
	for l, ids := range result.Layers {
		for _, id := range ids {
			layer[id] = l
		}
	}
	return layer
}

func TestLayersAreLongestPaths(t *testing.T) {
	nodes, edges := graph("a>b", "b>c", "c>d", "a>d", "b>d")
	layer := layerOf(Layout(nodes, edges, LayoutOptions{}))
	if want := (map[string]int{"a": 0, "b": 1, "c": 2, "d": 3}); !reflect.DeepEqual(layer, want) {
		t.Fatalf("layers %v", layer)
	}
}

func TestASourceSitsBesideWhatItFeeds(t *testing.T) {
	// i only feeds z, so it has no reason to stay back with a.
	nodes, edges := graph("a>b", "b>z", "i>z")
	layer := layerOf(Layout(nodes, edges, LayoutOptions{}))
	if layer["i"] != 1 || layer["z"] != 2 {
		t.Fatalf("layers %v", layer)
	}
}

func TestSizesAndSpacingComeFromTheNodes(t *testing.T) {
	result := Layout([]Node{{ID: "a", Width: 100, Height: 40}, {ID: "b", Width: 300, Measured: &Dimensions{Width: 200, Height: 80}}, {ID: "c", Width: 50, Height: 40}},
		[]Edge{{ID: "1", Source: "a", Target: "b"}, {ID: "2", Source: "b", Target: "c"}},
		LayoutOptions{LayerSpacing: 30, NodeSpacing: 10})
	a, b, c := result.Nodes[0], result.Nodes[1], result.Nodes[2]
	if a.Position.X != 0 || b.Position.X != 130 || c.Position.X != 360 {
		t.Fatalf("along the flow: %v %v %v", a.Position, b.Position, c.Position)
	}
	if a.Position.Y+20 != b.Position.Y+40 || c.Position.Y+20 != b.Position.Y+40 {
		t.Fatalf("a chain is a straight line through centres: %v %v %v", a.Position, b.Position, c.Position)
	}
	if a.SourcePosition != PositionRight || a.TargetPosition != PositionLeft {
		t.Fatalf("handles %v %v", a.SourcePosition, a.TargetPosition)
	}
	if result.Bounds != (Rect{X: 0, Y: 0, Width: 410, Height: 80}) {
		t.Fatalf("bounds %+v", result.Bounds)
	}
}

func TestTopToBottomSwapsTheAxes(t *testing.T) {
	nodes, edges := graph("a>b", "a>c")
	across := Layout(nodes, edges, LayoutOptions{LayerSpacing: 20, NodeSpacing: 10})
	down := Layout(nodes, edges, LayoutOptions{Direction: LayoutTopToBottom, LayerSpacing: 20, NodeSpacing: 10})
	if across.Nodes[0].Position.Y != 25 || across.Nodes[1].Position.X != 120 {
		t.Fatalf("across: %+v", across.Nodes)
	}
	if down.Nodes[1].Position.Y != 60 || down.Nodes[0].Position.X != 55 {
		t.Fatalf("down: %+v", down.Nodes)
	}
	if down.Nodes[0].SourcePosition != PositionBottom || down.Nodes[1].TargetPosition != PositionTop {
		t.Fatalf("handles: %+v", down.Nodes[0])
	}
}

func TestCrossingsOnKnownGraphs(t *testing.T) {
	tree := []string{"r>c", "r>a", "a>z", "a>y", "c>x", "c>w", "z>p", "z>q", "w>m", "w>n"}
	tests := []struct {
		name  string
		pairs []string
		want  int
	}{
		{"a chain", []string{"a>b", "b>c", "c>d"}, 0},
		{"a tree given out of order", tree, 0},
		{"a diamond", []string{"a>b", "a>c", "b>d", "c>d"}, 0},
		{"two edges that want to swap", []string{"a>y", "b>x"}, 0},
		{"K2,2", []string{"a>x", "a>y", "b>x", "b>y"}, 1},
		{"K2,3", []string{"a>x", "a>y", "a>z", "b>x", "b>y", "b>z"}, 3},
		{"K3,3", []string{"a>x", "a>y", "a>z", "b>x", "b>y", "b>z", "c>x", "c>y", "c>z"}, 9},
		{"a long edge beside a chain", []string{"a>b", "b>c", "c>d", "a>d"}, 0},
		{"long edges that nest", []string{"a>b", "a>e", "a>f", "b>c", "c>d", "d>g", "e>g", "f>g"}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			nodes, edges := graph(test.pairs...)
			if got := Layout(nodes, edges, LayoutOptions{}).Crossings; got != test.want {
				t.Fatalf("%d crossings, want %d", got, test.want)
			}
		})
	}
}

func TestAPlanarGridHasNoCrossings(t *testing.T) {
	// Every edge of a grid runs one layer on, and the grid is planar in those layers,
	// though nothing about the IDs says so.
	const size = 6
	random := rand.New(rand.NewSource(7))
	names := random.Perm(size * size)
	name := func(x, y int) string { return fmt.Sprintf("%03d", names[x*size+y]) }
	var nodes []Node
	var edges []Edge
	for x := range size {
		for y := range size {
			nodes = append(nodes, Node{ID: name(x, y), Width: 100, Height: 40})
			if x+1 < size {
				edges = append(edges, Edge{ID: name(x, y) + ">" + name(x+1, y), Source: name(x, y), Target: name(x+1, y)})
			}
			if y+1 < size {
				edges = append(edges, Edge{ID: name(x, y) + ">" + name(x, y+1), Source: name(x, y), Target: name(x, y+1)})
			}
		}
	}
	if got := Layout(nodes, edges, LayoutOptions{}).Crossings; got != 0 {
		t.Fatalf("%d crossings", got)
	}
}

// Sweeps should find a good deal less than a random order has.
func TestSweepsImproveOnTheStartingOrder(t *testing.T) {
	for seed := range int64(10) {
		nodes, edges := randomGraph(seed, 60, 90, false)
		parts := layoutParts(nodes, edges)
		slices.SortFunc(parts, func(a, b layoutPart) int { return len(b.nodes) - len(a.nodes) })
		g := newLayered(parts[0], nodes, edges, LayoutOptions{}.settled())
		g.removeCycles()
		g.assignLayers()
		g.insertDummies()
		random := rand.New(rand.NewSource(seed))
		shuffled := g.startingOrder(false)
		for _, layer := range shuffled {
			random.Shuffle(len(layer), func(i, j int) { layer[i], layer[j] = layer[j], layer[i] })
		}
		g.setLayers(shuffled)
		before := g.countCrossings()
		g.reduceCrossings()
		if g.crossings*2 > before {
			t.Fatalf("seed %d: from %d to %d crossings", seed, before, g.crossings)
		}
		if brute := bruteCrossings(g); brute != g.crossings {
			t.Fatalf("seed %d: counted %d, there are %d", seed, g.crossings, brute)
		}
	}
}

func bruteCrossings(g *layered) int {
	count := 0
	for _, layer := range g.layers {
		for i, a := range layer {
			for _, b := range layer[i+1:] {
				count += g.pairCrossings(g.down[a], g.down[b])
			}
		}
	}
	return count
}

func TestTheSameGraphHasTheSameLayout(t *testing.T) {
	for seed := range int64(8) {
		nodes, edges := randomGraph(seed, 80, 130, true)
		want := Layout(nodes, edges, LayoutOptions{EdgeType: EdgeSmoothStep})
		for range 3 {
			if again := Layout(nodes, edges, LayoutOptions{EdgeType: EdgeSmoothStep}); !reflect.DeepEqual(again, want) {
				t.Fatalf("seed %d: changed between runs", seed)
			}
		}
		random := rand.New(rand.NewSource(seed))
		shuffledNodes, shuffledEdges := slices.Clone(nodes), slices.Clone(edges)
		random.Shuffle(len(shuffledNodes), func(i, j int) { shuffledNodes[i], shuffledNodes[j] = shuffledNodes[j], shuffledNodes[i] })
		random.Shuffle(len(shuffledEdges), func(i, j int) { shuffledEdges[i], shuffledEdges[j] = shuffledEdges[j], shuffledEdges[i] })
		shuffled := Layout(shuffledNodes, shuffledEdges, LayoutOptions{EdgeType: EdgeSmoothStep})
		if !reflect.DeepEqual(shuffled.Layers, want.Layers) || shuffled.Crossings != want.Crossings || shuffled.Bounds != want.Bounds {
			t.Fatalf("seed %d: the order given changed the layout", seed)
		}
		for _, node := range shuffled.Nodes {
			original, _ := NodeByID(want.Nodes, node.ID)
			if node.Position != original.Position {
				t.Fatalf("seed %d: %s moved from %v to %v", seed, node.ID, original.Position, node.Position)
			}
		}
		for _, edge := range shuffled.Edges {
			original, _ := EdgeByID(want.Edges, edge.ID)
			if !slices.Equal(edge.Waypoints, original.Waypoints) {
				t.Fatalf("seed %d: %s took another route", seed, edge.ID)
			}
		}
	}
}

func TestACycleIsBrokenWithoutLosingAnEdge(t *testing.T) {
	nodes, edges := graph("a>b", "b>c", "c>a")
	result := Layout(nodes, edges, LayoutOptions{})
	layer := layerOf(result)
	if layer["a"] != 0 || layer["b"] != 1 || layer["c"] != 2 {
		t.Fatalf("layers %v", layer)
	}
	back, _ := EdgeByID(result.Edges, "c>a")
	if back.Source != "c" || back.Target != "a" {
		t.Fatalf("the edge was turned round for good: %+v", back)
	}
	if back.SourcePosition != PositionLeft || back.TargetPosition != PositionRight {
		t.Fatalf("a back edge leaves against the flow: %+v", back)
	}
	if len(back.Waypoints) < 2 {
		t.Fatalf("a back edge goes around what is between: %+v", back)
	}
	forward := back.Waypoints
	if forward[0].X < forward[len(forward)-1].X {
		t.Fatalf("waypoints run from the source, at the far end: %v", forward)
	}
	geometry, ok := BuildEdgeGeometry(back, result.Nodes, EdgeGeometryOptions{NodeDimensions: Dimensions{Width: 100, Height: 40}})
	c, _ := NodeByID(result.Nodes, "c")
	a, _ := NodeByID(result.Nodes, "a")
	if !ok || geometry.Source.X != c.Position.X || geometry.Target.X != a.Position.X+100 {
		t.Fatalf("ends %+v", geometry)
	}
}

func TestLoopsAndPairsOfOppositeEdges(t *testing.T) {
	nodes, edges := graph("a>a", "a>b", "b>a", "c>c")
	result := Layout(nodes, edges, LayoutOptions{EdgeType: EdgeSmoothStep})
	if len(result.Nodes) != 3 || len(result.Edges) != 4 {
		t.Fatalf("%+v", result)
	}
	loop, _ := EdgeByID(result.Edges, "a>a")
	if len(loop.Waypoints) != 4 {
		t.Fatalf("loop %+v", loop)
	}
	if _, ok := BuildEdgeGeometry(loop, result.Nodes, EdgeGeometryOptions{}); !ok {
		t.Fatal("no geometry for a loop")
	}
	assertNoOverlaps(t, result, 1)
}

func TestHiddenThingsAreLeftAlone(t *testing.T) {
	nodes, edges := graph("a>b", "b>c")
	nodes[1].Hidden = true
	nodes[1].Position = XYPosition{X: 7, Y: 9}
	edges = append(edges, Edge{ID: "gone", Source: "a", Target: "nowhere"})
	result := Layout(nodes, edges, LayoutOptions{})
	if result.Nodes[1].Position != (XYPosition{X: 7, Y: 9}) {
		t.Fatalf("%+v", result.Nodes[1])
	}
	if len(result.Layers) != 1 || len(result.Layers[0]) != 2 {
		t.Fatalf("a and c are alone now: %v", result.Layers)
	}
}

func TestAnEmptyGraph(t *testing.T) {
	result := Layout(nil, nil, LayoutOptions{})
	if len(result.Nodes) != 0 || len(result.Layers) != 0 || !result.Bounds.Empty() {
		t.Fatalf("%+v", result)
	}
}

func TestTheGivenSlicesAreNotChanged(t *testing.T) {
	nodes, edges := graph("a>b", "b>c", "a>c")
	before, beforeEdges := slices.Clone(nodes), slices.Clone(edges)
	Layout(nodes, edges, LayoutOptions{})
	if !reflect.DeepEqual(nodes, before) || !reflect.DeepEqual(edges, beforeEdges) {
		t.Fatal("the graph was changed")
	}
}

func TestPartsAreStackedApart(t *testing.T) {
	nodes, edges := graph("a>b", "c>d", "e>f")
	result := Layout(nodes, edges, LayoutOptions{NodeSpacing: 10})
	assertNoOverlaps(t, result, 10)
	if result.Bounds.Width != 264 || result.Bounds.Height != 160 {
		t.Fatalf("bounds %+v", result.Bounds)
	}
}

func TestLongEdgesRunStraight(t *testing.T) {
	// A long edge beside a chain, on both sides of it.
	nodes, edges := graph("a>b", "b>c", "c>d", "d>e", "a>x", "x>e", "a>y", "y>z", "z>e", "a>e")
	for _, options := range []LayoutOptions{{}, {EdgeType: EdgeSmoothStep}, {Direction: LayoutTopToBottom}} {
		result := Layout(nodes, edges, options)
		long, _ := EdgeByID(result.Edges, "a>e")
		// A run through three layers has a corner on and off it, or none if it is on
		// the line from a to e: never one for each layer it passes.
		if len(long.Waypoints) > 4 {
			t.Fatalf("%+v: the long edge wanders: %v", options, long.Waypoints)
		}
	}
	g := newLayered(layoutParts(nodes, edges)[0], nodes, edges, LayoutOptions{}.settled())
	g.removeCycles()
	g.assignLayers()
	g.insertDummies()
	g.reduceCrossings()
	g.assignCoordinates()
	for _, chain := range g.chains {
		for i := 2; i < len(chain.path)-1; i++ {
			if g.centre[chain.path[i]] != g.centre[chain.path[i-1]] {
				t.Fatalf("dummies of %v at %v and %v", chain.path, g.centre[chain.path[i-1]], g.centre[chain.path[i]])
			}
		}
	}
}

func TestAChainIsOneLine(t *testing.T) {
	nodes, edges := graph("a>b", "b>c", "c>d", "d>e")
	for _, direction := range []LayoutDirection{LayoutLeftToRight, LayoutTopToBottom} {
		result := Layout(nodes, edges, LayoutOptions{Direction: direction, EdgeType: EdgeSmoothStep})
		for _, node := range result.Nodes {
			if direction == LayoutLeftToRight && node.Position.Y != 0 || direction == LayoutTopToBottom && node.Position.X != 0 {
				t.Fatalf("%s at %v", node.ID, node.Position)
			}
		}
		for _, edge := range result.Edges {
			if len(edge.Waypoints) != 0 {
				t.Fatalf("%s bends at %v", edge.ID, edge.Waypoints)
			}
		}
	}
}

func TestADiamondIsSymmetric(t *testing.T) {
	nodes, edges := graph("a>b", "a>c", "b>d", "c>d")
	result := Layout(nodes, edges, LayoutOptions{})
	a, _ := NodeByID(result.Nodes, "a")
	b, _ := NodeByID(result.Nodes, "b")
	c, _ := NodeByID(result.Nodes, "c")
	d, _ := NodeByID(result.Nodes, "d")
	if a.Position.Y != d.Position.Y || (b.Position.Y+c.Position.Y)/2 != a.Position.Y {
		t.Fatalf("%v %v %v %v", a.Position, b.Position, c.Position, d.Position)
	}
}

func assertNoOverlaps(t *testing.T, result LayoutResult, gap float64) {
	t.Helper()
	defaults := Dimensions{Width: 100, Height: 40}
	for i, a := range result.Nodes {
		box := rectInset(a.Rect(defaults), gap/2-.5)
		for _, b := range result.Nodes[i+1:] {
			if other := rectInset(b.Rect(defaults), gap/2-.5); box.Intersects(other) {
				t.Fatalf("%s %+v and %s %+v are closer than %v", a.ID, a.Rect(defaults), b.ID, b.Rect(defaults), gap)
			}
		}
	}
}

func TestNothingOverlaps(t *testing.T) {
	for seed := range int64(30) {
		for _, direction := range []LayoutDirection{LayoutLeftToRight, LayoutTopToBottom} {
			nodes, edges := randomGraph(seed, 40+int(seed)*8, 60+int(seed)*16, seed%2 == 1)
			result := Layout(nodes, edges, LayoutOptions{Direction: direction, NodeSpacing: 12, LayerSpacing: 40, EdgeType: EdgeSmoothStep})
			assertNoOverlaps(t, result, 12)
			for _, node := range result.Nodes {
				if !finite(node.Position.X) || !finite(node.Position.Y) || node.Position.X < 0 || node.Position.Y < 0 {
					t.Fatalf("seed %d: %s at %v", seed, node.ID, node.Position)
				}
			}
		}
	}
}

func segmentHitsBox(a, b XYPosition, box Rect) bool {
	// Clip the segment to the box with Liang-Barsky.
	low, high := 0., 1.
	dx, dy := b.X-a.X, b.Y-a.Y
	for _, side := range [][2]float64{{-dx, a.X - box.X}, {dx, box.Right() - a.X}, {-dy, a.Y - box.Y}, {dy, box.Bottom() - a.Y}} {
		p, q := side[0], side[1]
		if p == 0 {
			if q < 0 {
				return false
			}
			continue
		}
		if t := q / p; p < 0 {
			low = math.Max(low, t)
		} else {
			high = math.Min(high, t)
		}
	}
	return low < high
}

func TestRoutesGoAroundNodes(t *testing.T) {
	for _, edgeType := range []EdgeType{EdgeSmoothStep, EdgeStep, EdgeStraight, EdgeDefault} {
		for seed := range int64(12) {
			for _, direction := range []LayoutDirection{LayoutLeftToRight, LayoutTopToBottom} {
				nodes, edges := randomGraph(seed, 50, 80, seed%2 == 1)
				result := Layout(nodes, edges, LayoutOptions{Direction: direction, NodeSpacing: 16, EdgeSpacing: 12, EdgeType: edgeType})
				for _, edge := range result.Edges {
					edge.Type = edgeType
					geometry, ok := BuildEdgeGeometry(edge, result.Nodes, EdgeGeometryOptions{})
					if !ok {
						t.Fatalf("no geometry for %s", edge.ID)
					}
					for _, node := range result.Nodes {
						if node.ID == edge.Source || node.ID == edge.Target {
							continue
						}
						box := rectInset(node.Rect(Dimensions{}), -1)
						for i := 1; i < len(geometry.Path.Points); i++ {
							if segmentHitsBox(geometry.Path.Points[i-1], geometry.Path.Points[i], box) {
								t.Fatalf("%s seed %d %s: %s runs through %s", edgeType, seed, direction, edge.ID, node.ID)
							}
						}
					}
				}
			}
		}
	}
}

func TestStepEdgesTurnOnTheirOwnTracks(t *testing.T) {
	// a and b each go to a far place. Sharing the middle of the gap would run the two
	// edges along each other, so that neither could be followed.
	nodes := []Node{{ID: "a", Width: 100, Height: 40}, {ID: "b", Width: 100, Height: 40}, {ID: "c", Width: 100, Height: 40}, {ID: "d", Width: 100, Height: 40}, {ID: "e", Width: 100, Height: 40}}
	edges := []Edge{{ID: "1", Source: "a", Target: "c"}, {ID: "2", Source: "a", Target: "d"}, {ID: "3", Source: "b", Target: "d"}, {ID: "4", Source: "b", Target: "e"}}
	result := Layout(nodes, edges, LayoutOptions{EdgeType: EdgeSmoothStep, LayerSpacing: 60})
	tracks := map[float64]bool{}
	for _, edge := range result.Edges {
		for _, point := range edge.Waypoints {
			tracks[point.X] = true
		}
	}
	if len(tracks) < 2 {
		t.Fatalf("every turn at %v", tracks)
	}
	if result.Crossings != 0 {
		t.Fatalf("%d crossings", result.Crossings)
	}
}

func TestEveryoneToEveryoneIsOneBus(t *testing.T) {
	// Two of these are straight, which must not make the two sources look different.
	nodes, edges := graph("a>w", "a>x", "a>y", "a>z", "b>w", "b>x", "b>y", "b>z")
	result := Layout(nodes, edges, LayoutOptions{EdgeType: EdgeSmoothStep})
	tracks := map[float64]bool{}
	for _, edge := range result.Edges {
		if len(edge.Waypoints) > 0 {
			tracks[edge.Waypoints[0].X] = true
		}
	}
	if len(tracks) != 1 {
		t.Fatalf("tracks %v", tracks)
	}
}

func TestAGapMakesRoomForItsTracks(t *testing.T) {
	var nodes []Node
	var edges []Edge
	for i := range 6 {
		source, target := fmt.Sprintf("a%d", i), fmt.Sprintf("b%d", 5-i)
		nodes = append(nodes, Node{ID: source, Width: 100, Height: 40}, Node{ID: target, Width: 100, Height: 40})
		edges = append(edges, Edge{ID: source, Source: source, Target: target})
	}
	edges = append(edges, Edge{ID: "x", Source: "a0", Target: "b0"}, Edge{ID: "y", Source: "a5", Target: "b5"})
	result := Layout(nodes, edges, LayoutOptions{EdgeType: EdgeSmoothStep, LayerSpacing: 10, EdgeSpacing: 10})
	gap := result.Bounds.Width - 200
	if gap <= 10 {
		t.Fatalf("gap %v", gap)
	}
}

func TestWaypointsMakeThePath(t *testing.T) {
	nodes := []Node{{ID: "a", Position: XYPosition{}, Width: 100, Height: 40}, {ID: "b", Position: XYPosition{X: 300, Y: 200}, Width: 100, Height: 40}}
	waypoints := []XYPosition{{X: 150, Y: 20}, {X: 150, Y: 220}}
	for _, edgeType := range []EdgeType{EdgeSmoothStep, EdgeStep, EdgeStraight, EdgeDefault} {
		edge := Edge{ID: "e", Source: "a", Target: "b", Type: edgeType, Waypoints: waypoints}
		geometry, ok := BuildEdgeGeometry(edge, nodes, EdgeGeometryOptions{})
		if !ok {
			t.Fatal("no geometry")
		}
		points := geometry.Path.Points
		if points[0] != (XYPosition{X: 100, Y: 20}) || points[len(points)-1] != (XYPosition{X: 300, Y: 220}) {
			t.Fatalf("%s runs %v", edgeType, points)
		}
		if geometry.Path.Path == "" || geometry.Path.Path[0] != 'M' {
			t.Fatalf("%s path %q", edgeType, geometry.Path.Path)
		}
		if geometry.Path.LabelX != 150 || geometry.Path.LabelY != 170 {
			t.Fatalf("%s label %v %v", edgeType, geometry.Path.LabelX, geometry.Path.LabelY)
		}
		if direction := geometry.EndDirection(); direction.X <= 0 || direction.Y != 0 {
			t.Fatalf("%s arrives %v", edgeType, direction)
		}
	}
}

func TestStepsAreAddedBetweenFreeWaypoints(t *testing.T) {
	points := squared([]XYPosition{{X: 0, Y: 0}, {X: 100, Y: 50}}, true)
	if !slices.Equal(points, []XYPosition{{}, {X: 50}, {X: 50, Y: 50}, {X: 100, Y: 50}}) {
		t.Fatalf("%v", points)
	}
	points = squared([]XYPosition{{X: 0, Y: 0}, {X: 100, Y: 50}}, false)
	if !slices.Equal(points, []XYPosition{{}, {Y: 25}, {X: 100, Y: 25}, {X: 100, Y: 50}}) {
		t.Fatalf("%v", points)
	}
}

func TestFitViewportStartsALongGraphAtTheStart(t *testing.T) {
	bounds := Rect{X: 10, Y: 20, Width: 2000, Height: 100}
	view := FitViewport(bounds, 1000, 400, 1, 2, .1)
	if view.Zoom != 1 || view.X != 100-10 {
		t.Fatalf("%+v", view)
	}
	if view.Y != 200-70 {
		t.Fatalf("the way it fits stays centred: %+v", view)
	}
	bounds = Rect{Width: 100, Height: 100}
	if got, want := FitViewport(bounds, 1000, 400, 1, 2, .1), GetViewportForBounds(bounds, 1000, 400, 1, 2, .1); got != want {
		t.Fatalf("%+v, want %+v", got, want)
	}
}

func BenchmarkLayout(b *testing.B) {
	for _, size := range []struct{ nodes, links int }{{30, 45}, {100, 180}, {300, 500}, {300, 1200}} {
		for _, edgeType := range []EdgeType{EdgeSmoothStep, EdgeDefault} {
			nodes, edges := randomGraph(1, size.nodes, size.links, true)
			b.Run(fmt.Sprintf("%dnodes-%dedges-%s", size.nodes, len(edges), edgeType), func(b *testing.B) {
				for b.Loop() {
					Layout(nodes, edges, LayoutOptions{EdgeType: edgeType})
				}
			})
		}
	}
}

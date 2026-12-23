package constructor

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

const (
	pipelineNodeWidth  = 168.
	pipelineNodeHeight = 64.

	// The gaps start at what keeps a plan clear, and open up to fill a panel with room.
	pipelineLayerGap    = 44.
	pipelineLayerGapMax = 112.
	pipelineNodeGap     = 24.
	pipelineNodeGapMax  = 48.
	pipelineEdgeGap     = 12.

	// A step's name is 13 points and its note 11, and below this zoom the note stops
	// being easy to read. A plan too long for the panel here pans instead of shrinking.
	pipelineReadableZoom = .85
	pipelineLargestFit   = 1.25
	pipelineFitPadding   = .03

	// How much better flowing down must fit than flowing across before the panel
	// changes over to it, and how much it must stay better by to keep it. A plan reads
	// across by choice, and the gap keeps a panel near the line from flipping.
	pipelineDownGain = 1.2
	pipelineDownKeep = 1.1
)

// pipelineArrangement is where the steps of a plan go in a panel. The graph's shape and
// the panel's are all it is made from, so nothing that happens to a step can move one.
type pipelineArrangement struct {
	key       string
	direction flow.LayoutDirection
	layout    flow.LayoutResult
}

// arrange works out an arrangement if the plan or the panel changed, and reports whether
// it did.
func (a *pipelineArrangement) arrange(nodes []flow.Node, edges []flow.Edge, panel fluidui.Rect) bool {
	key := pipelineKey(nodes, edges, panel)
	if key == a.key {
		return false
	}
	a.key = key
	a.direction = pipelineDirection(nodes, edges, panel, a.direction)
	a.layout = pipelineSpread(nodes, edges, panel, a.direction)
	return true
}

// apply puts freshly drawn steps where the arrangement has them.
func (a *pipelineArrangement) apply(nodes []flow.Node, edges []flow.Edge) {
	for i := range nodes {
		if placed, ok := flow.NodeByID(a.layout.Nodes, nodes[i].ID); ok {
			nodes[i].Position, nodes[i].SourcePosition, nodes[i].TargetPosition = placed.Position, placed.SourcePosition, placed.TargetPosition
		}
	}
	for i := range edges {
		if routed, ok := flow.EdgeByID(a.layout.Edges, edges[i].ID); ok {
			edges[i].Waypoints, edges[i].SourcePosition, edges[i].TargetPosition = routed.Waypoints, routed.SourcePosition, routed.TargetPosition
		}
	}
}

func pipelineKey(nodes []flow.Node, edges []flow.Edge, panel fluidui.Rect) string {
	ids := make([]string, 0, len(nodes)+len(edges))
	for _, node := range nodes {
		ids = append(ids, node.ID)
	}
	for _, edge := range edges {
		ids = append(ids, edge.ID)
	}
	slices.Sort(ids)
	return fmt.Sprint(strings.Join(ids, " "), panel.W, panel.H)
}

func pipelineOptions(direction flow.LayoutDirection) flow.LayoutOptions {
	return flow.LayoutOptions{
		Direction: direction, LayerSpacing: pipelineLayerGap, NodeSpacing: pipelineNodeGap, EdgeSpacing: pipelineEdgeGap,
		EdgeType: flow.EdgeSmoothStep,
	}
}

// pipelineRoom is the part of a panel that fitting uses.
func pipelineRoom(panel fluidui.Rect) (width, height float64) {
	return panel.W * (1 - 2*pipelineFitPadding), panel.H * (1 - 2*pipelineFitPadding)
}

// pipelineFit is how big a layout comes out in a panel, up to full size.
func pipelineFit(layout flow.LayoutResult, panel fluidui.Rect) float64 {
	width, height := pipelineRoom(panel)
	return min(1, width/layout.Bounds.Width, height/layout.Bounds.Height)
}

// pipelineDirection chooses the way the plan flows from the way that shows its steps
// biggest. A wide panel is across, and a tall one is down if it has more steps in a line
// than fit across.
func pipelineDirection(nodes []flow.Node, edges []flow.Edge, panel fluidui.Rect, current flow.LayoutDirection) flow.LayoutDirection {
	if len(nodes) == 0 || panel.W <= 0 || panel.H <= 0 {
		return flow.LayoutLeftToRight
	}
	across := pipelineFit(flow.Layout(nodes, edges, pipelineOptions(flow.LayoutLeftToRight)), panel)
	down := pipelineFit(flow.Layout(nodes, edges, pipelineOptions(flow.LayoutTopToBottom)), panel)
	gain := pipelineDownGain
	if current == flow.LayoutTopToBottom {
		gain = pipelineDownKeep
	}
	if down > across*gain {
		return flow.LayoutTopToBottom
	}
	return flow.LayoutLeftToRight
}

// pipelineSpread lays a plan out to fill a panel: the gaps open up to take the room there
// is, so that a short plan spreads out rather than sitting small in the middle.
func pipelineSpread(nodes []flow.Node, edges []flow.Edge, panel fluidui.Rect, direction flow.LayoutDirection) flow.LayoutResult {
	options := pipelineOptions(direction)
	layout := flow.Layout(nodes, edges, options)
	if len(nodes) == 0 || panel.W <= 0 || panel.H <= 0 {
		return layout
	}
	along, across := pipelineRoom(panel)
	spare, spareAcross := along-layout.Bounds.Width, across-layout.Bounds.Height
	if direction == flow.LayoutTopToBottom {
		spare, spareAcross = across-layout.Bounds.Height, along-layout.Bounds.Width
	}
	deepest := 1
	for _, layer := range layout.Layers {
		deepest = max(deepest, len(layer))
	}
	if layers := len(layout.Layers); layers > 1 {
		options.LayerSpacing = min(pipelineLayerGapMax, pipelineLayerGap+max(spare, 0)/float64(layers-1))
	}
	if deepest > 1 {
		options.NodeSpacing = min(pipelineNodeGapMax, pipelineNodeGap+max(spareAcross, 0)/float64(deepest-1))
	}
	return flow.Layout(nodes, edges, options)
}

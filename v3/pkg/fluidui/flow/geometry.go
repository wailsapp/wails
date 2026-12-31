package flow

import "math"

// EdgeGeometryOptions supplies the renderer defaults used when an edge or node
// leaves a property unset.
type EdgeGeometryOptions struct {
	NodeDimensions   Dimensions
	DefaultEdgeType  EdgeType
	DefaultMarkerEnd MarkerType
	BorderRadius     float64
	Offset           float64
	Curvature        float64
}

// EdgeGeometry is an edge resolved to graph-space geometry. Renderers map the
// points through the viewport; the SVG path is ready for an HTML renderer.
type EdgeGeometry struct {
	Edge           Edge
	Source         XYPosition
	Target         XYPosition
	SourcePosition Position
	TargetPosition Position
	SourceHandle   HandlePoint
	TargetHandle   HandlePoint
	Path           PathResult
	Type           EdgeType
	MarkerStart    MarkerType
	MarkerEnd      MarkerType
	Bounds         Rect
	Style          EdgeStyle
}

// BuildEdgeGeometry resolves both endpoints and the edge path. It returns
// false when either node is missing or hidden, or when the edge has no usable
// handle.
func BuildEdgeGeometry(edge Edge, nodes []Node, options EdgeGeometryOptions) (EdgeGeometry, bool) {
	if edge.Hidden {
		return EdgeGeometry{}, false
	}
	var sourceNode, targetNode *Node
	for i := range nodes {
		if nodes[i].ID == edge.Source {
			sourceNode = &nodes[i]
		}
		if nodes[i].ID == edge.Target {
			targetNode = &nodes[i]
		}
	}
	if sourceNode == nil || targetNode == nil || sourceNode.Hidden || targetNode.Hidden {
		return EdgeGeometry{}, false
	}
	defaults := options.NodeDimensions
	if defaults.Width <= 0 || defaults.Height <= 0 {
		defaults = Dimensions{Width: DefaultNodeWidth, Height: DefaultNodeHeight}
	}
	sourceHandle, ok := NodeHandle(*sourceNode, defaults, edge.SourceHandle, HandleSource)
	if !ok {
		return EdgeGeometry{}, false
	}
	targetHandle, ok := NodeHandle(*targetNode, defaults, edge.TargetHandle, HandleTarget)
	if !ok {
		return EdgeGeometry{}, false
	}
	sourceHandle = handleOnSide(sourceHandle, *sourceNode, defaults, edge.SourcePosition)
	targetHandle = handleOnSide(targetHandle, *targetNode, defaults, edge.TargetPosition)
	edgeType := edge.Type
	if edgeType == "" {
		edgeType = options.DefaultEdgeType
	}
	if edgeType == "" {
		edgeType = EdgeDefault
	}
	style := edge.EffectiveStyle(EdgeStyle{Width: 1.5})
	var path PathResult
	if len(edge.Waypoints) > 0 {
		path = pathThrough(edgeType, sourceHandle.Point, targetHandle.Point, edge.Waypoints, sourceHandle.Position)
	} else {
		path = PathForEdge(edgeType, sourceHandle.Point, targetHandle.Point, sourceHandle.Position, targetHandle.Position, style)
	}
	markerStart, markerEnd := edge.MarkerStart, edge.MarkerEnd
	if markerEnd == MarkerNone && options.DefaultMarkerEnd != MarkerNone {
		markerEnd = options.DefaultMarkerEnd
	}
	geometry := EdgeGeometry{
		Edge: edge, Source: sourceHandle.Point, Target: targetHandle.Point,
		SourcePosition: sourceHandle.Position, TargetPosition: targetHandle.Position,
		SourceHandle: sourceHandle, TargetHandle: targetHandle,
		Path: path, Type: edgeType, MarkerStart: markerStart, MarkerEnd: markerEnd, Style: style,
	}
	bounds := Rect{X: math.Min(sourceHandle.Point.X, targetHandle.Point.X), Y: math.Min(sourceHandle.Point.Y, targetHandle.Point.Y)}
	bounds.Width = math.Abs(targetHandle.Point.X - sourceHandle.Point.X)
	bounds.Height = math.Abs(targetHandle.Point.Y - sourceHandle.Point.Y)
	for _, point := range edge.Waypoints {
		bounds = growRect(bounds, point)
	}
	// Curves can bow outside the endpoint box by roughly the control offset.
	bow := math.Max(options.Offset, 0) + 32
	geometry.Bounds = rectInset(bounds, -bow)
	return geometry, true
}

// handleOnSide moves a handle to the middle of a side of its node. An empty side
// leaves it where it is.
func handleOnSide(handle HandlePoint, node Node, defaults Dimensions, side Position) HandlePoint {
	if side == "" {
		return handle
	}
	d := node.Dimensions(defaults)
	fraction := defaultHandleFraction(side)
	handle.Position, handle.X, handle.Y = side, fraction.X, fraction.Y
	handle.Point = XYPosition{X: node.Position.X + fraction.X*d.Width, Y: node.Position.Y + fraction.Y*d.Height}
	return handle
}

// growRect is the smallest box holding r and a point. Unlike Union it keeps a box
// with no area, as an edge's box often is.
func growRect(r Rect, p XYPosition) Rect {
	x, y := math.Min(r.X, p.X), math.Min(r.Y, p.Y)
	return Rect{X: x, Y: y, Width: math.Max(r.Right(), p.X) - x, Height: math.Max(r.Bottom(), p.Y) - y}
}

func rectInset(r Rect, amount float64) Rect {
	return Rect{X: r.X - amount, Y: r.Y - amount, Width: r.Width + 2*amount, Height: r.Height + 2*amount}
}

// LabelPoint returns the edge label's graph-space point.
func (g EdgeGeometry) LabelPoint() XYPosition {
	return XYPosition{X: g.Path.LabelX, Y: g.Path.LabelY}
}

// StartDirection returns the unit direction of the first path segment.
func (g EdgeGeometry) StartDirection() XYPosition {
	return polylineDirection(g.Path.Points, false)
}

// EndDirection returns the unit direction of the last path segment.
func (g EdgeGeometry) EndDirection() XYPosition {
	return polylineDirection(g.Path.Points, true)
}

func polylineDirection(points []XYPosition, atEnd bool) XYPosition {
	if len(points) < 2 {
		return XYPosition{X: 1}
	}
	if atEnd {
		for i := len(points) - 1; i > 0; i-- {
			dx, dy := points[i].X-points[i-1].X, points[i].Y-points[i-1].Y
			if math.Hypot(dx, dy) > 1e-9 {
				return XYPosition{X: dx, Y: dy}
			}
		}
		return XYPosition{X: 1}
	}
	for i := 1; i < len(points); i++ {
		dx, dy := points[i].X-points[i-1].X, points[i].Y-points[i-1].Y
		if math.Hypot(dx, dy) > 1e-9 {
			return XYPosition{X: dx, Y: dy}
		}
	}
	return XYPosition{X: 1}
}

// ScreenRect maps a graph-space node box through a viewport.
func ScreenRect(node Node, defaults Dimensions, viewport Viewport) Rect {
	r := node.Rect(defaults)
	topLeft := viewport.Point(XYPosition{X: r.X, Y: r.Y})
	size := viewport.Size(Dimensions{Width: r.Width, Height: r.Height})
	return Rect{X: topLeft.X, Y: topLeft.Y, Width: size.Width, Height: size.Height}
}

// ScreenPoint maps a graph-space point through a viewport.
func ScreenPoint(point XYPosition, viewport Viewport) XYPosition { return viewport.Point(point) }

// TransformPoints maps graph-space points through a viewport, reusing dst when
// it has capacity. The returned slice may share dst's backing array.
func TransformPoints(dst, points []XYPosition, viewport Viewport) []XYPosition {
	if cap(dst) < len(points) {
		dst = make([]XYPosition, len(points))
	} else {
		dst = dst[:len(points)]
	}
	for i, p := range points {
		dst[i] = viewport.Point(p)
	}
	return dst
}

// NodesInRect returns node IDs whose boxes intersect rect in flow coordinates.
// When fully is true a node must be completely inside rect (React Flow's
// box-selection behaviour when not partially selecting).
func NodesInRect(nodes []Node, defaults Dimensions, rect Rect, fully bool) []string {
	ids := make([]string, 0)
	for _, node := range nodes {
		if node.Hidden || !node.CanSelect() {
			continue
		}
		box := node.Rect(defaults)
		if fully {
			if box.X >= rect.X && box.Y >= rect.Y && box.Right() <= rect.Right() && box.Bottom() <= rect.Bottom() {
				ids = append(ids, node.ID)
			}
		} else if box.Intersects(rect) {
			ids = append(ids, node.ID)
		}
	}
	return ids
}

// SortNodesByZ returns node indices in ascending paint order, preserving data
// order for equal z indices. React Flow paints edges below nodes by default, so
// this order is only needed for node selection and custom paint loops.
func SortNodesByZ(nodes []Node) []int {
	order := make([]int, len(nodes))
	for i := range order {
		order[i] = i
	}
	// Stable insertion is enough for typical graphs and avoids a closure in
	// the render loop. Z indices are small and rarely change.
	for i := 1; i < len(order); i++ {
		for j := i; j > 0 && nodes[order[j]].ZIndex < nodes[order[j-1]].ZIndex; j-- {
			order[j], order[j-1] = order[j-1], order[j]
		}
	}
	return order
}

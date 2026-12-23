// Package flow is a Go port of React Flow's (xyflow) graph model and geometry.
//
// It carries the parts of React Flow that are independent of a browser:
// nodes and edges, handles, the viewport transform, edge-path algorithms,
// selection and change helpers, connection validation, and graph utilities.
// The package has no UI dependency, so one graph can be painted by the native
// FluidUI renderer and serialised to HTML for the ASMR HTML renderer.
//
// The API follows React Flow where Go allows it. Nodes and edges are
// application-owned values. Renderers copy the values they retain and never
// mutate the caller's slices. The model names and path algorithms are derived
// from React Flow's @xyflow/system package, which is MIT licensed.
//
// React Flow leaves placing nodes to the application. Layout does that here, for
// any directed graph.
package flow

import (
	"image/color"
	"math"
	"slices"
	"strings"
)

// Dimensions of a React Flow node.
const (
	DefaultNodeWidth  = 180.0
	DefaultNodeHeight = 68.0
	DefaultMinZoom    = 0.2
	DefaultMaxZoom    = 4.0
)

// Edge geometry defaults mirror @xyflow/system.
const (
	DefaultCurvature    = 0.25
	DefaultBorderRadius = 5.0
	DefaultEdgeOffset   = 20.0
	DefaultStepPosition = 0.5
)

// Position is the side of a node a handle or edge attaches to.
type Position string

const (
	PositionLeft   Position = "left"
	PositionTop    Position = "top"
	PositionRight  Position = "right"
	PositionBottom Position = "bottom"
)

// XYPosition is a point in graph (flow) coordinates.
type XYPosition struct{ X, Y float64 }

// Dimensions is a width/height pair.
type Dimensions struct{ Width, Height float64 }

// Rect is an axis-aligned rectangle in graph coordinates.
type Rect struct {
	X, Y, Width, Height float64
}

// Empty reports whether the rectangle has no positive area.
func (r Rect) Empty() bool { return !(r.Width > 0 && r.Height > 0) }

// Right and Bottom return the far edges of the rectangle.
func (r Rect) Right() float64  { return r.X + r.Width }
func (r Rect) Bottom() float64 { return r.Y + r.Height }

// Intersects reports whether two rectangles overlap with positive area.
func (r Rect) Intersects(other Rect) bool {
	return r.X < other.Right() && other.X < r.Right() && r.Y < other.Bottom() && other.Y < r.Bottom()
}

// Contains reports whether a point lies inside the rectangle.
func (r Rect) Contains(p XYPosition) bool {
	return p.X >= r.X && p.X < r.Right() && p.Y >= r.Y && p.Y < r.Bottom()
}

// Union returns the smallest rectangle containing both operands.
func (r Rect) Union(other Rect) Rect {
	if r.Empty() {
		return other
	}
	if other.Empty() {
		return r
	}
	x, y := math.Min(r.X, other.X), math.Min(r.Y, other.Y)
	return Rect{X: x, Y: y,
		Width:  math.Max(r.Right(), other.Right()) - x,
		Height: math.Max(r.Bottom(), other.Bottom()) - y}
}

// Viewport is React Flow's [x, y, zoom] transform. A flow point maps to a
// screen point with screen = flow*Zoom + (X, Y).
type Viewport struct {
	X, Y, Zoom float64
}

// Normalize gives the zero viewport React Flow's identity transform.
func (v Viewport) Normalize(minZoom, maxZoom float64) Viewport {
	if !finite(v.Zoom) || v.Zoom <= 0 {
		v.Zoom = 1
	}
	if !finite(v.X) {
		v.X = 0
	}
	if !finite(v.Y) {
		v.Y = 0
	}
	if minZoom <= 0 || !finite(minZoom) {
		minZoom = DefaultMinZoom
	}
	if maxZoom < minZoom || !finite(maxZoom) {
		maxZoom = max(minZoom, DefaultMaxZoom)
	}
	v.Zoom = clamp(v.Zoom, minZoom, maxZoom)
	return v
}

// Point maps graph coordinates to screen coordinates.
func (v Viewport) Point(p XYPosition) XYPosition {
	return XYPosition{X: p.X*v.Zoom + v.X, Y: p.Y*v.Zoom + v.Y}
}

// Inverse maps screen coordinates to graph coordinates.
func (v Viewport) Inverse(p XYPosition) XYPosition {
	if v.Zoom == 0 {
		return XYPosition{}
	}
	return XYPosition{X: (p.X - v.X) / v.Zoom, Y: (p.Y - v.Y) / v.Zoom}
}

// ZoomAt is this viewport at another zoom, with the graph point at screen point x, y
// staying where it is.
func (v Viewport) ZoomAt(x, y, zoom float64) Viewport {
	anchor := v.Inverse(XYPosition{X: x, Y: y})
	return Viewport{X: x - anchor.X*zoom, Y: y - anchor.Y*zoom, Zoom: zoom}
}

// WheelZoom is the zoom a wheel's movement asks for: the same movement is the same
// factor at any zoom, so a gesture feels the same all the way in and out.
func WheelZoom(zoom, delta float64) float64 { return zoom * math.Exp(-delta*.0015) }

// Size maps a graph-space size to a screen-space size.
func (v Viewport) Size(d Dimensions) Dimensions {
	return Dimensions{Width: d.Width * v.Zoom, Height: d.Height * v.Zoom}
}

// HandleType distinguishes source and target handles.
type HandleType string

const (
	HandleSource HandleType = "source"
	HandleTarget HandleType = "target"
)

// Handle is a connection point on a node. X and Y are fractions of the node's
// box (0.5 is the middle); Position names the side used for edge curvature.
// An empty ID is allowed for a node's single handle of that type.
type Handle struct {
	ID          string
	Type        HandleType
	Position    Position
	X, Y        float64
	Connectable *bool
	Hidden      bool
}

// HandlePoint is a handle resolved to absolute graph coordinates.
type HandlePoint struct {
	ID       string
	Type     HandleType
	Position Position
	Point    XYPosition
	// X and Y are the node-relative fractions used by the point.
	X, Y        float64
	Connectable bool
}

// Node is one React Flow node. Data is application-owned and may be any value.
// Position is the top-left corner in graph coordinates. Width and Height are
// the layout size; zero uses the renderer's defaults. Measured, when set,
// overrides Width/Height (the equivalent of React Flow's measured field).
type Node struct {
	ID       string
	Type     string
	Data     any
	Position XYPosition

	SourcePosition Position
	TargetPosition Position

	Width, Height float64
	Measured      *Dimensions
	Hidden        bool
	Selected      bool
	Dragging      bool
	ZIndex        float64
	Draggable     *bool
	Selectable    *bool
	Connectable   *bool
	Deletable     *bool
	// Handles explicitly defines connection points. Nil supplies one target on
	// the left and one source on the right.
	Handles []Handle
}

// Dimensions returns the node's size, preferring measured dimensions.
func (n Node) Dimensions(defaults Dimensions) Dimensions {
	w, h := n.Width, n.Height
	if n.Measured != nil {
		if n.Measured.Width > 0 {
			w = n.Measured.Width
		}
		if n.Measured.Height > 0 {
			h = n.Measured.Height
		}
	}
	if w <= 0 {
		w = defaults.Width
	}
	if h <= 0 {
		h = defaults.Height
	}
	if w <= 0 {
		w = DefaultNodeWidth
	}
	if h <= 0 {
		h = DefaultNodeHeight
	}
	if !finite(w) {
		w = DefaultNodeWidth
	}
	if !finite(h) {
		h = DefaultNodeHeight
	}
	return Dimensions{Width: w, Height: h}
}

// Rect returns the node's graph-space box.
func (n Node) Rect(defaults Dimensions) Rect {
	d := n.Dimensions(defaults)
	return Rect{X: n.Position.X, Y: n.Position.Y, Width: d.Width, Height: d.Height}
}

// CanDrag, CanSelect, CanConnect and CanDelete apply React Flow's default of
// true when the corresponding optional flag is unset.
func (n Node) CanDrag() bool    { return n.Draggable == nil || *n.Draggable }
func (n Node) CanSelect() bool  { return n.Selectable == nil || *n.Selectable }
func (n Node) CanConnect() bool { return n.Connectable == nil || *n.Connectable }
func (n Node) CanDelete() bool  { return n.Deletable == nil || *n.Deletable }

// Enabled is a convenience for constructing optional flags in literals.
func Enabled(v bool) *bool { return &v }

// NodeData is the standard data value understood by the default renderers.
// Applications may put any other value in Node.Data and supply a custom
// painter instead.
type NodeData struct {
	Label       string
	Description string
	Badge       string
	Icon        string
	Accent      color.NRGBA
}

// NodeLabel returns a display label from the node's data, falling back to the
// node type and then its ID.
func NodeLabel(node Node) string {
	switch data := node.Data.(type) {
	case nil:
	case string:
		if strings.TrimSpace(data) != "" {
			return data
		}
	case NodeData:
		if data.Label != "" {
			return data.Label
		}
	case *NodeData:
		if data != nil && data.Label != "" {
			return data.Label
		}
	case interface{ FlowLabel() string }:
		if label := data.FlowLabel(); label != "" {
			return label
		}
	}
	if node.Type != "" {
		return node.Type
	}
	return node.ID
}

// NodeDescription returns the standard description, if any.
func NodeDescription(node Node) string {
	switch data := node.Data.(type) {
	case NodeData:
		return data.Description
	case *NodeData:
		if data != nil {
			return data.Description
		}
	case interface{ FlowDescription() string }:
		return data.FlowDescription()
	}
	return ""
}

// NodeBadge returns the standard badge, if any.
func NodeBadge(node Node) string {
	switch data := node.Data.(type) {
	case NodeData:
		return data.Badge
	case *NodeData:
		if data != nil {
			return data.Badge
		}
	}
	return ""
}

// NodeIcon returns the standard icon name, if any.
func NodeIcon(node Node) string {
	switch data := node.Data.(type) {
	case NodeData:
		return data.Icon
	case *NodeData:
		if data != nil {
			return data.Icon
		}
	}
	return ""
}

// NodeAccent returns the standard accent colour. A zero colour means the
// renderer chooses from its palette.
func NodeAccent(node Node) color.NRGBA {
	switch data := node.Data.(type) {
	case NodeData:
		return data.Accent
	case *NodeData:
		if data != nil {
			return data.Accent
		}
	}
	return color.NRGBA{}
}

// NodeHandles returns the node's connection points in graph coordinates.
// Nodes without explicit handles get React Flow's default target on the left
// and source on the right, using SourcePosition/TargetPosition when set.
func NodeHandles(node Node, defaults Dimensions) []HandlePoint {
	d := node.Dimensions(defaults)
	makePoint := func(h Handle) HandlePoint {
		position := h.Position
		typ := h.Type
		if typ != HandleTarget {
			typ = HandleSource
		}
		if position == "" {
			if typ == HandleTarget {
				position = node.TargetPosition
				if position == "" {
					position = PositionLeft
				}
			} else {
				position = node.SourcePosition
				if position == "" {
					position = PositionRight
				}
			}
		}
		x, y := h.X, h.Y
		if x == 0 && y == 0 {
			fraction := defaultHandleFraction(position)
			x, y = fraction.X, fraction.Y
		} else {
			if x == 0 {
				x = defaultHandleFraction(position).X
			}
			if y == 0 {
				y = defaultHandleFraction(position).Y
			}
		}
		return HandlePoint{
			ID: h.ID, Type: typ, Position: position, X: x, Y: y,
			Point:       XYPosition{X: node.Position.X + x*d.Width, Y: node.Position.Y + y*d.Height},
			Connectable: !h.Hidden && (h.Connectable == nil || *h.Connectable),
		}
	}
	if len(node.Handles) == 0 {
		sourcePosition := node.SourcePosition
		if sourcePosition == "" {
			sourcePosition = PositionRight
		}
		targetPosition := node.TargetPosition
		if targetPosition == "" {
			targetPosition = PositionLeft
		}
		return []HandlePoint{
			{ID: "", Type: HandleTarget, Position: targetPosition, X: defaultHandleFraction(targetPosition).X, Y: defaultHandleFraction(targetPosition).Y,
				Point: XYPosition{X: node.Position.X + defaultHandleFraction(targetPosition).X*d.Width, Y: node.Position.Y + defaultHandleFraction(targetPosition).Y*d.Height}, Connectable: node.CanConnect()},
			{ID: "", Type: HandleSource, Position: sourcePosition, X: defaultHandleFraction(sourcePosition).X, Y: defaultHandleFraction(sourcePosition).Y,
				Point: XYPosition{X: node.Position.X + defaultHandleFraction(sourcePosition).X*d.Width, Y: node.Position.Y + defaultHandleFraction(sourcePosition).Y*d.Height}, Connectable: node.CanConnect()},
		}
	}
	points := make([]HandlePoint, 0, len(node.Handles))
	for _, handle := range node.Handles {
		if handle.Hidden {
			continue
		}
		points = append(points, makePoint(handle))
	}
	return points
}

// NodeHandle finds the handle matching a type and ID. An empty ID finds the
// first handle of that type. A missing handle reports false.
func NodeHandle(node Node, defaults Dimensions, handleID string, typ HandleType) (HandlePoint, bool) {
	for _, handle := range NodeHandles(node, defaults) {
		if handle.Type != typ {
			continue
		}
		if handleID == "" || handle.ID == handleID {
			return handle, true
		}
	}
	return HandlePoint{}, false
}

func defaultHandleFraction(position Position) XYPosition {
	switch position {
	case PositionLeft:
		return XYPosition{X: 0, Y: .5}
	case PositionTop:
		return XYPosition{X: .5, Y: 0}
	case PositionBottom:
		return XYPosition{X: .5, Y: 1}
	default:
		return XYPosition{X: 1, Y: .5}
	}
}

// EdgeType selects the path algorithm used by an edge.
type EdgeType string

const (
	EdgeDefault      EdgeType = "default"
	EdgeStraight     EdgeType = "straight"
	EdgeStep         EdgeType = "step"
	EdgeSmoothStep   EdgeType = "smoothstep"
	EdgeSimpleBezier EdgeType = "simplebezier"
)

// MarkerType is an optional arrowhead.
type MarkerType string

const (
	MarkerNone        MarkerType = ""
	MarkerArrow       MarkerType = "arrow"
	MarkerArrowClosed MarkerType = "arrowclosed"
)

// EdgeStyle controls an edge's appearance. Zero colours mean "renderer
// default"; a zero Width means 1.5; zero Opacity means 1.
type EdgeStyle struct {
	Color           color.NRGBA
	Width           float64
	Dash            []float64
	Opacity         float64
	LabelColor      color.NRGBA
	LabelBackground color.NRGBA
	LabelPadding    float64
	LabelRadius     float64
}

// Edge is one React Flow edge.
type Edge struct {
	ID           string
	Type         EdgeType
	Source       string
	Target       string
	SourceHandle string
	TargetHandle string
	Data         any

	Animated      bool
	Hidden        bool
	Selected      bool
	Focusable     *bool
	Deletable     *bool
	Reconnectable *bool
	ZIndex        float64

	Label       string
	MarkerStart MarkerType
	MarkerEnd   MarkerType
	Style       EdgeStyle

	// Waypoints are the points an edge passes through between its two ends, in
	// graph coordinates. Without them the edge type chooses its own path. With
	// them a straight edge is a polyline, a step edge joins points that do not
	// already share an axis with a step, and a bezier edge curves between them.
	// Layout fills them in.
	Waypoints []XYPosition
	// SourcePosition and TargetPosition make the edge leave or reach that side
	// of the node rather than its handle's. Layout uses them for an edge that
	// runs against the flow.
	SourcePosition Position
	TargetPosition Position
}

// CanDelete and CanFocus apply React Flow's true defaults.
func (e Edge) CanDelete() bool { return e.Deletable == nil || *e.Deletable }
func (e Edge) CanFocus() bool  { return e.Focusable == nil || *e.Focusable }

// EffectiveStyle fills zero fields with the renderer's defaults.
func (e Edge) EffectiveStyle(defaults EdgeStyle) EdgeStyle {
	style := e.Style
	if style.Color.A == 0 {
		style.Color = defaults.Color
	}
	if style.Width <= 0 {
		style.Width = defaults.Width
		if style.Width <= 0 {
			style.Width = 1.5
		}
	}
	if style.Opacity == 0 {
		style.Opacity = 1
	}
	if style.LabelColor.A == 0 {
		style.LabelColor = defaults.LabelColor
	}
	if style.LabelBackground.A == 0 {
		style.LabelBackground = defaults.LabelBackground
	}
	return style
}

// Connection is a proposed edge between two handles.
type Connection struct {
	Source       string
	Target       string
	SourceHandle string
	TargetHandle string
}

// ConnectionMode controls which handle types may connect. Strict (the React
// Flow default) requires a source handle to a target handle; Loose allows any
// two handles.
type ConnectionMode string

const (
	ConnectionModeStrict ConnectionMode = "strict"
	ConnectionModeLoose  ConnectionMode = "loose"
)

// GetEdgeID is React Flow's default edge ID generator.
func GetEdgeID(connection Connection) string {
	return "xy-edge__" + connection.Source + connection.SourceHandle + "-" + connection.Target + connection.TargetHandle
}

// AddEdge appends a connection to edges, unless it is incomplete, duplicates
// an existing connection, or is self-connected at the same handle. The
// returned slice is a new slice; edges itself is not modified.
func AddEdge(connection Connection, edges []Edge) []Edge {
	result := slices.Clone(edges)
	if connection.Source == "" || connection.Target == "" {
		return result
	}
	if connection.Source == connection.Target && connection.SourceHandle == connection.TargetHandle {
		return result
	}
	for _, edge := range result {
		if edge.Source != connection.Source || edge.Target != connection.Target {
			continue
		}
		if sameHandle(edge.SourceHandle, connection.SourceHandle) && sameHandle(edge.TargetHandle, connection.TargetHandle) {
			return result
		}
	}
	result = append(result, Edge{
		ID:           GetEdgeID(connection),
		Source:       connection.Source,
		Target:       connection.Target,
		SourceHandle: connection.SourceHandle,
		TargetHandle: connection.TargetHandle,
	})
	return result
}

func sameHandle(a, b string) bool { return a == b || a == "" && b == "" }

// ReconnectEdge updates the connection endpoints of an existing edge.
func ReconnectEdge(old Edge, connection Connection, edges []Edge) []Edge {
	out := make([]Edge, 0, len(edges))
	for _, edge := range edges {
		if edge.ID != old.ID {
			out = append(out, edge)
			continue
		}
		edge.Source, edge.Target = connection.Source, connection.Target
		edge.SourceHandle, edge.TargetHandle = connection.SourceHandle, connection.TargetHandle
		edge.ID = GetEdgeID(connection)
		out = append(out, edge)
	}
	return out
}

// IsValidConnection checks a proposed connection. Validate may add
// application rules; it runs after the built-in checks.
func IsValidConnection(connection Connection, nodes []Node, edges []Edge, mode ConnectionMode, defaults Dimensions, validate func(Connection) bool) bool {
	if connection.Source == "" || connection.Target == "" {
		return false
	}
	var source, target *Node
	for i := range nodes {
		switch nodes[i].ID {
		case connection.Source:
			source = &nodes[i]
		case connection.Target:
			target = &nodes[i]
		}
	}
	if source == nil || target == nil || !source.CanConnect() || !target.CanConnect() {
		return false
	}
	if connection.Source == connection.Target && connection.SourceHandle == "" && connection.TargetHandle == "" {
		return false
	}
	sourceHandle, sourceOK := NodeHandle(*source, defaults, connection.SourceHandle, HandleSource)
	targetHandle, targetOK := NodeHandle(*target, defaults, connection.TargetHandle, HandleTarget)
	if mode != ConnectionModeLoose {
		if !sourceOK || !targetOK || !sourceHandle.Connectable || !targetHandle.Connectable {
			return false
		}
	} else if !source.CanConnect() || !target.CanConnect() {
		return false
	}
	for _, edge := range edges {
		if edge.Source == connection.Source && edge.Target == connection.Target &&
			sameHandle(edge.SourceHandle, connection.SourceHandle) && sameHandle(edge.TargetHandle, connection.TargetHandle) {
			return false
		}
	}
	return validate == nil || validate(connection)
}

// GetConnectedEdges returns edges touching any of the supplied node IDs.
func GetConnectedEdges(nodeIDs []string, edges []Edge) []Edge {
	set := make(map[string]bool, len(nodeIDs))
	for _, id := range nodeIDs {
		set[id] = true
	}
	out := make([]Edge, 0, len(edges))
	for _, edge := range edges {
		if set[edge.Source] || set[edge.Target] {
			out = append(out, edge)
		}
	}
	return out
}

// GetIncomers returns nodes with edges pointing at node.
func GetIncomers(node Node, nodes []Node, edges []Edge) []Node {
	byID := nodeIndex(nodes)
	out := make([]Node, 0)
	for _, edge := range edges {
		if edge.Target != node.ID {
			continue
		}
		if source, ok := byID[edge.Source]; ok {
			out = append(out, source)
		}
	}
	return out
}

// GetOutgoers returns nodes that node has edges pointing to.
func GetOutgoers(node Node, nodes []Node, edges []Edge) []Node {
	byID := nodeIndex(nodes)
	out := make([]Node, 0)
	for _, edge := range edges {
		if edge.Source != node.ID {
			continue
		}
		if target, ok := byID[edge.Target]; ok {
			out = append(out, target)
		}
	}
	return out
}

func nodeIndex(nodes []Node) map[string]Node {
	index := make(map[string]Node, len(nodes))
	for _, node := range nodes {
		index[node.ID] = node
	}
	return index
}

// NodeByID returns a node and whether it exists.
func NodeByID(nodes []Node, id string) (Node, bool) {
	for _, node := range nodes {
		if node.ID == id {
			return node, true
		}
	}
	return Node{}, false
}

// EdgeByID returns an edge and whether it exists.
func EdgeByID(edges []Edge, id string) (Edge, bool) {
	for _, edge := range edges {
		if edge.ID == id {
			return edge, true
		}
	}
	return Edge{}, false
}

// GetNodesBounds returns the smallest box around every visible node. An empty
// graph returns a zero rectangle.
func GetNodesBounds(nodes []Node, defaults Dimensions) Rect {
	var bounds Rect
	for _, node := range nodes {
		if node.Hidden {
			continue
		}
		bounds = bounds.Union(node.Rect(defaults))
	}
	return bounds
}

// FitViewport fits bounds as GetViewportForBounds does, except that bounds too
// big for the viewport at minZoom start at the left or top padding rather than
// run off both ends. That keeps the start of a long graph in view, to pan on from.
func FitViewport(bounds Rect, width, height, minZoom, maxZoom, padding float64) Viewport {
	view := GetViewportForBounds(bounds, width, height, minZoom, maxZoom, padding)
	if bounds.Empty() || width <= 0 || height <= 0 {
		return view
	}
	if padding < 0 || !finite(padding) {
		padding = 0
	}
	if bounds.Width*view.Zoom > width*(1-2*padding) {
		view.X = width*padding - bounds.X*view.Zoom
	}
	if bounds.Height*view.Zoom > height*(1-2*padding) {
		view.Y = height*padding - bounds.Y*view.Zoom
	}
	return view
}

// GetViewportForBounds returns a centred viewport that fits bounds inside a
// width x height viewport with the supplied fractional padding. It is the Go
// equivalent of React Flow's getViewportForBounds.
func GetViewportForBounds(bounds Rect, width, height, minZoom, maxZoom, padding float64) Viewport {
	if bounds.Empty() || width <= 0 || height <= 0 {
		return Viewport{Zoom: 1}
	}
	if minZoom <= 0 || !finite(minZoom) {
		minZoom = DefaultMinZoom
	}
	if maxZoom < minZoom || !finite(maxZoom) {
		maxZoom = max(minZoom, DefaultMaxZoom)
	}
	if padding < 0 || !finite(padding) {
		padding = 0
	}
	usableWidth := width * (1 - 2*padding)
	usableHeight := height * (1 - 2*padding)
	if usableWidth <= 0 || usableHeight <= 0 {
		usableWidth, usableHeight = width, height
	}
	zoom := math.Min(usableWidth/bounds.Width, usableHeight/bounds.Height)
	zoom = clamp(zoom, minZoom, maxZoom)
	centerX := bounds.X + bounds.Width/2
	centerY := bounds.Y + bounds.Height/2
	return Viewport{
		X:    width/2 - centerX*zoom,
		Y:    height/2 - centerY*zoom,
		Zoom: zoom,
	}
}

// SnapPosition rounds a position to a grid.
func SnapPosition(position XYPosition, grid [2]float64) XYPosition {
	gx, gy := grid[0], grid[1]
	if gx <= 0 || !finite(gx) {
		gx = 1
	}
	if gy <= 0 || !finite(gy) {
		gy = 1
	}
	return XYPosition{X: gx * math.Round(position.X/gx), Y: gy * math.Round(position.Y/gy)}
}

// PointToRendererPoint maps screen coordinates to flow coordinates, optionally
// snapping to a grid. It is React Flow's pointToRendererPoint.
func PointToRendererPoint(point XYPosition, viewport Viewport, snap bool, grid [2]float64) XYPosition {
	position := viewport.Inverse(point)
	if snap {
		position = SnapPosition(position, grid)
	}
	return position
}

// RendererPointToPoint maps flow coordinates to screen coordinates.
func RendererPointToPoint(point XYPosition, viewport Viewport) XYPosition {
	return viewport.Point(point)
}

// SelectNodes sets Selected on every node in ids and clears it elsewhere.
func SelectNodes(nodes []Node, ids []string) []Node {
	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		selected[id] = true
	}
	out := slices.Clone(nodes)
	for i := range out {
		out[i].Selected = selected[out[i].ID]
	}
	return out
}

// SelectEdges sets Selected on every edge in ids and clears it elsewhere.
func SelectEdges(edges []Edge, ids []string) []Edge {
	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		selected[id] = true
	}
	out := slices.Clone(edges)
	for i := range out {
		out[i].Selected = selected[out[i].ID]
	}
	return out
}

// SelectedNodeIDs and SelectedEdgeIDs return the selection in data order.
func SelectedNodeIDs(nodes []Node) []string {
	ids := make([]string, 0)
	for _, node := range nodes {
		if node.Selected {
			ids = append(ids, node.ID)
		}
	}
	return ids
}

func SelectedEdgeIDs(edges []Edge) []string {
	ids := make([]string, 0)
	for _, edge := range edges {
		if edge.Selected {
			ids = append(ids, edge.ID)
		}
	}
	return ids
}

func clamp(value, low, high float64) float64 {
	if high < low {
		high = low
	}
	return math.Min(math.Max(value, low), high)
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

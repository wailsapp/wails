package fluidui

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// FlowKind is a retained React Flow-style node editor. The widget paints its
// graph as a canvas and owns panning, zooming, selection, node dragging,
// connecting, box selection, a minimap and zoom controls.
const FlowKind Kind = "flow"

const (
	flowMaxNodes          = 4096
	flowMaxEdges          = 16384
	flowDefaultNodeWidth  = 180.0
	flowDefaultNodeHeight = 68.0
	flowDefaultMinZoom    = .2
	flowDefaultMaxZoom    = 4.0
	flowDefaultBackground = 24.0
	flowHandleHitRadius   = 10.0
	flowDragThreshold     = 3.0
	flowMinimapWidth      = 160.0
	flowMinimapHeight     = 108.0
	flowControlSize       = 26.0
	flowControlGap        = 4.0
)

// FlowPanelPosition places the canvas controls or minimap at a corner.
type FlowPanelPosition string

const (
	FlowPanelTopLeft     FlowPanelPosition = "top-left"
	FlowPanelTopRight    FlowPanelPosition = "top-right"
	FlowPanelBottomLeft  FlowPanelPosition = "bottom-left"
	FlowPanelBottomRight FlowPanelPosition = "bottom-right"
)

// FlowBackground selects the graph canvas pattern.
type FlowBackground string

const (
	FlowBackgroundDots  FlowBackground = "dots"
	FlowBackgroundLines FlowBackground = "lines"
	FlowBackgroundNone  FlowBackground = "none"
)

// FlowInteraction enables the gestures of a flow canvas. Use
// DefaultFlowInteraction and edit a copy; a nil Interaction uses the defaults.
type FlowInteraction struct {
	PanOnDrag          bool
	PanOnScroll        bool
	ZoomOnScroll       bool
	SelectionOnDrag    bool
	NodesDraggable     bool
	NodesConnectable   bool
	ElementsSelectable bool
	DeleteKey          bool
}

// DefaultFlowInteraction is React Flow's editing behaviour: drag empty space to
// pan, wheel to zoom, drag nodes and connect handles, click to select.
func DefaultFlowInteraction() FlowInteraction {
	return FlowInteraction{
		PanOnDrag: true, ZoomOnScroll: true,
		NodesDraggable: true, NodesConnectable: true,
		ElementsSelectable: true, DeleteKey: true,
	}
}

// FlowNodeView is the transient interaction state passed to a node painter.
type FlowNodeView struct {
	Selected, Hovered, Dragging, Connected, Connecting, Target bool
	Zoom                                                       float64
}

// FlowNodePainter paints one node inside the flow canvas. Bounds are screen
// coordinates (already transformed by the viewport); callers must only paint
// and must not mutate the UI or retain the renderer. The default painter draws
// the standard card, icon, description and badge.
type FlowNodePainter func(r *Renderer, node flow.Node, bounds Rect, view FlowNodeView)

// FlowNodeStyle is the appearance of the default node card. Zero fields receive
// the active theme's values.
type FlowNodeStyle struct {
	Background, Border, Text, Muted, Accent, Selection        color.NRGBA
	Radius, BorderWidth, FontSize, DescriptionSize, BadgeSize float64
	Shadow                                                    bool
}

// DefaultFlowNodeStyle derives a node card from a FluidUI theme.
func DefaultFlowNodeStyle(theme Theme) FlowNodeStyle {
	return FlowNodeStyle{
		Background:      theme.Card,
		Border:          theme.Border,
		Text:            theme.CardForeground,
		Muted:           theme.MutedForeground,
		Accent:          theme.Primary,
		Selection:       theme.Ring,
		Radius:          max(9, theme.Corner(RadiusLG)),
		BorderWidth:     1,
		FontSize:        13,
		DescriptionSize: 11,
		BadgeSize:       9,
		Shadow:          true,
	}
}

// FlowProps configures a flow. Nodes and edges are application-owned values;
// the constructor copies the slices. Callbacks run on the UI goroutine.
type FlowProps struct {
	Nodes []flow.Node
	Edges []flow.Edge
	// Viewport is the initial pan and zoom. A zero Zoom starts at the fitted
	// view when FitView is set, otherwise at zoom 1.
	Viewport   flow.Viewport
	FitView    bool
	FitPadding float64
	// FitMinZoom and FitMaxZoom limit the zoom that fitting chooses, as React Flow's
	// fitViewOptions do, and zero leaves it to MinZoom and MaxZoom. With a FitMinZoom a
	// graph that is too long to read when fitted starts at that zoom, from its first
	// nodes, and gestures can still go on to MinZoom.
	FitMinZoom  float64
	FitMaxZoom  float64
	MinZoom     float64
	MaxZoom     float64
	SnapToGrid  bool
	SnapGrid    [2]float64
	Interaction *FlowInteraction
	// ConnectionMode defaults to strict (source handles to target handles).
	ConnectionMode flow.ConnectionMode

	NodeWidth, NodeHeight float64
	// DefaultEdgeType and DefaultEdgeStyle apply to edges that omit them.
	DefaultEdgeType  flow.EdgeType
	DefaultEdgeStyle flow.EdgeStyle
	DefaultMarkerEnd flow.MarkerType
	NodeStyle        *FlowNodeStyle
	NodePainter      FlowNodePainter

	Background       FlowBackground
	BackgroundGap    float64
	HideBackground   bool
	HideControls     bool
	HideMiniMap      bool
	HideHandles      bool
	HideEdgeLabels   bool
	ControlsPosition FlowPanelPosition
	MiniMapPosition  FlowPanelPosition

	Label, Description string
	// OnNodesChange receives the position/selection removals the canvas applies.
	OnNodesChange     func([]flow.NodeChange)
	OnEdgesChange     func([]flow.EdgeChange)
	OnConnect         func(flow.Connection)
	OnNodeClick       func(flow.Node)
	OnNodeDoubleClick func(flow.Node)
	OnEdgeClick       func(flow.Edge)
	OnPaneClick       func()
	OnViewportChange  func(flow.Viewport)
	OnSelectionChange func(nodes []flow.Node, edges []flow.Edge)
	OnNodeDrag        func(flow.Node)
	OnNodeDragStop    func(flow.Node)
	IsValidConnection func(flow.Connection, []flow.Node, []flow.Edge) bool
}

// FlowOptions is the retained state of a mounted flow. Applications use the
// Flow controller methods instead of mutating it directly.
type FlowOptions struct {
	Nodes                 []flow.Node
	Edges                 []flow.Edge
	Viewport              flow.Viewport
	MinZoom, MaxZoom      float64
	FitView               bool
	FitPadding            float64
	FitMinZoom            float64
	FitMaxZoom            float64
	SnapToGrid            bool
	SnapGrid              [2]float64
	Interaction           FlowInteraction
	ConnectionMode        flow.ConnectionMode
	NodeWidth, NodeHeight float64
	DefaultEdgeType       flow.EdgeType
	DefaultEdgeStyle      flow.EdgeStyle
	DefaultMarkerEnd      flow.MarkerType
	NodeStyle             *FlowNodeStyle
	NodePainter           FlowNodePainter
	Background            FlowBackground
	BackgroundGap         float64
	HideBackground        bool
	HideControls          bool
	HideMiniMap           bool
	HideHandles           bool
	HideEdgeLabels        bool
	ControlsPosition      FlowPanelPosition
	MiniMapPosition       FlowPanelPosition
	Label, Description    string

	onNodesChange     func([]flow.NodeChange)
	onEdgesChange     func([]flow.EdgeChange)
	onConnect         func(flow.Connection)
	onNodeClick       func(flow.Node)
	onNodeDoubleClick func(flow.Node)
	onEdgeClick       func(flow.Edge)
	onPaneClick       func()
	onViewportChange  func(flow.Viewport)
	onSelectionChange func(nodes []flow.Node, edges []flow.Edge)
	onNodeDrag        func(flow.Node)
	onNodeDragStop    func(flow.Node)
	isValidConnection func(flow.Connection, []flow.Node, []flow.Edge) bool
	sync              func()

	fitPending bool
	geometry   map[string]flow.EdgeGeometry
	owner      *Flow
	// Transient interaction state. All coordinates are flow-local: relative to
	// the widget's top-left corner after transforms above it.
	hoverNode     string
	hoverHandle   flowHandleRef
	hoverControl  int
	hoverMinimap  bool
	hoverEdge     string
	dragMode      flowDragMode
	dragStart     flow.XYPosition
	dragLast      flow.XYPosition
	dragMoved     bool
	dragNodes     []string
	dragOrigin    map[string]flow.XYPosition
	connect       flowHandleRef
	connectPoint  flow.XYPosition
	connectTarget *flowHandleRef
	selectRect    flow.Rect
	selectAdd     bool
	pressedNode   string
	pressedEdge   string
	lastClickTime float64
	lastClickNode string
	lastClickEdge string
	minimapDrag   bool
	stats         FlowStats
}

// FlowStats describes the most recent paint.
type FlowStats struct {
	Nodes, Edges                 int
	VisibleNodes, VisibleEdges   int
	SelectedNodes, SelectedEdges int
	Zoom                         float64
}

// FlowState is a detached snapshot of the controller state.
type FlowState struct {
	Nodes, Edges   int
	Viewport       flow.Viewport
	HoveredNode    string
	HoveredHandle  string
	HoveredControl int
	HoveredEdge    string
	DraggingNodes  []string
	Connecting     bool
	SelectedNodes  []string
	SelectedEdges  []string
	VisibleNodes   int
	VisibleEdges   int
}

// Flow retains a flow component and its controller methods. All methods belong
// on the UI goroutine. The Element mounts the flow in a normal layout.
type Flow struct {
	ownerUI       *UI
	Element       Element
	root          *Widget
	options       *FlowOptions
	lastClick     time.Time
	lastClickNode string
}

type flowHandleRef struct {
	nodeID   string
	handleID string
	typ      flow.HandleType
}

type flowDragMode uint8

const (
	flowDragNone flowDragMode = iota
	flowDragPan
	flowDragNodes
	flowDragSelect
	flowDragConnect
	flowDragMinimap
)

// NewFlow creates a flow element. Invalid data makes AddTree return an error.
func NewFlow(id string, props FlowProps) *Flow {
	f := &Flow{options: &FlowOptions{}}
	o := f.options
	o.Nodes = cloneFlowNodes(props.Nodes)
	o.Edges = cloneFlowEdges(props.Edges)
	o.Viewport = props.Viewport
	o.MinZoom, o.MaxZoom = props.MinZoom, props.MaxZoom
	if o.MinZoom == 0 {
		o.MinZoom = flowDefaultMinZoom
	}
	if o.MaxZoom == 0 {
		o.MaxZoom = flowDefaultMaxZoom
	}
	o.NodeWidth, o.NodeHeight = props.NodeWidth, props.NodeHeight
	if o.NodeWidth <= 0 {
		o.NodeWidth = flowDefaultNodeWidth
	}
	if o.NodeHeight <= 0 {
		o.NodeHeight = flowDefaultNodeHeight
	}
	if o.MinZoom <= 0 || !finite(o.MinZoom) {
		o.MinZoom = flowDefaultMinZoom
	}
	if o.MaxZoom < o.MinZoom || !finite(o.MaxZoom) {
		o.MaxZoom = max(o.MinZoom, flowDefaultMaxZoom)
	}
	o.FitView = props.FitView
	o.FitPadding = props.FitPadding
	if o.FitPadding < 0 || o.FitPadding > .45 {
		o.FitPadding = .08
	}
	o.FitMinZoom, o.FitMaxZoom = props.FitMinZoom, props.FitMaxZoom
	o.SnapToGrid = props.SnapToGrid
	o.SnapGrid = props.SnapGrid
	if o.SnapGrid[0] <= 0 {
		o.SnapGrid[0] = 1
	}
	if o.SnapGrid[1] <= 0 {
		o.SnapGrid[1] = 1
	}
	o.Interaction = DefaultFlowInteraction()
	if props.Interaction != nil {
		o.Interaction = *props.Interaction
	}
	o.ConnectionMode = props.ConnectionMode
	if o.ConnectionMode == "" {
		o.ConnectionMode = flow.ConnectionModeStrict
	}
	o.DefaultEdgeType = props.DefaultEdgeType
	o.DefaultEdgeStyle = props.DefaultEdgeStyle
	o.DefaultMarkerEnd = props.DefaultMarkerEnd
	o.NodeStyle = props.NodeStyle
	o.NodePainter = props.NodePainter
	o.Background = props.Background
	if o.Background == "" {
		o.Background = FlowBackgroundDots
	}
	o.BackgroundGap = props.BackgroundGap
	if o.BackgroundGap <= 0 {
		o.BackgroundGap = flowDefaultBackground
	}
	o.HideBackground = props.HideBackground
	o.HideControls = props.HideControls
	o.HideMiniMap = props.HideMiniMap
	o.HideHandles = props.HideHandles
	o.HideEdgeLabels = props.HideEdgeLabels
	o.ControlsPosition = props.ControlsPosition
	if o.ControlsPosition == "" {
		o.ControlsPosition = FlowPanelBottomLeft
	}
	o.MiniMapPosition = props.MiniMapPosition
	if o.MiniMapPosition == "" {
		o.MiniMapPosition = FlowPanelBottomRight
	}
	o.Label, o.Description = props.Label, props.Description
	o.onNodesChange = props.OnNodesChange
	o.onEdgesChange = props.OnEdgesChange
	o.onConnect = props.OnConnect
	o.onNodeClick = props.OnNodeClick
	o.onNodeDoubleClick = props.OnNodeDoubleClick
	o.onEdgeClick = props.OnEdgeClick
	o.onPaneClick = props.OnPaneClick
	o.onViewportChange = props.OnViewportChange
	o.onSelectionChange = props.OnSelectionChange
	o.onNodeDrag = props.OnNodeDrag
	o.onNodeDragStop = props.OnNodeDragStop
	o.isValidConnection = props.IsValidConnection
	o.fitPending = props.FitView
	if o.Viewport.Zoom <= 0 {
		o.Viewport.Zoom = 1
	}
	o.owner = f
	f.root = &Widget{ID: id, Kind: FlowKind, Flow: o}
	f.root.OnPointer = f.pointer
	f.root.OnKey = f.key
	f.root.OnStep = f.step
	f.root.OnStepPending = f.pending
	f.Element = Element{Widget: f.root}
	f.options.sync = f.syncAccessibility
	f.syncAccessibility()
	return f
}

// Root returns the flow's widget for advanced configuration.
func (f *Flow) Root() *Widget { return f.root }

// State returns a snapshot of the graph and interaction state.
func (f *Flow) State() FlowState {
	o := f.options
	state := FlowState{
		Nodes: len(o.Nodes), Edges: len(o.Edges), Viewport: o.Viewport,
		HoveredNode: o.hoverNode, HoveredControl: o.hoverControl, HoveredEdge: o.hoverEdge,
		DraggingNodes: slices.Clone(o.dragNodes),
		Connecting:    o.dragMode == flowDragConnect,
		SelectedNodes: flow.SelectedNodeIDs(o.Nodes), SelectedEdges: flow.SelectedEdgeIDs(o.Edges),
		VisibleNodes: o.stats.VisibleNodes, VisibleEdges: o.stats.VisibleEdges,
	}
	if o.hoverHandle.nodeID != "" {
		state.HoveredHandle = o.hoverHandle.nodeID + ":" + o.hoverHandle.handleID
	}
	if state.SelectedNodes == nil {
		state.SelectedNodes = []string{}
	}
	if state.SelectedEdges == nil {
		state.SelectedEdges = []string{}
	}
	return state
}

// Nodes returns a copy of the retained nodes.
func (f *Flow) Nodes() []flow.Node { return cloneFlowNodes(f.options.Nodes) }

// Edges returns a copy of the retained edges.
func (f *Flow) Edges() []flow.Edge { return cloneFlowEdges(f.options.Edges) }

// SetNodes replaces the graph's nodes. Invalid data leaves the graph
// unchanged. Edges that would reference a missing node are rejected.
func (f *Flow) SetNodes(nodes []flow.Node) error {
	candidate := cloneFlowNodes(nodes)
	if err := validateFlowData(candidate, f.options.Edges); err != nil {
		return err
	}
	f.options.Nodes = candidate
	f.options.geometry = nil
	f.options.pressedNode = ""
	f.options.dragMode = flowDragNone
	f.syncAccessibility()
	return nil
}

// SetEdges replaces the graph's edges.
func (f *Flow) SetEdges(edges []flow.Edge) error {
	candidate := cloneFlowEdges(edges)
	if err := validateFlowData(f.options.Nodes, candidate); err != nil {
		return err
	}
	f.options.Edges = candidate
	f.options.geometry = nil
	f.syncAccessibility()
	return nil
}

// SetData replaces nodes and edges atomically.
func (f *Flow) SetData(nodes []flow.Node, edges []flow.Edge) error {
	nodes, edges = cloneFlowNodes(nodes), cloneFlowEdges(edges)
	if err := validateFlowData(nodes, edges); err != nil {
		return err
	}
	f.options.Nodes, f.options.Edges = nodes, edges
	f.options.geometry = nil
	// New data is often only new colours, and panning has no hold on the nodes.
	if mode := f.options.dragMode; mode != flowDragPan && mode != flowDragMinimap {
		f.options.dragMode = flowDragNone
	}
	f.syncAccessibility()
	return nil
}

// SetViewport changes the pan and zoom, clamped to the graph's zoom range.
func (f *Flow) SetViewport(viewport flow.Viewport) {
	viewport = viewport.Normalize(f.options.MinZoom, f.options.MaxZoom)
	if viewport == f.options.Viewport {
		return
	}
	f.options.Viewport = viewport
	f.options.fitPending = false
	if f.options.onViewportChange != nil {
		f.options.onViewportChange(viewport)
	}
}

// Viewport returns the current pan and zoom.
func (f *Flow) Viewport() flow.Viewport { return f.options.Viewport }

// FitView fits every visible node in the current bounds. Before the first
// paint the fit is deferred until the graph knows its size.
func (f *Flow) FitView() {
	f.options.fitPending = true
}

// ZoomIn and ZoomOut step the zoom around the canvas centre.
func (f *Flow) ZoomIn()  { f.zoomBy(1.2, f.root.Bounds.W/2, f.root.Bounds.H/2) }
func (f *Flow) ZoomOut() { f.zoomBy(1/1.2, f.root.Bounds.W/2, f.root.Bounds.H/2) }

// SelectNodes replaces the node selection. OnSelectionChange runs when the
// resulting selection differs.
func (f *Flow) SelectNodes(ids []string) {
	nodes := flow.SelectNodes(f.options.Nodes, ids)
	if slices.Equal(flow.SelectedNodeIDs(nodes), flow.SelectedNodeIDs(f.options.Nodes)) {
		return
	}
	f.options.Nodes = nodes
	f.notifySelection()
	f.syncAccessibility()
}

// SelectEdges replaces the edge selection.
func (f *Flow) SelectEdges(ids []string) {
	edges := flow.SelectEdges(f.options.Edges, ids)
	if slices.Equal(flow.SelectedEdgeIDs(edges), flow.SelectedEdgeIDs(f.options.Edges)) {
		return
	}
	f.options.Edges = edges
	f.notifySelection()
	f.syncAccessibility()
}

// ClearSelection removes all node and edge selection.
func (f *Flow) ClearSelection() {
	f.SelectNodes(nil)
	f.SelectEdges(nil)
}

// DeleteSelected removes selected deletable elements and emits the changes.
func (f *Flow) DeleteSelected() {
	o := f.options
	nodeChanges := make([]flow.NodeChange, 0)
	edgeChanges := make([]flow.EdgeChange, 0)
	removedNodes := make(map[string]bool)
	keptNodes := make([]flow.Node, 0, len(o.Nodes))
	for _, node := range o.Nodes {
		if node.Selected && node.CanDelete() {
			nodeChanges = append(nodeChanges, flow.NodeChange{Type: flow.NodeRemoveChange, ID: node.ID})
			removedNodes[node.ID] = true
			continue
		}
		keptNodes = append(keptNodes, node)
	}
	keptEdges := make([]flow.Edge, 0, len(o.Edges))
	for _, edge := range o.Edges {
		remove := edge.Selected && edge.CanDelete() || removedNodes[edge.Source] || removedNodes[edge.Target]
		if remove {
			edgeChanges = append(edgeChanges, flow.EdgeChange{Type: flow.EdgeRemoveChange, ID: edge.ID})
			continue
		}
		keptEdges = append(keptEdges, edge)
	}
	if len(nodeChanges) == 0 && len(edgeChanges) == 0 {
		return
	}
	o.Nodes, o.Edges = keptNodes, keptEdges
	o.geometry = nil
	if len(nodeChanges) > 0 && o.onNodesChange != nil {
		o.onNodesChange(nodeChanges)
	}
	if len(edgeChanges) > 0 && o.onEdgesChange != nil {
		o.onEdgesChange(edgeChanges)
	}
	f.notifySelection()
	f.syncAccessibility()
}

// AddEdge adds a connection when it is valid and not a duplicate. It returns
// whether the edge was added.
func (f *Flow) AddEdge(connection flow.Connection) bool {
	o := f.options
	if !flow.IsValidConnection(connection, o.Nodes, o.Edges, o.ConnectionMode,
		flow.Dimensions{Width: o.NodeWidth, Height: o.NodeHeight}, nil) {
		if o.isValidConnection == nil || !o.isValidConnection(connection, o.Nodes, o.Edges) {
			return false
		}
	}
	before := len(o.Edges)
	o.Edges = flow.AddEdge(connection, o.Edges)
	if len(o.Edges) == before {
		return false
	}
	o.geometry = nil
	if o.onEdgesChange != nil {
		o.onEdgesChange([]flow.EdgeChange{{Type: flow.EdgeAddChange, ID: o.Edges[len(o.Edges)-1].ID, Edge: &o.Edges[len(o.Edges)-1]}})
	}
	f.syncAccessibility()
	return true
}

// ScreenToFlowPosition maps a root-local screen point to graph coordinates.
func (f *Flow) ScreenToFlowPosition(point flow.XYPosition) flow.XYPosition {
	return f.options.Viewport.Inverse(point)
}

// FlowToScreenPosition maps graph coordinates to root-local screen coordinates.
func (f *Flow) FlowToScreenPosition(point flow.XYPosition) flow.XYPosition {
	return f.options.Viewport.Point(point)
}

// NodeScreenRect returns a node's root-local screen rectangle.
func (f *Flow) NodeScreenRect(id string) (Rect, bool) {
	node, ok := flow.NodeByID(f.options.Nodes, id)
	if !ok {
		return Rect{}, false
	}
	r := flow.ScreenRect(node, flow.Dimensions{Width: f.options.NodeWidth, Height: f.options.NodeHeight}, f.options.Viewport)
	return Rect{X: r.X, Y: r.Y, W: r.Width, H: r.Height}, true
}

// EdgePath returns the resolved path and label point for an edge.
func (f *Flow) EdgePath(id string) (string, flow.XYPosition, bool) {
	edge, ok := flow.EdgeByID(f.options.Edges, id)
	if !ok {
		return "", flow.XYPosition{}, false
	}
	geometry, ok := f.options.edgeGeometry(edge, f.options.Nodes)
	if !ok {
		return "", flow.XYPosition{}, false
	}
	return geometry.Path.Path, geometry.LabelPoint(), true
}

func (f *Flow) zoomBy(factor, x, y float64) {
	o := f.options
	zoom := clamp(o.Viewport.Zoom*factor, o.MinZoom, o.MaxZoom)
	if zoom == o.Viewport.Zoom {
		return
	}
	o.Viewport = o.Viewport.ZoomAt(x, y, zoom)
	if o.onViewportChange != nil {
		o.onViewportChange(o.Viewport)
	}
}

// pinch zooms about a point, and moves that point with the fingers if a drag pans.
func (f *Flow) pinch(fromX, fromY, toX, toY, factor float64) {
	o := f.options
	if !o.Interaction.PanOnDrag {
		toX, toY = fromX, fromY
	}
	view := pinchedViewport(o.Viewport, fromX, fromY, toX, toY, clamp(o.Viewport.Zoom*factor, o.MinZoom, o.MaxZoom))
	if view == o.Viewport {
		return
	}
	o.Viewport = view
	if o.onViewportChange != nil {
		o.onViewportChange(o.Viewport)
	}
}

func (f *Flow) notifySelection() {
	o := f.options
	if o.onSelectionChange != nil {
		o.onSelectionChange(cloneFlowNodes(o.Nodes), cloneFlowEdges(o.Edges))
	}
}

func (f *Flow) syncAccessibility() {
	if f.root == nil {
		return
	}
	o := f.options
	label := o.Label
	if label == "" {
		label = "Node workflow"
	}
	selected := len(flow.SelectedNodeIDs(o.Nodes))
	label += fmt.Sprintf(", %d nodes, %d edges", len(o.Nodes), len(o.Edges))
	if selected > 0 {
		label += fmt.Sprintf(", %d selected", selected)
	}
	description := o.Description
	if description == "" {
		description = "Drag the background to pan, scroll to zoom, drag nodes to move them, and drag from a handle to connect. Delete removes the selection; Escape clears it."
	}
	f.root.Text = label
	f.root.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &label, Description: description}
}

func (o *FlowOptions) dimensions() flow.Dimensions {
	d := flow.Dimensions{Width: o.NodeWidth, Height: o.NodeHeight}
	if d.Width <= 0 || d.Height <= 0 {
		d = flow.Dimensions{Width: flowDefaultNodeWidth, Height: flowDefaultNodeHeight}
	}
	return d
}

// fitted is the viewport that fits the graph in a canvas of that size.
func (o *FlowOptions) fitted(width, height float64) flow.Viewport {
	low, high := o.MinZoom, o.MaxZoom
	if o.FitMinZoom > 0 && finite(o.FitMinZoom) {
		low = max(low, o.FitMinZoom)
	}
	if o.FitMaxZoom > 0 && finite(o.FitMaxZoom) {
		high = max(low, min(high, o.FitMaxZoom))
	}
	return flow.FitViewport(flow.GetNodesBounds(o.Nodes, o.dimensions()), width, height, low, high, o.FitPadding)
}

func (o *FlowOptions) edgeGeometry(edge flow.Edge, nodes []flow.Node) (flow.EdgeGeometry, bool) {
	if o.geometry == nil {
		o.geometry = make(map[string]flow.EdgeGeometry, len(o.Edges))
	}
	if cached, ok := o.geometry[edge.ID]; ok {
		return cached, true
	}
	geometry, ok := flow.BuildEdgeGeometry(edge, nodes, flow.EdgeGeometryOptions{
		NodeDimensions: o.dimensions(), DefaultEdgeType: o.DefaultEdgeType,
		DefaultMarkerEnd: o.DefaultMarkerEnd, BorderRadius: flow.DefaultBorderRadius,
		Offset: flow.DefaultEdgeOffset,
	})
	if ok {
		o.geometry[edge.ID] = geometry
	}
	return geometry, ok
}

func (o *FlowOptions) clearGeometry() { o.geometry = nil }

func validateFlow(w *Widget) error {
	if w == nil || w.Flow == nil {
		return fmt.Errorf("flow requires options")
	}
	o := w.Flow
	if o.MinZoom <= 0 || o.MaxZoom < o.MinZoom || !finite(o.MinZoom) || !finite(o.MaxZoom) {
		return fmt.Errorf("flow zoom bounds must be finite and ordered")
	}
	if o.NodeWidth <= 0 || o.NodeHeight <= 0 || !finite(o.NodeWidth) || !finite(o.NodeHeight) {
		return fmt.Errorf("flow node dimensions must be finite and positive")
	}
	if o.BackgroundGap <= 0 || !finite(o.BackgroundGap) {
		return fmt.Errorf("flow background gap must be finite and positive")
	}
	switch o.Background {
	case FlowBackgroundDots, FlowBackgroundLines, FlowBackgroundNone:
	default:
		return fmt.Errorf("unknown flow background %q", o.Background)
	}
	return validateFlowData(o.Nodes, o.Edges)
}

func validateFlowData(nodes []flow.Node, edges []flow.Edge) error {
	if len(nodes) > flowMaxNodes || len(edges) > flowMaxEdges {
		return fmt.Errorf("flow supports at most %d nodes and %d edges", flowMaxNodes, flowMaxEdges)
	}
	ids := make(map[string]bool, len(nodes))
	for i := range nodes {
		node := &nodes[i]
		if node.ID == "" {
			return fmt.Errorf("flow node IDs must be nonempty")
		}
		if ids[node.ID] {
			return fmt.Errorf("flow node ID %q is repeated", node.ID)
		}
		ids[node.ID] = true
		if !finite(node.Position.X) || !finite(node.Position.Y) {
			return fmt.Errorf("flow node %q has a nonfinite position", node.ID)
		}
		if node.Width < 0 || node.Height < 0 || !finite(node.Width) || !finite(node.Height) {
			return fmt.Errorf("flow node %q has invalid dimensions", node.ID)
		}
		if node.Measured != nil && (node.Measured.Width < 0 || node.Measured.Height < 0 ||
			!finite(node.Measured.Width) || !finite(node.Measured.Height)) {
			return fmt.Errorf("flow node %q has invalid measured dimensions", node.ID)
		}
		seenHandles := make(map[string]bool, len(node.Handles))
		for _, handle := range node.Handles {
			if handle.ID != "" && seenHandles[handle.ID] {
				return fmt.Errorf("flow node %q repeats handle ID %q", node.ID, handle.ID)
			}
			seenHandles[handle.ID] = true
			if !finite(handle.X) || !finite(handle.Y) || handle.X < 0 || handle.X > 1 || handle.Y < 0 || handle.Y > 1 {
				return fmt.Errorf("flow node %q handle %q must use fractions between 0 and 1", node.ID, handle.ID)
			}
		}
	}
	edgeIDs := make(map[string]bool, len(edges))
	for i := range edges {
		edge := &edges[i]
		if edge.ID == "" {
			return fmt.Errorf("flow edge IDs must be nonempty")
		}
		if edgeIDs[edge.ID] {
			return fmt.Errorf("flow edge ID %q is repeated", edge.ID)
		}
		edgeIDs[edge.ID] = true
		if !ids[edge.Source] || !ids[edge.Target] {
			return fmt.Errorf("flow edge %q references an unknown node", edge.ID)
		}
		if edge.Style.Width < 0 || !finite(edge.Style.Width) || !finite(edge.Style.Opacity) {
			return fmt.Errorf("flow edge %q has invalid style values", edge.ID)
		}
	}
	return nil
}

func cloneFlowNodes(nodes []flow.Node) []flow.Node {
	out := slices.Clone(nodes)
	for i := range out {
		out[i].Handles = slices.Clone(out[i].Handles)
		if out[i].Measured != nil {
			d := *out[i].Measured
			out[i].Measured = &d
		}
	}
	return out
}

func cloneFlowEdges(edges []flow.Edge) []flow.Edge {
	out := slices.Clone(edges)
	for i := range out {
		out[i].Style.Dash = slices.Clone(out[i].Style.Dash)
		out[i].Waypoints = slices.Clone(out[i].Waypoints)
	}
	return out
}

func flowNodeIcon(name string) lucide.Icon {
	switch strings.ToLower(name) {
	case "database", "db", "postgres", "storage":
		return lucide.Database
	case "cloud", "api", "http":
		return lucide.Cloud
	case "code", "function", "lambda", "script":
		return lucide.Code
	case "globe", "web", "browser":
		return lucide.Globe
	case "settings", "config", "cog":
		return lucide.Settings
	case "image", "picture":
		return lucide.Image
	case "hammer", "build", "compile":
		return lucide.Hammer
	case "package", "archive":
		return lucide.Package
	case "shield-check", "sign":
		return lucide.ShieldCheck
	case "hard-drive", "disk":
		return lucide.HardDrive
	case "app-window", "app":
		return lucide.AppWindow
	case "file-cog":
		return lucide.FileCog
	case "user", "person", "account":
		return lucide.User
	case "bolt", "zap", "event", "trigger":
		return lucide.Zap
	case "search", "find":
		return lucide.Search
	case "layers", "stack":
		return lucide.Layers
	case "server", "service", "worker":
		return lucide.Server
	case "terminal", "shell", "cli":
		return lucide.Terminal
	case "play", "start", "run":
		return lucide.Play
	case "sparkles", "ai", "magic":
		return lucide.Sparkles
	case "workflow", "flow", "graph", "branch":
		return lucide.Workflow
	case "bot", "agent":
		return lucide.Bot
	case "cpu", "processor":
		return lucide.Cpu
	case "box", "container", "docker":
		return lucide.Box
	case "git", "gitbranch", "branching":
		return lucide.GitBranch
	}
	return lucide.Invalid
}

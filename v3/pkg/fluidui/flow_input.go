package fluidui

import (
	"math"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

// pointer handles all captured input for a flow. Coordinates are relative to
// the canvas origin; the viewport transform is applied only when positions are
// mapped into graph coordinates.
func (f *Flow) pointer(event PointerEvent) bool {
	o := f.options
	if o == nil {
		return false
	}
	bounds := Rect{W: event.Bounds.W, H: event.Bounds.H}
	local := flow.XYPosition{X: event.X, Y: event.Y}
	switch event.Phase {
	case PointerPress:
		return f.pointerDown(local, bounds, event.Modifiers)
	case PointerMove:
		return f.pointerMove(local, bounds)
	case PointerRelease:
		return f.pointerUp(local, bounds)
	case PointerCancel:
		f.cancelInteraction()
		return true
	}
	return false
}

func (f *Flow) pointerDown(local flow.XYPosition, bounds Rect, mods Modifiers) bool {
	o := f.options
	o.dragStart, o.dragLast = local, local
	o.dragMoved = false
	o.pressedNode, o.pressedEdge = "", ""
	o.connectTarget = nil
	multi := mods.Shift || mods.Control || mods.Meta

	if control := flowControlHit(local, bounds, o); control > 0 {
		f.pressControl(control)
		return true
	}
	if f.minimapHit(local, bounds) {
		o.dragMode = flowDragMinimap
		f.centerOnMinimap(local, bounds)
		return true
	}
	if o.Interaction.NodesConnectable {
		if handle, ok := f.handleAt(local, bounds); ok {
			o.dragMode = flowDragConnect
			o.connect = handle
			o.connectPoint = local
			f.setCursor(CursorCrosshair)
			return true
		}
	}
	if node, ok := f.nodeAt(local, bounds); ok {
		o.pressedNode = node.ID
		if o.Interaction.ElementsSelectable && node.CanSelect() {
			f.selectNodeFromPress(node, multi)
		}
		if o.Interaction.NodesDraggable && node.CanDrag() {
			if len(o.dragNodes) == 0 || !slicesContains(o.dragNodes, node.ID) {
				o.dragNodes = []string{node.ID}
			}
			o.dragMode = flowDragNodes
			o.dragOrigin = make(map[string]flow.XYPosition, len(o.dragNodes))
			for _, id := range o.dragNodes {
				if n, ok := flow.NodeByID(o.Nodes, id); ok {
					o.dragOrigin[id] = n.Position
				}
			}
			f.setCursor(CursorGrabbing)
		}
		return true
	}
	if edge, ok := f.edgeAt(local, bounds); ok {
		o.pressedEdge = edge.ID
		if o.Interaction.ElementsSelectable {
			f.selectEdgeFromPress(edge, multi)
		}
		f.setCursor(CursorPointer)
		return true
	}
	// Empty canvas.
	if !multi {
		o.selectRect = flow.Rect{}
		f.setSelection(nil, nil)
	}
	if o.Interaction.SelectionOnDrag || mods.Shift {
		o.dragMode = flowDragSelect
		o.selectAdd = multi
		o.selectRect = flow.Rect{X: local.X, Y: local.Y}
		f.setCursor(CursorCrosshair)
	} else if o.Interaction.PanOnDrag {
		o.dragMode = flowDragPan
		f.setCursor(CursorGrabbing)
	}
	return true
}

func (f *Flow) pointerMove(local flow.XYPosition, bounds Rect) bool {
	o := f.options
	if o.dragMode == flowDragNone {
		return false
	}
	dx, dy := local.X-o.dragLast.X, local.Y-o.dragLast.Y
	if math.Hypot(local.X-o.dragStart.X, local.Y-o.dragStart.Y) > flowDragThreshold {
		o.dragMoved = true
	}
	switch o.dragMode {
	case flowDragPan:
		o.Viewport.X += dx
		o.Viewport.Y += dy
		f.viewportChanged()
	case flowDragNodes:
		scale := max(o.Viewport.Zoom, .01)
		deltaX, deltaY := (local.X-o.dragStart.X)/scale, (local.Y-o.dragStart.Y)/scale
		changes := make([]flow.NodeChange, 0, len(o.dragNodes))
		for _, id := range o.dragNodes {
			origin, ok := o.dragOrigin[id]
			if !ok {
				continue
			}
			position := flow.XYPosition{X: origin.X + deltaX, Y: origin.Y + deltaY}
			if o.SnapToGrid {
				position = flow.SnapPosition(position, o.SnapGrid)
			}
			if index, ok := indexNode(o.Nodes, id); ok {
				o.Nodes[index].Position = position
				copied := position
				changes = append(changes, flow.NodeChange{Type: flow.NodePositionChange, ID: id, Position: &copied})
			}
		}
		o.clearGeometry()
		if len(changes) > 0 {
			if o.onNodesChange != nil {
				o.onNodesChange(changes)
			}
			if o.onNodeDrag != nil && o.pressedNode != "" {
				if node, ok := flow.NodeByID(o.Nodes, o.pressedNode); ok {
					o.onNodeDrag(node)
				}
			}
		}
	case flowDragSelect:
		o.selectRect = rectFromPoints(o.dragStart, local)
	case flowDragConnect:
		o.connectPoint = local
		if target, ok := f.handleAt(local, bounds); ok &&
			(target.nodeID != o.connect.nodeID || target.handleID != o.connect.handleID || target.typ != o.connect.typ) {
			copied := target
			o.connectTarget = &copied
		} else {
			o.connectTarget = nil
		}
	case flowDragMinimap:
		f.centerOnMinimap(local, bounds)
	}
	o.dragLast = local
	f.updateCursorFromHover(local, bounds)
	return true
}

func (f *Flow) pointerUp(local flow.XYPosition, bounds Rect) bool {
	o := f.options
	mode := o.dragMode
	moved := o.dragMoved
	pressedNode, pressedEdge := o.pressedNode, o.pressedEdge
	o.dragMode = flowDragNone
	o.pressedNode, o.pressedEdge = "", ""
	switch mode {
	case flowDragConnect:
		if target := o.connectTarget; target != nil {
			connection := flow.Connection{
				Source: o.connect.nodeID, SourceHandle: o.connect.handleID,
				Target: target.nodeID, TargetHandle: target.handleID,
			}
			if o.connect.typ == flow.HandleTarget {
				connection.Source, connection.Target = target.nodeID, o.connect.nodeID
				connection.SourceHandle, connection.TargetHandle = target.handleID, o.connect.handleID
			}
			if f.connectionValid(connection) {
				if o.onConnect != nil {
					o.onConnect(connection)
				} else {
					f.AddEdge(connection)
				}
			}
		}
		o.connect = flowHandleRef{}
		o.connectTarget = nil
	case flowDragNodes:
		if !moved {
			f.emitNodeClick(pressedNode)
		} else {
			if o.onNodeDragStop != nil && pressedNode != "" {
				if node, ok := flow.NodeByID(o.Nodes, pressedNode); ok {
					o.onNodeDragStop(node)
				}
			}
			o.clearGeometry()
		}
		o.dragNodes = nil
		o.dragOrigin = nil
	case flowDragSelect:
		f.applySelectionRect()
		o.selectRect = flow.Rect{}
	case flowDragPan:
		if !moved {
			if pressedEdge != "" {
				f.emitEdgeClick(pressedEdge)
			} else if pressedNode == "" {
				if o.onPaneClick != nil {
					o.onPaneClick()
				}
			}
		}
	case flowDragNone:
		if !moved && pressedEdge != "" {
			f.emitEdgeClick(pressedEdge)
		} else if !moved && pressedNode != "" {
			f.emitNodeClick(pressedNode)
		}
	}
	_ = local
	_ = bounds
	f.updateCursorFromHover(local, bounds)
	return true
}

func (f *Flow) cancelInteraction() {
	o := f.options
	o.dragMode = flowDragNone
	o.dragNodes = nil
	o.dragOrigin = nil
	o.selectRect = flow.Rect{}
	o.connect = flowHandleRef{}
	o.connectTarget = nil
	o.pressedNode, o.pressedEdge = "", ""
}

func (f *Flow) connectionValid(connection flow.Connection) bool {
	o := f.options
	if o.isValidConnection != nil {
		return o.isValidConnection(connection, cloneFlowNodes(o.Nodes), cloneFlowEdges(o.Edges))
	}
	return flow.IsValidConnection(connection, o.Nodes, o.Edges, o.ConnectionMode, o.dimensions(), nil)
}

func (f *Flow) viewportChanged() {
	o := f.options
	o.Viewport = o.Viewport.Normalize(o.MinZoom, o.MaxZoom)
	if o.onViewportChange != nil {
		o.onViewportChange(o.Viewport)
	}
}

func (f *Flow) pressControl(control int) {
	switch control {
	case 1:
		f.ZoomIn()
	case 2:
		f.ZoomOut()
	case 3:
		f.FitView()
		f.fitNow()
	}
}

func (f *Flow) fitNow() {
	o := f.options
	b := f.root.Bounds
	if b.W <= 0 || b.H <= 0 {
		return
	}
	o.Viewport = o.fitted(b.W, b.H)
	o.fitPending = false
	f.viewportChanged()
}

func (f *Flow) emitNodeClick(id string) {
	o := f.options
	if id == "" {
		return
	}
	node, ok := flow.NodeByID(o.Nodes, id)
	if !ok {
		return
	}
	now := time.Now()
	if f.lastClickNode == id && now.Sub(f.lastClick) < 400*time.Millisecond {
		if o.onNodeDoubleClick != nil {
			o.onNodeDoubleClick(node)
		}
	} else if o.onNodeClick != nil {
		o.onNodeClick(node)
	}
	f.lastClickNode, f.lastClick = id, now
}

func (f *Flow) emitEdgeClick(id string) {
	o := f.options
	if id == "" || o.onEdgeClick == nil {
		return
	}
	if edge, ok := flow.EdgeByID(o.Edges, id); ok {
		o.onEdgeClick(edge)
	}
}

func (f *Flow) selectNodeFromPress(node flow.Node, multi bool) {
	o := f.options
	ids := flow.SelectedNodeIDs(o.Nodes)
	if multi {
		if slicesContains(ids, node.ID) {
			ids = removeString(ids, node.ID)
		} else {
			ids = append(ids, node.ID)
		}
	} else if !slicesContains(ids, node.ID) || len(ids) > 1 {
		ids = []string{node.ID}
	}
	f.setSelection(ids, nil)
	o.dragNodes = slicesCloneStrings(flow.SelectedNodeIDs(o.Nodes))
	if len(o.dragNodes) == 0 && !multi {
		o.dragNodes = []string{node.ID}
	}
}

func (f *Flow) selectEdgeFromPress(edge flow.Edge, multi bool) {
	o := f.options
	nodeIDs := flow.SelectedNodeIDs(o.Nodes)
	ids := flow.SelectedEdgeIDs(o.Edges)
	if multi {
		if slicesContains(ids, edge.ID) {
			ids = removeString(ids, edge.ID)
		} else {
			ids = append(ids, edge.ID)
		}
	} else {
		ids = []string{edge.ID}
	}
	f.setSelection(nodeIDs, ids)
}

func (f *Flow) setSelection(nodeIDs, edgeIDs []string) {
	o := f.options
	beforeNodes := flow.SelectedNodeIDs(o.Nodes)
	beforeEdges := flow.SelectedEdgeIDs(o.Edges)
	o.Nodes = flow.SelectNodes(o.Nodes, nodeIDs)
	o.Edges = flow.SelectEdges(o.Edges, edgeIDs)
	if !flowEqualStrings(beforeNodes, flow.SelectedNodeIDs(o.Nodes)) || !flowEqualStrings(beforeEdges, flow.SelectedEdgeIDs(o.Edges)) {
		f.notifySelection()
		f.syncAccessibility()
	}
}

func (f *Flow) applySelectionRect() {
	o := f.options
	if o.selectRect.Empty() {
		return
	}
	topLeft := o.Viewport.Inverse(flow.XYPosition{X: o.selectRect.X, Y: o.selectRect.Y})
	bottomRight := o.Viewport.Inverse(flow.XYPosition{X: o.selectRect.X + o.selectRect.Width, Y: o.selectRect.Y + o.selectRect.Height})
	rect := flow.Rect{X: topLeft.X, Y: topLeft.Y, Width: bottomRight.X - topLeft.X, Height: bottomRight.Y - topLeft.Y}
	ids := flow.NodesInRect(o.Nodes, o.dimensions(), rect, false)
	if o.selectAdd {
		ids = appendUniqueStrings(flow.SelectedNodeIDs(o.Nodes), ids...)
	}
	f.setSelection(ids, nil)
	o.dragNodes = nil
}

func (f *Flow) handleAt(local flow.XYPosition, bounds Rect) (flowHandleRef, bool) {
	o := f.options
	if !o.Interaction.NodesConnectable {
		return flowHandleRef{}, false
	}
	best := flowHandleRef{}
	bestDistance := flowHandleHitRadius
	for _, node := range o.Nodes {
		if node.Hidden || !node.CanConnect() {
			continue
		}
		df := o.dimensions()
		screen := flow.ScreenRect(node, df, o.Viewport)
		if !(Rect{X: screen.X, Y: screen.Y, W: screen.Width, H: screen.Height}).Inset(-16).Contains(local.X, local.Y) {
			continue
		}
		for _, handle := range flow.NodeHandles(node, df) {
			if !handle.Connectable {
				continue
			}
			point := o.Viewport.Point(handle.Point)
			distance := math.Hypot(point.X-local.X, point.Y-local.Y)
			if distance <= bestDistance {
				best = flowHandleRef{nodeID: node.ID, handleID: handle.ID, typ: handle.Type}
				bestDistance = distance
			}
		}
	}
	return best, best.nodeID != ""
}

func (f *Flow) nodeAt(local flow.XYPosition, bounds Rect) (flow.Node, bool) {
	o := f.options
	order := flow.SortNodesByZ(o.Nodes)
	for i := len(order) - 1; i >= 0; i-- {
		node := o.Nodes[order[i]]
		if node.Hidden {
			continue
		}
		r := flow.ScreenRect(node, o.dimensions(), o.Viewport)
		if (Rect{X: r.X, Y: r.Y, W: r.Width, H: r.Height}).Contains(local.X, local.Y) {
			return node, true
		}
	}
	return flow.Node{}, false
}

func (f *Flow) edgeAt(local flow.XYPosition, bounds Rect) (flow.Edge, bool) {
	o := f.options
	for i := len(o.Edges) - 1; i >= 0; i-- {
		edge := o.Edges[i]
		geometry, ok := o.edgeGeometry(edge, o.Nodes)
		if !ok {
			continue
		}
		points := geometry.Path.Points
		for j := 1; j < len(points); j++ {
			a := o.Viewport.Point(points[j-1])
			b := o.Viewport.Point(points[j])
			if distanceToSegment(local, a, b) <= max(6, edge.Style.Width+4) {
				return edge, true
			}
		}
	}
	return flow.Edge{}, false
}

func (f *Flow) minimapHit(local flow.XYPosition, bounds Rect) bool {
	o := f.options
	if o.HideMiniMap || len(o.Nodes) == 0 {
		return false
	}
	return flowMinimapRect(bounds, o.MiniMapPosition).Contains(local.X, local.Y)
}

func (f *Flow) centerOnMinimap(local flow.XYPosition, bounds Rect) {
	o := f.options
	rect := flowMinimapRect(bounds, o.MiniMapPosition)
	mapData := o.minimapMap()
	px := (local.X - rect.X - mapData.offsetX) / mapData.scale
	py := (local.Y - rect.Y - mapData.offsetY) / mapData.scale
	worldX := mapData.bounds.X + px
	worldY := mapData.bounds.Y + py
	o.Viewport.X = bounds.W/2 - worldX*o.Viewport.Zoom
	o.Viewport.Y = bounds.H/2 - worldY*o.Viewport.Zoom
	f.viewportChanged()
}

func (f *Flow) step(ui *UI, w *Widget) bool {
	f.ownerUI = ui
	return f.pending()
}

func (f *Flow) pending() bool {
	o := f.options
	if o == nil {
		return false
	}
	if f.ownerUI != nil && !f.ownerUI.effectOnscreen(f.root) {
		return false
	}
	if o.dragMode == flowDragConnect {
		return true
	}
	if f.ownerUI != nil && f.ownerUI.ReducedMotion {
		return false
	}
	for _, edge := range o.Edges {
		if edge.Animated && !edge.Hidden {
			return true
		}
	}
	return false
}

func (f *Flow) key(key Key, mods Modifiers) bool {
	o := f.options
	switch key {
	case KeyDelete, KeyBackspace:
		if !o.Interaction.DeleteKey {
			return false
		}
		f.DeleteSelected()
		return true
	case KeyEscape:
		if o.dragMode != flowDragNone {
			f.cancelInteraction()
			return true
		}
		if len(flow.SelectedNodeIDs(o.Nodes)) > 0 || len(flow.SelectedEdgeIDs(o.Edges)) > 0 {
			f.setSelection(nil, nil)
			return true
		}
		return false
	case KeyA:
		if !mods.Control && !mods.Meta {
			return false
		}
		nodes := make([]string, 0, len(o.Nodes))
		for _, node := range o.Nodes {
			if node.CanSelect() && !node.Hidden {
				nodes = append(nodes, node.ID)
			}
		}
		edges := make([]string, 0, len(o.Edges))
		for _, edge := range o.Edges {
			if !edge.Hidden {
				edges = append(edges, edge.ID)
			}
		}
		f.setSelection(nodes, edges)
		return true
	case KeyMinus, KeyNumpadSubtract:
		f.ZoomOut()
		return true
	case KeyEqual, KeyNumpadAdd:
		f.ZoomIn()
		return true
	case Key0, KeyNumpad0:
		f.FitView()
		f.fitNow()
		return true
	case KeyF:
		f.FitView()
		f.fitNow()
		return true
	case KeyI:
		f.ZoomIn()
		return true
	case KeyO:
		f.ZoomOut()
		return true
	case KeyLeft, KeyRight, KeyUp, KeyDown:
		step := 40.0
		if mods.Shift {
			step = 160
		}
		switch key {
		case KeyLeft:
			o.Viewport.X += step
		case KeyRight:
			o.Viewport.X -= step
		case KeyUp:
			o.Viewport.Y += step
		case KeyDown:
			o.Viewport.Y -= step
		}
		f.viewportChanged()
		return true
	case KeyEnter:
		ids := flow.SelectedNodeIDs(o.Nodes)
		if len(ids) == 0 {
			return false
		}
		f.emitNodeClick(ids[0])
		return true
	}
	return false
}

// flowWheel handles wheel input routed by the shared scroll dispatcher.
func (ui *UI) flowWheel(w *Widget, x, y, dx, dy float64) bool {
	if w == nil || w.Kind != FlowKind || w.Flow == nil {
		return false
	}
	o := w.Flow
	b := ui.worldBounds(w)
	localX, localY := ui.inputPoint(w, x, y)
	localX -= b.X
	localY -= b.Y
	if o.Interaction.PanOnScroll && !o.Interaction.ZoomOnScroll || o.Interaction.ZoomOnScroll && ui.wheelPans() {
		o.Viewport.X -= dx
		o.Viewport.Y -= dy
		ui.flowViewportChanged(w)
		return true
	}
	if !o.Interaction.ZoomOnScroll || dy == 0 {
		return false
	}
	zoom := clamp(flow.WheelZoom(o.Viewport.Zoom, dy), o.MinZoom, o.MaxZoom)
	if zoom == o.Viewport.Zoom {
		return false
	}
	o.Viewport = o.Viewport.ZoomAt(localX, localY, zoom)
	ui.flowViewportChanged(w)
	return true
}

func (ui *UI) flowViewportChanged(w *Widget) {
	if w == nil || w.Flow == nil {
		return
	}
	w.Flow.Viewport = w.Flow.Viewport.Normalize(w.Flow.MinZoom, w.Flow.MaxZoom)
	if w.Flow.onViewportChange != nil {
		w.Flow.onViewportChange(w.Flow.Viewport)
	}
}

// flowPointerMove updates hover state and the cursor for mounted flows. It
// runs before captured drag handling so a hover can never consume a drag.
func (ui *UI) flowPointerMove(x, y float64) {
	for _, w := range ui.widgets {
		if w.Kind != FlowKind || w.Flow == nil || !ui.available(w) || !ui.pointVisible(w, x, y) {
			continue
		}
		b := ui.worldBounds(w)
		lx, ly := ui.inputPoint(w, x, y)
		local := flow.XYPosition{X: lx - b.X, Y: ly - b.Y}
		bounds := Rect{W: b.W, H: b.H}
		if ui.captured == w.ID || w.Flow.dragMode != flowDragNone {
			w.Flow.owner.updateCursorFromHover(local, bounds)
			continue
		}
		inside := local.X >= 0 && local.Y >= 0 && local.X < b.W && local.Y < b.H
		if !inside {
			w.Flow.owner.clearHover()
			continue
		}
		w.Flow.owner.updateHover(local, bounds)
	}
}

func (f *Flow) updateHover(local flow.XYPosition, bounds Rect) {
	o := f.options
	changed := false
	control := flowControlHit(local, bounds, o)
	if o.hoverControl != control {
		o.hoverControl = control
		changed = true
	}
	minimap := f.minimapHit(local, bounds)
	if o.hoverMinimap != minimap {
		o.hoverMinimap = minimap
		changed = true
	}
	if control == 0 && !minimap && o.Interaction.NodesConnectable {
		if handle, ok := f.handleAt(local, bounds); ok {
			if handle != o.hoverHandle {
				o.hoverHandle = handle
				changed = true
			}
		} else if o.hoverHandle.nodeID != "" {
			o.hoverHandle = flowHandleRef{}
			changed = true
		}
	} else if o.hoverHandle.nodeID != "" {
		o.hoverHandle = flowHandleRef{}
		changed = true
	}
	nodeID := ""
	if node, ok := f.nodeAt(local, bounds); ok {
		nodeID = node.ID
	}
	if o.hoverNode != nodeID {
		o.hoverNode = nodeID
		changed = true
	}
	edgeID := ""
	if nodeID == "" && control == 0 && !minimap {
		if edge, ok := f.edgeAt(local, bounds); ok {
			edgeID = edge.ID
		}
	}
	if o.hoverEdge != edgeID {
		o.hoverEdge = edgeID
		changed = true
	}
	_ = changed
	f.updateCursorFromHover(local, bounds)
}

func (f *Flow) clearHover() {
	o := f.options
	o.hoverNode = ""
	o.hoverEdge = ""
	o.hoverHandle = flowHandleRef{}
	o.hoverControl = 0
	o.hoverMinimap = false
	f.setCursor(CursorGrab)
}

func (f *Flow) updateCursorFromHover(local flow.XYPosition, bounds Rect) {
	o := f.options
	switch o.dragMode {
	case flowDragNodes, flowDragPan, flowDragMinimap:
		f.setCursor(CursorGrabbing)
		return
	case flowDragConnect:
		f.setCursor(CursorCrosshair)
		return
	case flowDragSelect:
		f.setCursor(CursorCrosshair)
		return
	}
	if o.hoverControl != 0 || o.hoverMinimap {
		f.setCursor(CursorPointer)
		return
	}
	if o.hoverHandle.nodeID != "" {
		f.setCursor(CursorCrosshair)
		return
	}
	if o.hoverNode != "" {
		f.setCursor(CursorPointer)
		return
	}
	if o.hoverEdge != "" {
		f.setCursor(CursorPointer)
		return
	}
	f.setCursor(CursorGrab)
}

func (f *Flow) setCursor(cursor Cursor) {
	if f.root == nil {
		return
	}
	copied := cursor
	f.root.CursorOverride = &copied
}

func flowControlHit(local flow.XYPosition, bounds Rect, o *FlowOptions) int {
	if o.HideControls {
		return 0
	}
	for i, rect := range flowControlRects(bounds, o.ControlsPosition) {
		if rect.Contains(local.X, local.Y) {
			return i + 1
		}
	}
	return 0
}

func rectFromPoints(a, b flow.XYPosition) flow.Rect {
	return flow.Rect{
		X: math.Min(a.X, b.X), Y: math.Min(a.Y, b.Y),
		Width: math.Abs(b.X - a.X), Height: math.Abs(b.Y - a.Y),
	}
}

func distanceToSegment(p, a, b flow.XYPosition) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	if dx == 0 && dy == 0 {
		return math.Hypot(p.X-a.X, p.Y-a.Y)
	}
	t := ((p.X-a.X)*dx + (p.Y-a.Y)*dy) / (dx*dx + dy*dy)
	t = clamp(t, 0, 1)
	return math.Hypot(p.X-(a.X+t*dx), p.Y-(a.Y+t*dy))
}

func indexNode(nodes []flow.Node, id string) (int, bool) {
	for i := range nodes {
		if nodes[i].ID == id {
			return i, true
		}
	}
	return 0, false
}

func removeString(values []string, value string) []string {
	out := values[:0]
	for _, item := range values {
		if item != value {
			out = append(out, item)
		}
	}
	return out
}

func appendUniqueStrings(base []string, values ...string) []string {
	for _, value := range values {
		if !slicesContains(base, value) {
			base = append(base, value)
		}
	}
	return base
}

func flowEqualStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func slicesCloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	return append([]string(nil), values...)
}

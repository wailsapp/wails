package fluidui

import (
	"image/color"
	"math"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

// drawFlow paints a retained flow canvas. The canvas is a single widget: nodes
// and edges are culled to the viewport, so a large graph does not allocate node
// widgets or paint what is off screen.
func (ui *UI) drawFlow(r *Renderer, w *Widget, _ State) {
	if w == nil || w.Flow == nil {
		return
	}
	o := w.Flow
	// drawControl passes a display copy whose Bounds are already in world
	// coordinates. Do not map them again through worldBounds: the canvas, its
	// nodes and its pointer hit testing all use these bounds.
	b := w.Bounds
	if !validRenderBounds(b) {
		return
	}
	if o.fitPending {
		fit := o.fitted(b.W, b.H)
		o.Viewport = fit
		o.fitPending = false
		if o.onViewportChange != nil {
			o.onViewportChange(fit)
		}
	}
	o.Viewport = o.Viewport.Normalize(o.MinZoom, o.MaxZoom)
	p := &flowPainter{
		ui: ui, r: r, w: w, o: o, b: b, view: o.Viewport, now: ui.AnimationTime,
		theme: r.Theme,
	}
	p.nodeStyle = DefaultFlowNodeStyle(r.Theme)
	if o.NodeStyle != nil {
		p.nodeStyle = mergeFlowNodeStyle(p.nodeStyle, *o.NodeStyle)
	}
	p.edgeStyle = flow.EdgeStyle{
		Color:           blendNRGBA(r.Theme.MutedForeground, r.Theme.Border, .25),
		Width:           1.6,
		LabelColor:      r.Theme.Foreground,
		LabelBackground: r.Theme.Card,
	}
	if o.DefaultEdgeStyle.Color.A != 0 || o.DefaultEdgeStyle.Width > 0 {
		p.edgeStyle = mergeEdgeStyle(p.edgeStyle, o.DefaultEdgeStyle)
	}
	// The background fill is painted outside the clip so the panel's own rounded
	// corners remain authoritative; the graph itself is clipped below.
	r.Fill(b, 0, p.theme.Background)
	r.Clip(b, 0, func() {
		p.paintBackground()
		p.paintEdges()
		p.paintNodes()
		p.paintHandles()
		p.paintConnection()
		p.paintSelection()
		p.paintControls()
		p.paintMinimap()
	})
	o.stats = FlowStats{
		Nodes: len(o.Nodes), Edges: len(o.Edges),
		VisibleNodes: p.visibleNodes, VisibleEdges: p.visibleEdges,
		SelectedNodes: len(flow.SelectedNodeIDs(o.Nodes)),
		SelectedEdges: len(flow.SelectedEdgeIDs(o.Edges)),
		Zoom:          o.Viewport.Zoom,
	}
}

type flowPainter struct {
	ui           *UI
	r            *Renderer
	w            *Widget
	o            *FlowOptions
	b            Rect
	view         flow.Viewport
	theme        Theme
	nodeStyle    FlowNodeStyle
	edgeStyle    flow.EdgeStyle
	visibleNodes int
	visibleEdges int
	now          float64
}

func mergeFlowNodeStyle(base, over FlowNodeStyle) FlowNodeStyle {
	if over.Background.A != 0 {
		base.Background = over.Background
	}
	if over.Border.A != 0 {
		base.Border = over.Border
	}
	if over.Text.A != 0 {
		base.Text = over.Text
	}
	if over.Muted.A != 0 {
		base.Muted = over.Muted
	}
	if over.Accent.A != 0 {
		base.Accent = over.Accent
	}
	if over.Selection.A != 0 {
		base.Selection = over.Selection
	}
	if over.Radius > 0 {
		base.Radius = over.Radius
	}
	if over.BorderWidth > 0 {
		base.BorderWidth = over.BorderWidth
	}
	if over.FontSize > 0 {
		base.FontSize = over.FontSize
	}
	if over.DescriptionSize > 0 {
		base.DescriptionSize = over.DescriptionSize
	}
	if over.BadgeSize > 0 {
		base.BadgeSize = over.BadgeSize
	}
	base.Shadow = over.Shadow
	return base
}

func mergeEdgeStyle(base, over flow.EdgeStyle) flow.EdgeStyle {
	if over.Color.A != 0 {
		base.Color = over.Color
	}
	if over.Width > 0 {
		base.Width = over.Width
	}
	if over.Dash != nil {
		base.Dash = over.Dash
	}
	if over.Opacity > 0 {
		base.Opacity = over.Opacity
	}
	if over.LabelColor.A != 0 {
		base.LabelColor = over.LabelColor
	}
	if over.LabelBackground.A != 0 {
		base.LabelBackground = over.LabelBackground
	}
	if over.LabelPadding > 0 {
		base.LabelPadding = over.LabelPadding
	}
	if over.LabelRadius > 0 {
		base.LabelRadius = over.LabelRadius
	}
	return base
}

func (p *flowPainter) paintBackground() {
	if p.o.HideBackground || p.o.Background == FlowBackgroundNone {
		return
	}
	paintCanvasBackground(p.r, p.b, p.view, p.o.Background, p.o.BackgroundGap)
}

func (p *flowPainter) paintEdges() {
	selected := make([]flow.Edge, 0, len(p.o.Edges))
	normal := make([]flow.Edge, 0, len(p.o.Edges))
	for _, edge := range p.o.Edges {
		if edge.Selected {
			selected = append(selected, edge)
		} else {
			normal = append(normal, edge)
		}
	}
	for _, edge := range normal {
		p.paintEdge(edge)
	}
	for _, edge := range selected {
		p.paintEdge(edge)
	}
}

func (p *flowPainter) paintEdge(edge flow.Edge) {
	geometry, ok := p.o.edgeGeometry(edge, p.o.Nodes)
	if !ok {
		return
	}
	screen := make([]flow.XYPosition, len(geometry.Path.Points))
	for i, point := range geometry.Path.Points {
		screen[i] = p.view.Point(point)
	}
	if !polylineIntersects(screen, Rect{W: p.b.W, H: p.b.H}, 18) {
		return
	}
	p.visibleEdges++
	style := geometry.Style
	if style.Width <= 0 {
		style.Width = p.edgeStyle.Width
	}
	if style.Color.A == 0 {
		style.Color = p.edgeStyle.Color
	}
	ink := style.Color
	width := clamp(style.Width*p.view.Zoom, .8, 12)
	if edge.Selected {
		ink = p.theme.Ring
		halo := make([][2]float64, len(screen))
		for i, point := range screen {
			halo[i] = [2]float64{p.b.X + point.X, p.b.Y + point.Y}
		}
		p.r.Stroke(halo, width+5, flowWithAlpha(p.theme.Ring, .22))
	} else if p.o.hoverEdge == edge.ID {
		ink = p.theme.Foreground
	}
	opacity := style.Opacity
	if opacity <= 0 {
		opacity = 1
	}
	if opacity < 1 {
		ink = flowWithAlpha(ink, opacity)
	}
	points := make([][2]float64, len(screen))
	for i, point := range screen {
		points[i] = [2]float64{p.b.X + point.X, p.b.Y + point.Y}
	}
	animated := edge.Animated
	dash := style.Dash
	if animated {
		dash = []float64{7, 5}
	}
	if len(dash) > 0 {
		dash = append([]float64(nil), dash...)
		for i := range dash {
			dash[i] *= p.view.Zoom
		}
		offset := 0.0
		if animated && !p.ui.ReducedMotion {
			cycle := dash[0]
			if len(dash) > 1 {
				cycle += dash[1]
			}
			if cycle > 0 {
				offset = math.Mod(p.now*44, cycle)
			}
		}
		p.r.StrokeDashed(points, width, ink, dash, offset)
	} else {
		p.r.Stroke(points, width, ink)
	}
	// Arrowheads are drawn in screen space so their size stays legible as the
	// graph zooms out.
	markerLength := clamp((9+width)*p.view.Zoom, 7, 24)
	if geometry.MarkerEnd == flow.MarkerArrow || geometry.MarkerEnd == flow.MarkerArrowClosed {
		tip := flow.XYPosition{X: p.b.X + screen[len(screen)-1].X, Y: p.b.Y + screen[len(screen)-1].Y}
		p.paintMarker(tip, geometry.EndDirection(), markerLength, width, ink, geometry.MarkerEnd == flow.MarkerArrowClosed)
	}
	if geometry.MarkerStart == flow.MarkerArrow || geometry.MarkerStart == flow.MarkerArrowClosed {
		tip := flow.XYPosition{X: p.b.X + screen[0].X, Y: p.b.Y + screen[0].Y}
		direction := geometry.StartDirection()
		p.paintMarker(tip, flow.XYPosition{X: -direction.X, Y: -direction.Y}, markerLength, width, ink, geometry.MarkerStart == flow.MarkerArrowClosed)
	}
	if edge.Label != "" && !p.o.HideEdgeLabels && p.view.Zoom >= .4 {
		label := p.view.Point(geometry.LabelPoint())
		size := clamp(10*p.view.Zoom, 8, 13)
		textWidth, _ := p.r.Measure(edge.Label, size, 600)
		padding := 5 * p.view.Zoom
		if padding < 3 {
			padding = 3
		}
		rect := Rect{
			X: p.b.X + label.X - textWidth/2 - padding,
			Y: p.b.Y + label.Y - size - padding*.6,
			W: textWidth + padding*2,
			H: size + padding*1.2,
		}
		labelBG := style.LabelBackground
		if labelBG.A == 0 {
			labelBG = p.edgeStyle.LabelBackground
		}
		p.r.Fill(rect, 5, labelBG)
		p.r.Border(rect, 5, 1, flowWithAlpha(p.theme.Border, .8))
		textInk := style.LabelColor
		if textInk.A == 0 {
			textInk = p.edgeStyle.LabelColor
		}
		p.r.Text(rect, edge.Label, size, 600, textInk, true)
	}
}

func (p *flowPainter) paintMarker(tip, direction flow.XYPosition, length, width float64, ink color.NRGBA, closed bool) {
	arrow := flow.Arrow(tip, direction, length, length*.72)
	if closed {
		points := make([][2]float64, len(arrow))
		for i, point := range arrow {
			points[i] = [2]float64{point.X, point.Y}
		}
		p.r.Polygon(points, ink)
		return
	}
	for _, side := range []int{1, 2} {
		p.r.Stroke([][2]float64{
			{arrow[0].X, arrow[0].Y},
			{arrow[side].X, arrow[side].Y},
		}, max(1, width*.9), ink)
	}
}

func (p *flowPainter) paintNodes() {
	order := flow.SortNodesByZ(p.o.Nodes)
	connected := make(map[string]bool, len(p.o.Nodes))
	for _, edge := range p.o.Edges {
		connected[edge.Source] = true
		connected[edge.Target] = true
	}
	for _, index := range order {
		node := p.o.Nodes[index]
		if node.Hidden {
			continue
		}
		df := p.o.dimensions()
		r := flow.ScreenRect(node, df, p.view)
		rect := Rect{X: p.b.X + r.X, Y: p.b.Y + r.Y, W: r.Width, H: r.Height}
		if !rectsOverlap(rect.Inset(-24), p.b) {
			continue
		}
		p.visibleNodes++
		view := FlowNodeView{
			Selected: node.Selected, Hovered: p.o.hoverNode == node.ID,
			Dragging:  p.o.dragMode == flowDragNodes && slicesContains(p.o.dragNodes, node.ID),
			Connected: connected[node.ID], Zoom: p.view.Zoom,
			Connecting: p.o.dragMode == flowDragConnect,
		}
		if p.o.connectTarget != nil && p.o.connectTarget.nodeID == node.ID {
			view.Target = true
		}
		if p.o.NodePainter != nil {
			p.o.NodePainter(p.r, node, rect, view)
		} else {
			paintFlowNode(p.r, node, rect, view, p.nodeStyle)
		}
	}
}

func (p *flowPainter) paintHandles() {
	if p.o.HideHandles || p.view.Zoom < .28 || !p.o.Interaction.NodesConnectable {
		return
	}
	for _, node := range p.o.Nodes {
		if node.Hidden {
			continue
		}
		df := p.o.dimensions()
		screen := flow.ScreenRect(node, df, p.view)
		if !rectsOverlap(Rect{X: p.b.X + screen.X, Y: p.b.Y + screen.Y, W: screen.Width, H: screen.Height}, p.b) {
			continue
		}
		for _, handle := range flow.NodeHandles(node, df) {
			if !handle.Connectable {
				continue
			}
			point := p.view.Point(handle.Point)
			radius := clamp(4*p.view.Zoom, 2.5, 6.5)
			ink := p.theme.Primary
			if handle.Type == flow.HandleTarget {
				ink = p.theme.Chart[1]
			}
			hovered := p.o.hoverHandle.nodeID == node.ID && p.o.hoverHandle.handleID == handle.ID && p.o.hoverHandle.typ == handle.Type
			targeted := p.o.connectTarget != nil && p.o.connectTarget.nodeID == node.ID && p.o.connectTarget.handleID == handle.ID && p.o.connectTarget.typ == handle.Type
			if hovered || targeted {
				radius += 1.2
			}
			center := Rect{X: p.b.X + point.X - radius, Y: p.b.Y + point.Y - radius, W: radius * 2, H: radius * 2}
			p.r.Fill(center, radius, p.theme.Background)
			border := ink
			if targeted {
				border = p.theme.Ring
			}
			p.r.Border(center, radius, max(1.2, 2*p.view.Zoom), border)
			if hovered || targeted {
				p.r.Fill(center.Inset(radius*.45), radius*.55, ink)
			}
		}
	}
}

func (p *flowPainter) paintConnection() {
	if p.o.dragMode != flowDragConnect || p.o.connect.nodeID == "" {
		return
	}
	sourceNode, ok := flow.NodeByID(p.o.Nodes, p.o.connect.nodeID)
	if !ok {
		return
	}
	sourceHandle, ok := flow.NodeHandle(sourceNode, p.o.dimensions(), p.o.connect.handleID, p.o.connect.typ)
	if !ok {
		return
	}
	target := p.o.connectPoint
	targetPosition := flow.PositionRight
	if p.o.connect.typ == flow.HandleTarget {
		targetPosition = flow.PositionLeft
	}
	if p.o.connectTarget != nil {
		if node, ok := flow.NodeByID(p.o.Nodes, p.o.connectTarget.nodeID); ok {
			if handle, ok := flow.NodeHandle(node, p.o.dimensions(), p.o.connectTarget.handleID, p.o.connectTarget.typ); ok {
				target = p.view.Point(handle.Point)
				targetPosition = handle.Position
			}
		}
	}
	source := p.view.Point(sourceHandle.Point)
	path := flow.GetBezierPath(flow.BezierPathParams{
		SourceX: source.X, SourceY: source.Y, SourcePosition: sourceHandle.Position,
		TargetX: target.X, TargetY: target.Y, TargetPosition: targetPosition,
	})
	points := make([][2]float64, len(path.Points))
	for i, point := range path.Points {
		points[i] = [2]float64{p.b.X + point.X, p.b.Y + point.Y}
	}
	ink := p.theme.Primary
	p.r.StrokeDashed(points, 2, flowWithAlpha(ink, .9), []float64{6, 4}, math.Mod(p.now*30, 10))
	p.r.Fill(Rect{X: p.b.X + target.X - 3, Y: p.b.Y + target.Y - 3, W: 6, H: 6}, 3, ink)
}

func (p *flowPainter) paintSelection() {
	if p.o.dragMode != flowDragSelect || p.o.selectRect.Empty() {
		return
	}
	rect := Rect{
		X: p.b.X + p.o.selectRect.X, Y: p.b.Y + p.o.selectRect.Y,
		W: p.o.selectRect.Width, H: p.o.selectRect.Height,
	}
	p.r.Fill(rect, 2, flowWithAlpha(p.theme.Ring, .12))
	p.r.Border(rect, 2, max(1, p.view.Zoom), flowWithAlpha(p.theme.Ring, .85))
}

// flowControlRects returns the local rectangles of zoom-in, zoom-out and fit.
func flowControlRects(bounds Rect, position FlowPanelPosition) [3]Rect {
	height := flowControlSize*3 + flowControlGap*2
	x := 12.0
	y := bounds.H - 12 - height
	if position == FlowPanelTopLeft || position == FlowPanelTopRight {
		y = 12
	}
	if position == FlowPanelTopRight || position == FlowPanelBottomRight {
		x = bounds.W - 12 - flowControlSize
	}
	return [3]Rect{
		{X: x, Y: y, W: flowControlSize, H: flowControlSize},
		{X: x, Y: y + flowControlSize + flowControlGap, W: flowControlSize, H: flowControlSize},
		{X: x, Y: y + (flowControlSize+flowControlGap)*2, W: flowControlSize, H: flowControlSize},
	}
}

func (p *flowPainter) paintControls() {
	if p.o.HideControls {
		return
	}
	rects := flowControlRects(p.b, p.o.ControlsPosition)
	canIn := p.view.Zoom < p.o.MaxZoom-1e-6
	canOut := p.view.Zoom > p.o.MinZoom+1e-6
	for i, local := range rects {
		rect := Rect{X: p.b.X + local.X, Y: p.b.Y + local.Y, W: local.W, H: local.H}
		active := i == 0 && canIn || i == 1 && canOut || i == 2
		ink := p.theme.Foreground
		if !active {
			ink = flowWithAlpha(p.theme.MutedForeground, .5)
		}
		fill := flowWithAlpha(p.theme.Card, .92)
		border := p.theme.Border
		if p.o.hoverControl == i+1 && active {
			fill = flowWithAlpha(p.theme.Primary, .16)
			border = flowWithAlpha(p.theme.Primary, .8)
			ink = p.theme.Primary
		}
		p.r.Fill(rect, 7, fill)
		p.r.Border(rect, 7, 1, border)
		mid := Rect{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2, W: 0, H: 0}
		switch i {
		case 0:
			p.r.Stroke([][2]float64{{mid.X - 5, mid.Y}, {mid.X + 5, mid.Y}}, 1.6, ink)
			p.r.Stroke([][2]float64{{mid.X, mid.Y - 5}, {mid.X, mid.Y + 5}}, 1.6, ink)
		case 1:
			p.r.Stroke([][2]float64{{mid.X - 5, mid.Y}, {mid.X + 5, mid.Y}}, 1.6, ink)
		case 2:
			for _, corner := range [4][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
				x, y := mid.X+corner[0]*5, mid.Y+corner[1]*5
				p.r.Stroke([][2]float64{{x, y - corner[1]*3}, {x, y}, {x - corner[0]*3, y}}, 1.6, ink)
			}
		}
	}
}

func flowMinimapRect(bounds Rect, position FlowPanelPosition) Rect {
	x := bounds.W - 12 - flowMinimapWidth
	y := bounds.H - 12 - flowMinimapHeight
	if position == FlowPanelTopLeft || position == FlowPanelBottomLeft {
		x = 12
	}
	if position == FlowPanelTopLeft || position == FlowPanelTopRight {
		y = 12
	}
	return Rect{X: x, Y: y, W: flowMinimapWidth, H: flowMinimapHeight}
}

type flowMinimapMap struct {
	bounds           flow.Rect
	scale            float64
	offsetX, offsetY float64
}

func (o *FlowOptions) minimapMap() flowMinimapMap {
	bounds := flow.GetNodesBounds(o.Nodes, o.dimensions())
	if bounds.Empty() {
		bounds = flow.Rect{X: 0, Y: 0, Width: 1, Height: 1}
	}
	innerW, innerH := flowMinimapWidth-12, flowMinimapHeight-12
	scale := math.Min(innerW/bounds.Width, innerH/bounds.Height)
	if scale <= 0 || !finite(scale) {
		scale = 1
	}
	return flowMinimapMap{
		bounds: bounds, scale: scale,
		offsetX: (flowMinimapWidth - bounds.Width*scale) / 2,
		offsetY: (flowMinimapHeight - bounds.Height*scale) / 2,
	}
}

func (p *flowPainter) paintMinimap() {
	if p.o.HideMiniMap || len(p.o.Nodes) == 0 {
		return
	}
	local := flowMinimapRect(p.b, p.o.MiniMapPosition)
	rect := Rect{X: p.b.X + local.X, Y: p.b.Y + local.Y, W: local.W, H: local.H}
	p.r.Fill(rect, 8, flowWithAlpha(p.theme.Card, .92))
	p.r.Border(rect, 8, 1, p.theme.Border)
	mapData := p.o.minimapMap()
	p.r.Clip(rect, 8, func() {
		for _, node := range p.o.Nodes {
			if node.Hidden {
				continue
			}
			nr := node.Rect(p.o.dimensions())
			x := rect.X + mapData.offsetX + (nr.X-mapData.bounds.X)*mapData.scale
			y := rect.Y + mapData.offsetY + (nr.Y-mapData.bounds.Y)*mapData.scale
			ink := flowWithAlpha(p.theme.MutedForeground, .8)
			if node.Selected {
				ink = p.theme.Primary
			}
			p.r.Fill(Rect{X: x, Y: y, W: max(2, nr.Width*mapData.scale), H: max(2, nr.Height*mapData.scale)}, 2, ink)
		}
		topLeft := p.view.Inverse(flow.XYPosition{X: 0, Y: 0})
		bottomRight := p.view.Inverse(flow.XYPosition{X: p.b.W, Y: p.b.H})
		vx := rect.X + mapData.offsetX + (topLeft.X-mapData.bounds.X)*mapData.scale
		vy := rect.Y + mapData.offsetY + (topLeft.Y-mapData.bounds.Y)*mapData.scale
		vw := max(3, (bottomRight.X-topLeft.X)*mapData.scale)
		vh := max(3, (bottomRight.Y-topLeft.Y)*mapData.scale)
		p.r.Fill(Rect{X: vx, Y: vy, W: vw, H: vh}, 2, flowWithAlpha(p.theme.Primary, .18))
		p.r.Border(Rect{X: vx, Y: vy, W: vw, H: vh}, 2, 1.2, p.theme.Primary)
	})
}

// paintFlowNode is the default node card used by Flow when no custom painter
// is configured. It is exported so themes and applications can reuse the same
// card geometry and call it from their own painter.
func paintFlowNode(r *Renderer, node flow.Node, b Rect, view FlowNodeView, style FlowNodeStyle) {
	if !validRenderBounds(b) {
		return
	}
	zoom := clamp(view.Zoom, .05, 8)
	radius := max(3, style.Radius*zoom)
	background := style.Background
	if background.A == 0 {
		background = r.Theme.Card
	}
	border := style.Border
	if border.A == 0 {
		border = r.Theme.Border
	}
	text := style.Text
	if text.A == 0 {
		text = r.Theme.CardForeground
	}
	muted := style.Muted
	if muted.A == 0 {
		muted = r.Theme.MutedForeground
	}
	accent := flow.NodeAccent(node)
	if accent.A == 0 {
		accent = style.Accent
	}
	if accent.A == 0 {
		accent = r.Theme.Primary
	}
	selectedInk := style.Selection
	if selectedInk.A == 0 {
		selectedInk = r.Theme.Ring
	}
	if style.Shadow {
		blur := clamp(10*zoom, 3, 18)
		r.Shadow(b, radius, blur, color.NRGBA{A: 70})
	}
	r.Fill(b, radius, background)
	borderWidth := max(.7, style.BorderWidth*zoom)
	borderInk := border
	if view.Selected {
		borderInk = selectedInk
		borderWidth = max(1.5, 1.8*zoom)
	} else if view.Hovered || view.Dragging {
		borderInk = flowWithAlpha(accent, .9)
		borderWidth = max(1, 1.3*zoom)
	}
	if view.Target {
		borderInk = r.Theme.Ring
		borderWidth = max(2, 2.2*zoom)
	}
	r.Border(b, radius, borderWidth, borderInk)
	if view.Selected {
		r.Border(b.Inset(-2*zoom), radius+2*zoom, max(1, 1.4*zoom), flowWithAlpha(selectedInk, .4))
	}
	r.Clip(b, radius, func() {
		// Accent rail.
		railWidth := clamp(3*zoom, 2, 6)
		r.Fill(Rect{X: b.X, Y: b.Y, W: railWidth, H: b.H}, 0, accent)
		icon := flowNodeIcon(flow.NodeIcon(node))
		contentLeft := b.X + 14*zoom
		if icon.Valid() && zoom >= .45 {
			tile := 27 * zoom
			tileY := b.Y + (b.H-tile)/2
			tileRect := Rect{X: b.X + 13*zoom, Y: tileY, W: tile, H: tile}
			r.Fill(tileRect, max(4, 8*zoom), flowWithAlpha(accent, .16))
			iconRect := tileRect.Inset(tile * .2)
			if r.GPU() {
				_ = r.DrawIcon(iconRect, icon, IconOptions{Color: flowWithAlpha(accent, .95), StrokeWidth: 1.8})
			} else {
				r.Text(iconRect, initialNodeIcon(flow.NodeIcon(node)), tile*.5, 700, accent, true)
			}
			contentLeft = b.X + 48*zoom
		}
		right := b.X + b.W - 12*zoom
		titleSize := max(6, style.FontSize*zoom)
		titleY := b.Y + 9*zoom
		if flow.NodeDescription(node) == "" {
			titleY = b.Y + (b.H-titleSize*1.35)/2
		}
		titleWidth := right - contentLeft
		badge := flow.NodeBadge(node)
		if badge != "" && zoom >= .55 {
			badgeSize := max(7, style.BadgeSize*zoom)
			badgeW, _ := r.Measure(badge, badgeSize, 600)
			badgeW += 10 * zoom
			badgeRect := Rect{X: b.X + b.W - 9*zoom - badgeW, Y: b.Y + 8*zoom, W: badgeW, H: badgeSize + 6*zoom}
			r.Fill(badgeRect, 5*zoom, flowWithAlpha(accent, .18))
			r.Text(badgeRect, badge, badgeSize, 600, accent, true)
			titleWidth = badgeRect.X - 6*zoom - contentLeft
		}
		if titleSize >= 6 && titleWidth > 0 {
			label := fitNodeLabel(r, flow.NodeLabel(node), titleSize, titleWidth)
			r.Text(Rect{X: contentLeft, Y: titleY, W: titleWidth, H: titleSize * 1.4}, label, titleSize, 600, text, false)
		}
		if description := flow.NodeDescription(node); description != "" && zoom >= .42 {
			descSize := max(6, style.DescriptionSize*zoom)
			descWidth := right - contentLeft
			if descWidth > 0 {
				description = fitNodeLabel(r, description, descSize, descWidth)
				r.Text(Rect{X: contentLeft, Y: b.Y + 29*zoom, W: descWidth, H: descSize * 1.4}, description, descSize, 400, muted, false)
			}
		}
		if view.Dragging {
			r.Fill(b, radius, color.NRGBA{A: 8})
		}
	})
}

func fitNodeLabel(r *Renderer, label string, size, maxWidth float64) string {
	if label == "" || maxWidth <= 0 {
		return label
	}
	width, _ := r.Measure(label, size, 600)
	if width <= maxWidth {
		return label
	}
	runes := []rune(label)
	ellipsis := "…"
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		candidate := string(runes) + ellipsis
		width, _ := r.Measure(candidate, size, 600)
		if width <= maxWidth {
			return candidate
		}
	}
	return ellipsis
}

func initialNodeIcon(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "?"
	}
	return strings.ToUpper(name[:1])
}

// flowStatsVisible counts nodes and edges in the current viewport without
// painting. It is used by tests and accessibility summaries.
func (ui *UI) flowVisibleStats(w *Widget) (nodes, edges int) {
	if w == nil || w.Flow == nil {
		return 0, 0
	}
	o := w.Flow
	b := ui.worldBounds(w)
	for _, node := range o.Nodes {
		if node.Hidden {
			continue
		}
		r := flow.ScreenRect(node, o.dimensions(), o.Viewport)
		if rectsOverlap(Rect{X: b.X + r.X, Y: b.Y + r.Y, W: r.Width, H: r.Height}, b) {
			nodes++
		}
	}
	for _, edge := range o.Edges {
		geometry, ok := o.edgeGeometry(edge, o.Nodes)
		if !ok {
			continue
		}
		screen := make([]flow.XYPosition, len(geometry.Path.Points))
		for i, point := range geometry.Path.Points {
			screen[i] = o.Viewport.Point(point)
		}
		for i := range screen {
			screen[i] = flow.XYPosition{X: screen[i].X + b.X, Y: screen[i].Y + b.Y}
		}
		if polylineIntersects(screen, b, 18) {
			edges++
		}
	}
	return nodes, edges
}

func polylineIntersects(points []flow.XYPosition, bounds Rect, padding float64) bool {
	if len(points) == 0 {
		return false
	}
	if len(points) == 1 {
		return rectsOverlap((Rect{X: points[0].X, Y: points[0].Y, W: 1, H: 1}).Inset(-padding), bounds)
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, point := range points {
		minX, minY = math.Min(minX, point.X), math.Min(minY, point.Y)
		maxX, maxY = math.Max(maxX, point.X), math.Max(maxY, point.Y)
	}
	box := Rect{X: minX - padding, Y: minY - padding, W: maxX - minX + 2*padding, H: maxY - minY + 2*padding}
	return rectsOverlap(box, bounds)
}

func slicesContains(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}

func flowWithAlpha(c color.NRGBA, a float64) color.NRGBA {
	a = clamp(a, 0, 1)
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: uint8(math.Round(float64(c.A) * a))}
}

func blendNRGBA(a, b color.NRGBA, t float64) color.NRGBA {
	t = clamp(t, 0, 1)
	blend := func(x, y uint8) uint8 { return uint8(math.Round(float64(x)*(1-t) + float64(y)*t)) }
	return color.NRGBA{R: blend(a.R, b.R), G: blend(a.G, b.G), B: blend(a.B, b.B), A: blend(a.A, b.A)}
}

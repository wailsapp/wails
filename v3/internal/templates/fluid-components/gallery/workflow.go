package gallery

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

// workflowSection is the native React Flow port in the gallery. The graph is a
// small deploy pipeline with labelled edges, an animated retry loop, handles,
// a minimap and zoom controls.
func (d *Demo) workflowSection() fluidui.Element {
	return fluidui.NewCard(fluidui.CardProps{
		Title:       "Workflow Builder",
		Description: "Click canvas for wheel zoom · drag nodes, pan, select and connect handles",
	}).ID("workflow").WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(680), MinWidth: fluidui.Px(260), Height: fluidui.Px(420), Grow: 1, MaxWidth: fluidui.Px(780)})
}

func (d *Demo) addWorkflow() error {
	blue := fluidui.RGB(0x4a5df0)
	teal := fluidui.RGB(0x22d3ee)
	violet := fluidui.RGB(0xa78bfa)
	amber := fluidui.RGB(0xfbbf24)
	green := fluidui.RGB(0x34d399)
	pink := fluidui.RGB(0xff5c8a)
	nodes := []flow.Node{
		{ID: "trigger", Type: "input", Position: flow.XYPosition{X: 0, Y: 100},
			Data: flow.NodeData{Label: "Webhook", Description: "Incoming event", Icon: "zap", Badge: "EVENT", Accent: blue}},
		{ID: "validate", Position: flow.XYPosition{X: 220, Y: 10},
			Data: flow.NodeData{Label: "Validate", Description: "Schema & auth", Icon: "code", Badge: "HTTP", Accent: teal}},
		{ID: "enrich", Position: flow.XYPosition{X: 220, Y: 190},
			Data: flow.NodeData{Label: "Enrich", Description: "Lookup profile", Icon: "sparkles", Accent: violet}},
		{ID: "route", Position: flow.XYPosition{X: 440, Y: 100},
			Data: flow.NodeData{Label: "Route", Description: "Choose destination", Icon: "workflow", Badge: "RULES", Accent: amber}},
		{ID: "postgres", Position: flow.XYPosition{X: 660, Y: 10},
			Data: flow.NodeData{Label: "Postgres", Description: "orders.upsert", Icon: "database", Badge: "SQL", Accent: green}},
		{ID: "slack", Position: flow.XYPosition{X: 660, Y: 190},
			Data: flow.NodeData{Label: "Notify", Description: "#ops-alerts", Icon: "bot", Accent: pink}},
	}
	edges := []flow.Edge{
		{ID: "trigger-validate", Source: "trigger", Target: "validate", MarkerEnd: flow.MarkerArrowClosed},
		{ID: "trigger-enrich", Source: "trigger", Target: "enrich", MarkerEnd: flow.MarkerArrowClosed},
		{ID: "validate-route", Source: "validate", Target: "route", MarkerEnd: flow.MarkerArrowClosed},
		{ID: "enrich-route", Source: "enrich", Target: "route", MarkerEnd: flow.MarkerArrowClosed},
		{ID: "route-postgres", Source: "route", Target: "postgres", Label: "write", MarkerEnd: flow.MarkerArrowClosed},
		{ID: "route-slack", Source: "route", Target: "slack", Label: "notify", MarkerEnd: flow.MarkerArrowClosed},
		{ID: "slack-enrich", Source: "slack", Target: "enrich", Label: "retry", Animated: true,
			MarkerEnd: flow.MarkerArrowClosed, Style: flow.EdgeStyle{Dash: []float64{5, 4}, Color: pink}},
	}
	style := fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}
	d.workflow = fluidui.NewFlow("workflow-canvas", fluidui.FlowProps{
		Nodes: nodes, Edges: edges,
		FitView: true, FitPadding: .06,
		MinZoom: .25, MaxZoom: 2.5,
		NodeWidth: 180, NodeHeight: 68,
		Background: fluidui.FlowBackgroundDots, BackgroundGap: 22,
		ControlsPosition: fluidui.FlowPanelTopLeft, MiniMapPosition: fluidui.FlowPanelBottomLeft,
		DefaultEdgeStyle: flow.EdgeStyle{Color: fluidui.RGB(0x7a8eb8)},
		Label:            "FluidUI workflow builder",
		Description:      "Drag nodes to arrange the pipeline, drag the background to pan, focus the canvas to zoom with the wheel, and drag a handle to connect two steps. Delete removes the selection.",
		OnNodeClick: func(node flow.Node) {
			d.status("Workflow node: " + flow.NodeLabel(node))
		},
		OnNodeDragStop: func(node flow.Node) {
			d.status(fmt.Sprintf("Moved %s to %.0f, %.0f", flow.NodeLabel(node), node.Position.X, node.Position.Y))
		},
		OnEdgeClick: func(edge flow.Edge) {
			d.status("Workflow edge: " + edge.ID)
		},
		OnPaneClick: func() { d.status("Workflow selection cleared") },
		OnConnect: func(connection flow.Connection) {
			if d.workflow != nil && d.workflow.AddEdge(connection) {
				d.status(fmt.Sprintf("Connected %s → %s", connection.Source, connection.Target))
			}
		},
	})
	d.workflow.Element.Widget.Parent = "workflow::body"
	d.workflow.Element.Widget.Flex = &style
	return d.UI.AddTree(d.workflow.Element)
}

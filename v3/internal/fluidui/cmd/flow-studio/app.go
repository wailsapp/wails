// Flow Studio is a standalone FluidUI application demonstrating the native React
// Flow port: a live editable canvas, palette, inspector, theme switching,
// versioned JSON save/load and a static HTML export.
//
// app.go owns the retained widget tree and application state. main.go owns the
// Ebitengine host. Both use only public FluidUI packages.
package main

import (
	"fmt"
	"image/color"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	defaultSavePath = "flow-studio.workflow.json"
	defaultTitle    = "Order pipeline"
	fitPadding      = .07
	minFlowZoom     = .2
	maxFlowZoom     = 3.0
)

// studio is the complete application model. Fields are written on the UI
// goroutine; tests construct it without a window and drive the same methods.
type studio struct {
	ui   *fluidui.UI
	flow *fluidui.Flow

	dark  bool
	path  string
	title string
	dirty bool

	status     *fluidui.Widget
	saveState  *fluidui.Widget
	counts     *fluidui.Widget
	zoomLabel  *fluidui.Widget
	themeLabel *fluidui.Widget

	selected        string
	nodeName        *fluidui.Widget
	nodeMeta        *fluidui.Widget
	titleInput      *fluidui.Widget
	descInput       *fluidui.Widget
	badgeInput      *fluidui.Widget
	iconSelect      *fluidui.Widget
	accentSelect    *fluidui.Widget
	deleteButton    *fluidui.Widget
	duplicateButton *fluidui.Widget
	focusButton     *fluidui.Widget

	canvasTitle *fluidui.Widget
	addCounter  int
	onTheme     func(bool)
	invalidate  func()
}

func newStudio(dark bool, path string) (*studio, error) {
	if strings.TrimSpace(path) == "" {
		path = defaultSavePath
	}
	s := &studio{
		ui: fluidui.NewUI(), dark: dark, path: path, title: defaultTitle, dirty: true,
	}
	s.ui.SetSkin(borealis.Skin())
	nodes, edges := sampleWorkflow()
	s.flow = fluidui.NewFlow("canvas", fluidui.FlowProps{
		Nodes: nodes, Edges: edges,
		FitView: true, FitPadding: fitPadding, MinZoom: minFlowZoom, MaxZoom: maxFlowZoom,
		NodeWidth: 180, NodeHeight: 68,
		Background: fluidui.FlowBackgroundDots, BackgroundGap: 22,
		ControlsPosition: fluidui.FlowPanelTopLeft, MiniMapPosition: fluidui.FlowPanelBottomLeft,
		DefaultEdgeType: flow.EdgeSmoothStep, DefaultMarkerEnd: flow.MarkerArrowClosed,
		Label:       "Order pipeline workflow",
		Description: "Drag nodes to arrange the pipeline, drag the background to pan, scroll to zoom, and drag a handle to connect steps. Delete removes the selection.",
		OnConnect: func(connection flow.Connection) {
			if s.flow.AddEdge(connection) {
				s.setDirty(true)
				s.refreshChrome()
				s.setStatus(fmt.Sprintf("Connected %s → %s", connection.Source, connection.Target))
			}
		},
		OnNodeClick: func(node flow.Node) {
			s.setStatus("Selected " + flow.NodeLabel(node))
		},
		OnNodeDoubleClick: func(node flow.Node) {
			s.focusNode(node.ID)
		},
		OnEdgeClick: func(edge flow.Edge) {
			s.setStatus("Selected edge " + edge.ID)
		},
		OnPaneClick: func() {
			s.setStatus("Selection cleared")
		},
		OnNodesChange: func(_ []flow.NodeChange) {
			s.setDirty(true)
			s.refreshChrome()
		},
		OnEdgesChange: func(_ []flow.EdgeChange) {
			s.setDirty(true)
			s.refreshChrome()
		},
		OnNodeDragStop: func(node flow.Node) {
			s.setDirty(true)
			s.setStatus(fmt.Sprintf("Moved %s to %.0f, %.0f", flow.NodeLabel(node), node.Position.X, node.Position.Y))
		},
		OnSelectionChange: func(nodes []flow.Node, edges []flow.Edge) {
			s.syncInspector(nodes, edges)
		},
		OnViewportChange: func(viewport flow.Viewport) {
			s.updateZoom(viewport)
		},
	})

	root := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Percent(100),
	}, s.header(), s.body(), s.footer()).ID("app")
	root.Widget.Paint = paintBackdrop
	if err := s.ui.AddTree(root); err != nil {
		return nil, err
	}
	if title, ok := s.ui.Lookup("canvas-panel::title"); ok {
		s.title = defaultTitle
		s.canvasTitle = title
	}
	s.ui.OnKey = s.onKey
	s.flow.SelectNodes([]string{"trigger"})
	s.setDirty(true)
	s.refreshChrome()
	s.setStatus("Ready · drag a node, connect a handle or edit the inspector")
	return s, nil
}

func (s *studio) header() fluidui.Element {
	brand := fluidui.NewCustom(paintBrand).ID("brand").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(36), Height: fluidui.Px(36), NoShrink: true})
	brandText := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 0, Grow: 1, MinWidth: fluidui.Px(0)},
		fluidui.NewText("Flow Studio", fluidui.TextProps{Size: 20, Weight: 700}).ID("brand-title"),
		fluidui.Text("FluidUI native workflow editor · save & load").ID("brand-subtitle").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
	).ID("brand-copy")
	saveState := fluidui.Text("Unsaved sample").ID("save-state").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	s.saveState = saveState.Widget
	zoomLabel := fluidui.Text("100%").ID("zoom-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	s.zoomLabel = zoomLabel.Widget
	themeLabel := fluidui.Text(themeName(s.dark)).ID("theme-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	s.themeLabel = themeLabel.Widget
	header := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 12, AlignItems: fluidui.AlignCenter, NoShrink: true,
		Height: fluidui.Px(64), Padding: fluidui.Edges{Top: 12, Right: 18, Bottom: 12, Left: 18},
	}, brand, brandText, saveState, zoomLabel, themeLabel,
		fluidui.NewSwitch(fluidui.SwitchProps{Checked: s.dark, OnChange: s.setDark}).ID("theme"),
	).ID("header")
	header.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.FillVerticalGradient(b, 0, r.Theme.Card, blend(r.Theme.Card, r.Theme.Background, .55))
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, r.Theme.Border)
	}
	return header
}

func (s *studio) body() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 14, Padding: fluidui.AllEdges(14), Grow: 1, MinHeight: fluidui.Px(0),
	}, s.tools(), s.canvas(), s.inspector()).ID("body")
}

func (s *studio) tools() fluidui.Element {
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(12), Width: fluidui.Percent(100)},
		fluidui.Text("FILE").ID("file-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		sideCard("file-card",
			fluidui.NewInput(fluidui.InputProps{Value: s.path, Placeholder: defaultSavePath, OnChange: s.setPath}).ID("workflow-path").
				WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(30), NoShrink: true}),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, Wrap: fluidui.Wrap},
				growButton(fluidui.NewButton("Save", fluidui.ButtonProps{OnClick: func() { s.saveFromUI() }}).ID("save-workflow"), 1),
				growButton(fluidui.NewButton("Load", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: func() { s.loadFromUI() }}).ID("load-workflow"), 1),
			).ID("file-actions"),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, Wrap: fluidui.Wrap},
				growButton(fluidui.NewButton("Export HTML", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { s.exportFromUI() }}).ID("export-html"), 1),
				growButton(fluidui.NewButton("Reset", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { s.resetWorkflow(); s.setStatus("Sample workflow restored") }}).ID("reset-workflow"), 1),
			).ID("file-actions-2"),
			fluidui.Text("Ctrl+S save · Ctrl+O load").ID("file-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		),
		fluidui.Text("ADD STEP").ID("palette-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		sideCard("palette-card", s.palette()),
		fluidui.Text("ABOUT").ID("about-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		sideCard("about-card",
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 7, AlignItems: fluidui.AlignCenter},
				fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
					r.Fill(b, b.W/2, r.Theme.Primary)
				}).ID("about-dot").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(7), Height: fluidui.Px(7), NoShrink: true}),
				fluidui.NewText("React Flow in Go", fluidui.TextProps{Truncate: true}).ID("about-title"),
			).ID("about-title-row"),
			fluidui.Text("Native GPU canvas.").ID("about-copy").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
			fluidui.Text("JSON save/load · HTML export.").ID("about-html").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		),
	).ID("tools-content")
	scroll := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, content).ID("tools-scroll").
		WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0)})
	tools := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(244), NoShrink: true}, scroll).ID("tools")
	tools.Widget.Paint = paintSidebar
	return tools
}

func (s *studio) palette() fluidui.Element {
	grid := fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 6}).ID("palette-grid")
	for _, kind := range stepKinds {
		kind := kind
		button := fluidui.NewButton(kind.Name, fluidui.ButtonProps{
			Variant: fluidui.Secondary,
			OnClick: func() {
				if err := s.addStep(kind.Key); err != nil {
					s.setStatus("Add step: " + err.Error())
				}
			},
		}).ID("add-" + kind.Key)
		grid = grid.WithChildren(button.WithFlex(fluidui.FlexStyle{
			Width: fluidui.Percent(48), Height: fluidui.Px(30), NoShrink: true,
		}))
	}
	return grid
}

func (s *studio) canvas() fluidui.Element {
	s.flow.Element.Widget.Flex = &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}
	panel := fluidui.NewCard(fluidui.CardProps{
		Title:       s.title,
		Description: "Live canvas · drag, pan, zoom, connect",
		Actions: []fluidui.Element{
			fluidui.NewButton("Fit workflow", fluidui.ButtonProps{Variant: fluidui.Ghost,
				OnClick: func() { s.fitView() }, Icons: fluidui.IconSlots{Leading: lucide.Expand}, IconOnly: true}).ID("fit-view"),
		},
		Layout: &fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(12), Gap: 0, Grow: 1},
	}, s.flow.Element).ID("canvas-panel").WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)})
	return panel
}

func (s *studio) inspector() fluidui.Element {
	nodeName := fluidui.NewText("No node selected", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("inspector-name")
	s.nodeName = nodeName.Widget
	nodeMeta := fluidui.Text("Click a node to inspect its card").ID("inspector-meta").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	s.nodeMeta = nodeMeta.Widget

	titleInput := fluidui.NewInput(fluidui.InputProps{
		Placeholder: "Card title",
		OnChange: func(value string) {
			s.updateSelectedNode(func(node *flow.Node) {
				data := nodeData(*node)
				data.Label = value
				node.Data = data
			})
		},
	}).ID("node-title").WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(30), NoShrink: true})
	s.titleInput = titleInput.Widget
	descInput := fluidui.NewInput(fluidui.InputProps{
		Placeholder: "Short description",
		OnChange: func(value string) {
			s.updateSelectedNode(func(node *flow.Node) {
				data := nodeData(*node)
				data.Description = value
				node.Data = data
			})
		},
	}).ID("node-description").WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(30), NoShrink: true})
	s.descInput = descInput.Widget
	badgeInput := fluidui.NewInput(fluidui.InputProps{
		Placeholder: "Optional badge",
		OnChange: func(value string) {
			s.updateSelectedNode(func(node *flow.Node) {
				data := nodeData(*node)
				data.Badge = value
				node.Data = data
			})
		},
	}).ID("node-badge").WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(30), NoShrink: true})
	s.badgeInput = badgeInput.Widget

	iconOptions := []fluidui.SelectOption{
		{Value: "zap", Label: "Bolt"}, {Value: "code", Label: "Code"},
		{Value: "sparkles", Label: "Sparkles"}, {Value: "workflow", Label: "Workflow"},
		{Value: "database", Label: "Database"}, {Value: "bot", Label: "Bot"},
		{Value: "user", Label: "User"}, {Value: "cloud", Label: "Cloud"},
		{Value: "server", Label: "Server"}, {Value: "settings", Label: "Settings"},
	}
	iconSelect := fluidui.NewSelect(fluidui.SelectProps{Options: iconOptions, OnChange: func(value string) {
		s.updateSelectedNode(func(node *flow.Node) {
			data := nodeData(*node)
			data.Icon = value
			node.Data = data
		})
	}}).ID("node-icon").WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(30), NoShrink: true})
	s.iconSelect = iconSelect.Widget
	accentOptions := make([]fluidui.SelectOption, 0, len(accentChoices))
	for _, choice := range accentChoices {
		accentOptions = append(accentOptions, fluidui.SelectOption{Value: choice.Name, Label: choice.Name})
	}
	accentSelect := fluidui.NewSelect(fluidui.SelectProps{Options: accentOptions, OnChange: func(value string) {
		s.updateSelectedNode(func(node *flow.Node) {
			data := nodeData(*node)
			data.Accent = accentColor(value)
			node.Data = data
		})
	}}).ID("node-accent").WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(30), NoShrink: true})
	s.accentSelect = accentSelect.Widget

	duplicate := fluidui.NewButton("Duplicate", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: func() {
		if err := s.duplicateSelected(); err != nil {
			s.setStatus("Duplicate: " + err.Error())
		}
	}}).ID("duplicate-node")
	s.duplicateButton = duplicate.Widget
	focus := fluidui.NewButton("Focus", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() {
		s.focusNode(s.selected)
	}}).ID("focus-node")
	s.focusButton = focus.Widget
	deleteButton := fluidui.NewButton("Delete", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: func() {
		s.deleteSelected()
	}}).ID("delete-node")
	s.deleteButton = deleteButton.Widget

	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10, Padding: fluidui.AllEdges(12), Width: fluidui.Percent(100)},
		fluidui.Text("INSPECTOR").ID("inspector-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		nodeName, nodeMeta,
		field("field-title", "TITLE", titleInput),
		field("field-description", "DESCRIPTION", descInput),
		field("field-badge", "BADGE", badgeInput),
		field("field-icon", "ICON", iconSelect),
		field("field-accent", "ACCENT", accentSelect),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, Wrap: fluidui.Wrap, Margin: fluidui.Edges{Top: 2}},
			growButton(focus, 1), growButton(duplicate, 1), growButton(deleteButton, 1)).ID("inspector-actions"),
		divider("inspector-divider"),
		fluidui.Text("SHORTCUTS").ID("shortcuts-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		sideCard("shortcuts-card",
			shortcut("Wheel", "Zoom around pointer"),
			shortcut("Drag", "Pan the background"),
			shortcut("Drag node", "Move a card"),
			shortcut("Drag handle", "Connect steps"),
			shortcut("Shift drag", "Marquee select"),
			shortcut("Double click", "Focus a node"),
			shortcut("Delete", "Remove selection"),
			shortcut("Ctrl S / O", "Save / load JSON"),
		),
	).ID("inspector-content")
	scroll := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, content).ID("inspector-scroll").
		WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0)})
	inspector := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(272), NoShrink: true}, scroll).ID("inspector")
	inspector.Widget.Paint = paintSidebar
	return inspector
}

func (s *studio) footer() fluidui.Element {
	status := fluidui.NewText("Ready", fluidui.TextProps{Size: 12, Weight: 500}).ID("status").
		WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(18)})
	s.status = status.Widget
	counts := fluidui.Text("0 nodes · 0 edges").ID("counts").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	s.counts = counts.Widget
	footer := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 12, AlignItems: fluidui.AlignCenter, NoShrink: true,
		Height: fluidui.Px(32), Padding: fluidui.Edges{Left: 18, Right: 18},
	}, status, counts, fluidui.Text("Ctrl+S save · Ctrl+O load").ID("footer-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})).ID("footer")
	footer.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, r.Theme.Card)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: 1}, 0, r.Theme.Border)
	}
	return footer
}

func (s *studio) addStep(key string) error {
	kind, ok := stepKindByKey(key)
	if !ok {
		return fmt.Errorf("unknown step type %q", key)
	}
	nodes, edges := s.flow.Nodes(), s.flow.Edges()
	id := s.uniqueNodeID(kind.Key)
	position := s.newNodePosition(len(nodes))
	node := newStepNode(kind, id, position)
	if err := s.flow.SetData(append(nodes, node), edges); err != nil {
		return err
	}
	s.flow.SelectNodes([]string{id})
	s.setDirty(true)
	s.refreshChrome()
	s.setStatus(fmt.Sprintf("Added %s · drag a handle to connect", kind.Name))
	s.invalidateFrame()
	return nil
}

func (s *studio) newNodePosition(index int) flow.XYPosition {
	width, height := s.flow.Root().Bounds.W, s.flow.Root().Bounds.H
	if width < 200 {
		width = 760
	}
	if height < 200 {
		height = 520
	}
	center := s.flow.Viewport().Inverse(flow.XYPosition{X: width / 2, Y: height / 2})
	column := float64((index%3)-1) * 205
	row := float64((index/3)%3) * 96
	return flow.XYPosition{X: center.X - 90 + column, Y: center.Y - 34 + row}
}

func (s *studio) uniqueNodeID(prefix string) string {
	for {
		s.addCounter++
		id := fmt.Sprintf("%s-%d", prefix, s.addCounter)
		if _, ok := flow.NodeByID(s.flow.Nodes(), id); !ok {
			return id
		}
	}
}

func (s *studio) updateSelectedNode(update func(*flow.Node)) error {
	if s.selected == "" {
		return fmt.Errorf("no node selected")
	}
	nodes := s.flow.Nodes()
	found := false
	for i := range nodes {
		if nodes[i].ID != s.selected {
			continue
		}
		update(&nodes[i])
		found = true
		break
	}
	if !found {
		return fmt.Errorf("node %q is missing", s.selected)
	}
	if err := s.flow.SetNodes(nodes); err != nil {
		return err
	}
	for _, node := range nodes {
		if node.ID == s.selected {
			s.nodeName.Text = flow.NodeLabel(node)
			s.nodeMeta.Text = fmt.Sprintf("%s · %.0f, %.0f", node.Type, node.Position.X, node.Position.Y)
			break
		}
	}
	s.setDirty(true)
	s.refreshChrome()
	s.invalidateFrame()
	return nil
}

func (s *studio) duplicateSelected() error {
	if s.selected == "" {
		return fmt.Errorf("no node selected")
	}
	node, ok := flow.NodeByID(s.flow.Nodes(), s.selected)
	if !ok {
		return fmt.Errorf("node %q is missing", s.selected)
	}
	copyNode := node
	copyNode.ID = s.uniqueNodeID(node.Type)
	copyNode.Position.X += 28
	copyNode.Position.Y += 28
	copyNode.Selected = false
	copyNode.Data = nodeData(node)
	copyNode.Handles = append([]flow.Handle(nil), node.Handles...)
	if err := s.flow.SetData(append(s.flow.Nodes(), copyNode), s.flow.Edges()); err != nil {
		return err
	}
	s.flow.SelectNodes([]string{copyNode.ID})
	s.setDirty(true)
	s.refreshChrome()
	s.setStatus("Duplicated " + flow.NodeLabel(copyNode))
	s.invalidateFrame()
	return nil
}

func (s *studio) deleteSelected() {
	state := s.flow.State()
	if len(state.SelectedNodes) == 0 && len(state.SelectedEdges) == 0 {
		s.setStatus("Select a node or edge first")
		return
	}
	s.flow.DeleteSelected()
	s.setDirty(true)
	s.refreshChrome()
	s.setStatus("Deleted selection")
	s.invalidateFrame()
}

func (s *studio) selectNode(id string) {
	s.flow.SelectNodes([]string{id})
	s.syncInspector(s.flow.Nodes(), s.flow.Edges())
}

func (s *studio) focusNode(id string) {
	node, ok := flow.NodeByID(s.flow.Nodes(), id)
	if !ok {
		return
	}
	root := s.flow.Root().Bounds
	width, height := root.W, root.H
	if width <= 0 || height <= 0 {
		return
	}
	viewport := s.flow.Viewport()
	zoom := viewport.Zoom
	if zoom < 1.1 {
		zoom = 1.1
	}
	size := flow.Dimensions{Width: 180, Height: 68}
	centerX := node.Position.X + size.Width/2
	centerY := node.Position.Y + size.Height/2
	s.flow.SetViewport(flow.Viewport{X: width/2 - centerX*zoom, Y: height/2 - centerY*zoom, Zoom: zoom})
	s.setStatus("Focused " + flow.NodeLabel(node))
}

func (s *studio) fitView() {
	if s.fitNow() {
		s.setStatus("Fitted workflow to the canvas")
		return
	}
	s.flow.FitView()
	s.setStatus("Fitted workflow to the canvas")
	s.invalidateFrame()
}

// fitNow fits immediately when layout bounds are available. The canvas's
// deferred FitView remains the fallback before first layout.
func (s *studio) fitNow() bool {
	root := s.flow.Root().Bounds
	nodes := s.flow.Nodes()
	if root.W <= 0 || root.H <= 0 || len(nodes) == 0 {
		return false
	}
	bounds := flow.GetNodesBounds(nodes, flow.Dimensions{Width: 180, Height: 68})
	viewport := flow.GetViewportForBounds(bounds, root.W, root.H, minFlowZoom, maxFlowZoom, fitPadding)
	s.flow.SetViewport(viewport)
	return true
}

func (s *studio) resetWorkflow() {
	nodes, edges := sampleWorkflow()
	if err := s.flow.SetData(nodes, edges); err != nil {
		s.setStatus("Reset: " + err.Error())
		return
	}
	s.flow.SelectNodes(nil)
	s.flow.SelectEdges(nil)
	if !s.fitNow() {
		s.flow.FitView()
	}
	s.title = defaultTitle
	if s.canvasTitle != nil {
		s.canvasTitle.Text = defaultTitle
	}
	s.setDirty(true)
	s.refreshChrome()
	s.syncInspector(s.flow.Nodes(), s.flow.Edges())
	s.invalidateFrame()
}

func (s *studio) syncInspector(nodes []flow.Node, edges []flow.Edge) {
	ids := flow.SelectedNodeIDs(nodes)
	selected := ""
	if len(ids) > 0 {
		selected = ids[0]
	}
	s.selected = selected
	var node flow.Node
	if selected != "" {
		node, _ = flow.NodeByID(nodes, selected)
	}
	hasSelection := selected != ""
	if !hasSelection {
		s.nodeName.Text = "No node selected"
		s.nodeMeta.Text = "Click a node to inspect its card"
		s.titleInput.Text = ""
		s.descInput.Text = ""
		s.badgeInput.Text = ""
		s.iconSelect.Choice = ""
		s.accentSelect.Choice = ""
	} else {
		data := nodeData(node)
		s.nodeName.Text = flow.NodeLabel(node)
		s.nodeMeta.Text = fmt.Sprintf("%s · %.0f, %.0f", node.Type, node.Position.X, node.Position.Y)
		if len(ids) > 1 {
			s.nodeMeta.Text = fmt.Sprintf("%d selected · showing %s", len(ids), flow.NodeLabel(node))
		}
		s.titleInput.Text = data.Label
		s.descInput.Text = data.Description
		s.badgeInput.Text = data.Badge
		s.iconSelect.Choice = data.Icon
		s.accentSelect.Choice = accentName(data.Accent)
	}
	for _, widget := range []*fluidui.Widget{s.titleInput, s.descInput, s.badgeInput, s.iconSelect, s.accentSelect} {
		widget.Disabled = !hasSelection
	}
	s.deleteButton.Disabled = !hasSelection && len(flow.SelectedEdgeIDs(edges)) == 0
	s.duplicateButton.Disabled = !hasSelection
	s.focusButton.Disabled = !hasSelection
	s.refreshChrome()
	s.invalidateFrame()
}

func (s *studio) refreshChrome() {
	if s.flow == nil {
		return
	}
	state := s.flow.State()
	if s.counts != nil {
		s.counts.Text = fmt.Sprintf("%d nodes · %d edges", state.Nodes, state.Edges)
	}
	if s.zoomLabel != nil {
		s.zoomLabel.Text = fmt.Sprintf("%.0f%%", state.Viewport.Zoom*100)
	}
}

func (s *studio) updateZoom(viewport flow.Viewport) {
	if s.zoomLabel != nil {
		s.zoomLabel.Text = fmt.Sprintf("%.0f%%", viewport.Zoom*100)
	}
	s.invalidateFrame()
}

func (s *studio) setDirty(dirty bool) {
	s.dirty = dirty
	if s.saveState == nil {
		return
	}
	if dirty {
		s.saveState.Text = "Unsaved changes"
		return
	}
	s.saveState.Text = "Saved"
}

func (s *studio) setStatus(message string) {
	if s.status != nil {
		s.status.Text = message
	}
	s.invalidateFrame()
}

func (s *studio) invalidateFrame() {
	if s.invalidate != nil {
		s.invalidate()
	}
}

func (s *studio) setPath(path string) {
	s.path = path
}

func (s *studio) setDark(dark bool) {
	s.dark = dark
	if s.themeLabel != nil {
		s.themeLabel.Text = themeName(dark)
	}
	if w, ok := s.ui.Lookup("theme"); ok {
		w.Checked = dark
	}
	if s.onTheme != nil {
		s.onTheme(dark)
	}
	s.setStatus("Theme: " + themeName(dark))
}

func (s *studio) saveWorkflow() error {
	state := s.flow.State()
	document := newWorkflowDocument(s.title, s.dark, s.flow.Nodes(), s.flow.Edges(),
		state.Viewport, state.SelectedNodes, state.SelectedEdges)
	if err := saveWorkflowFile(s.path, document); err != nil {
		return err
	}
	s.setDirty(false)
	if s.saveState != nil {
		s.saveState.Text = "Saved · " + filepath.Base(s.path)
	}
	s.setStatus(fmt.Sprintf("Saved %d nodes, %d edges to %s", len(document.Nodes), len(document.Edges), s.path))
	s.invalidateFrame()
	return nil
}

func (s *studio) saveFromUI() {
	if err := s.saveWorkflow(); err != nil {
		s.setStatus("Save failed: " + err.Error())
	}
}

func (s *studio) loadWorkflow() error {
	document, err := loadWorkflowFile(s.path)
	if err != nil {
		return err
	}
	nodes, edges, err := document.graph()
	if err != nil {
		return err
	}
	if err := s.flow.SetData(nodes, edges); err != nil {
		return err
	}
	s.flow.SelectNodes(document.SelectedNodes)
	s.flow.SelectEdges(document.SelectedEdges)
	if document.Viewport.Zoom <= 0 {
		s.flow.FitView()
	} else {
		s.flow.SetViewport(document.Viewport)
	}
	if document.Title != "" && document.Title != s.title {
		s.title = document.Title
		if s.canvasTitle != nil {
			s.canvasTitle.Text = document.Title
		}
	}
	if document.Theme == "dark" && !s.dark {
		s.setDark(true)
	} else if document.Theme == "light" && s.dark {
		s.setDark(false)
	}
	s.setDirty(false)
	if s.saveState != nil {
		s.saveState.Text = "Loaded · " + filepath.Base(s.path)
	}
	s.syncInspector(s.flow.Nodes(), s.flow.Edges())
	s.refreshChrome()
	s.setStatus(fmt.Sprintf("Loaded %d nodes, %d edges from %s", len(nodes), len(edges), s.path))
	s.invalidateFrame()
	return nil
}

func (s *studio) loadFromUI() {
	if err := s.loadWorkflow(); err != nil {
		s.setStatus("Load failed: " + err.Error())
	}
}

func (s *studio) exportHTML() error {
	theme := flow.LightHTMLTheme()
	if s.dark {
		theme = flow.DarkHTMLTheme()
	}
	state := s.flow.State()
	document := flow.HTML(s.flow.Nodes(), s.flow.Edges(), flow.HTMLOptions{
		Width: 1440, Height: 900, Theme: theme, Title: s.title,
		Viewport: state.Viewport, Background: "dots",
		ShowControls: true, ShowMinimap: true, ShowHandles: true, Animated: true,
	})
	path := htmlExportPath(s.path)
	if err := writeFileAtomic(path, []byte(document), 0o644); err != nil {
		return err
	}
	s.setStatus("Exported static HTML to " + path)
	s.invalidateFrame()
	return nil
}

func (s *studio) exportFromUI() {
	if err := s.exportHTML(); err != nil {
		s.setStatus("Export failed: " + err.Error())
	}
}

func (s *studio) onKey(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	if !modifiers.Control && !modifiers.Meta {
		return false
	}
	switch key {
	case fluidui.KeyS:
		s.saveFromUI()
		return true
	case fluidui.KeyO:
		s.loadFromUI()
		return true
	case fluidui.KeyE:
		s.exportFromUI()
		return true
	}
	return false
}

func htmlExportPath(path string) string {
	base := strings.TrimSuffix(path, filepath.Ext(path))
	if strings.TrimSpace(base) == "" {
		base = strings.TrimSuffix(defaultSavePath, filepath.Ext(defaultSavePath))
	}
	return base + ".html"
}

func accentName(value color.NRGBA) string {
	for _, choice := range accentChoices {
		if choice.Color == value {
			return choice.Name
		}
	}
	return "Blue"
}

func themeName(dark bool) string {
	if dark {
		return "Dark"
	}
	return "Light"
}

func sideCard(id string, children ...fluidui.Element) fluidui.Element {
	card := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(12), Width: fluidui.Percent(100)}, children...).ID(id)
	card.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 10, r.Theme.Card)
		r.Border(b, 10, 1, blend(r.Theme.Border, r.Theme.Background, .25))
	}
	return card
}

func paintSidebar(r *fluidui.Renderer, b fluidui.Rect) {
	r.FillVerticalGradient(b, 12, r.Theme.Card, blend(r.Theme.Card, r.Theme.Background, .4))
	r.Border(b, 12, 1, r.Theme.Border)
}

func paintBackdrop(r *fluidui.Renderer, b fluidui.Rect) {
	r.FillVerticalGradient(b, 0, r.Theme.Background, blend(r.Theme.Background, r.Theme.Card, .38))
}

func paintBrand(r *fluidui.Renderer, b fluidui.Rect) {
	t := r.Theme
	r.Fill(b, 9, t.Primary)
	ink := t.PrimaryForeground
	// Three graph nodes joined by two edges.
	nodes := []fluidui.Rect{
		{X: b.X + 7, Y: b.Y + 9, W: 8, H: 8},
		{X: b.X + 21, Y: b.Y + 6, W: 8, H: 8},
		{X: b.X + 15, Y: b.Y + 22, W: 8, H: 8},
	}
	r.Stroke([][2]float64{
		{b.X + 15, b.Y + 13}, {b.X + 21, b.Y + 10},
	}, 1.5, alpha(ink, 190))
	r.Stroke([][2]float64{
		{b.X + 15, b.Y + 13}, {b.X + 19, b.Y + 22},
	}, 1.5, alpha(ink, 190))
	for _, node := range nodes {
		r.Fill(node, 2.5, ink)
	}
}

func growButton(element fluidui.Element, grow float64) fluidui.Element {
	style := fluidui.FlexStyle{Height: fluidui.Px(30), NoShrink: true}
	if element.Widget.Flex != nil {
		style = *element.Widget.Flex
	}
	style.Grow = grow
	return element.WithFlex(style)
}

func field(id, label string, control fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4}, fluidui.Text(label).ID(id+"::label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), control).ID(id)
}

func shortcut(key, description string) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter, NoShrink: true},
		fluidui.NewText(key, fluidui.TextProps{Size: 10, Weight: 600}).ID("shortcut-"+strings.ReplaceAll(strings.ToLower(key), " ", "-")+"::key").
			WithFlex(fluidui.FlexStyle{Width: fluidui.Px(68), NoShrink: true}),
		fluidui.Text(description).ID("shortcut-"+strings.ReplaceAll(strings.ToLower(key), " ", "-")+"::description").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).
			WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}),
	).ID("shortcut-" + strings.ReplaceAll(strings.ToLower(key), " ", "-"))
}

func divider(id string) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H/2, W: b.W, H: 1}, 0, r.Theme.Border)
	}).ID(id).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(1), NoShrink: true})
}

func blend(a, b color.NRGBA, t float64) color.NRGBA {
	t = max(0, min(1, t))
	mix := func(x, y uint8) uint8 {
		return uint8(float64(x)*(1-t) + float64(y)*t + .5)
	}
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: mix(a.A, b.A)}
}

func alpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}

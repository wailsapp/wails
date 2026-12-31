package flow

import (
	"fmt"
	hp "html"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/segmenter"
)

// HTMLTheme is the appearance of the standalone HTML renderer. It intentionally
// uses plain CSS values so the same document can be rendered by ASMR, a browser
// or a screenshot tool.
type HTMLTheme struct {
	Background, Grid, GridStrong   color.NRGBA
	Node, NodeBorder, NodeText     color.NRGBA
	NodeMuted, NodeAccent          color.NRGBA
	Edge, EdgeSelected             color.NRGBA
	EdgeLabel, EdgeLabelBackground color.NRGBA
	Selection                      color.NRGBA
	Minimap, MinimapBorder         color.NRGBA
	MinimapMask, MinimapNode       color.NRGBA
	Control, ControlBorder         color.NRGBA
	ControlText                    color.NRGBA
	FontSize, NodeRadius, Radius   float64
	EdgeWidth                      float64
	FontFamily                     string
}

// DarkHTMLTheme is a React Flow-like dark palette matching FluidUI's navy.
func DarkHTMLTheme() HTMLTheme {
	return HTMLTheme{
		Background:          color.NRGBA{R: 31, G: 43, B: 70, A: 255},
		Grid:                color.NRGBA{R: 71, G: 93, B: 139, A: 255},
		GridStrong:          color.NRGBA{R: 103, G: 128, B: 178, A: 255},
		Node:                color.NRGBA{R: 37, G: 51, B: 83, A: 255},
		NodeBorder:          color.NRGBA{R: 71, G: 93, B: 139, A: 255},
		NodeText:            color.NRGBA{R: 244, G: 246, B: 251, A: 255},
		NodeMuted:           color.NRGBA{R: 170, G: 182, B: 212, A: 255},
		NodeAccent:          color.NRGBA{R: 74, G: 93, B: 240, A: 255},
		Edge:                color.NRGBA{R: 122, G: 142, B: 184, A: 255},
		EdgeSelected:        color.NRGBA{R: 142, G: 162, B: 255, A: 255},
		EdgeLabel:           color.NRGBA{R: 244, G: 246, B: 251, A: 255},
		EdgeLabelBackground: color.NRGBA{R: 37, G: 51, B: 83, A: 245},
		Selection:           color.NRGBA{R: 142, G: 162, B: 255, A: 255},
		Minimap:             color.NRGBA{R: 26, G: 37, B: 61, A: 235},
		MinimapBorder:       color.NRGBA{R: 71, G: 93, B: 139, A: 255},
		MinimapMask:         color.NRGBA{R: 74, G: 93, B: 240, A: 40},
		MinimapNode:         color.NRGBA{R: 122, G: 142, B: 184, A: 255},
		Control:             color.NRGBA{R: 37, G: 51, B: 83, A: 245},
		ControlBorder:       color.NRGBA{R: 71, G: 93, B: 139, A: 255},
		ControlText:         color.NRGBA{R: 244, G: 246, B: 251, A: 255},
		FontSize:            13, NodeRadius: 10, Radius: 8, EdgeWidth: 1.6,
		FontFamily: "Manrope, Inter, sans-serif",
	}
}

// LightHTMLTheme is the warm-cream FluidUI light palette.
func LightHTMLTheme() HTMLTheme {
	return HTMLTheme{
		Background:          color.NRGBA{R: 243, G: 239, B: 232, A: 255},
		Grid:                color.NRGBA{R: 225, G: 216, B: 201, A: 255},
		GridStrong:          color.NRGBA{R: 209, G: 197, B: 177, A: 255},
		Node:                color.NRGBA{R: 255, G: 253, B: 250, A: 255},
		NodeBorder:          color.NRGBA{R: 225, G: 216, B: 201, A: 255},
		NodeText:            color.NRGBA{R: 43, G: 39, B: 35, A: 255},
		NodeMuted:           color.NRGBA{R: 118, G: 111, B: 100, A: 255},
		NodeAccent:          color.NRGBA{R: 184, G: 134, B: 43, A: 255},
		Edge:                color.NRGBA{R: 167, G: 155, B: 136, A: 255},
		EdgeSelected:        color.NRGBA{R: 184, G: 134, B: 43, A: 255},
		EdgeLabel:           color.NRGBA{R: 43, G: 39, B: 35, A: 255},
		EdgeLabelBackground: color.NRGBA{R: 255, G: 253, B: 250, A: 245},
		Selection:           color.NRGBA{R: 184, G: 134, B: 43, A: 255},
		Minimap:             color.NRGBA{R: 255, G: 253, B: 250, A: 242},
		MinimapBorder:       color.NRGBA{R: 225, G: 216, B: 201, A: 255},
		MinimapMask:         color.NRGBA{R: 184, G: 134, B: 43, A: 36},
		MinimapNode:         color.NRGBA{R: 198, G: 185, B: 165, A: 255},
		Control:             color.NRGBA{R: 255, G: 253, B: 250, A: 245},
		ControlBorder:       color.NRGBA{R: 225, G: 216, B: 201, A: 255},
		ControlText:         color.NRGBA{R: 43, G: 39, B: 35, A: 255},
		FontSize:            13, NodeRadius: 10, Radius: 8, EdgeWidth: 1.6,
		FontFamily: "Manrope, Inter, sans-serif",
	}
}

// HTMLOptions configures the standalone HTML/SVG document.
type HTMLOptions struct {
	Width, Height int
	Theme         HTMLTheme
	// Viewport is the initial view. A zero Zoom fits every node.
	Viewport     Viewport
	FitPadding   float64
	Background   string // "dots" (default), "lines" or "none"
	ShowControls bool
	ShowMinimap  bool
	ShowHandles  bool
	Animated     bool
	Title        string
	// NodeDimensions supplies defaults for nodes whose Width/Height are zero.
	NodeDimensions Dimensions
}

// HTML renders the graph as a standalone HTML document with absolutely
// positioned nodes and SVG edges. The markup uses only the subset of CSS that
// ASMR implements: absolute positioning, transforms, borders, radii, flexbox
// text boxes, SVG paths and triangles.
func HTML(nodes []Node, edges []Edge, options HTMLOptions) string {
	if options.Width <= 0 {
		options.Width = 1200
	}
	if options.Height <= 0 {
		options.Height = 800
	}
	if options.Theme.FontSize <= 0 {
		options.Theme = DarkHTMLTheme()
	}
	theme := options.Theme
	defaults := options.NodeDimensions
	if defaults.Width <= 0 || defaults.Height <= 0 {
		defaults = Dimensions{Width: DefaultNodeWidth, Height: DefaultNodeHeight}
	}
	background := options.Background
	if background == "" {
		background = "dots"
	}
	title := options.Title
	if title == "" {
		title = "React Flow Go"
	}

	bounds := GetNodesBounds(nodes, defaults)
	for _, edge := range edges {
		geometry, ok := BuildEdgeGeometry(edge, nodes, EdgeGeometryOptions{
			NodeDimensions: defaults, DefaultEdgeType: EdgeDefault,
			BorderRadius: DefaultBorderRadius, Offset: DefaultEdgeOffset,
		})
		if ok {
			bounds = bounds.Union(geometry.Bounds)
		}
	}
	if bounds.Empty() {
		bounds = Rect{X: 0, Y: 0, Width: 1, Height: 1}
	}
	baseX := math.Floor(bounds.X) - 40
	baseY := math.Floor(bounds.Y) - 40
	viewport := options.Viewport
	if viewport.Zoom <= 0 || !finite(viewport.Zoom) {
		viewport = GetViewportForBounds(bounds, float64(options.Width), float64(options.Height),
			DefaultMinZoom, DefaultMaxZoom, options.FitPadding)
	}
	viewport = viewport.Normalize(DefaultMinZoom, DefaultMaxZoom)
	// The document rebases graph coordinates by (baseX, baseY) so the SVG's
	// origin is usable even when nodes have negative coordinates.
	shifted := make([]Node, len(nodes))
	for i, node := range nodes {
		shifted[i] = node
		shifted[i].Position.X -= baseX
		shifted[i].Position.Y -= baseY
	}
	// screen = world*zoom + viewport. Content coordinates subtract base, so
	// the adjusted translation adds base*zoom back.
	vx := viewport.X + baseX*viewport.Zoom
	vy := viewport.Y + baseY*viewport.Zoom

	var b strings.Builder
	b.WriteString("<!doctype html>\n<html><head><meta charset=\"utf-8\"><title>")
	b.WriteString(hp.EscapeString(title))
	b.WriteString("</title><style>")
	b.WriteString(htmlCSS(theme))
	b.WriteString("</style></head><body><div class=\"rf-root\" style=\"width:")
	b.WriteString(strconv.Itoa(options.Width))
	b.WriteString("px;height:")
	b.WriteString(strconv.Itoa(options.Height))
	b.WriteString("px;background:")
	b.WriteString(cssColor(theme.Background))
	b.WriteString("\">")
	b.WriteString(htmlGrid(options.Width, options.Height, viewport, theme, background))
	b.WriteString(htmlControls(options, theme))
	b.WriteString(htmlMinimap(nodes, defaults, viewport, options, theme))
	b.WriteString("<div class=\"rf-viewport\" style=\"position:absolute;left:0;top:0;width:100%;height:100%;transform:translate(")
	b.WriteString(cssNumber(vx))
	b.WriteString("px,")
	b.WriteString(cssNumber(vy))
	b.WriteString("px) scale(")
	b.WriteString(cssNumber(viewport.Zoom))
	b.WriteString(");transform-origin:0 0;\">")
	b.WriteString(htmlEdges(edges, shifted, defaults, theme, options.Animated))
	b.WriteString(htmlEdgeLabels(edges, shifted, defaults, theme))
	b.WriteString(htmlNodes(shifted, defaults, theme))
	if options.ShowHandles {
		b.WriteString(htmlHandles(shifted, defaults, theme))
	}
	b.WriteString("</div>")
	b.WriteString("<div class=\"rf-attribution\" style=\"position:absolute;right:10px;top:6px;color:")
	b.WriteString(cssColor(theme.NodeMuted))
	b.WriteString(";font:10px ")
	b.WriteString(theme.FontFamily)
	b.WriteString(";opacity:.75\">Go port of React Flow</div>")
	b.WriteString("</div></body></html>")
	return b.String()
}

func htmlCSS(theme HTMLTheme) string {
	font := theme.FontFamily
	if font == "" {
		font = "sans-serif"
	}
	return fmt.Sprintf(`html,body{margin:0;padding:0;overflow:hidden;font-family:%s;font-size:%gpx}
.rf-root{position:relative;overflow:hidden;box-sizing:border-box}
.rf-node{position:absolute;box-sizing:border-box;overflow:hidden;border-radius:%gpx;background:%s;border:1px solid %s;color:%s;box-shadow:0 2px 8px rgba(0,0,0,.16)}
.rf-node.rf-selected{border-color:%s;box-shadow:0 0 0 2px %s}
.rf-node-bar{position:absolute;left:0;top:0;bottom:0;width:3px;background:%s}
.rf-node-icon{position:absolute;left:12px;top:50%%;width:26px;height:26px;margin-top:-13px;border-radius:8px;background:%s;color:%s;font-size:12px;line-height:26px;text-align:center;font-weight:700}
.rf-node-body{position:absolute;left:14px;right:12px;top:10px;bottom:8px}
.rf-node-body.rf-has-icon{left:50px}
.rf-node-title{font-size:%gpx;line-height:18px;font-weight:600;overflow:hidden;white-space:nowrap;text-overflow:ellipsis}
.rf-node-desc{font-size:%gpx;line-height:15px;color:%s;overflow:hidden;white-space:nowrap;text-overflow:ellipsis;margin-top:2px}
.rf-node-badge{position:absolute;right:9px;top:9px;font-size:9px;line-height:14px;padding:0 5px;border-radius:6px;background:%s;color:%s;font-weight:600}
.rf-edge{fill:none;stroke-linecap:round;stroke-linejoin:round}
.rf-edge-label{position:absolute;transform:translate(-50%%,-50%%);padding:2px 6px;border-radius:5px;font-size:10px;line-height:13px;white-space:nowrap;background:%s;color:%s;border:1px solid %s}
.rf-handle{position:absolute;width:9px;height:9px;margin-left:-5px;margin-top:-5px;border-radius:50%%;background:%s;border:2px solid %s;box-sizing:border-box}
.rf-text{font-family:%s}
`, font, theme.FontSize, theme.NodeRadius, cssColor(theme.Node), cssColor(theme.NodeBorder),
		cssColor(theme.NodeText), cssColor(theme.NodeAccent), cssColorWithAlpha(theme.NodeAccent, .28),
		cssColor(theme.NodeAccent), cssColorWithAlpha(theme.NodeAccent, .22), cssColor(theme.NodeAccent),
		theme.FontSize, theme.FontSize-2, cssColor(theme.NodeMuted), cssColorWithAlpha(theme.NodeAccent, .2),
		cssColor(theme.NodeAccent), cssColor(theme.EdgeLabelBackground), cssColor(theme.EdgeLabel),
		cssColor(theme.NodeBorder), cssColor(theme.NodeAccent), cssColor(theme.Node), font)
}

func htmlEdgeColor(style EdgeStyle, fallback color.NRGBA) color.NRGBA {
	if style.Color.A != 0 {
		return style.Color
	}
	return fallback
}

func htmlEdges(edges []Edge, nodes []Node, defaults Dimensions, theme HTMLTheme, animated bool) string {
	var b strings.Builder
	b.WriteString("<svg class=\"rf-edges\" style=\"position:absolute;left:0;top:0;overflow:visible\" width=\"100%\" height=\"100%\">")
	for _, edge := range edges {
		geometry, ok := BuildEdgeGeometry(edge, nodes, EdgeGeometryOptions{
			NodeDimensions: defaults, DefaultEdgeType: EdgeDefault,
			BorderRadius: DefaultBorderRadius, Offset: DefaultEdgeOffset,
		})
		if !ok {
			continue
		}
		style := geometry.Style
		ink := htmlEdgeColor(style, theme.Edge)
		if edge.Selected {
			ink = theme.EdgeSelected
		}
		width := style.Width
		if width <= 0 {
			width = theme.EdgeWidth
		}
		var dash string
		if edge.Animated && animated {
			dash = " stroke-dasharray=\"6 5\" class=\"rf-edge rf-animated\""
		} else if len(style.Dash) > 0 {
			parts := make([]string, len(style.Dash))
			for i, d := range style.Dash {
				parts[i] = strconv.FormatFloat(d, 'f', -1, 64)
			}
			dash = " stroke-dasharray=\"" + strings.Join(parts, " ") + "\" class=\"rf-edge\""
		} else {
			dash = " class=\"rf-edge\""
		}
		b.WriteString("<path")
		b.WriteString(dash)
		b.WriteString(" d=\"")
		b.WriteString(hp.EscapeString(svgPolyline(geometry.Path.Points)))
		b.WriteString("\" stroke=\"")
		b.WriteString(cssColor(ink))
		b.WriteString("\" stroke-width=\"")
		b.WriteString(cssNumber(width))
		b.WriteString("\" opacity=\"")
		b.WriteString(cssNumber(style.Opacity))
		b.WriteString("\"/>")
		if geometry.MarkerEnd == MarkerArrow || geometry.MarkerEnd == MarkerArrowClosed {
			writeHTMLArrow(&b, geometry.Target, geometry.EndDirection(), ink, width, geometry.MarkerEnd == MarkerArrowClosed)
		}
		if geometry.MarkerStart == MarkerArrow || geometry.MarkerStart == MarkerArrowClosed {
			start := geometry.Source
			direction := XYPosition{X: -geometry.StartDirection().X, Y: -geometry.StartDirection().Y}
			writeHTMLArrow(&b, start, direction, ink, width, geometry.MarkerStart == MarkerArrowClosed)
		}
	}
	b.WriteString("</svg>")
	return b.String()
}

func svgPolyline(points []XYPosition) string {
	if len(points) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("M")
	b.WriteString(cssNumber(points[0].X))
	b.WriteString(" ")
	b.WriteString(cssNumber(points[0].Y))
	for _, point := range points[1:] {
		b.WriteString("L")
		b.WriteString(cssNumber(point.X))
		b.WriteString(" ")
		b.WriteString(cssNumber(point.Y))
	}
	return b.String()
}

func htmlEdgeLabels(edges []Edge, nodes []Node, defaults Dimensions, theme HTMLTheme) string {
	var b strings.Builder
	for _, edge := range edges {
		if edge.Label == "" || edge.Hidden {
			continue
		}
		geometry, ok := BuildEdgeGeometry(edge, nodes, EdgeGeometryOptions{
			NodeDimensions: defaults, DefaultEdgeType: EdgeDefault,
			BorderRadius: DefaultBorderRadius, Offset: DefaultEdgeOffset,
		})
		if !ok {
			continue
		}
		label := geometry.LabelPoint()
		style := geometry.Style
		background := style.LabelBackground
		if background.A == 0 {
			background = theme.EdgeLabelBackground
		}
		ink := style.LabelColor
		if ink.A == 0 {
			ink = theme.EdgeLabel
		}
		b.WriteString("<div id=\"rf-edge-label-")
		b.WriteString(safeHTMLID(edge.ID))
		b.WriteString("\" data-edge-id=\"")
		b.WriteString(hp.EscapeString(edge.ID))
		b.WriteString("\" class=\"rf-edge-label\" style=\"left:")
		b.WriteString(cssNumber(label.X))
		b.WriteString("px;top:")
		b.WriteString(cssNumber(label.Y))
		b.WriteString("px;background:")
		b.WriteString(cssColor(background))
		b.WriteString(";color:")
		b.WriteString(cssColor(ink))
		b.WriteString(";border-color:")
		b.WriteString(cssColor(theme.NodeBorder))
		b.WriteString("\">")
		b.WriteString(hp.EscapeString(edge.Label))
		b.WriteString("</div>")
	}
	return b.String()
}

func writeHTMLArrow(b *strings.Builder, tip, direction XYPosition, ink color.NRGBA, width float64, closed bool) {
	arrow := Arrow(tip, direction, 10+width*2, 7+width*2)
	// ASMR's SVG path renderer is the reliable primitive for filled triangle
	// markers; polygon fill is not consistently rasterised by the HTML engine.
	if closed {
		b.WriteString("<path class=\"rf-arrow\" d=\"M")
		b.WriteString(cssNumber(arrow[0].X))
		b.WriteString(" ")
		b.WriteString(cssNumber(arrow[0].Y))
		for _, point := range arrow[1:] {
			b.WriteString("L")
			b.WriteString(cssNumber(point.X))
			b.WriteString(" ")
			b.WriteString(cssNumber(point.Y))
		}
		b.WriteString("Z\" fill=\"")
		b.WriteString(cssColor(ink))
		b.WriteString("\" stroke=\"")
		b.WriteString(cssColor(ink))
		b.WriteString("\" stroke-width=\"")
		b.WriteString(cssNumber(width))
		b.WriteString("\"/>")
		return
	}
	for _, point := range arrow[1:] {
		b.WriteString("<path class=\"rf-arrow\" d=\"M")
		b.WriteString(cssNumber(arrow[0].X))
		b.WriteString(" ")
		b.WriteString(cssNumber(arrow[0].Y))
		b.WriteString("L")
		b.WriteString(cssNumber(point.X))
		b.WriteString(" ")
		b.WriteString(cssNumber(point.Y))
		b.WriteString("\" fill=\"none\" stroke=\"")
		b.WriteString(cssColor(ink))
		b.WriteString("\" stroke-width=\"")
		b.WriteString(cssNumber(width))
		b.WriteString("\"/>")
	}
}

func htmlNodes(nodes []Node, defaults Dimensions, theme HTMLTheme) string {
	var b strings.Builder
	for _, node := range nodes {
		if node.Hidden {
			continue
		}
		size := node.Dimensions(defaults)
		accent := NodeAccent(node)
		if accent.A == 0 {
			accent = theme.NodeAccent
		}
		selected := ""
		if node.Selected {
			selected = " rf-selected"
		}
		b.WriteString("<div id=\"rf-node-")
		b.WriteString(safeHTMLID(node.ID))
		b.WriteString("\" data-node-id=\"")
		b.WriteString(hp.EscapeString(node.ID))
		b.WriteString("\" class=\"rf-node")
		b.WriteString(selected)
		b.WriteString("\" style=\"left:")
		b.WriteString(cssNumber(node.Position.X))
		b.WriteString("px;top:")
		b.WriteString(cssNumber(node.Position.Y))
		b.WriteString("px;width:")
		b.WriteString(cssNumber(size.Width))
		b.WriteString("px;height:")
		b.WriteString(cssNumber(size.Height))
		b.WriteString("px;\">")
		b.WriteString("<div class=\"rf-node-bar\" style=\"background:")
		b.WriteString(cssColor(accent))
		b.WriteString("\"></div>")
		label := NodeLabel(node)
		description := NodeDescription(node)
		icon := NodeIcon(node)
		bodyClass := "rf-node-body"
		if icon != "" {
			bodyClass += " rf-has-icon"
			b.WriteString("<div class=\"rf-node-icon\" style=\"background:")
			b.WriteString(cssColorWithAlpha(accent, .2))
			b.WriteString(";color:")
			b.WriteString(cssColor(accent))
			b.WriteString("\">")
			b.WriteString(hp.EscapeString(initial(icon)))
			b.WriteString("</div>")
		}
		b.WriteString("<div class=\"")
		b.WriteString(bodyClass)
		b.WriteString("\"><div class=\"rf-node-title\">")
		b.WriteString(hp.EscapeString(label))
		b.WriteString("</div>")
		if description != "" {
			b.WriteString("<div class=\"rf-node-desc\">")
			b.WriteString(hp.EscapeString(description))
			b.WriteString("</div>")
		}
		b.WriteString("</div>")
		if badge := NodeBadge(node); badge != "" {
			b.WriteString("<div class=\"rf-node-badge\" style=\"background:")
			b.WriteString(cssColorWithAlpha(accent, .2))
			b.WriteString(";color:")
			b.WriteString(cssColor(accent))
			b.WriteString("\">")
			b.WriteString(hp.EscapeString(badge))
			b.WriteString("</div>")
		}
		b.WriteString("</div>")
	}
	return b.String()
}

func htmlHandles(nodes []Node, defaults Dimensions, theme HTMLTheme) string {
	var b strings.Builder
	for _, node := range nodes {
		if node.Hidden {
			continue
		}
		for _, handle := range NodeHandles(node, defaults) {
			b.WriteString("<div class=\"rf-handle\" data-handle-id=\"")
			b.WriteString(hp.EscapeString(handle.ID))
			b.WriteString("\" data-handle-type=\"")
			b.WriteString(hp.EscapeString(string(handle.Type)))
			b.WriteString("\" style=\"left:")
			b.WriteString(cssNumber(handle.Point.X))
			b.WriteString("px;top:")
			b.WriteString(cssNumber(handle.Point.Y))
			b.WriteString("px\"></div>")
		}
	}
	return b.String()
}

func htmlGrid(width, height int, viewport Viewport, theme HTMLTheme, variant string) string {
	if variant == "none" || viewport.Zoom <= 0 {
		return ""
	}
	step := 24 * viewport.Zoom
	if step < 12 {
		step *= 2
	}
	if step > 96 {
		step /= 2
	}
	if step < 6 {
		return ""
	}
	var b strings.Builder
	b.WriteString("<div class=\"rf-grid\" style=\"position:absolute;left:0;top:0;width:100%;height:100%;overflow:hidden\">")
	if variant == "lines" {
		startX := math.Mod(viewport.X, step)
		if startX < 0 {
			startX += step
		}
		for x := startX; x < float64(width) && x >= 0; x += step {
			b.WriteString("<div style=\"position:absolute;left:")
			b.WriteString(cssNumber(x))
			b.WriteString("px;top:0;width:1px;height:100%;background:")
			b.WriteString(cssColor(theme.Grid))
			b.WriteString("\"></div>")
		}
		startY := math.Mod(viewport.Y, step)
		if startY < 0 {
			startY += step
		}
		for y := startY; y < float64(height) && y >= 0; y += step {
			b.WriteString("<div style=\"position:absolute;left:0;top:")
			b.WriteString(cssNumber(y))
			b.WriteString("px;width:100%;height:1px;background:")
			b.WriteString(cssColor(theme.Grid))
			b.WriteString("\"></div>")
		}
	} else {
		radius := math.Max(1, 1.2*viewport.Zoom)
		startX := math.Mod(viewport.X, step)
		if startX < 0 {
			startX += step
		}
		startY := math.Mod(viewport.Y, step)
		if startY < 0 {
			startY += step
		}
		count := 0
		for x := startX; x < float64(width) && count < 12000; x += step {
			for y := startY; y < float64(height) && count < 12000; y += step {
				b.WriteString("<div style=\"position:absolute;left:")
				b.WriteString(cssNumber(x - radius))
				b.WriteString("px;top:")
				b.WriteString(cssNumber(y - radius))
				b.WriteString("px;width:")
				b.WriteString(cssNumber(radius * 2))
				b.WriteString("px;height:")
				b.WriteString(cssNumber(radius * 2))
				b.WriteString("px;border-radius:50%;background:")
				b.WriteString(cssColor(theme.GridStrong))
				b.WriteString("\"></div>")
				count++
			}
		}
	}
	b.WriteString("</div>")
	return b.String()
}

func htmlControls(options HTMLOptions, theme HTMLTheme) string {
	if !options.ShowControls {
		return ""
	}
	var b strings.Builder
	b.WriteString("<div id=\"rf-controls\" class=\"rf-controls\" style=\"position:absolute;left:12px;bottom:12px;background:")
	b.WriteString(cssColor(theme.Control))
	b.WriteString(";border:1px solid ")
	b.WriteString(cssColor(theme.ControlBorder))
	b.WriteString(";border-radius:")
	b.WriteString(cssNumber(theme.Radius))
	b.WriteString("px;padding:4px\">")
	for _, glyph := range []string{"+", "-", "F"} {
		b.WriteString("<div style=\"display:inline-block;width:24px;height:24px;margin:2px;border-radius:6px;text-align:center;line-height:24px;font-size:14px;color:")
		b.WriteString(cssColor(theme.ControlText))
		b.WriteString(";background:")
		b.WriteString(cssColorWithAlpha(theme.ControlText, .07))
		b.WriteString("\">")
		b.WriteString(glyph)
		b.WriteString("</div>")
	}
	b.WriteString("</div>")
	return b.String()
}

func htmlMinimap(nodes []Node, defaults Dimensions, viewport Viewport, options HTMLOptions, theme HTMLTheme) string {
	if !options.ShowMinimap {
		return ""
	}
	width, height := 150.0, 100.0
	bounds := GetNodesBounds(nodes, defaults)
	if bounds.Empty() {
		return ""
	}
	scale := math.Min((width-12)/bounds.Width, (height-12)/bounds.Height)
	if scale <= 0 || !finite(scale) {
		scale = 1
	}
	offsetX := (width - bounds.Width*scale) / 2
	offsetY := (height - bounds.Height*scale) / 2
	var b strings.Builder
	b.WriteString("<div id=\"rf-minimap\" class=\"rf-minimap\" style=\"position:absolute;right:12px;bottom:12px;width:")
	b.WriteString(cssNumber(width))
	b.WriteString("px;height:")
	b.WriteString(cssNumber(height))
	b.WriteString("px;background:")
	b.WriteString(cssColor(theme.Minimap))
	b.WriteString(";border:1px solid ")
	b.WriteString(cssColor(theme.MinimapBorder))
	b.WriteString(";border-radius:")
	b.WriteString(cssNumber(theme.Radius))
	b.WriteString("px;overflow:hidden\">")
	for _, node := range nodes {
		if node.Hidden {
			continue
		}
		r := node.Rect(defaults)
		x := offsetX + (r.X-bounds.X)*scale
		y := offsetY + (r.Y-bounds.Y)*scale
		b.WriteString("<div style=\"position:absolute;left:")
		b.WriteString(cssNumber(x))
		b.WriteString("px;top:")
		b.WriteString(cssNumber(y))
		b.WriteString("px;width:")
		b.WriteString(cssNumber(math.Max(2, r.Width*scale)))
		b.WriteString("px;height:")
		b.WriteString(cssNumber(math.Max(2, r.Height*scale)))
		b.WriteString("px;border-radius:2px;background:")
		b.WriteString(cssColor(theme.MinimapNode))
		b.WriteString("\"></div>")
	}
	// The current viewport rectangle: inverse-map the screen rectangle.
	topLeft := viewport.Inverse(XYPosition{X: 0, Y: 0})
	bottomRight := viewport.Inverse(XYPosition{X: float64(options.Width), Y: float64(options.Height)})
	b.WriteString("<div style=\"position:absolute;left:")
	b.WriteString(cssNumber(offsetX + (topLeft.X-bounds.X)*scale))
	b.WriteString("px;top:")
	b.WriteString(cssNumber(offsetY + (topLeft.Y-bounds.Y)*scale))
	b.WriteString("px;width:")
	b.WriteString(cssNumber(math.Max(4, (bottomRight.X-topLeft.X)*scale)))
	b.WriteString("px;height:")
	b.WriteString(cssNumber(math.Max(4, (bottomRight.Y-topLeft.Y)*scale)))
	b.WriteString("px;border:1px solid ")
	b.WriteString(cssColor(theme.Selection))
	b.WriteString(";background:")
	b.WriteString(cssColor(theme.MinimapMask))
	b.WriteString("\"></div>")
	b.WriteString("</div>")
	return b.String()
}

func cssColor(c color.NRGBA) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("rgba(%d,%d,%d,%g)", c.R, c.G, c.B, float64(c.A)/255)
}

func cssColorWithAlpha(c color.NRGBA, alpha float64) string {
	a := math.Min(1, math.Max(0, alpha))
	return fmt.Sprintf("rgba(%d,%d,%d,%g)", c.R, c.G, c.B, a)
}

func cssNumber(v float64) string {
	if !finite(v) {
		return "0"
	}
	if math.Abs(v-math.Round(v)) < 1e-9 {
		return strconv.FormatFloat(math.Round(v), 'f', 0, 64)
	}
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func safeHTMLID(id string) string {
	var b strings.Builder
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	if b.Len() == 0 {
		return "node"
	}
	return b.String()
}

// initial is the first character of value, all the runes of it, upper-cased.
func initial(value string) string {
	var s segmenter.Segmenter
	s.Init([]rune(value))
	if it := s.GraphemeIterator(); it.Next() {
		return strings.ToUpper(string(it.Grapheme().Text))
	}
	return "?"
}

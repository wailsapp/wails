package fluidui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/skia"
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func transparent() color.NRGBA { return color.NRGBA{} }

func (r *Renderer) DialogOverlay(b Rect) {
	c := alpha(rgb(0), .5)
	r.Fill(b, 0, c)
}

func (r *Renderer) DialogContent(b Rect, title, description string) {
	r.largeShadow(b, r.Theme.Corner(RadiusLG))
	r.box(b, r.Theme.Corner(RadiusLG), r.Theme.Background, r.Theme.Border)
	r.dialogText(b, title, description)
}

func (r *Renderer) dialogText(b Rect, title, description string) {
	if title != "" {
		r.Text(Rect{b.X + 26, b.Y + 26, b.W - 50, 18}, title, 18, 600, r.Theme.Foreground, false)
	}
	if description != "" {
		r.Text(Rect{b.X + 26, b.Y + 52, b.W - 50, 20}, description, 14, 400, r.Theme.MutedForeground, false)
	}
}

func (r *Renderer) DialogClose(b Rect, s State) {
	if s.Focused {
		r.Border(b.Inset(-4), 4, 2, r.Theme.Ring)
	}
	opacity := .7
	if s.Hovered {
		opacity = 1
	}
	if amount := s.DisabledOpacity(0); amount < 1 {
		opacity = .35 + (opacity-.35)*amount
	}
	r.opacity(opacity, func() {
		r.svgLine(b.X, b.Y, 16, [][2]float64{{18, 6}, {6, 18}}, r.Theme.Foreground)
		r.svgLine(b.X, b.Y, 16, [][2]float64{{6, 6}, {18, 18}}, r.Theme.Foreground)
	})
}

func (r *Renderer) Popover(b Rect, title, description string) {
	r.mediumShadow(b, r.Theme.Corner(RadiusMD))
	r.box(b, r.Theme.Corner(RadiusMD), r.Theme.Popover, r.Theme.Border)
	r.popoverText(b, title, description)
}

func (r *Renderer) popoverText(b Rect, title, description string) {
	if title != "" {
		r.Text(Rect{b.X + 17, b.Y + 17, b.W - 34, 20}, title, 14, 500, r.Theme.PopoverForeground, false)
	}
	if description != "" {
		r.Text(Rect{b.X + 17, b.Y + 41, b.W - 34, 20}, description, 14, 400, r.Theme.MutedForeground, false)
	}
}

func (r *Renderer) tooltipBody(b Rect, text string) {
	r.tooltipSurface(b, r.Theme.Corner(RadiusMD))
	r.Text(Rect{b.X + 12, b.Y + 6, b.W - 24, b.H - 12}, text, 12, 400, r.tooltipInk(), true)
}

// tooltipFill is the bubble's colour. On a light theme it is the dark of the text, which
// stands off the page. On a dark theme the same inversion is a white flash in a dim room,
// so a tooltip there is a raised dark surface, like a popover.
func (r *Renderer) tooltipFill() color.NRGBA {
	if r.Theme.Dark {
		return r.Theme.Popover
	}
	return r.Theme.Foreground
}

func (r *Renderer) tooltipInk() color.NRGBA {
	if r.Theme.Dark {
		return r.Theme.PopoverForeground
	}
	return r.Theme.Background
}

func (r *Renderer) tooltipSurface(b Rect, radius float64) {
	r.Fill(b, radius, r.tooltipFill())
	if r.Theme.Dark {
		r.Border(b, radius, 1, r.Theme.Border)
	}
}

// Tooltip paints a manually placed tooltip with its legacy bottom arrow.
// Attached Widget tooltips use collision-aware placement and directional arrows.
func (r *Renderer) Tooltip(b Rect, text string) {
	r.tooltipBody(b, text)
	x, y := b.X+b.W/2, b.Y+b.H
	r.Polygon([][2]float64{{x - 5, y - 3}, {x, y + 2}, {x + 5, y - 3}}, r.tooltipFill())
}

func (r *Renderer) Alert(b Rect, title, description, icon string, variant Variant) {
	r.AlertWithIcons(b, title, description, variant, IconSlots{legacy: icon})
}

// AlertWithIcons uses the leading icon as the component media slot.
func (r *Renderer) AlertWithIcons(b Rect, title, description string, variant Variant, icons IconSlots) {
	r.box(b, r.Theme.Corner(RadiusLG), r.Theme.Card, r.Theme.Border)
	var fg, descriptionFG color.Color = r.Theme.CardForeground, r.Theme.MutedForeground
	if variant == Destructive {
		fg, descriptionFG = r.Theme.Destructive, alpha(r.Theme.Destructive, .9)
	}
	x := b.X + 17
	if icons.hasLeading() {
		r.slotIcon(Rect{x, b.Y + 15, 16, 16}, icons.Leading, icons.legacy, icons.Options, fg)
		x += 28
	}
	r.trackedText(Rect{x, b.Y + 13, b.X + b.W - 17 - x, 20}, title, 14, 500, fg, -.35)
	for i, line := range r.WrapText(description, b.X+b.W-17-x, 14, 400) {
		r.Text(Rect{x, b.Y + alertBodyTop + float64(i)*20, b.X + b.W - 17 - x, 20}, line, 14, 400, descriptionFG, false)
	}
}

// alertBodyTop is where an alert's description starts, beneath its title.
const alertBodyTop = 41

// MeasureAlert makes an alert as tall as its wrapped description. Without it an
// alert keeps the height it is given.
func (w *Widget) MeasureAlert() {
	w.component = &componentHooks{measure: func(ui *UI, current *Widget, width, _ float64) (float64, float64) {
		if !finite(width) || width <= 0 {
			width = 320
		}
		textWidth := width - 34
		if current.componentIcons().hasLeading() {
			textWidth -= 28
		}
		lines := componentTextLinesForWidget(ui, current, current.Content, max(1, textWidth), 14, 400)
		return width, alertBodyTop + float64(max(1, len(lines)))*20 + 19
	}}
}

func (r *Renderer) Avatar(b Rect, initials string) {
	r.Fill(b, b.H/2, r.Theme.Muted)
	size := 14.
	if b.W <= 24 {
		size = 12
	}
	r.Text(b, initials, size, 400, r.Theme.MutedForeground, true)
}

func (r *Renderer) Breadcrumb(b Rect, text string, current bool, s State) {
	r.BreadcrumbWithIcons(b, text, current, s, IconSlots{})
}

// BreadcrumbWithIcons adds icons to a breadcrumb link or current page.
func (r *Renderer) BreadcrumbWithIcons(b Rect, text string, current bool, s State, icons IconSlots) {
	fg := r.Theme.MutedForeground
	if current || s.Hovered {
		fg = r.Theme.Foreground
	}
	r.WithOpacity(s.DisabledOpacity(.5), func() { r.iconLabel(b, text, icons, menuLabelStyle, fg) })
}

// TableColumn widths are supplied in logical pixels. Table can be drawn inside
// a scroll area's CustomKind widget for horizontal and vertical scrolling.
type TableColumn struct {
	Label string
	Width float64
	Right bool
}

func (r *Renderer) Table(b Rect, columns []TableColumn, rows [][]string) {
	y := b.Y
	for row := -1; row < len(rows); row++ {
		height, weight := 37., 400
		if row < 0 {
			height, weight = 40, 500
		}
		x := b.X
		for col, column := range columns {
			text := column.Label
			if row >= 0 {
				text = ""
				if col < len(rows[row]) {
					text = rows[row][col]
				}
			}
			cell := Rect{x + 8, y, column.Width - 16, height}
			if column.Right {
				width, _ := r.Measure(text, 14, weight)
				cell.X = x + column.Width - 8 - width
			}
			r.Text(cell, text, 14, weight, r.Theme.Foreground, false)
			x += column.Width
		}
		if row < len(rows)-1 {
			r.Separator(Rect{b.X, y + height, b.W, 1})
		}
		y += height
	}
}

func (r *Renderer) icon(b Rect, name string, c color.Color) {
	if glyph, ok := lucide.Lookup(name); ok {
		if err := r.DrawIcon(b, glyph, IconOptions{Color: c}); err == nil {
			return
		}
	}
	switch name {
	case "check":
		r.svgLine(b.X, b.Y, b.W, [][2]float64{{20, 6}, {9, 17}, {4, 12}}, c)
	case "chevron-right":
		r.svgLine(b.X, b.Y, b.W, [][2]float64{{9, 6}, {15, 12}, {9, 18}}, c)
	case "chevron-left":
		r.svgLine(b.X, b.Y, b.W, [][2]float64{{15, 6}, {9, 12}, {15, 18}}, c)
	case "chevron-down":
		r.svgLine(b.X, b.Y, b.W, [][2]float64{{6, 9}, {12, 15}, {18, 9}}, c)
	case "x":
		r.svgLine(b.X, b.Y, b.W, [][2]float64{{18, 6}, {6, 18}}, c)
		r.svgLine(b.X, b.Y, b.W, [][2]float64{{6, 6}, {18, 18}}, c)
	default:
		r.Border(Rect{b.X + b.W/12, b.Y + b.H/12, b.W * 5 / 6, b.H * 5 / 6}, b.W/2, b.W/12, c)
		r.line([][2]float64{{b.X + b.W/2, b.Y + b.H/2}, {b.X + b.W/2, b.Y + b.H*2/3}}, b.W/12, c)
		r.Fill(Rect{b.X + b.W*11/24, b.Y + b.H*7/24, b.W / 12, b.H / 12}, b.W/24, c)
	}
}

// Preserve the historical Linux approximation; the macOS browser profile uses
// the exact CSS shadow-lg pair on its separately composited modal content.
func (r *Renderer) largeShadow(b Rect, radius float64) {
	if r.skia != nil && r.skia.Profile() == skia.ChromiumMacOS {
		r.modalPanelShadow(b, radius)
		return
	}
	r.shadowClip(b, radius, true, func() {
		r.shadow(Rect{b.X + 3, b.Y + 13, b.W - 6, b.H - 6}, max(0, radius-3), 13, alpha(rgb(0), .1))
	})
}

func (r *Renderer) Polygon(points [][2]float64, c color.Color) {
	if len(points) < 3 {
		return
	}
	if r.gpu != nil {
		r.gpu.Polygon(points, c)
		return
	}
	if r.skia != nil {
		r.skiaPaint(c, func(ink uint32) { r.skia.Polygon(points, ink) })
		return
	}
	native.c.NewPath(r.context)
	native.c.MoveTo(r.context, points[0][0], points[0][1])
	for _, point := range points[1:] {
		native.c.LineTo(r.context, point[0], point[1])
	}
	native.c.ClosePath(r.context)
	r.source(c)
	native.c.Fill(r.context)
}

func (r *Renderer) trackedText(b Rect, text string, size float64, weight int, c color.Color, spacing float64) {
	if r.gpu != nil {
		r.gpu.Text(b, text, size, weight, c, false, spacing)
		return
	}
	if r.skia != nil {
		r.skia.WithTracking(spacing, func() { r.Text(b, text, size, weight, c, false) })
		return
	}
	for _, glyph := range text {
		value := string(glyph)
		r.Text(b, value, size, weight, c, false)
		width, _ := r.Measure(value, size, weight)
		b.X += width + spacing
	}
}

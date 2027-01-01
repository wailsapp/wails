package fluidui

import (
	"math"
)

const (
	TooltipTop    = HoverTop
	TooltipBottom = HoverBottom
	TooltipLeft   = HoverLeft
	TooltipRight  = HoverRight
	TooltipCenter = HoverCenter
	TooltipStart  = HoverStart
	TooltipEnd    = HoverEnd
)

// Tooltip placement includes a 10px arrow box between the content and trigger.

func (ui *UI) tooltipPlacement(w *Widget, size Rect) (Rect, TooltipSide) {
	if w.TooltipBounds.W > 0 && w.TooltipBounds.H > 0 {
		return w.TooltipBounds, TooltipTop
	}
	c := TooltipOptions{}
	if w.TooltipOptions != nil {
		c = *w.TooltipOptions
	}
	return positionPopup(ui.screenBounds(w), size, ui.Viewport, c.placement(ui.widgetDirection(w)))
}

// The upstream arrow is a 10px rounded square rotated 45 degrees. Its centre
// sits 2px inside the content edge after the CSS translate/rotation transforms.
func tooltipArrowCenter(bounds, anchor Rect, side TooltipSide) (x, y float64, visible bool) {
	x, y = anchor.X+anchor.W/2, anchor.Y+anchor.H/2
	if side == TooltipTop || side == TooltipBottom {
		if x < bounds.X+5 || x > bounds.X+bounds.W-5 {
			return 0, 0, false
		}
		y = bounds.Y + 2
		if side == TooltipTop {
			y = bounds.Y + bounds.H - 2
		}
	} else {
		if y < bounds.Y+5 || y > bounds.Y+bounds.H-5 {
			return 0, 0, false
		}
		x = bounds.X + 2
		if side == TooltipLeft {
			x = bounds.X + bounds.W - 2
		}
	}
	return x, y, true
}

// The same outline feeds GPU vertices and pointer hit testing. Compute its
// rounded corners once; moving a tooltip only translates these logical points.
var tooltipArrowOutline = func() [28][2]float64 {
	var points [28][2]float64
	for corner, center := range [][2]float64{{3, -3}, {3, 3}, {-3, 3}, {-3, -3}} {
		for step := 0; step < 7; step++ {
			angle := float64(corner-1)*math.Pi/2 + float64(step)*math.Pi/12
			px, py := center[0]+2*math.Cos(angle), center[1]+2*math.Sin(angle)
			points[corner*7+step] = [2]float64{(px - py) / math.Sqrt2, (px + py) / math.Sqrt2}
		}
	}
	return points
}()

func tooltipArrowPoints(x, y float64) [28][2]float64 {
	points := tooltipArrowOutline
	for i := range points {
		points[i][0] += x
		points[i][1] += y
	}
	return points
}

func (r *Renderer) tooltipArrow(bounds, anchor Rect, side TooltipSide) {
	x, y, visible := tooltipArrowCenter(bounds, anchor, side)
	if !visible {
		return
	}
	points := tooltipArrowPoints(x, y)
	r.Polygon(points[:], r.tooltipFill())
}

func (ui *UI) tooltipContains(w *Widget, x, y float64) bool {
	bounds := ui.tooltipBounds(w)
	if bounds.W <= 0 || bounds.H <= 0 {
		return false
	}
	if bounds.Contains(x, y) {
		return true
	}
	if w.TooltipBounds.W > 0 && w.TooltipBounds.H > 0 {
		center, bottom := bounds.X+bounds.W/2, bounds.Y+bounds.H
		return tooltipInPolygon(x, y, [][2]float64{{center - 5, bottom - 3}, {center, bottom + 2}, {center + 5, bottom - 3}})
	}
	_, side := ui.tooltipPlacement(w, ui.tooltip.size)
	ax, ay, visible := tooltipArrowCenter(bounds, ui.screenBounds(w), side)
	if !visible {
		return false
	}
	points := tooltipArrowPoints(ax, ay)
	return tooltipInPolygon(x, y, points[:])
}

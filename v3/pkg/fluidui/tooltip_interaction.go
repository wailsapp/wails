package fluidui

import (
	"math"
	"sort"
	"time"
)

type tooltipState struct {
	owner, pending    string
	openAt, skipUntil time.Duration
	size              Rect
	region            int // 1: trigger, 2: content, 0: neither
	grace             [][2]float64
	keyboard          bool
	text              tooltipTextLayout
	wrap              typographyWrapCache
}

func (ui *UI) tooltipAvailable(w *Widget) bool {
	return w != nil && (w.Tooltip != "" || ui.tooltipContent(w) != nil) && w.ID != ui.dismissedTooltip && ui.available(w) && !ui.tooltipsSuppressed() && !w.labelRepeatedByTooltip()
}

func (ui *UI) tooltipOwner() *Widget {
	w := ui.byID[ui.tooltip.owner]
	if !ui.tooltipAvailable(w) {
		return nil
	}
	return w
}

func (ui *UI) closeTooltip() {
	if content := ui.tooltipContent(ui.byID[ui.tooltip.owner]); content != nil {
		content.Open = false
	}
	skipUntil := ui.tooltip.skipUntil
	if ui.tooltip.owner != "" {
		skipUntil = ui.tooltipTime() + max(0, ui.TooltipTiming.SkipDelay)
	}
	ui.tooltip = tooltipState{skipUntil: skipUntil}
}

func (ui *UI) tooltipTime() time.Duration {
	return time.Duration(math.Round(ui.AnimationTime * float64(time.Second)))
}

func (ui *UI) requestTooltip(w *Widget, keyboard bool) {
	if !ui.tooltipAvailable(w) || (!keyboard && ui.pointerPressed) {
		return
	}
	if ui.tooltip.owner == w.ID || (!keyboard && ui.tooltip.pending == w.ID) {
		return
	}
	delay := max(0, ui.TooltipTiming.OpenDelay)
	if w.TooltipOptions != nil && w.TooltipOptions.OpenDelay != nil {
		delay = max(0, *w.TooltipOptions.OpenDelay)
	}
	if keyboard || (ui.TooltipTiming.SkipDelay > 0 && (ui.tooltip.owner != "" || ui.tooltipTime() < ui.tooltip.skipUntil)) {
		delay = 0
	}
	ui.closeTooltip()
	ui.tooltip.pending, ui.tooltip.openAt = w.ID, ui.tooltipTime()+delay
	ui.tooltip.keyboard = keyboard
	if !keyboard {
		ui.tooltip.region = 1
	}
	ui.stepTooltips()
}

func (ui *UI) hoverTooltip() {
	w := ui.byID[ui.hover]
	if ui.tooltipAvailable(w) {
		ui.requestTooltip(w, false)
		return
	}
	if ui.tooltip.pending != "" || (!ui.tooltip.keyboard && ui.tooltip.region != 2 && len(ui.tooltip.grace) == 0) {
		ui.closeTooltip()
	}
}

func (ui *UI) stepTooltips() bool {
	previous := ui.tooltip.owner
	if previous != "" && ui.tooltipOwner() == nil {
		ui.closeTooltip()
	}
	if pending := ui.byID[ui.tooltip.pending]; ui.tooltip.pending != "" {
		if !ui.tooltipAvailable(pending) || (!ui.tooltip.keyboard && ui.hover != pending.ID) {
			ui.closeTooltip()
		} else if ui.tooltipTime() >= ui.tooltip.openAt {
			ui.tooltip.owner, ui.tooltip.pending = pending.ID, ""
			if content := ui.tooltipContent(pending); content != nil {
				content.Open = true
			}
		}
	}
	return previous != ui.tooltip.owner
}

func (ui *UI) tooltipBounds(w *Widget) Rect {
	if ui.tooltip.size.W <= 0 && w.TooltipBounds.W <= 0 {
		return Rect{}
	}
	bounds, _ := ui.tooltipPlacement(w, ui.tooltip.size)
	return bounds
}

// Tooltip content is a portal above controls. Crossing its grace polygon keeps
// the current tooltip, but does not transfer hover to controls below the popup.
func (ui *UI) tooltipPointerMove(x, y float64) bool {
	w := ui.tooltipOwner()
	if w == nil {
		return false
	}
	anchor, content := ui.worldBounds(w), ui.tooltipBounds(w)
	if anchor.Contains(x, y) && ui.pointVisible(w, x, y) {
		ui.tooltip.region, ui.tooltip.grace = 1, nil
		return false
	}
	if w.TooltipOptions != nil && w.TooltipOptions.DisableHoverableContent {
		if ui.tooltip.region == 1 {
			ui.closeTooltip()
		}
		return false
	}
	if content.W > 0 && ui.tooltipContains(w, x, y) {
		ui.hover = ""
		ui.tooltip.region, ui.tooltip.grace = 2, nil
		return true
	}
	return ui.tooltipPointerPassage(x, y, anchor, content)
}

func (ui *UI) tooltipPointerPassage(x, y float64, anchor, content Rect) bool {
	if ui.tooltip.region != 0 {
		if content.W <= 0 {
			ui.closeTooltip()
			return false
		}
		from, to := anchor, content
		if ui.tooltip.region == 2 {
			from, to = content, anchor
		}
		ui.tooltip.grace = tooltipGracePolygon(x, y, from, to)
		ui.tooltip.region = 0
		ui.hover = ""
		return true
	}
	if len(ui.tooltip.grace) != 0 {
		if tooltipInPolygon(x, y, ui.tooltip.grace) {
			ui.hover = ""
			return true
		}
		ui.closeTooltip()
	}
	return false
}

func (ui *UI) tooltipPointerDown(x, y float64) bool {
	if w := ui.tooltipOwner(); w != nil && ui.tooltipContains(w, x, y) {
		ui.pointerX, ui.pointerY, ui.hasPointer = x, y, true
		ui.pointerPressed, ui.pointerActive = true, true
		ui.tooltipPointerPressed = true
		ui.outsidePointer = true
		return true
	}
	return false
}

// Radix forms a convex hull from the destination rectangle and two points 5px
// inside the edge the pointer just left. Unlike a bounding box, this keeps
// diagonal passage forgiving without retaining a tooltip far off that path.
func tooltipGracePolygon(x, y float64, from, to Rect) [][2]float64 {
	distances := [4]float64{math.Abs(x - from.X), math.Abs(x - from.X - from.W), math.Abs(y - from.Y), math.Abs(y - from.Y - from.H)}
	side := 0
	for i := 1; i < len(distances); i++ {
		if distances[i] < distances[side] {
			side = i
		}
	}
	edges := [4][2][2]float64{
		{{x + 5, y - 5}, {x + 5, y + 5}},
		{{x - 5, y - 5}, {x - 5, y + 5}},
		{{x - 5, y + 5}, {x + 5, y + 5}},
		{{x - 5, y - 5}, {x + 5, y - 5}},
	}
	points := [][2]float64{{to.X, to.Y}, {to.X + to.W, to.Y}, {to.X + to.W, to.Y + to.H}, {to.X, to.Y + to.H}, edges[side][0], edges[side][1]}
	return tooltipHull(points)
}

func tooltipHull(points [][2]float64) [][2]float64 {
	sort.Slice(points, func(i, j int) bool {
		return points[i][0] < points[j][0] || (points[i][0] == points[j][0] && points[i][1] < points[j][1])
	})
	hull := make([][2]float64, 0, 12)
	for pass := 0; pass < 2; pass++ {
		start := len(hull)
		for i := range points {
			index := i
			if pass == 1 {
				index = len(points) - 1 - i
			}
			p := points[index]
			for len(hull)-start >= 2 {
				a, b := hull[len(hull)-2], hull[len(hull)-1]
				if (b[0]-a[0])*(p[1]-a[1])-(b[1]-a[1])*(p[0]-a[0]) > 0 {
					break
				}
				hull = hull[:len(hull)-1]
			}
			hull = append(hull, p)
		}
		hull = hull[:len(hull)-1]
	}
	return hull
}

func tooltipInPolygon(x, y float64, polygon [][2]float64) bool {
	inside := false
	for i, p := range polygon {
		q := polygon[(i+len(polygon)-1)%len(polygon)]
		if (p[1] > y) != (q[1] > y) && x < (q[0]-p[0])*(y-p[1])/(q[1]-p[1])+p[0] {
			inside = !inside
		}
	}
	return inside
}

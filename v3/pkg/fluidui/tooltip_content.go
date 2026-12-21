package fluidui

import (
	"fmt"
	"math"
)

const tooltipContentKind Kind = "tooltip-content"

// WithTooltipContent composes descriptive widgets in a tooltip. Content lives
// in the same retained tree, inherits the trigger's font and direction, and is
// removed with its trigger. It takes precedence over WithTooltip's plain text.
// Children default to a column with 4px gaps; use NewFlex for other arrangements.
// Inputs, buttons, drag/drop and other interactive content belong in a Popover.
func (e Element) WithTooltipContent(children ...Element) Element {
	if e.Widget == nil {
		return e
	}
	if len(children) == 0 {
		e.err = fmt.Errorf("element %q requires tooltip content", e.Widget.ID)
		return e
	}
	content := idNewFlex(e.Widget.ID+"::tooltip", FlexStyle{Direction: Column, Gap: 4,
		Padding: Edges{Top: 6, Right: 12, Bottom: 6, Left: 12}}, children...)
	content.Widget.Kind = tooltipContentKind
	return e.WithChildren(content)
}

func (ui *UI) tooltipContent(owner *Widget) *Widget {
	if owner == nil {
		return nil
	}
	content := ui.byID[owner.ID+"::tooltip"]
	if content == nil || content.Kind != tooltipContentKind || content.Parent != owner.ID || content.Hidden {
		return nil
	}
	return content
}

func (ui *UI) validateTooltipContentChild(w *Widget) error {
	for p, depth := ui.byID[w.Parent], 0; p != nil && depth < len(ui.widgets); p, depth = ui.byID[p.Parent], depth+1 {
		if p.Kind != tooltipContentKind {
			continue
		}
		interactive := w.component != nil && (w.component.key != nil || w.component.pointer != nil || w.component.tabStop != nil)
		if !isDecoration(w.Kind) || isOverlay(w) || w.Draggable || len(w.DropTypes) != 0 || interactive {
			return fmt.Errorf("tooltip content %q must be descriptive; use a popover for interactive widgets", w.ID)
		}
		break
	}
	return nil
}

func (ui *UI) drawTooltipContent(r *Renderer, owner, content *Widget) {
	naturalWidth, _ := ui.intrinsic(content, math.Inf(1), math.Inf(1))
	width := min(ui.tooltipMaxWidth(owner), naturalWidth)
	_, height := ui.intrinsic(content, width, math.Inf(1))
	ui.tooltip.size = Rect{W: width, H: height}
	bounds, side := ui.tooltipPlacement(owner, ui.tooltip.size)
	content.Bounds = bounds
	ui.layoutFlex(content)
	r.portal(func() {
		surface := SurfacePaint{Kind: SurfaceTooltip, Bounds: bounds, TooltipSide: side, Anchor: ui.worldBounds(owner)}
		if !ui.skinSurface(r, &surface) {
			r.tooltipSurface(bounds, r.Theme.Corner(RadiusMD))
			r.tooltipArrow(bounds, surface.Anchor, side)
		}
		previous, inTooltip := r.Theme, r.inTooltip
		r.Theme.Foreground, r.inTooltip = r.tooltipInk(), true
		if surface.Ink.A != 0 {
			r.Theme.Foreground = surface.Ink
		}
		defer func() { r.Theme, r.inTooltip = previous, inTooltip }()
		ui.drawTree(r, content.ID)
	})
}

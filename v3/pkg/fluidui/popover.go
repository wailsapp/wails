package fluidui

import "fmt"

type PopoverSide = HoverCardSide
type PopoverAlign = HoverCardAlign

const (
	PopoverBottom = HoverBottom
	PopoverTop    = HoverTop
	PopoverLeft   = HoverLeft
	PopoverRight  = HoverRight
	PopoverCenter = HoverCenter
	PopoverStart  = HoverStart
	PopoverEnd    = HoverEnd
)

// PopoverOptions positions a popup relative to an existing anchor. Zero options
// retain manual Bounds. Side/Align default to bottom/center and nil SideOffset
// uses 4 logical pixels; a pointer to zero removes the gap. Start/end follow the
// anchor's text direction. Bounds.W defaults to 288 and automatic height encloses
// the children with 17px bottom padding. Flex dimensions can override these sizes.
// Parent defaults to the anchor's parent; placement escapes ancestor scroll clips.
type PopoverOptions struct {
	AnchorID          string
	Side              PopoverSide
	Align             PopoverAlign
	SideOffset        *float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
}

func anchoredPopover(w *Widget) bool {
	return w != nil && w.Kind == PopoverKind && w.Popover != nil && w.Popover.AnchorID != ""
}

func (ui *UI) validatePopover(w *Widget) error {
	c := w.Popover
	if c == nil || *c == (PopoverOptions{}) {
		return nil
	}
	if c.AnchorID == w.ID || ui.byID[c.AnchorID] == nil {
		return fmt.Errorf("popover requires an existing external anchor")
	}
	return validatePopupPosition(c.placement(LeftToRight), w.Bounds)
}

func (ui *UI) popoverAnchorAvailable(w *Widget) bool {
	anchor := ui.byID[w.Popover.AnchorID]
	return anchor != nil && !ui.descendant(anchor, w.ID) && ui.available(anchor)
}

func (ui *UI) layoutPopovers() {
	for _, w := range ui.widgets {
		if !anchoredPopover(w) || ui.byID[w.ID] != w {
			continue
		}
		if !ui.popoverAnchorAvailable(w) {
			if w.Open {
				_ = ui.CloseOverlay(w.ID)
			}
			continue
		}
		ui.layoutPopover(w)
	}
}

func (ui *UI) popoverSize(w *Widget) (float64, float64) {
	style := flexStyle(w)
	width := w.preferred.W
	if width <= 0 {
		width = 288
	}
	if value, ok := style.Width.resolve(ui.Viewport.W); ok {
		width = value
	}
	width = dimensionLimit(width, style.MinWidth, style.MaxWidth, ui.Viewport.W)
	height, heightSet := style.Height.resolve(ui.Viewport.H)
	if !heightSet {
		height = w.preferred.H
	}
	contentHeight := 34.
	if w.Text != "" {
		contentHeight = 54
	}
	if w.Content != "" {
		contentHeight = 78
	}
	for _, child := range ui.children(w.ID) {
		if ui.skipLayout(child) || isOverlay(child) {
			continue
		}
		child.Bounds.W, child.Bounds.H = ui.intrinsic(child, width, height)
		ui.layoutRoot(child, Rect{W: width, H: height}, false)
		contentHeight = max(contentHeight, child.Bounds.Y+child.Bounds.H+17)
	}
	if !heightSet && height <= 0 {
		height = contentHeight
	}
	height = dimensionLimit(height, style.MinHeight, style.MaxHeight, ui.Viewport.H)
	return width, height
}

func (ui *UI) layoutPopover(w *Widget) {
	width, height := ui.popoverSize(w)
	anchor := ui.byID[w.Popover.AnchorID]
	w.Bounds = popupPlacement(ui.worldBounds(anchor), Rect{W: width, H: height}, ui.Viewport, w.Popover.placement(widgetDirection(anchor)))
}

func (c *PopoverOptions) placement(direction Direction) popupPosition {
	position := popupPosition{side: c.Side, align: c.Align, offset: 4, alignOffset: c.AlignOffset,
		padding: c.CollisionPadding, collisions: !c.DisableCollisions}
	if c.SideOffset != nil {
		position.offset = *c.SideOffset
	}
	return position.logical(direction)
}

package fluidui

import "fmt"

type popupPosition struct {
	side                         HoverCardSide
	align                        HoverCardAlign
	offset, alignOffset, padding float64
	collisions                   bool
}

func popupPlacement(anchor, content, viewport Rect, c popupPosition) Rect {
	bounds, _ := positionPopup(anchor, content, viewport, c)
	return bounds
}

func positionPopup(anchor, content, viewport Rect, c popupPosition) (Rect, HoverCardSide) {
	side, offset := c.side, c.offset
	if side == "" {
		side = HoverBottom
	}
	padding := c.padding
	if c.collisions && viewport.W > 0 && viewport.H > 0 {
		space := map[HoverCardSide]float64{
			HoverBottom: viewport.Y + viewport.H - padding - anchor.Y - anchor.H - offset,
			HoverTop:    anchor.Y - viewport.Y - padding - offset,
			HoverRight:  viewport.X + viewport.W - padding - anchor.X - anchor.W - offset,
			HoverLeft:   anchor.X - viewport.X - padding - offset,
		}
		opposite := map[HoverCardSide]HoverCardSide{HoverBottom: HoverTop, HoverTop: HoverBottom, HoverLeft: HoverRight, HoverRight: HoverLeft}[side]
		extent := content.H
		if side == HoverLeft || side == HoverRight {
			extent = content.W
		}
		if extent > space[side] && space[opposite] > space[side] {
			side = opposite
		}
	}
	x, y := anchor.X+(anchor.W-content.W)/2, anchor.Y+(anchor.H-content.H)/2
	if side == HoverBottom || side == HoverTop {
		if c.align == HoverStart {
			x = anchor.X + c.alignOffset
		}
		if c.align == HoverEnd {
			x = anchor.X + anchor.W - content.W - c.alignOffset
		}
		if side == HoverBottom {
			y = anchor.Y + anchor.H + offset
		} else {
			y = anchor.Y - offset - content.H
		}
	} else {
		if c.align == HoverStart {
			y = anchor.Y + c.alignOffset
		}
		if c.align == HoverEnd {
			y = anchor.Y + anchor.H - content.H - c.alignOffset
		}
		if side == HoverRight {
			x = anchor.X + anchor.W + offset
		} else {
			x = anchor.X - offset - content.W
		}
	}
	if c.collisions && viewport.W > 0 && viewport.H > 0 {
		// Radix's shift(mainAxis:true,crossAxis:false) shifts parallel to the
		// trigger. limitShift keeps at least an edge attached to an offscreen
		// trigger; it does not move an oversized card across the anchor.
		if side == HoverBottom || side == HoverTop {
			x = clamp(x, viewport.X+padding, max(viewport.X+padding, viewport.X+viewport.W-padding-content.W))
			x = clamp(x, anchor.X-content.W, anchor.X+anchor.W)
		} else {
			y = clamp(y, viewport.Y+padding, max(viewport.Y+padding, viewport.Y+viewport.H-padding-content.H))
			y = clamp(y, anchor.Y-content.H, anchor.Y+anchor.H)
		}
	}
	return Rect{x, y, content.W, content.H}, side
}

func (c popupPosition) logical(direction Direction) popupPosition {
	if direction == RightToLeft && (c.side == "" || c.side == HoverBottom || c.side == HoverTop) {
		switch c.align {
		case HoverStart:
			c.align = HoverEnd
		case HoverEnd:
			c.align = HoverStart
		}
	}
	return c
}

func validatePopupPosition(c popupPosition, bounds Rect) error {
	switch c.side {
	case "", HoverBottom, HoverTop, HoverLeft, HoverRight:
	default:
		return fmt.Errorf("invalid popup side %q", c.side)
	}
	switch c.align {
	case "", HoverCenter, HoverStart, HoverEnd:
	default:
		return fmt.Errorf("invalid popup alignment %q", c.align)
	}
	if !finite(c.offset) || !finite(c.alignOffset) || !finite(bounds.X) || !finite(bounds.Y) {
		return fmt.Errorf("popup offsets and coordinates must be finite")
	}
	for _, value := range []float64{bounds.W, bounds.H, c.padding} {
		if !finite(value) || value < 0 {
			return fmt.Errorf("popup dimensions and collision padding must be finite and nonnegative")
		}
	}
	return nil
}

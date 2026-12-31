package fluidui

import (
	"image/color"
	"math"
)

// Space reserved for the border, text padding, chevron and trailing padding.
const selectTriggerReservedWidth = 50.

func (r *Renderer) SelectTrigger(b Rect, label string, placeholder bool, s State) {
	r.selectTriggerShape(b, label, placeholder, s, controlShape{}, IconSlots{})
}

func (r *Renderer) selectTriggerShape(b Rect, label string, placeholder bool, s State, shape controlShape, icons IconSlots) {
	r.controlShapeFocus(b, r.Theme.Corner(RadiusMD), s, alpha(r.Theme.Ring, .5), shape, func() {
		if !s.GlassSurface {
			r.shadowXsShape(b, r.Theme.Corner(RadiusMD), false, shape)
		}
		var bg color.Color = color.NRGBA{}
		if r.Theme.Dark {
			bg = alpha(r.Theme.Input, .3)
			if s.Hovered && !s.Disabled {
				bg = alpha(r.Theme.Input, .5)
			}
		}
		border := r.Theme.Input
		if s.Focused {
			border = r.Theme.Ring
		}
		if s.Invalid {
			border = r.Theme.Destructive
		}
		if !s.GlassSurface {
			r.boxShape(b, r.Theme.Corner(RadiusMD), bg, border, shape)
		}
		fg := r.Theme.Foreground
		if placeholder {
			fg = r.Theme.MutedForeground
		}
		width, _ := r.Measure(label, 14, 400)
		width = math.Ceil(width*64)/64 + icons.extraWidth(label, 16, 8)
		left, innerWidth, top := b.X+13, b.W-selectTriggerReservedWidth, b.Y
		clipTop, clipHeight := b.Y+1, b.H-2
		if shape.NoLeftBorder {
			left--
			innerWidth++
		}
		if shape.NoTopBorder {
			top -= .5
			clipTop--
			clipHeight++
		}
		r.clip(Rect{left, clipTop, max(0, min(width, innerWidth)), clipHeight}, 0, func() {
			r.iconLabel(Rect{left, top, max(0, innerWidth), b.H}, label, icons, menuLabelStyle, fg)
		})
		r.opacity(.5, func() {
			r.svgLine(b.X+b.W-29, top+(b.H-16)/2, 16, [][2]float64{{6, 9}, {12, 15}, {18, 9}}, r.Theme.MutedForeground)
		})
	})
}

func (r *Renderer) SelectContent(b Rect) {
	r.mediumShadow(b, r.Theme.Corner(RadiusMD))
	r.box(b, r.Theme.Corner(RadiusMD), r.Theme.Popover, r.Theme.Border)
}

func (r *Renderer) SelectItem(b Rect, label string, s State) {
	r.SelectItemWithIcons(b, label, s, IconSlots{})
}

// SelectItemWithIcons reserves the selection checkmark independently of icons.
func (r *Renderer) SelectItemWithIcons(b Rect, label string, s State, icons IconSlots) {
	r.selectItemWithIcons(b, label, s, icons, menuLabelStyle)
}

func (r *Renderer) selectItemWithIcons(b Rect, label string, s State, icons IconSlots, style iconLabelStyle) {
	draw := func() {
		if s.Focused {
			r.Fill(b, r.Theme.Corner(RadiusSM), r.Theme.Accent)
		}
		fg := r.Theme.PopoverForeground
		if s.Focused {
			fg = r.Theme.AccentForeground
		}
		if !icons.any() {
			label = r.fitSelectLabel(label, style, max(0, b.W-40)) // an ellipsis, not a cut (select_menu_fit.go)
		}
		r.iconLabel(Rect{b.X + 8, b.Y, max(0, b.W-40), b.H}, label, icons, style, fg)
		if s.Checked {
			r.svgLine(b.X+b.W-23, b.Y+(b.H-16)/2, 16, [][2]float64{{20, 6}, {9, 17}, {4, 12}}, r.Theme.MutedForeground)
		}
	}
	if s.Focused {
		r.opacityForDisabled(s.Disabled, draw)
	} else {
		// The portal's transform uses greyscale text unless the item supplies
		// its own opaque accent background.
		if s.Disabled {
			r.opacity(.5, func() { draw() })
		} else {
			r.composited(1, draw)
		}
	}
}

func (r *Renderer) opacityForDisabled(disabled bool, draw func()) {
	if disabled {
		r.opacity(.5, draw)
	} else {
		draw()
	}
}

func (r *Renderer) mediumShadow(b Rect, radius float64) {
	r.shadowClip(b, radius, true, func() {
		r.shadow(Rect{b.X + 2, b.Y + 4, b.W - 4, b.H - 4}, max(0, radius-2), 4, alpha(rgb(0), .1))
		r.shadow(Rect{b.X + 1, b.Y + 5, b.W - 2, b.H - 2}, max(0, radius-1), 6, alpha(rgb(0), .1))
	})
}

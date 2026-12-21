package nanoui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
)

// DividerThickness is NanoUI's one-pixel separator thickness in logical
// pixels. It scales with the display, so a 2x surface renders two physical
// pixels without antialiasing at the edges.
const DividerThickness = 1.0

// NewDivider creates a full-width, one-pixel horizontal separator using the
// active theme's border token, matching NanoUI's ui.divider helper. The
// divider is non-interactive and therefore has no hover, focus, pressed or
// disabled state; it is exposed to accessibility as presentation content.
func NewDivider(id string) fluidui.Element {
	return newDivider(id, false)
}

// NewVerticalDivider creates the vertical counterpart of NewDivider. It is
// useful between inline groups where NanoUI would place a vertical rule.
func NewVerticalDivider(id string) fluidui.Element {
	return newDivider(id, true)
}

func newDivider(id string, vertical bool) fluidui.Element {
	e := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		paintDivider(r, b, vertical)
	}).ID(id)
	style := fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(DividerThickness), NoShrink: true}
	if vertical {
		style.Width, style.Height = fluidui.Px(DividerThickness), fluidui.Percent(100)
	}
	e = e.WithFlex(style)
	e.Widget.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityPresentation}
	return e
}

func paintDivider(r *fluidui.Renderer, b fluidui.Rect, vertical bool) {
	if r == nil || b.W <= 0 || b.H <= 0 {
		return
	}
	var line fluidui.Rect
	if vertical {
		line = fluidui.Rect{X: b.X + (b.W-DividerThickness)/2, Y: b.Y, W: DividerThickness, H: b.H}
	} else {
		line = fluidui.Rect{X: b.X, Y: b.Y + (b.H-DividerThickness)/2, W: b.W, H: DividerThickness}
	}
	r.Fill(crispRect(line, r.Scale()), 0, r.Theme.Border)
}

// crispRect snaps both edges of a rect to the physical pixel grid. Snapping
// both edges instead of only the origin keeps the hairline from drifting or
// straddling device pixels when bounds come from fractional flex layout.
func crispRect(b fluidui.Rect, scale float64) fluidui.Rect {
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return b
	}
	x0, y0 := math.Round(b.X*scale)/scale, math.Round(b.Y*scale)/scale
	x1, y1 := math.Round((b.X+b.W)*scale)/scale, math.Round((b.Y+b.H)*scale)/scale
	min := 1 / scale
	if x1 <= x0 {
		x1 = x0 + min
	}
	if y1 <= y0 {
		y1 = y0 + min
	}
	return fluidui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

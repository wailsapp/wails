package fluidui

import (
	"fmt"
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// IconOptions follows Lucide's SVG defaults: round caps/joins, no fill except
// upstream filled details, and a stroke width of 2 viewBox units.
type IconOptions struct {
	// Nil inherits Theme.Foreground. A ThemeColor is read from the theme as the icon
	// draws, so it follows a theme change. Explicit transparent colours draw nothing.
	Color color.Color
	// Zero selects Lucide's default 2; negative or nonfinite widths draw nothing.
	StrokeWidth float64
	// Keep stroke width in logical pixels as the icon is resized. Device scale
	// still applies, just as CSS pixels become physical pixels on Retina screens.
	AbsoluteStrokeWidth bool
}

// IconBackend is an optional GPU capability. width is already in logical
// pixels; bounds is a square viewport. It must preserve SVG element order,
// round strokes, clipping and alpha, without CPU rasterisation or readback.
type IconBackend interface {
	DrawIcon(bounds Rect, icon lucide.Icon, width float64, ink color.NRGBA)
}

// DrawIcon centres an undistorted Lucide icon in bounds (SVG xMidYMid meet).
// Use a square bounds for Lucide's size prop. Invalid icons/geometry draw
// nothing. Like an inline SVG, paint is clipped to its viewport. Viewports
// over 4096 physical pixels return an error, as do unsupported GPU backends.
func (r *Renderer) DrawIcon(bounds Rect, icon lucide.Icon, options IconOptions) error {
	if !icon.Valid() || !finite(bounds.X) || !finite(bounds.Y) || !finite(bounds.W) || !finite(bounds.H) || bounds.W <= 0 || bounds.H <= 0 {
		return nil
	}
	size := math.Min(bounds.W, bounds.H)
	if size*r.scale > 4096 {
		return fmt.Errorf("icon viewport exceeds 4096 physical pixels")
	}
	bounds = Rect{bounds.X + (bounds.W-size)/2, bounds.Y + (bounds.H-size)/2, size, size}
	width := options.StrokeWidth
	if width == 0 {
		width = 2
	}
	if !finite(width) || width <= 0 {
		return nil
	}
	if !options.AbsoluteStrokeWidth {
		width *= size / 24
	}
	ink := r.Theme.Foreground
	if options.Color != nil {
		ink = colorIn(options.Color, r.Theme)
	}
	if ink.A == 0 {
		return nil
	}
	if backend, ok := r.gpu.(IconBackend); ok {
		backend.DrawIcon(bounds, icon, width, ink)
		return nil
	}
	if r.gpu == nil && r.skia == nil {
		r.cairoIcon(bounds, icon, width, ink)
		return nil
	}
	return fmt.Errorf("DrawIcon requires a GPU backend implementing IconBackend")
}

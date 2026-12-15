package fluidui

import (
	"fmt"
	"image/color"
	"math"
)

// GlassVariant selects the material's contrast and translucency.
type GlassVariant uint8

const (
	GlassRegular GlassVariant = iota
	GlassClear
)

// GlassInteraction positions the material's lighting in normalized coordinates:
// -1 is the left/top edge, 1 is the right/bottom edge, and zero is the center.
// Widgets derive this state from pointer input; direct drawing may supply it.
type GlassInteraction struct {
	X, Y             float64
	Hovered, Pressed bool
}

// GlassOptions describes a GPU backdrop material. The zero value is regular
// glass with a 20px corner radius and a subtle theme tint. Radius is in logical
// pixels; a Tint with zero alpha selects the default. ReducedTransparency uses
// an opaque themed surface, as do renderers without backdrop support.
type GlassOptions struct {
	Variant GlassVariant
	Radius  float64
	// Thickness controls optical depth, refraction and shadow in logical pixels.
	// Zero uses 11; positive values clamp to [0.5,64].
	Thickness float64
	// BevelRadius is the width of the curved edge in logical pixels, distinct
	// from Radius, which controls the outline. Zero uses 9; positives clamp to
	// [0.5,64]. Direct drawing defaults either optical size if negative/nonfinite;
	// Widget.Glass rejects those values.
	BevelRadius float64
	// MergeDistance controls the smooth union between grouped regions, in
	// logical pixels. Zero keeps their outlines separate.
	MergeDistance float64
	Tint          color.NRGBA
	// Saturation defaults to 1.5 for regular glass and 1.3 for clear glass.
	// Zero is grayscale, one is neutral; values clamp to [0,3], and nonfinite
	// values use the preset. The renderer never changes the pointed-to value.
	Saturation *float64
	// Frost is how much of what is behind is diffused, from 0, a clear lens that only bends
	// it, to 1. It defaults to the variant's own, which makes text behind unreadable: use
	// a low value for glass over labels. The renderer never changes the pointed-to value.
	Frost *float64
	// Magnify is how much bigger the glass shows what is behind it: .1 is a tenth. It
	// defaults to the variant's own, and zero shows it at its own size.
	Magnify             *float64
	ReducedTransparency bool
	Interaction         GlassInteraction
}

// LiquidGlassBackend is an optional GPU capability. DrawLiquidGlass receives
// normalized options and logical bounds. It captures only previously painted
// content, respects the active clip, and never reads pixels back to the CPU.
// Return false without drawing when unsupported; the renderer paints a fallback.
type LiquidGlassBackend interface {
	DrawLiquidGlass(bounds Rect, options GlassOptions) bool
}

// GlassRegion is one rounded surface in a shared glass group. Radius zero
// inherits GlassOptions.Radius (or its default).
type GlassRegion struct {
	Bounds Rect
	Radius float64
}

// LiquidGlassGroupBackend optionally joins up to eight regions using one
// backdrop. Regions and options are normalized and borrowed for this call.
// Return false without drawing to select the opaque fallback.
type LiquidGlassGroupBackend interface {
	DrawLiquidGlassGroup(regions []GlassRegion, options GlassOptions) bool
}

// LiquidGlass paints a material behind subsequent content. It does not blur
// descendants or change the clip. Widget.Glass also clips its descendants to the
// material's rounded bounds. CPU and reduced-transparency fallbacks are opaque.
func (r *Renderer) LiquidGlass(bounds Rect, options GlassOptions) {
	if !validRenderBounds(bounds) {
		return
	}
	options = normalizeGlass(bounds, options, r.Theme)
	if !options.ReducedTransparency {
		if backend, ok := r.gpu.(LiquidGlassBackend); ok && backend.DrawLiquidGlass(bounds, options) {
			return
		}
	}
	r.liquidGlassFallback(bounds, options)
}

// GlassAvailable reports whether LiquidGlass shows what is behind it. Where it does not, it
// is an opaque surface, and anything to be seen through it has to go on top instead.
func (r *Renderer) GlassAvailable() bool {
	_, ok := r.gpu.(LiquidGlassBackend)
	return ok
}

// LiquidGlassGroup paints joined material behind subsequent content. It does
// not clip or affect input. Up to eight valid regions can share a GPU backdrop;
// larger groups and unsupported/reduced-transparency renderers paint every
// valid region as an individual opaque surface. Invalid regions are skipped.
func (r *Renderer) LiquidGlassGroup(regions []GlassRegion, options GlassOptions) {
	var normalized [8]GlassRegion
	count := 0
	var bounds Rect
	for _, region := range regions {
		if !validRenderBounds(region.Bounds) {
			continue
		}
		if count == 0 {
			bounds = region.Bounds
		} else {
			x, y := min(bounds.X, region.Bounds.X), min(bounds.Y, region.Bounds.Y)
			bounds = Rect{x, y, max(bounds.X+bounds.W, region.Bounds.X+region.Bounds.W) - x, max(bounds.Y+bounds.H, region.Bounds.Y+region.Bounds.H) - y}
		}
		if count < len(normalized) {
			style := options
			if region.Radius != 0 {
				style.Radius = region.Radius
			}
			normalized[count] = GlassRegion{Bounds: region.Bounds, Radius: glassRadius(region.Bounds, style)}
		}
		count++
	}
	if count == 0 {
		return
	}
	options = normalizeGlass(bounds, options, r.Theme)
	if !options.ReducedTransparency && count <= len(normalized) {
		if backend, ok := r.gpu.(LiquidGlassGroupBackend); ok && backend.DrawLiquidGlassGroup(normalized[:count], options) {
			return
		}
	}
	for _, region := range regions {
		if validRenderBounds(region.Bounds) {
			style := options
			if region.Radius != 0 {
				style.Radius = region.Radius
			}
			style.Radius = glassRadius(region.Bounds, style)
			r.liquidGlassFallback(region.Bounds, style)
		}
	}
}

func (r *Renderer) liquidGlassFallback(bounds Rect, options GlassOptions) {
	base, tint := r.Theme.Card, options.Tint
	amount := uint32(tint.A)
	mix := func(a, b uint8) uint8 { return uint8((uint32(a)*(255-amount) + uint32(b)*amount + 127) / 255) }
	r.Fill(bounds, options.Radius, color.NRGBA{R: mix(base.R, tint.R), G: mix(base.G, tint.G), B: mix(base.B, tint.B), A: 255})
	r.Border(bounds, options.Radius, 1, r.Theme.Border)
}

func glassRadius(bounds Rect, options GlassOptions) float64 {
	radius := options.Radius
	if !finite(radius) || radius <= 0 {
		radius = 20
	}
	return max(0, min(radius, bounds.W/2, bounds.H/2))
}

func normalizeGlass(bounds Rect, options GlassOptions, theme Theme) GlassOptions {
	if options.Variant != GlassClear {
		options.Variant = GlassRegular
	}
	options.Radius = glassRadius(bounds, options)
	options.Thickness = glassOpticalSize(options.Thickness, 11)
	options.BevelRadius = glassOpticalSize(options.BevelRadius, 9)
	saturation := 1.5
	if options.Variant == GlassClear {
		saturation = 1.3
	}
	if options.Saturation != nil && finite(*options.Saturation) {
		saturation = clamp(*options.Saturation, 0, 3)
	}
	options.Saturation = &saturation
	if options.Frost != nil {
		frost := 0.
		if finite(*options.Frost) {
			frost = clamp(*options.Frost, 0, 1)
		}
		options.Frost = &frost
	}
	if options.Magnify != nil {
		magnify := 0.
		if finite(*options.Magnify) {
			magnify = clamp(*options.Magnify, 0, 1)
		}
		options.Magnify = &magnify
	}
	if options.Tint.A == 0 {
		options.Tint = theme.Card
		options.Tint.A = 28
		if options.Variant == GlassClear {
			options.Tint.A = 8
		}
	}
	if !finite(options.MergeDistance) {
		options.MergeDistance = 0
	}
	options.MergeDistance = clamp(options.MergeDistance, 0, max(bounds.W, bounds.H))
	if !finite(options.Interaction.X) {
		options.Interaction.X = 0
	}
	if !finite(options.Interaction.Y) {
		options.Interaction.Y = 0
	}
	options.Interaction.X = clamp(options.Interaction.X, -1, 1)
	options.Interaction.Y = clamp(options.Interaction.Y, -1, 1)
	return options
}

func glassOpticalSize(value, preset float64) float64 {
	if !finite(value) || value <= 0 {
		return preset
	}
	return clamp(value, .5, 64)
}

func glassSurface(w *Widget) bool {
	return w != nil && w.Glass != nil
}

func validateGlass(w *Widget) error {
	if w.Glass == nil {
		return nil
	}
	if w.Glass.Variant > GlassClear || !finite(w.Glass.Radius) || w.Glass.Radius < 0 {
		return fmt.Errorf("glass requires a known variant and a finite nonnegative radius")
	}
	if !finite(w.Glass.MergeDistance) || w.Glass.MergeDistance < 0 {
		return fmt.Errorf("glass merge distance must be finite and nonnegative")
	}
	if !finite(w.Glass.Thickness) || w.Glass.Thickness < 0 || !finite(w.Glass.BevelRadius) || w.Glass.BevelRadius < 0 {
		return fmt.Errorf("glass thickness and bevel radius must be finite and nonnegative")
	}
	return nil
}

func glassContains(bounds Rect, options GlassOptions, x, y float64) bool {
	if !bounds.Contains(x, y) {
		return false
	}
	radius := glassRadius(bounds, options)
	dx := x - clamp(x, bounds.X+radius, bounds.X+bounds.W-radius)
	dy := y - clamp(y, bounds.Y+radius, bounds.Y+bounds.H-radius)
	return math.Hypot(dx, dy) <= radius
}

func (ui *UI) glassInteraction(w *Widget) GlassInteraction {
	bounds := ui.worldBounds(w)
	x, y := ui.inputPoint(w, ui.pointerX, ui.pointerY)
	if !ui.pointerActive || !ui.hasPointer || !ui.available(w) || !ui.pointVisible(w, ui.pointerX, ui.pointerY) || !glassContains(bounds, *w.Glass, x, y) {
		return GlassInteraction{}
	}
	return GlassInteraction{
		X:       2*(x-bounds.X)/bounds.W - 1,
		Y:       2*(y-bounds.Y)/bounds.H - 1,
		Hovered: true,
		Pressed: ui.pointerPressed,
	}
}

// paintsOwnPanel says that a widget's surface belongs inside what it draws: over its
// scrim and in its portal, where its own panel goes, and not under them.
func paintsOwnPanel(w *Widget) bool {
	switch w.Kind {
	case DialogKind, AlertDialogKind, SheetKind, PopoverKind, HoverCardKind:
		return true
	}
	return false
}

// drawPanelSurface paints a surface in place of the panel a widget draws for itself,
// and says whether it did. A surface of parts of a panel is for drawPanel.
func (ui *UI) drawPanelSurface(r *Renderer, w *Widget, bounds Rect) bool {
	surface := ui.componentSurface(w)
	if surface == nil || glassSurface(w) || (w.SurfaceParts != 0 || w.Surface == nil) && hasPanel(w) {
		return false
	}
	// (a radius alone paints nothing: it is for an image, or for ClipContent)
	if w.SurfaceParts != SurfaceRadius {
		if err := r.DrawSurface(bounds, *surface); err != nil {
			panic(err)
		}
	}
	if w.ClipContent {
		w.clipShape = panelShape{radius: surface.Radius, border: surface.BorderWidth}
	}
	return true
}

func (ui *UI) drawNodeSurface(r *Renderer, w *Widget) {
	if w.ClipContent {
		w.clipShape = panelShape{}
	}
	if !paintsOwnPanel(w) {
		ui.drawPanelSurface(r, w, ui.worldBounds(w))
	}
	if glassSurface(w) {
		options := *w.Glass
		options.Interaction = ui.glassInteraction(w)
		r.LiquidGlass(ui.worldBounds(w), options)
		ui.clipGlassSurface(r, w, func() { ui.drawNodeContent(r, w) })
		return
	}
	ui.drawNodeContent(r, w)
}

func (ui *UI) clipGlassSurface(r *Renderer, w *Widget, draw func()) {
	if glassSurface(w) {
		bounds := ui.worldBounds(w)
		r.clip(bounds, glassRadius(bounds, *w.Glass), draw)
		return
	}
	draw()
}

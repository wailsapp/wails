package fluidui

import (
	"image/color"
	"math"
	"slices"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
)

// A panel is the box a widget paints for itself, such as a Card or a Dialog, and what
// paints it is a skin, the built-in look or a widget's own Paint. Those are free to paint
// it however they like, and none of them need to know that an application changed a part
// of it. So the one rule for every panel is here, in the renderer: while a panel paints,
// the box's fill, its border, its shadows and its corners go to whoever owns that part.
// Shadow, edges and text that are not the box itself, such as the one lit edge of a
// Sheet, paint as they always do. Nothing here is drawn differently when an application
// has changed nothing.

// panelPaint is the panel being painted. A call is about the box when its rectangle is
// the box exactly: that is what a painter gets to paint in.
type panelPaint struct {
	bounds Rect
	style  SurfaceStyle // the application's parts of the panel
	parts  SurfaceParts
	shape  panelShape // what the panel turned out to be
	filled bool
	edged  bool
	skin   SurfaceStyle // what the painter asked for, whoever got to paint it
}

// panelShape is the box a panel painted: the corners and the border inside them.
type panelShape struct{ radius, border float64 }

// covers says that a rectangle is the panel's box, which a painter may snap to pixels.
func (p *panelPaint) covers(b Rect) bool { return b == p.bounds || b == p.bounds.pixelSnapped() }

// radiusOf is the application's radius, if it set one, in place of the painter's.
func (p *panelPaint) radiusOf(radius float64) float64 {
	if p.parts&SurfaceRadius != 0 {
		return p.style.Radius
	}
	return radius
}

// paintPanel runs paint with parts of style in place of what it paints.
func (r *Renderer) paintPanel(bounds Rect, style SurfaceStyle, parts SurfaceParts, paint func()) *panelPaint {
	p := &panelPaint{bounds: bounds, style: style, parts: parts, shape: panelShape{radius: style.Radius}}
	outer := r.panel
	r.panel = p
	paint()
	r.panel = outer
	// A painter that drew no fill or border of its own still has a box.
	if !p.filled && parts&(SurfaceFill|SurfaceShadow) != 0 {
		p.draw(r, SurfaceStyle{Fill: style.Fill, Shadows: style.Shadows}.only(parts), p.shape.radius)
	}
	if !p.edged && parts&SurfaceBorder != 0 {
		p.draw(r, SurfaceStyle{Border: style.Border, BorderWidth: style.BorderWidth}, p.shape.radius)
	}
	if parts&SurfaceBorder != 0 {
		p.shape.border = style.BorderWidth
	}
	return p
}

// with takes the parts named from other.
func (s SurfaceStyle) with(parts SurfaceParts, other SurfaceStyle) SurfaceStyle {
	if parts&SurfaceFill != 0 {
		s.Fill = other.Fill
	}
	if parts&SurfaceBorder != 0 {
		s.Border, s.BorderWidth = other.Border, other.BorderWidth
	}
	if parts&SurfaceShadow != 0 {
		s.Shadows = other.Shadows
	}
	if parts&SurfaceRadius != 0 {
		s.Radius = other.Radius
	}
	return s
}

// only leaves out the parts not named.
func (s SurfaceStyle) only(parts SurfaceParts) SurfaceStyle {
	if parts&SurfaceFill == 0 {
		s.Fill = Paint{}
	}
	if parts&SurfaceShadow == 0 {
		s.Shadows = nil
	}
	return s
}

func (p *panelPaint) draw(r *Renderer, style SurfaceStyle, radius float64) {
	outer := r.panel
	r.panel = nil
	defer func() { r.panel = outer }()
	style.Radius = radius
	if err := r.DrawSurface(p.bounds, style); err != nil {
		panic(err)
	}
}

// panelFill takes a fill of the panel's box, and says whether it has drawn it.
func (r *Renderer) panelFill(b Rect, radius float64, skin Paint) bool {
	p := r.panel
	if !p.covers(b) {
		return false
	}
	first := !p.filled
	p.filled = true
	if first {
		p.skin.Fill, p.skin.Radius = skin, radius
	}
	if p.parts&SurfaceRadius == 0 {
		p.shape.radius = radius
	}
	if p.parts&(SurfaceFill|SurfaceShadow|SurfaceRadius) == 0 {
		return false
	}
	if p.parts&SurfaceFill != 0 && !first {
		return true
	}
	style := p.style.only(p.parts)
	if p.parts&SurfaceFill == 0 {
		style.Fill = skin
	}
	if !first {
		style.Shadows = nil
	}
	style.Border, style.BorderWidth = Paint{}, 0
	p.draw(r, style, p.shape.radius)
	return true
}

// panelBorder takes a stroke of the panel's box. It says what radius to stroke it with
// and whether it is the application's to draw instead.
func (r *Renderer) panelBorder(b Rect, radius, width float64, c color.Color) (float64, bool) {
	p := r.panel
	if !p.covers(b) {
		return radius, false
	}
	p.skin.Border, p.skin.BorderWidth = Paint{Color: nrgba(c)}, width
	if !p.filled {
		p.skin.Radius = radius
		if p.parts&SurfaceRadius == 0 {
			p.shape.radius = radius
		}
	}
	if p.parts&SurfaceBorder == 0 {
		p.shape.border = max(p.shape.border, width)
		return p.radiusOf(radius), false
	}
	if !p.edged {
		p.edged = true
		p.draw(r, SurfaceStyle{Border: p.style.Border, BorderWidth: p.style.BorderWidth}, p.radiusOf(radius))
	}
	return radius, true
}

// panelBox takes the fill and border a box paints together, and says whether it has
// drawn them. It leaves a panel that nothing changes to box, which paints it exactly.
func (r *Renderer) panelBox(b Rect, radius float64, bg, border color.Color) bool {
	p := r.panel
	if !p.covers(b) {
		return false
	}
	if !p.filled {
		p.skin.Radius = radius
	}
	if p.parts == 0 {
		p.skin.Fill = Paint{Color: nrgba(bg)}
		p.filled, p.shape.radius = true, radius
		if paintcolor.Alpha(border) > 0 {
			p.skin.Border, p.skin.BorderWidth = Paint{Color: nrgba(border)}, 1
			p.shape.border = 1
		}
		return false
	}
	if paintcolor.Alpha(bg) > 0 || p.parts&SurfaceFill != 0 {
		r.Fill(b, radius, bg)
	}
	if paintcolor.Alpha(border) > 0 || p.parts&SurfaceBorder != 0 {
		r.Border(b, radius, 1, border)
	}
	return true
}

// panelShadow takes one of the panel's shadows. The application's shadows replace all of
// them. A fill that can be seen through must not show one under the box, as a shadow of
// a surface never does, and a skin may leave that to its opaque fill.
func (r *Renderer) panelShadow(b Rect, radius, blur float64, c color.Color) bool {
	p := r.panel
	if len(p.skin.Shadows) < maxSurfaceShadows {
		// A later shadow paints over an earlier one, and a surface lists the top one first.
		p.skin.Shadows = slices.Insert(p.skin.Shadows, 0, BoxShadow{
			X: b.X + b.W/2 - p.bounds.X - p.bounds.W/2, Y: b.Y + b.H/2 - p.bounds.Y - p.bounds.H/2,
			Blur: blur, Spread: (b.W - p.bounds.W) / 2, Color: nrgba(c),
		})
	}
	if p.parts&SurfaceShadow != 0 {
		return true
	}
	radius = p.radiusOf(radius)
	if p.parts&SurfaceFill == 0 && p.parts&SurfaceRadius == 0 {
		return false
	}
	r.panel = nil
	defer func() { r.panel = p }()
	r.outside(p.bounds, p.radiusOf(radius), func() { r.shadow(b, radius, blur, c) })
	return true
}

// panelSurface takes a whole surface a painter draws for the panel's box. It returns the
// surface to draw, and what to call afterwards.
func (r *Renderer) panelSurface(bounds Rect, style SurfaceStyle) (SurfaceStyle, func()) {
	p := r.panel
	r.panel = nil
	done := func() { r.panel = p }
	if !p.covers(bounds) {
		return style, done
	}
	p.filled, p.edged = true, true
	p.skin = *cloneSurface(&style)
	p.skin = resolveSurface(p.skin, r.Theme)
	if p.parts&SurfaceFill != 0 {
		style.Fill = p.style.Fill
	}
	if p.parts&SurfaceBorder != 0 {
		style.Border, style.BorderWidth = p.style.Border, p.style.BorderWidth
	}
	if p.parts&SurfaceShadow != 0 {
		style.Shadows = p.style.Shadows
	}
	style.Radius = p.radiusOf(style.Radius)
	p.shape.radius, p.shape.border = style.Radius, max(p.shape.border, style.BorderWidth)
	return style, done
}

// verticalPaint is a gradient from top to bottom.
func verticalPaint(top, bottom color.Color) Paint {
	return Paint{Gradient: &Gradient{Kind: LinearGradient, Y1: 1, Stops: []ColorStop{{Color: nrgba(top)}, {Offset: 1, Color: nrgba(bottom)}}}}
}

// hasPanel says that w paints a panel of its own, which a surface of parts goes into.
func hasPanel(w *Widget) bool {
	switch w.Kind {
	case DialogKind, AlertDialogKind, SheetKind, PopoverKind, HoverCardKind, TabsListKind, CardKind:
		return true
	case FlexKind, CollapsibleKind, CollapsibleContentKind, TabsKind, TabsContentKind:
		return w.Variant == Outline || w.PaintsPanel
	}
	return false
}

// skinsPanel says that w's panel is still its skin's, at least in part.
func (ui *UI) skinsPanel(w *Widget) bool {
	return w.Glass == nil && (w.Surface == nil || w.SurfaceParts != 0)
}

// drawPanel runs the paint of w's panel, with what the application set of it in place. A
// painter that was given nothing to replace draws exactly as it would alone, and what
// it asked for is kept, for a morph to start from.
func (ui *UI) drawPanel(r *Renderer, w *Widget, b Rect, paint func()) {
	var style SurfaceStyle
	surface, parts := ui.componentSurface(w), w.SurfaceParts
	if s := w.componentMorph; s != nil {
		parts |= s.parts
	}
	if surface == nil || glassSurface(w) {
		parts = 0
	} else {
		style = *surface
	}
	p := r.paintPanel(b, style, parts, paint)
	w.clipShape, w.panelSkin = p.shape, &p.skin
}

// surfaceParts says which parts of w's surface are the application's and not a skin's.
func (w *Widget) surfaceParts() SurfaceParts {
	switch {
	case w.Surface == nil:
		return 0
	case w.SurfaceParts == 0:
		return allSurfaceParts
	}
	return w.SurfaceParts
}

// shownParts says which parts of w's surface are on screen as a surface: its own, and
// those a morph is still carrying.
func (w *Widget) shownParts() SurfaceParts {
	parts := w.surfaceParts()
	if s := w.componentMorph; s != nil {
		parts |= s.parts
	}
	return parts
}

// shownSurface is w's surface as it is on screen, for a morph to start from. A panel's
// parts that no surface owns are what its skin painted last. That leaves nothing for a
// panel that has never been painted, and nobody has seen one of those.
func (ui *UI) shownSurface(w *Widget, theme Theme) *SurfaceStyle {
	surface := ui.componentSurface(w)
	if hasPanel(w) && !glassSurface(w) && w.panelSkin != nil {
		style := *w.panelSkin
		if surface != nil {
			style = style.with(w.shownParts(), *surface)
		}
		surface = &style
	}
	surface = cloneSurface(surface)
	if surface != nil {
		*surface = resolveSurface(*surface, theme)
	}
	return surface
}

// clipContent runs draw inside what ClipContent leaves of w: the padding box, as CSS's
// overflow does, so that a border stays whole and on top of what is clipped.
func (ui *UI) clipContent(r *Renderer, w *Widget, draw func()) {
	if !w.ClipContent {
		draw()
		return
	}
	box, radius := w.clipBox(ui.worldBounds(w))
	r.clip(box, radius, draw)
}

func (w *Widget) clipBox(bounds Rect) (Rect, float64) {
	return bounds.Inset(w.clipShape.border), max(0, w.clipShape.radius-w.clipShape.border)
}

// clipContains says whether a point, in w's own space, is inside what ClipContent leaves.
func (ui *UI) clipContains(w *Widget, x, y float64) bool {
	box, radius := w.clipBox(ui.worldBounds(w))
	if !box.Contains(x, y) {
		return false
	}
	radius = min(radius, box.W/2, box.H/2)
	dx := x - clamp(x, box.X+radius, box.X+box.W-radius)
	dy := y - clamp(y, box.Y+radius, box.Y+box.H-radius)
	return math.Hypot(dx, dy) <= radius
}

// surfaceChanges names the parts that differ between two surfaces.
func surfaceChanges(a, b *SurfaceStyle) SurfaceParts {
	if a == nil || b == nil {
		return 0
	}
	var parts SurfaceParts
	if a.Radius != b.Radius {
		parts |= SurfaceRadius
	}
	if a.BorderWidth != b.BorderWidth || !samePaint(a.Border, b.Border) {
		parts |= SurfaceBorder
	}
	if !slices.Equal(a.Shadows, b.Shadows) {
		parts |= SurfaceShadow
	}
	if !samePaint(a.Fill, b.Fill) {
		parts |= SurfaceFill
	}
	return parts
}

func samePaint(a, b Paint) bool {
	if a.Color != b.Color || a.Theme != b.Theme || (a.Gradient == nil) != (b.Gradient == nil) || (a.Image == nil) != (b.Image == nil) {
		return false
	}
	if a.Image != nil && *a.Image != *b.Image {
		return false
	}
	if a.Gradient == nil {
		return true
	}
	x, y := *a.Gradient, *b.Gradient
	return x.Kind == y.Kind && x.X0 == y.X0 && x.Y0 == y.Y0 && x.X1 == y.X1 && x.Y1 == y.Y1 && slices.Equal(x.Stops, y.Stops)
}

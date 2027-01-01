package fluidui

import (
	"image/color"
	"math"
)

// Variant selects a control's appearance. Its zero value is equivalent to Default.
type Variant string

const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)

type State struct {
	sharedIndicator                              bool
	Hovered, Focused, Disabled, Checked, Invalid bool
	// Indeterminate is a checkbox's mixed selection; Checked retains its value. On
	// progress it means the amount of work is unknown.
	Indeterminate bool
	// IndeterminateProgress is the optional mixed-mark transition. Subtract it
	// from Progress.Checked to isolate the checkmark amount. Nil uses the
	// Indeterminate boolean immediately.
	IndeterminateProgress *float64
	// GlassSurface tells the built-in control painter that its widget surface
	// is already supplied by a Liquid Glass material.
	GlassSurface bool
	Progress     *InteractionProgress
	// DisabledProgress is the optional visual transition from enabled (0) to
	// disabled (1). Disabled itself still controls input and accessibility
	// immediately. Nil preserves the instantaneous boolean appearance.
	DisabledProgress *float64
}

// DisabledOpacity blends to the painter's disabled opacity without delaying
// disabled behaviour. It falls back to Disabled when no transition is supplied.
func (s State) DisabledOpacity(endpoint float64) float64 {
	if !finite(endpoint) {
		endpoint = 1
	}
	amount := boolFloat(s.Disabled)
	if s.DisabledProgress != nil && finite(*s.DisabledProgress) {
		amount = clamp(*s.DisabledProgress, 0, 1)
	}
	endpoint = clamp(endpoint, 0, 1)
	if amount == 0 {
		return 1
	}
	if amount == 1 {
		return endpoint
	}
	return 1 + (endpoint-1)*amount
}

// ControlState supplies interaction state to an alternative control painter.
// Pressed is pointer capture inside the control; Checked is retained selection.
// Disabled controls retain Checked, Indeterminate and Invalid, but have no hover, focus,
// press or animated interaction progress, including when an ancestor is disabled.
// DisabledProgress is separate: painters may fade appearance after behaviour has
// already become disabled.
type ControlState struct {
	State
	Pressed bool
	// Vertical is set for tab triggers inside vertically oriented tabs.
	Vertical bool
	// Joins are the sides where the control meets a neighbour it is joined to,
	// in a button group or a toggle group with no gap. Paint its body with
	// Renderer.PaintJoined so the group reads as one control.
	Joins Joins
}

// Joins names the sides of a control that meet a joined neighbour. Those corners
// are square, and the neighbours share the border between them.
type Joins struct{ Left, Right, Top, Bottom bool }

func (j Joins) shape() controlShape {
	return controlShape{
		SquareTopLeft: j.Left || j.Top, SquareTopRight: j.Right || j.Top,
		SquareBottomRight: j.Right || j.Bottom, SquareBottomLeft: j.Left || j.Bottom,
		NoLeftBorder: j.Left, NoTopBorder: j.Top,
	}
}

// PaintJoined paints a control's body so it joins its neighbours: draw paints
// the body as usual, with the bounds and corner radius to use, and is called once
// for each corner, clipped to that corner's quarter, so a joined corner is
// square. The bounds reach a pixel past a joined left or top side, so the border
// there is the neighbour's and there is one line between them. overflow is how
// far the body's paint reaches beyond b, such as a shadow, which is kept off the
// joined sides.
func (r *Renderer) PaintJoined(b Rect, radius, overflow float64, j Joins, draw func(b Rect, radius float64)) {
	if j == (Joins{}) {
		draw(b, radius)
		return
	}
	body := b
	if j.Left {
		body.X--
		body.W++
	}
	if j.Top {
		body.Y--
		body.H++
	}
	reach := b.Inset(-overflow)
	if j.Left {
		reach.W -= b.X - reach.X
		reach.X = b.X
	}
	if j.Top {
		reach.H -= b.Y - reach.Y
		reach.Y = b.Y
	}
	if j.Right {
		reach.W = b.X + b.W - reach.X
	}
	if j.Bottom {
		reach.H = b.Y + b.H - reach.Y
	}
	r.clip(reach, 0, func() {
		r.shapeSlices(b, radius, overflow, j.shape(), func(corner float64) { draw(body, corner) })
	})
}

// ShownState is a state to draw a control in whatever is really happening to it, for a
// picture of how it looks when hovered, pressed or focused. It changes nothing else.
type ShownState struct{ Hovered, Pressed, Focused bool }

func (r *Renderer) control(b Rect, radius float64, s State, draw func()) {
	r.controlFocus(b, radius, s, r.Theme.Ring, draw)
}

func (r *Renderer) controlFocus(b Rect, radius float64, s State, ring color.Color, draw func()) {
	if s.Disabled || s.DisabledProgress != nil {
		opacity := s.DisabledOpacity(.5)
		s.DisabledProgress = nil
		if s.Disabled {
			s.Disabled, s.Focused, s.Hovered = false, false, false
			s.Progress = nil
		}
		r.opacity(opacity, func() { r.controlFocus(b, radius, s, ring, draw) })
		return
	}
	if s.Invalid && s.focusAmount() > 0 {
		r.Border(b.Inset(-3), radius+3, 3, alpha(r.Theme.Destructive, s.focusAmount()))
	} else if s.focusAmount() > 0 {
		r.Border(b.Inset(-3), radius+3, 3, alpha(ring, s.focusAmount()))
	}
	draw()
}

func (r *Renderer) variant(v Variant, s State) (color.Color, color.Color) {
	if s.Progress != nil {
		t := s.hoverAmount()
		s.Progress = nil
		s.Hovered = false
		a, af := r.variant(v, s)
		s.Hovered = true
		b, bf := r.variant(v, s)
		return mixColor(a, b, t), mixColor(af, bf, t)
	}
	t := r.Theme
	var bg, fg color.Color = t.Primary, t.PrimaryForeground
	switch v {
	case Secondary:
		bg, fg = t.Secondary, t.SecondaryForeground
	case Outline, Ghost:
		bg, fg = color.NRGBA{}, t.Foreground
	case Link:
		bg, fg = color.NRGBA{}, t.Primary
	case Destructive:
		bg, fg = t.Destructive, t.DestructiveForeground
		// Dark ink needs the fill behind it at full strength.
		if t.Dark && luminance(fg) > .5 {
			bg = alpha(bg, .6)
		}
	}
	if s.Hovered && !s.Disabled {
		switch v {
		case "", Default, Destructive:
			bg = alpha(bg, .9)
		case Secondary:
			bg = alpha(bg, .8)
		case Outline, Ghost:
			bg, fg = t.Accent, t.AccentForeground
			if t.Dark && v == Ghost {
				bg = alpha(bg, .5)
			}
		}
	}
	return bg, fg
}

func (r *Renderer) Button(b Rect, label string, variant Variant, s State) {
	r.buttonWithOptions(b, label, variant, s, buttonRenderOptions{Radius: r.Theme.Corner(RadiusMD)})
}

// ButtonWithIcons draws a button with component-sized leading/trailing icons.
func (r *Renderer) ButtonWithIcons(b Rect, label string, variant Variant, s State, icons IconSlots) {
	r.buttonWithOptions(b, label, variant, s, buttonRenderOptions{Radius: r.Theme.Corner(RadiusMD), Icons: icons})
}

type buttonRenderOptions struct {
	Icons             IconSlots
	IconSize, IconGap float64
	Radius            float64
	NoShadow          bool
	Shape             controlShape
	FontSize          float64
	FontWeight        int
	LabelStart        bool
}

func (r *Renderer) buttonWithOptions(b Rect, label string, variant Variant, s State, options buttonRenderOptions) {
	ring := r.Theme.Ring
	if variant == Destructive {
		ring = r.Theme.Destructive
	}
	r.controlShapeFocus(b, options.Radius, s, ring, options.Shape, func() {
		bg, fg := r.variant(variant, s)
		if variant == Ghost && s.Checked {
			// A row of a selectable list: see Theme.Selected.
			bg, fg = r.Theme.Selected(), r.Theme.Foreground
		}
		var border color.Color = color.NRGBA{}
		if variant == Outline {
			if !options.NoShadow && !s.GlassSurface {
				r.shadowXsShape(b, options.Radius, !r.Theme.Dark, options.Shape)
			}
			bg, border = r.outlineButtonColors(s)
			if !r.Theme.Dark {
				border = mixColor(border, r.Theme.Ring, s.focusAmount())
			}
			// The upstream dark:border-input rule follows and overrides the
			// focus/invalid border rules; the destructive focus ring remains.
			if s.Invalid && !r.Theme.Dark {
				border = r.Theme.Destructive
			}
		}
		if s.GlassSurface {
			bg, border = color.NRGBA{}, color.NRGBA{}
		} else {
			bg = r.pressedFill(bg, fg, s)
		}
		r.boxShape(b, options.Radius, bg, border, options.Shape)
		content := b
		if variant == Outline && options.Shape.NoLeftBorder {
			content.X -= .5
		}
		if variant == Outline && options.Shape.NoTopBorder {
			content.Y -= .5
		}
		r.buttonLabel(content, label, variant, s, options, fg)
	})
}

// Outline buttons use input translucency in dark mode, including on hover.
func (r *Renderer) outlineButtonColors(s State) (color.Color, color.Color) {
	if s.Progress != nil {
		t := s.hoverAmount()
		s.Progress = nil
		s.Hovered = false
		a, ab := r.outlineButtonColors(s)
		s.Hovered = true
		b, bb := r.outlineButtonColors(s)
		return mixColor(a, b, t), mixColor(ab, bb, t)
	}
	var bg, border color.Color = r.Theme.Background, r.Theme.Border
	if r.Theme.Dark {
		bg, border = alpha(r.Theme.Input, .3), r.Theme.Input
	}
	if s.Hovered && !s.Disabled {
		bg = r.Theme.Accent
		if r.Theme.Dark {
			bg = alpha(r.Theme.Input, .5)
		}
	}
	return bg, border
}

func (r *Renderer) Badge(b Rect, label string, variant Variant) {
	r.BadgeWithIcons(b, label, variant, IconSlots{})
}

// BadgeWithIcons uses the badge's 12px icon size and 4px gap.
func (r *Renderer) BadgeWithIcons(b Rect, label string, variant Variant, icons IconSlots) {
	bg, fg := r.variant(variant, State{})
	r.Fill(b, b.H/2, bg)
	if variant == Outline {
		r.Border(b, b.H/2, 1, r.Theme.Border)
	}
	if variant == Destructive {
		r.literalColor(fg, func() { r.iconLabel(b, label, icons, badgeLabelStyle, fg) })
	} else {
		r.iconLabel(b, label, icons, badgeLabelStyle, fg)
	}
}

func (r *Renderer) Checkbox(b Rect, s State) {
	r.control(b, 4, s, func() {
		if !s.GlassSurface {
			r.shadowXs(b, 4, s.Checked || s.Indeterminate)
		}
		var bg color.Color = color.NRGBA{}
		if r.Theme.Dark && !s.Checked && !s.Indeterminate {
			bg = alpha(r.Theme.Input, .3)
		}
		if s.GlassSurface {
			bg = color.NRGBA{}
		}
		border := r.Theme.Input
		bg = mixColor(bg, r.Theme.Primary, s.checkedAmount())
		border = mixColor(border, r.Theme.Primary, s.checkedAmount())
		border = mixColor(border, r.Theme.Ring, s.focusAmount())
		if s.Invalid {
			border = r.Theme.Destructive
		}
		r.box(b, 4, bg, border)
		if selected := s.checkedAmount(); selected > 0 {
			size := max(0, min(b.W, b.H)-2)
			mixed := 0.
			if s.Indeterminate {
				mixed = selected
			}
			if s.IndeterminateProgress != nil && finite(*s.IndeterminateProgress) {
				mixed = clamp(*s.IndeterminateProgress, 0, selected)
			}
			x, y := b.X+(b.W-size)/2, b.Y+(b.H-size)/2
			if mixed > 0 {
				r.svgLine(x, y, size, [][2]float64{{5, 12}, {19, 12}}, alpha(r.Theme.PrimaryForeground, mixed))
			}
			if checked := selected - mixed; checked > 0 {
				r.svgLine(x, y, size, [][2]float64{{20, 6}, {9, 17}, {4, 12}}, alpha(r.Theme.PrimaryForeground, checked))
			}
		}
	})
}

func (r *Renderer) Switch(b Rect, s State) {
	r.control(b, b.H/2, s, func() {
		b = b.pixelSnapped()
		if !s.GlassSurface {
			r.shadowXs(b, b.H/2, s.Checked || !r.Theme.Dark)
		}
		var bg, thumb color.Color = r.Theme.Input, r.Theme.Background
		if r.Theme.Dark {
			bg = alpha(bg, .8)
		}
		bg = mixColor(bg, r.Theme.Primary, s.checkedAmount())
		if s.GlassSurface {
			bg = color.NRGBA{}
		}
		if r.Theme.Dark {
			thumb = r.Theme.Foreground
			thumb = mixColor(thumb, r.Theme.PrimaryForeground, s.checkedAmount())
		}
		r.Fill(b, b.H/2, bg)
		// Keep a one-point inset and travel across the entire track at any size.
		size := max(0, min(b.W, b.H)-2)
		x := b.X + 1 + max(0, b.W-size-2)*s.checkedAmount()
		r.Fill(Rect{x, b.Y + (b.H-size)/2, size, size}, size/2, thumb)
	})
}

func (r *Renderer) Input(b Rect, value, placeholder string, s State) {
	size, _ := r.editorTypography()
	r.inputFrame(b, s, func() {
		fg := r.Theme.Foreground
		if value == "" {
			value = placeholder
			fg = r.Theme.MutedForeground
		}
		r.clip(Rect{b.X + 13, b.Y + 1, b.W - 26, b.H - 2}, 0, func() { r.Text(Rect{b.X + 13, b.Y, b.W - 26, b.H}, value, size, 400, fg, false) })
	})
}

func (r *Renderer) Progress(b Rect, fraction float64) {
	r.Fill(b, b.H/2, alpha(r.Theme.Primary, .2))
	fraction = unitFraction(fraction)
	r.clip(b, b.H/2, func() { r.Fill(Rect{b.X, b.Y, b.W * fraction, b.H}, 0, r.Theme.Primary) })
}

// IndeterminateProgress shows work of unknown length: a band that crosses the
// track. phase is in seconds; a fixed phase holds the band still.
func (r *Renderer) IndeterminateProgress(b Rect, phase float64) {
	const cycle, span = 1.6, .4
	r.Fill(b, b.H/2, alpha(r.Theme.Primary, .2))
	start := math.Mod(phase, cycle)/cycle*(1+span) - span
	r.clip(b, b.H/2, func() { r.Fill(Rect{b.X + b.W*start, b.Y, b.W * span, b.H}, b.H/2, r.Theme.Primary) })
}

func (r *Renderer) Slider(b Rect, fraction float64, s State) {
	r.control(b, 8, State{Disabled: s.Disabled}, func() {
		track := Rect{b.X, b.Y + (b.H-6)/2, b.W, 6}
		r.Fill(track, 3, r.Theme.Muted)
		x := b.X + 8 + (b.W-16)*unitFraction(fraction)
		r.clip(track, 3, func() { r.Fill(Rect{track.X, track.Y, x - track.X, 6}, 0, r.Theme.Primary) })
		thumb := Rect{math.Round(x - 8), math.Round(b.Y + (b.H-16)/2), 16, 16}
		r.smallShadow(thumb, 8, true)
		if amount := max(.5*s.hoverAmount(), s.focusAmount()); amount > 0 {
			r.Border(thumb.Inset(-4), 12, 4, alpha(r.Theme.Ring, amount))
		}
		r.literalColor(rgb(0xffffff), func() { r.box(thumb, 8, rgb(0xffffff), r.Theme.Primary) })
	})
}

func (r *Renderer) Separator(b Rect)                { r.Fill(b, 0, r.Theme.Border) }
func (r *Renderer) Skeleton(b Rect, radius float64) { r.Fill(b, radius, r.Theme.Muted) }
func (r *Renderer) Card(b Rect) {
	r.smallShadow(b, r.Theme.Corner(RadiusXL), true)
	r.box(b, r.Theme.Corner(RadiusXL), r.Theme.Card, r.Theme.Border)
}
func (r *Renderer) Label(b Rect, text string) { r.Text(b, text, 14, 500, r.Theme.Foreground, false) }

func (r *Renderer) Toggle(b Rect, text string, variant Variant, s State) {
	r.ToggleWithIcons(b, text, variant, s, IconSlots{})
}

// ToggleWithIcons composes icon-only or labelled toggles and toggle-group items.
func (r *Renderer) ToggleWithIcons(b Rect, text string, variant Variant, s State, icons IconSlots) {
	r.toggleShaped(b, text, variant, s, icons, controlShape{})
}

// toggleShaped paints a toggle whose corners may be squared where it abuts a
// neighbouring segment of a toggle group.
func (r *Renderer) toggleShaped(b Rect, text string, variant Variant, s State, icons IconSlots, shape controlShape) {
	radius := r.Theme.Corner(RadiusMD)
	r.controlShapeFocus(b, radius, s, r.Theme.Ring, shape, func() {
		fg := r.Theme.Foreground
		var bg, border color.Color = color.NRGBA{}, color.NRGBA{}
		if variant == Outline {
			r.shadowXsShape(b, radius, s.Checked || (s.Hovered && !s.Disabled), shape)
			border = r.Theme.Input
		}
		checked := s.checkedAmount()
		if s.sharedIndicator {
			checked = 0
		}
		bg = alpha(r.Theme.Muted, max(checked, s.hoverAmount()))
		if s.GlassSurface {
			bg, border = color.NRGBA{}, color.NRGBA{}
		} else {
			bg = r.pressedFill(bg, fg, s)
		}
		r.boxShape(b, radius, bg, border, shape)
		r.iconLabel(b, text, icons, buttonLabelStyle, fg)
	})
}

func (r *Renderer) Radio(b Rect, s State) {
	r.control(b, b.W/2, s, func() {
		r.shadowXs(b, b.W/2, false)
		var bg, border color.Color = color.NRGBA{}, r.Theme.Input
		if r.Theme.Dark {
			bg = alpha(r.Theme.Input, .3)
		}
		if s.GlassSurface {
			bg = color.NRGBA{}
		}
		border = mixColor(border, r.Theme.Ring, s.focusAmount())
		if s.Invalid {
			border = r.Theme.Destructive
		}
		r.box(b, b.W/2, bg, border)
		if s.checkedAmount() > 0 {
			size := 8 * s.checkedAmount()
			r.svgCircle(b.X+(b.W-size)/2, b.Y+(b.H-size)/2, size, r.Theme.Primary)
		}
	})
}

func (r *Renderer) smallShadow(b Rect, radius float64, opaque bool) {
	r.shadowClip(b, radius, opaque, func() {
		// CSS paints the last listed shadow first.
		r.shadow(Rect{b.X + 1, b.Y + 2, b.W - 2, b.H - 2}, math.Max(0, radius-1), 2, alpha(rgb(0), .1))
		r.shadow(Rect{b.X, b.Y + 1, b.W, b.H}, radius, 3, alpha(rgb(0), .1))
	})
}

func clamp(v, low, high float64) float64 { return math.Max(low, math.Min(v, high)) }

// unitFraction is v held to 0..1, with NaN as 0: clamp would pass NaN on to the
// geometry.
func unitFraction(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return clamp(v, 0, 1)
}

// labelStartInset keeps a start-aligned label clear of its button's edge.
const labelStartInset = 12

func (r *Renderer) buttonLabel(b Rect, label string, variant Variant, s State, options buttonRenderOptions, fg color.Color) {
	size, weight := options.FontSize, options.FontWeight
	if size <= 0 {
		size = 14
	}
	if weight <= 0 {
		weight = 500
	}
	style := buttonLabelStyle
	style.fontSize, style.weight = size, weight
	if options.IconSize > 0 {
		style.iconSize, style.gap = options.IconSize, options.IconGap
	}
	if options.LabelStart {
		b = Rect{b.X + labelStartInset, b.Y, max(0, b.W-2*labelStartInset), b.H}
		style.centered = false
		if width, _ := r.Measure(label, size, weight); width > b.W {
			label = r.ellipsize(label, size, weight, b.W)
		}
	}
	var labelBounds Rect
	draw := func() { labelBounds = r.iconLabel(b, label, options.Icons, style, fg) }
	if variant == Destructive {
		r.literalColor(fg, draw)
	} else {
		draw()
	}
	if variant == Link && s.Hovered && !s.Disabled {
		if !options.Icons.any() && !options.LabelStart {
			width, _ := r.Measure(label, size, weight)
			labelBounds = Rect{b.X + (b.W-width)/2, b.Y, width, b.H}
		}
		r.Fill(Rect{labelBounds.X, b.Y + b.H/2 + 9, labelBounds.W, 1}, 0, fg)
	}
}

package borealis

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/skinkit"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Shared helpers live in skinkit so other component sets reuse them.
var (
	Mix     = skinkit.Mix
	FitText = skinkit.FitText
)

func PaintControl(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	switch w.Kind {
	case fluidui.InputKind, fluidui.TextareaKind:
		// The engine calls PaintFrame separately, then draws editable content.
		return false
	case fluidui.SelectKind:
		paintSelect(r, w, s)
		return true
	case fluidui.LabelKind:
		return paintLabel(r, w, s)
	case fluidui.InputGroupButtonKind:
		p := Presentation(s)
		r.WithOpacity(s.DisabledOpacity(.45), func() {
			if amount := max(p.Hover, p.Pressed); amount > 0 {
				r.WithOpacity(amount, func() { r.Fill(w.Bounds, itemRadius, r.Theme.Secondary) })
			}
			if s.Focused {
				FocusRing(r, w.Bounds, itemRadius)
			}
			r.DrawControlLabel(w.Bounds.Inset(4), w, fluidui.TextProps{Size: Metrics.EditorFontSize, Weight: 500}, r.Theme.MutedForeground)
		})
		return true
	case fluidui.SliderKind:
		r.WithOpacity(s.DisabledOpacity(.45), func() { paintSlider(r, w, s) })
		return true
	case fluidui.ProgressKind:
		b := w.Bounds
		r.Fill(b, b.H/2, Mix(r.Theme.Input, r.Theme.Background, .55))
		b.W *= max(0, min(1, w.Value))
		if b.W > 0 {
			r.Fill(b, b.H/2, r.Theme.Primary)
		}
		return true
	case fluidui.ButtonKind, fluidui.DropdownKind, fluidui.ToggleKind, fluidui.ToggleGroupKind, fluidui.TabKind:
	default:
		return false
	}
	r.WithOpacity(s.DisabledOpacity(.45), func() { PaintAction(r, w, s) })
	return true
}

func paintSelect(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) {
	paintField(r, w, s)
	r.WithOpacity(s.DisabledOpacity(.45), func() {
		b, ink := w.Bounds, r.Theme.Foreground
		if w.Choice == "" {
			ink = r.Theme.MutedForeground
		}
		size := w.Size
		if size == 0 {
			size = Metrics.EditorFontSize
		}
		r.DrawSelectLabel(fluidui.Rect{X: b.X + 12, Y: b.Y, W: max(0, b.W-40), H: b.H}, w, fluidui.TextProps{Size: size, Weight: 400}, ink)
		r.Clip(b, r.Theme.Corner(fluidui.RadiusMD), func() {
			DrawIcon(r, fluidui.Rect{X: b.X + b.W - 24, Y: b.Y + (b.H-16)/2, W: 16, H: 16}, Chevron, r.Theme.MutedForeground)
		})
	})
}

func paintLabel(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	size, weight := w.Size, w.Weight
	if size == 0 {
		size = Metrics.EditorFontSize
	}
	if weight == 0 {
		weight = 500
	}
	r.WithOpacity(s.DisabledOpacity(.45), func() {
		r.DrawIconLabel(w.Bounds, w.Text, w.Icons, fluidui.TextProps{Size: size, Weight: weight}, r.Theme.Foreground)
	})
	return true
}

// paintFrame replaces only the input well. Selection, caret, IME, scrolling
// and validation text remain owned by the shared editing engine.
func PaintFrame(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	switch w.Kind {
	case fluidui.InputKind, fluidui.TextareaKind, fluidui.InputGroupKind, fluidui.TimePickerKind, fluidui.DatePickerKind:
	default:
		return false
	}
	paintField(r, w, s)
	return true
}

func paintField(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) {
	p := Presentation(s)
	r.WithOpacity(s.DisabledOpacity(.45), func() {
		b, t := w.Bounds, r.Theme
		fill, edge := t.Card, t.Input
		if t.Dark {
			fill = Mix(t.Muted, t.Background, .35)
		}
		edge = Mix(edge, t.Foreground, .15*p.Hover)
		if s.Focused && !s.Disabled {
			edge = t.Ring
			FocusRing(r, b, r.Theme.Corner(fluidui.RadiusMD))
		}
		if s.Invalid {
			edge = t.Destructive
		}
		if g, lit := rigOf(t); lit {
			g.field(r, b, r.Theme.Corner(fluidui.RadiusMD), fill, edge, 1)
			return
		}
		r.Fill(b, r.Theme.Corner(fluidui.RadiusMD), fill)
		r.Border(b, r.Theme.Corner(fluidui.RadiusMD), 1, edge)
		// The darker upper edge distinguishes a recessed editor from an action.
		r.Clip(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: 2}, 0, func() {
			r.Border(b.Inset(1), max(0, r.Theme.Corner(fluidui.RadiusMD)-1), 1, Mix(fill, MaterialShade(t), .08))
		})
	})
}

// actionColors resolves the semantic fill, ink and edge for an action. Tabs and
// toggles keep their own selected treatment so they read as navigation and
// switches rather than as buttons.
func ActionColors(t fluidui.Theme, w *fluidui.Widget, checked bool) (bg, fg, edge color.NRGBA) {
	bg, fg, edge = t.Secondary, t.SecondaryForeground, Mix(t.Border, t.Background, .20)
	switch w.Variant {
	case "", fluidui.Default:
		bg, fg, edge = t.Primary, t.PrimaryForeground, Mix(t.Primary, t.Background, .22)
	case fluidui.Destructive:
		bg, fg, edge = t.Destructive, t.DestructiveForeground, Mix(t.Destructive, t.Background, .20)
	case fluidui.Ghost:
		bg, fg, edge = color.NRGBA{}, t.Foreground, color.NRGBA{}
	case fluidui.Link:
		bg, fg, edge = color.NRGBA{}, t.Primary, color.NRGBA{}
	case fluidui.Outline:
		bg, fg, edge = t.Card, t.Foreground, Mix(t.Border, t.Background, .25)
	}
	if checked {
		bg, fg, edge = t.Accent, t.AccentForeground, Mix(t.Border, t.Accent, .35)
		if w.Kind == fluidui.ButtonKind && w.Variant == fluidui.Ghost {
			// A row of a selectable list: see Theme.Selected.
			bg, fg, edge = t.Selected(), t.Foreground, color.NRGBA{}
		}
	}
	switch w.Kind {
	case fluidui.TabKind:
		// Tabs read as a clean segmented control: unselected segments stay
		// transparent over the track, the selected segment is a raised card
		// pill, and hover adds a quiet wash. No primary fill, no line marker.
		bg, fg, edge = color.NRGBA{}, t.MutedForeground, color.NRGBA{}
		if checked {
			bg, fg, edge = t.Card, t.Foreground, Mix(t.Border, t.Background, .25)
			if t.Dark {
				bg = t.Secondary
			}
		}
	case fluidui.ToggleKind:
		if !checked {
			bg, fg, edge = t.Card, t.Foreground, Mix(t.Border, t.Background, .20)
		}
	case fluidui.ToggleGroupKind:
		if !checked {
			bg, fg, edge = color.NRGBA{}, t.Foreground, color.NRGBA{}
			if w.Variant == fluidui.Outline {
				edge = Mix(t.Border, t.Background, .20)
			}
		}
	}
	return
}

func PaintAction(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) {
	t, b := r.Theme, w.Bounds
	radius := r.Theme.Corner(fluidui.RadiusMD)
	if w.Kind == fluidui.TabKind {
		radius = max(0, radius-3)
	}
	p := Presentation(s)
	bg, fg, edge := ActionColors(t, w, false)
	selectedBG, selectedFG, selectedEdge := ActionColors(t, w, true)
	bg, fg, edge = mixPaint(bg, selectedBG, p.Checked), Mix(fg, selectedFG, p.Checked), mixPaint(edge, selectedEdge, p.Checked)
	baseBg := bg
	if p.Hover > 0 {
		hoverBG := bg
		if hoverBG.A == 0 {
			hoverBG = Mix(t.Secondary, t.Background, .18)
		}
		hoverBG = Mix(hoverBG, t.Ring, .07)
		hoverBG.A = 255
		bg = mixPaint(bg, hoverBG, p.Hover)
	}
	if p.Pressed > 0 {
		// Press starts from the resting body and darkens only enough to feel
		// responsive. Ghost and tab bodies borrow a quiet secondary wash.
		pressedBG := baseBg
		switch {
		case baseBg.A == 0:
			pressedBG = Mix(t.Secondary, t.Background, .28)
			if !t.Dark {
				pressedBG = Mix(t.Secondary, t.Background, .10)
			}
			pressedBG.A = 255
		case t.Dark:
			pressedBG = Mix(baseBg, t.Background, .24)
		default:
			pressedBG = Mix(baseBg, MatDeepInk, .10)
		}
		bg = mixPaint(bg, pressedBG, p.Pressed)
	}
	if s.Invalid {
		edge = t.Destructive
	}
	if s.Focused && !s.Disabled {
		FocusRing(r, b, radius)
	}
	raised := !s.Pressed && edge.A != 0 && !(w.Kind == fluidui.ToggleKind && s.Checked)
	// In a button group or a joined toggle group, neighbours share their inner
	// corners and the border between them.
	r.PaintJoined(b, radius, 4, s.Joins, func(body fluidui.Rect, corner float64) { Surface(r, body, bg, edge, corner, raised) })
	padding := min(8., max(0, (b.W-16)/2))
	if w.Variant == fluidui.Link {
		padding = 0 // A link is its text.
	}
	content := fluidui.Rect{X: b.X + padding, Y: b.Y, W: max(0, b.W-padding*2), H: b.H}
	if w.Flex != nil && w.Flex.Padding != (fluidui.Edges{}) {
		p := w.Flex.Padding
		content = fluidui.Rect{X: b.X + p.Left, Y: b.Y + p.Top, W: max(0, b.W-p.Left-p.Right), H: max(0, b.H-p.Top-p.Bottom)}
	}
	r.DrawControlLabel(content, w, fluidui.TextProps{Size: 13, Weight: 500}, fg)
}

func paintSlider(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) {
	b, t := w.Bounds, r.Theme
	track := fluidui.Rect{X: b.X + 8, Y: b.Y + b.H/2 - 2, W: max(0, b.W-16), H: 4}
	fraction := 0.
	if w.Max > w.Min {
		fraction = max(0, min(1, (w.Value-w.Min)/(w.Max-w.Min)))
	}
	// The value may have become NaN since the slider was added.
	if math.IsNaN(fraction) {
		fraction = 0
	}
	well := Mix(t.Input, t.Background, .45)
	r.Fill(track, 2, well)
	fill := track
	fill.W *= fraction
	if fill.W > 0 {
		r.Fill(fill, 2, t.Primary)
	}
	thumb := fluidui.Rect{X: track.X + track.W*fraction - 7, Y: b.Y + b.H/2 - 7, W: 14, H: 14}
	if s.Focused && !s.Disabled {
		FocusRing(r, thumb, 7)
	}
	thumbFill := matPaperWhite
	if t.Dark {
		thumbFill = Mix(t.Foreground, t.Background, .12)
	}
	r.Fill(thumb, 7, thumbFill)
	r.Border(thumb, 7, 1, Mix(t.Input, t.Background, .25))
}

// paintTab draws a raised active segment over the recessed tab track.
func paintTab(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	return PaintControl(r, w, s)
}

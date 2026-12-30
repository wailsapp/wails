package borealis

import (
	"image/color"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const workspaceRadius = 8.

// Docked panes share a plane. Elevation belongs to floating overlays.
func paintWorkspaceFrame(r *fluidui.Renderer, b fluidui.Rect) {
	t := r.Theme
	edge := Mix(t.Border, t.Background, .25)
	if g, lit := rigOf(t); lit {
		// Under a light a pane is a slab raised a little off the window.
		g.shadow(r, b, workspaceRadius, .6, 1)
		g.fill(r, b, workspaceRadius, t.Card, .6, false)
		r.Border(b, workspaceRadius, 1, edge)
		g.edges(r, b, workspaceRadius, edge, 1)
		return
	}
	r.Fill(b, workspaceRadius, t.Card)
	r.Border(b, workspaceRadius, 1, edge)
}

func paintWorkspaceBar(r *fluidui.Renderer, b fluidui.Rect) {
	t := r.Theme
	// Inside the frame's border, and cut to its corners: the bar is at the top of a frame
	// that may be floating over something, whose corners have to stay open.
	inner := fluidui.Rect{X: b.X + 1, Y: b.Y + 1, W: max(0, b.W-2), H: max(0, b.H-1)}
	r.Clip(fluidui.Rect{X: inner.X, Y: inner.Y, W: inner.W, H: inner.H + workspaceRadius}, workspaceRadius-1, func() {
		r.Fill(inner, 0, workspaceStrip(t))
		r.Fill(fluidui.Rect{X: inner.X, Y: b.Y + b.H - 1, W: inner.W, H: 1}, 0, Mix(t.Border, t.Background, .35))
	})
}

// workspaceStrip is the strip the tabs stand on. It is a step away from the card the
// chosen tab is made of, so that the tab is told from the strip by more than a hairline:
// darker than the page in a light theme, and nearer black in a dark one.
func workspaceStrip(t fluidui.Theme) color.NRGBA {
	if t.Dark {
		return Mix(t.Background, color.NRGBA{A: 255}, .16)
	}
	return Mix(t.Background, t.Foreground, .045)
}

// workspaceTabRadius rounds a tab's pill.
const workspaceTabRadius = 7.

// PaintWorkspaceTab draws a tab as a pill that stands apart from the others: the chosen
// one is a raised card ringed in the theme's ring colour, the rest are their label until
// the pointer is over one. Each has its panel's icon before its name.
func PaintWorkspaceTab(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	b, t := w.Bounds, r.Theme
	p := Presentation(s)
	if b.W <= 0 || b.H <= 0 {
		return true
	}
	pill := fluidui.Rect{X: b.X + .5, Y: b.Y + .5, W: b.W - 1, H: b.H - 1}
	r.WithOpacity(s.DisabledOpacity(.45), func() {
		hover := p.Hover * (1 - p.Checked)
		if hover > 0 {
			r.WithOpacity(hover, func() {
				r.Fill(pill, workspaceTabRadius, Mix(t.Card, t.Secondary, .55))
				r.Border(pill, workspaceTabRadius, 1, Mix(t.Border, t.Background, .35))
			})
		}
		if p.Checked > 0 {
			r.WithOpacity(p.Checked, func() {
				r.Fill(pill, workspaceTabRadius, Mix(t.Card, t.Ring, .16))
				r.Border(pill, workspaceTabRadius, 1, Mix(t.Ring, t.Border, .35))
			})
		}
		if s.Focused && !s.Disabled {
			r.Border(pill.Inset(-2), workspaceTabRadius+2, 1.5, t.Ring)
		}
		ink := Mix(t.MutedForeground, t.Foreground, max(p.Hover, p.Checked))
		// A close button, when tabs have one, keeps its own hit target and content slot.
		reserved := 0.
		if w.Flex != nil {
			reserved = w.Flex.Padding.Right
		}
		// Too narrow for even its icon, it shows nothing rather than paint under the close.
		if room := b.W - 18 - reserved + 4; room >= 16 {
			r.DrawIconLabel(fluidui.Rect{X: b.X + 9, Y: b.Y, W: room, H: b.H}, w.Text, w.Icons, fluidui.TextProps{Size: 12, Weight: 500}, ink)
		}
	})
	return true
}

// PaintWorkspaceTitle names a panel alone in its group, with no tab around it: its icon
// and its name, as an IDE's tool window is headed.
func PaintWorkspaceTitle(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	b, t := w.Bounds, r.Theme
	p := Presentation(s)
	if p.Hover > 0 {
		r.WithOpacity(p.Hover*.7, func() { r.Fill(b, workspaceTabRadius, Mix(t.Card, t.Secondary, .5)) })
	}
	r.DrawIconLabel(fluidui.Rect{X: b.X + 8, Y: b.Y, W: max(0, b.W-16), H: b.H}, w.Text, w.Icons, fluidui.TextProps{Size: 12, Weight: 600}, t.Foreground)
	if s.Focused && !s.Disabled {
		r.Border(b.Inset(1), workspaceTabRadius, 1.5, t.Ring)
	}
	return true
}

func paintWorkspaceControl(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	r.WithOpacity(s.DisabledOpacity(.45), func() { drawWorkspaceControl(r, w, s) })
	return true
}

func drawWorkspaceControl(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) {
	b, t := w.Bounds, r.Theme
	p := Presentation(s)
	amount := max(p.Hover, p.Pressed)
	if s.Focused && !s.Disabled {
		amount = 1
	}
	ink := Mix(t.MutedForeground, t.Foreground, amount)
	if amount > 0 {
		fill := Mix(t.Secondary, t.Background, .16+.12*p.Pressed)
		r.WithOpacity(amount, func() { r.Fill(b, 6, fill) })
	}
	if strings.HasSuffix(w.ID, "::split") {
		mark := b
		if b.W < b.H {
			mark.X += b.W/2 - .5
			mark.W = 1
		} else {
			mark.Y += b.H/2 - .5
			mark.H = 1
		}
		r.Fill(mark, 0, Mix(t.Border, t.Background, .40))
		if amount > 0 {
			r.WithOpacity(amount, func() { r.Fill(mark, 0, t.Primary) })
		}
		return
	}
	switch {
	case strings.HasSuffix(w.ID, "::tabx"):
		DrawIcon(r, b.Inset(3), Close, ink)
	case strings.HasSuffix(w.ID, "::tabs"):
		DrawIcon(r, b.Inset(5), Chevron, ink)
	case strings.HasSuffix(w.ID, "::add"):
		DrawIcon(r, fluidui.Rect{X: b.X + b.W/2 - 8, Y: b.Y + b.H/2 - 8, W: 16, H: 16}, Plus, ink)
	case strings.HasSuffix(w.ID, "::resize"):
		for i := 0; i < 3; i++ {
			r.Fill(fluidui.Rect{X: b.X + b.W - 4 - float64(i)*4, Y: b.Y + b.H - 4, W: 2, H: 2}, 0, ink)
		}
	case w.Icons.Leading.Valid():
		// The header menu and whatever has been pinned beside it.
		_ = r.DrawIcon(fluidui.Rect{X: b.X + b.W/2 - 8, Y: b.Y + b.H/2 - 8, W: 16, H: 16}, w.Icons.Leading, fluidui.IconOptions{Color: ink})
	}
}

func paintWorkspaceWindowTitle(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	b := w.Bounds
	r.DrawIconLabel(fluidui.Rect{X: b.X + 10, Y: b.Y, W: max(0, b.W-20), H: b.H}, w.Text, w.Icons, fluidui.TextProps{Size: 12, Weight: 600}, r.Theme.Foreground)
	if s.Focused {
		r.Border(b.Inset(3), 4, 1, r.Theme.Ring)
	}
	return true
}

package fluiduidemo

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

func (s *transitionStudy) updateSurfaces() {
	t := ApplicationTheme(s.demo.Dark)
	if s.surfaceDark != s.demo.Dark {
		s.surfaceDark = s.demo.Dark
		s.effectCard.Surface.Fill.Color = t.Card
		if s.cardExpanded {
			s.effectCard.Surface.Fill.Color = t.Accent
		}
		s.effectCard.Surface.Border.Color = t.Border
	}
	for _, item := range []struct {
		w    *fluidui.Widget
		fill color.NRGBA
	}{
		{s.sidebar, t.Sidebar}, {s.library, t.Card}, {s.inspector, t.Card},
	} {
		if item.w.Surface == nil {
			item.w.Surface = &fluidui.SurfaceStyle{}
		}
		item.w.Surface.Fill.Color = item.fill
		item.w.Surface.Border.Color = t.Border
		item.w.Surface.BorderWidth = 1
	}
}

// The label is revealed by the growing control rather than scaled with it.
// Icons keep one fixed inset, so the original target remains recognisable.
func paintExpandingNavigation(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
	b, t := w.Bounds, r.Theme
	selected := 0.0
	if state.Checked {
		selected = 1
	}
	if state.Progress != nil {
		selected = state.Progress.Checked
	}
	fill := t.Accent
	fill.A = uint8(float64(fill.A) * selected)
	if state.Hovered && selected == 0 {
		fill = t.Secondary
	}
	r.Fill(b, b.H/2, fill)
	ink := t.Foreground
	if !state.Checked {
		ink = t.MutedForeground
	}
	_ = r.DrawIcon(fluidui.Rect{X: b.X + 10, Y: b.Y + (b.H-16)/2, W: 16, H: 16}, w.Icons.Leading, fluidui.IconOptions{Color: ink})
	amount := max(0, min(1, (b.W-42)/60))
	r.Clip(b.Inset(2), b.H/2, func() {
		r.WithOpacity(amount, func() { r.Text(fluidui.Rect{X: b.X + 34, Y: b.Y, W: 76, H: b.H}, w.Text, 12, 500, ink, false) })
	})
	if state.Focused {
		r.Border(b.Inset(1), b.H/2, 1, t.Ring)
	}
	return true
}

func paintProjectRow(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
	b, t := w.Bounds, r.Theme
	if state.Hovered || state.Pressed {
		r.Fill(b, 6, t.Secondary)
	}
	_ = r.DrawIcon(fluidui.Rect{X: b.X + 8, Y: b.Y + (b.H-16)/2, W: 16, H: 16}, w.Icons.Leading, fluidui.IconOptions{Color: t.MutedForeground})
	r.Text(fluidui.Rect{X: b.X + 34, Y: b.Y, W: max(0, b.W-42), H: b.H}, w.Text, 12, 400, t.Foreground, false)
	if state.Focused {
		r.Border(b.Inset(1), 6, 1, t.Ring)
	}
	return true
}

func paintDocumentRow(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
	b, t := w.Bounds, r.Theme
	fill := color.NRGBA{}
	if w.ID == "transition-document-0" {
		fill = t.Secondary
	}
	if state.Hovered {
		fill = t.Accent
	}
	r.Fill(b, 7, fill)
	r.Clip(b.Inset(8), 0, func() {
		r.Text(fluidui.Rect{X: b.X + 10, Y: b.Y + 9, W: b.W - 20, H: 20}, w.Text, 12, 600, t.Foreground, false)
		r.Text(fluidui.Rect{X: b.X + 10, Y: b.Y + 31, W: b.W - 20, H: 18}, w.Content, 11, 400, t.MutedForeground, false)
		r.Text(fluidui.Rect{X: b.X + 10, Y: b.Y + 52, W: b.W - 20, H: 16}, "Today", 10, 400, t.MutedForeground, false)
	})
	if state.Focused {
		r.Border(b.Inset(1), 7, 1, t.Ring)
	}
	return true
}

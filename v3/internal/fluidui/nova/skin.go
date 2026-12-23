package nova

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// Skin returns Nova's look as a skin. Install it with UI.SetSkin together with
// the Dark theme to restyle plain ui.* widgets, menus and tab strips without
// calling nova.New*. The constructors remain for Nova's extra widgets
// (pill buttons, search bars, notifications, the showcase).
func Skin() fluidui.Skin { return skin{} }

type skin struct{ fluidui.DefaultSkin }

func (skin) PaintControl(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	switch w.Kind {
	case fluidui.TextKind:
		return paintText(r, w, s)
	case fluidui.CardKind:
		paintPanel(r, w.Bounds)
		return true
	}
	return paintControl(r, w, s)
}

func (skin) PaintFrame(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	return paintFrame(r, w, s)
}

func (skin) PaintSurface(r *fluidui.Renderer, s *fluidui.SurfacePaint) bool {
	switch s.Kind {
	case fluidui.SurfaceTabsList:
		paintTabList(r, s.Bounds)
	case fluidui.SurfaceCard:
		paintPanel(r, s.Bounds)
	default:
		return false
	}
	return true
}

func (skin) Metrics() fluidui.Metrics { return metrics }

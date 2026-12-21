package gallery

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// look is the gallery's family: the Borealis skin with its light and dark themes.
var look, _ = skins.Lookup(skins.Borealis)

// Theme is the gallery's light or dark Borealis theme.
func Theme(dark bool) fluidui.Theme {
	if dark {
		return look.Dark
	}
	return look.Light
}

// studioText is a single line of text at a size and weight, muted or not, that shortens
// with an ellipsis rather than wrapping.
func studioText(id, text string, size float64, weight int, muted bool) fluidui.Element {
	e := fluidui.NewText(text, fluidui.TextProps{Size: size, Weight: weight}).ID(id).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(size + 7), NoShrink: true})
	e.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		ink := r.Theme.Foreground
		if muted {
			ink = r.Theme.MutedForeground
		}
		r.WithOpacity(state.DisabledOpacity(.45), func() {
			r.Text(w.Bounds, fitText(r, w.Text, w.Bounds.W, size, weight), size, weight, ink, false)
		})
		return true
	}
	return e
}

// fitText is text, or as much of it as fits width followed by an ellipsis.
func fitText(r *fluidui.Renderer, text string, width, size float64, weight int) string {
	if measured, _ := r.Measure(text, size, weight); measured <= width {
		return text
	}
	if measured, _ := r.Measure("…", size, weight); measured > width {
		return ""
	}
	runes := []rune(text)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if measured, _ := r.Measure(string(runes[:mid])+"…", size, weight); measured <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:lo]) + "…"
}

// studyField is a labelled control whose label is also its accessible name.
func studyField(id, label string, control fluidui.Element) fluidui.Element {
	name := label
	control.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &name}
	return inspectorField(id, label, control)
}

// studySection is a titled card of controls.
func studySection(id, title, description string, children ...fluidui.Element) fluidui.Element {
	body := []fluidui.Element{studioText(id+"-title", title, 16, 600, false), studioText(id+"-description", description, 12, 400, true).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(20), NoShrink: true, Margin: fluidui.Edges{Bottom: 6}})}
	body = append(body, children...)
	e := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(20), Gap: 6}, body...).ID(id)
	e.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 8, r.Theme.Card)
		r.Border(b, 8, 1, r.Theme.Border)
	}
	return e
}

// workspaceBody is the content of a docked panel: a padded column filling it.
func workspaceBody(id string, children ...fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Percent(100), Gap: 10, Padding: fluidui.AllEdges(14)}, children...).ID(id)
}

// inspectorField is a control with a small muted label above it.
func inspectorField(id, label string, control fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6}, studioText(id+"-label", label, 12, 400, true), control).ID(id)
}

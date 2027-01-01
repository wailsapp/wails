package fluidui

// Portal widgets retain their document palette even though they paint outside
// the parent's traversal. Limit the walk defensively, as other ancestry helpers do.
// fallback is the palette of a widget with no Theme or Recolor above it.
func (ui *UI) widgetTheme(w *Widget, fallback Theme) Theme {
	return ui.themeWithin(w, fallback, len(ui.widgets))
}

// themeWithin is widgetTheme, with what is left of the walk's limit.
func (ui *UI) themeWithin(w *Widget, fallback Theme, limit int) Theme {
	for ; w != nil && limit >= 0; limit-- {
		if state := w.componentMorph; state != nil && state.themeActive {
			return blendMorphTheme(state.fromTheme, ui.ownTheme(w, limit), clamp(state.progress.value, 0, 1))
		}
		if w.Theme != nil || w.Recolor != nil {
			return ui.ownTheme(w, limit)
		}
		w = ui.parentOf(w)
	}
	return fallback
}

// ownTheme is the palette w draws with: its Theme, or else what it inherits, with
// its Recolor over that, read as it draws so that it follows the theme. What it
// inherits starts from the palette being drawn, not from a caller's fallback, which
// in a walk of the tree is the parent's and so has this Recolor's ancestors in it.
func (ui *UI) ownTheme(w *Widget, limit int) Theme {
	if w.Theme != nil {
		return w.Recolor.Over(*w.Theme)
	}
	return w.Recolor.Over(ui.themeWithin(ui.parentOf(w), ui.renderTheme, limit-1))
}

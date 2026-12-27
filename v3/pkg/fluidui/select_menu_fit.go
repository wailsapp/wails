package fluidui

// A select's menu fits its labels. A select's menu was exactly as
// wide as the field, so a label longer than the field ran under the
// selection mark and was cut at the panel's edge mid-word: Constructor's
// Inspector offered "Rows where Enrolment ▸ Started on is" with the rest
// gone. The menu now grows to its longest label, up to selectMenuMaxWidth
// and the viewport (the viewport clamp moves it left when it would run off
// the window), and a label still longer than its row is cut short with an
// ellipsis. A menu whose labels fit keeps the field's width, and a select
// with PopupBounds keeps them. Growing needs the host's text measurer; a
// UI without one keeps the field's width.

// selectMenuMaxWidth is the widest a select's menu grows to fit its labels.
const selectMenuMaxWidth = 420.0

// selectRowChrome is the width a select menu keeps besides a label: the
// panel's and the row's insets, and the selection mark.
const selectRowChrome = 50.0

// selectMenuFitWidth is the width of w's menu, width when its labels fit.
func (ui *UI) selectMenuFitWidth(w *Widget, width float64) float64 {
	if w == nil || w.Kind != SelectKind || ui.MeasureWidget == nil || w.PopupBounds.W > 0 && w.PopupBounds.H > 0 {
		return width
	}
	size := ui.menuFontSize(w)
	need := 0.0
	for _, option := range w.Options {
		if option.Kind == MenuSeparator || len(option.Children) > 0 || option.Label == "" {
			continue
		}
		label, _ := ui.MeasureWidget(&Widget{Kind: TextKind, Text: option.Label, Size: size})
		extra := selectRowChrome
		if option.Icons.any() {
			extra += 2 * (menuLabelStyle.iconSize + menuLabelStyle.gap)
		}
		need = max(need, label+extra)
	}
	if need <= width {
		return width
	}
	return min(need, max(width, selectMenuMaxWidth))
}

// fitSelectLabel is label cut short with an ellipsis to room, as it fits.
func (r *Renderer) fitSelectLabel(label string, style iconLabelStyle, room float64) string {
	if label == "" || room <= 0 {
		return label
	}
	if width, _ := r.Measure(label, style.fontSize, style.weight); width <= room {
		return label
	}
	return r.ellipsize(label, style.fontSize, style.weight, room)
}

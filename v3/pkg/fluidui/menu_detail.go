package fluidui

// A menu row's Detail: muted secondary text after the label, at
// the row's right, as a shortcut is, such as the expression a computed
// column preset writes beside its plain name ("On hand", then
// "sum(movements.qty where …) - …"). It gives way to the label: it is cut
// short with an ellipsis to the room the label leaves, and left out when
// that is too little to read. A menu grows for it up to menuDetailMaxWidth.

// menuDetailMaxWidth is the most width a detail adds to a menu.
const menuDetailMaxWidth = 300.0

// menuDetailGap is the space between a label and its detail.
const menuDetailGap = 16.0

// menuDetailSize is a detail's text size in a menu whose rows are size.
func menuDetailSize(size float64) float64 { return max(1, size-1) }

// menuDetail draws option's detail at the right of b, the room for its
// label and detail, and returns the width it takes from the label.
func (r *Renderer) menuDetail(b Rect, option SelectOption, style iconLabelStyle) float64 {
	labelWidth, _ := r.Measure(option.Label, style.fontSize, style.weight)
	room := b.W - labelWidth - menuDetailGap
	if room < 40 {
		return 0
	}
	size := menuDetailSize(style.fontSize)
	text := option.Detail
	width, _ := r.Measure(text, size, 400)
	if width > room {
		text = r.ellipsize(option.Detail, size, 400, room)
		width, _ = r.Measure(text, size, 400)
	}
	r.Text(Rect{b.X + b.W - width, b.Y, width, b.H}, text, size, 400, r.Theme.MutedForeground, false)
	return width + menuDetailGap
}

// menuDetailWidth is the width option's detail adds to its menu.
func (ui *UI) menuDetailWidth(option SelectOption, fontSize float64) float64 {
	if option.Detail == "" {
		return 0
	}
	size := menuDetailSize(fontSize)
	width := float64(len([]rune(option.Detail))) * size / 2
	if ui.MeasureWidget != nil {
		width, _ = ui.MeasureWidget(&Widget{Kind: TextKind, Text: option.Detail, Size: size})
	}
	return min(width, menuDetailMaxWidth) + menuDetailGap
}

// menuOptionDescription is what a screen reader hears after a menu row's
// label: its shortcut, else its detail.
func menuOptionDescription(option SelectOption) string {
	if option.Shortcut != "" {
		return option.Shortcut
	}
	return option.Detail
}

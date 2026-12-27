package fluidui

import (
	"image/color"
	"math"
	"strings"
)

// TextAlign places each line of a Text across its width. The zero value is the
// start edge, which is the right in right-to-left text.
type TextAlign uint8

const (
	TextAlignStart TextAlign = iota
	TextAlignCenter
	TextAlignEnd
)

// TextAlign places each line of a Text across the width it is given.
func (e Element) TextAlign(a TextAlign) Element {
	return e.mutate(func(w *Widget) { w.TextAlign = a })
}

// Truncate keeps a Text to one line, shortened with an ellipsis when it does not
// fit. Without it a Text wraps to its width. Truncate(false) wraps again.
func (e Element) Truncate(v ...bool) Element {
	return e.mutate(func(w *Widget) { w.Truncate = flag(v) })
}

// SelectOnFocus makes a single-line field select all of its text when it takes
// focus, by keyboard or by a press, so that typing replaces what it shows: a
// number or a date that a form starts with. SelectOnFocus(false) turns it off.
func (e Element) SelectOnFocus(v ...bool) Element {
	return e.mutate(func(w *Widget) { w.SelectOnFocus = flag(v) })
}

// A Text wraps at the width layout gives it, measured with the same functions and
// cache as typography and MeasureWrappedText, and paints one line per row. Text that
// fits measures and paints exactly as one line always has: its width is the text's,
// and its height the one line's.

// textWrapSlack is how far short of a line's width a box may be and still hold it
// on one line, for flex arithmetic that shares out a row to within a rounding error.
const textWrapSlack = .5

// textWrapState holds a Text's wrapped lines: those layout measured, which are
// dropped before each layout, and those the renderer painted, kept between frames.
type textWrapState struct {
	measured, painted typographyWrapCache
}

func (w *Widget) textWrapState() *textWrapState {
	if w.textWrap == nil {
		w.textWrap = &textWrapState{}
	}
	return w.textWrap
}

// wraps reports whether a Text takes part in wrapping at all.
func (w *Widget) wraps() bool { return w.Kind == TextKind && !w.Truncate }

// naturalText is a Text's size at width: one line when it fits or when it is
// truncated, and otherwise the lines it wraps to, each the height of one line.
func (ui *UI) naturalText(w *Widget, width float64) (float64, float64) {
	x, y, _ := ui.wrappedText(w, width)
	return x, y
}

// wrappedText measures a Text at width, and says how many lines it wraps to there.
func (ui *UI) wrappedText(w *Widget, width float64) (x, y float64, lines int) {
	pad := Edges{}
	if w.Flex != nil {
		pad = flexPadding(w, w.Flex.Padding)
	}
	across, down := pad.Left+pad.Right, pad.Top+pad.Bottom
	x, line := ui.MeasureWidget(w)
	x, line = ui.skinMeasure(w, x, line)
	breaks := strings.ContainsRune(w.Text, '\n')
	unbounded := !finite(width) || width <= 0
	if !w.wraps() || w.Text == "" || !breaks && (unbounded || width+textWrapSlack >= x+across) {
		return x + across, line + down, 1
	}
	// Text that wraps takes the whole width, as a view's and a browser's does; text
	// with line breaks that fits takes its widest line.
	if widest := ui.widestParagraph(w); unbounded || widest+across <= width+textWrapSlack {
		width = widest + across
	}
	wrapped := ui.textLines(w, max(1, width-across))
	lines = max(1, len(wrapped))
	return width, float64(lines)*line + down, lines
}

// widestParagraph is the width of the widest line a Text's line breaks make.
func (ui *UI) widestParagraph(w *Widget) float64 {
	key := typographyWrapKey{text: w.Text, family: widgetFontFamily(w), direction: widgetDirection(w), ui: ui, scale: ui.TextScale(), size: w.textSize(), weight: w.Weight}
	return w.textWrapState().measured.widest(key, func() float64 {
		measure := componentTextMeasurer(ui, w, w.textSize(), w.Weight)
		text := segmentText(w.Text)
		widest := 0.
		for start, end := range text.paragraphs() {
			widest = max(widest, measure(string(text.runes[start:end])))
		}
		return widest
	})
}

// wrapSource is the text a Text wraps: its own, with the spaces it must not break
// at joined, in a table column that wraps only after its commas.
func (w *Widget) wrapSource() string {
	if w.commaBreaks {
		return breakAfterCommaText(w.Text)
	}
	return w.Text
}

// textLines wraps a Text for layout, through the layout's measurer.
func (ui *UI) textLines(w *Widget, width float64) []string {
	size, weight := w.textSize(), w.Weight
	text := w.wrapSource()
	key := typographyWrapKey{text: text, width: width, family: widgetFontFamily(w), direction: widgetDirection(w), ui: ui, scale: ui.TextScale(), size: size, weight: weight}
	return w.textWrapState().measured.lines(key, func() []string {
		return componentTextLinesForWidget(ui, w, text, width+textWrapSlack, size, weight)
	})
}

// paintedTextLines wraps a Text for the renderer, at what it paints in.
func (r *Renderer) paintedTextLines(w *Widget, width, size float64, weight int) []string {
	text := w.wrapSource()
	key := typographyWrapKey{text: text, width: width, family: r.textFamily, direction: r.textDirection, renderer: r, font: r.Font, scale: r.scale * r.TextScale(), size: size, weight: weight}
	return w.textWrapState().painted.lines(key, func() []string {
		lines := r.WrapText(text, width+textWrapSlack, size, weight)
		if w.commaBreaks {
			// The joined spaces are spaces again once the lines are found.
			spaced := make([]string, len(lines))
			for i, line := range lines {
				spaced[i] = strings.ReplaceAll(line, "\u00a0", " ")
			}
			return spaced
		}
		return lines
	})
}

// paintText paints a Text in b, its padding already taken off. A box that holds one
// line paints it as it always has, all of it on that line; one that holds more paints
// the lines that fit, centred down the box as a single line is, and ends the last
// with an ellipsis when more of the text is left over.
func (ui *UI) paintText(r *Renderer, w *Widget, b Rect, size float64, weight int, fg color.NRGBA) {
	text := w.Text
	if w.Truncate {
		if width, _ := r.Measure(text, size, weight); width > b.W {
			text = r.ellipsize(text, size, weight, b.W)
		}
		r.alignedText(w, b, text, 0, size, weight, fg)
		return
	}
	var lines []string
	if width, _ := r.Measure(text, size, weight); width > b.W+textWrapSlack || strings.ContainsRune(text, '\n') {
		lines = r.paintedTextLines(w, b.W, size, weight)
	}
	_, line := r.measureTextWidget("", w.textSize(), w.Weight)
	line *= r.TextScale()
	fits := int(math.Floor((b.H + .5) / line))
	if len(lines) <= 1 || fits <= 1 && !strings.ContainsRune(text, '\n') {
		r.alignedText(w, b, text, 0, size, weight, fg)
		return
	}
	shown := min(len(lines), max(1, fits))
	top := b.Y + (b.H-float64(shown)*line)/2
	offset := 0
	for i, lineText := range lines[:shown] {
		if at := strings.Index(text[offset:], lineText); at >= 0 {
			offset += at
		}
		start := offset
		offset = min(len(text), offset+len(lineText))
		if i == shown-1 && shown < len(lines) {
			lineText = r.ellipsize(lineText+lines[i+1], size, weight, b.W)
		}
		r.alignedText(w, Rect{b.X, top + float64(i)*line, b.W, line}, lineText, start, size, weight, fg)
	}
}

// alignedText paints one line of a Text at its TextAlign. Its start edge is the
// renderer's: the right in right-to-left text.
func (r *Renderer) alignedText(w *Widget, b Rect, text string, start int, size float64, weight int, fg color.NRGBA) {
	if w.TextAlign != TextAlignStart {
		// A line's last space is where it broke, and takes no room.
		text = strings.TrimRight(text, " ")
		width, _ := r.Measure(text, size, weight)
		if width < b.W {
			switch {
			case w.TextAlign == TextAlignCenter:
				b.X += (b.W - width) / 2
			case r.textDirection != RightToLeft:
				b.X += b.W - width
			}
			b.W = width
		}
	}
	r.widgetSyntaxText(w, b, text, start, size, weight, fg)
}

// textBaseline is the first line's baseline metrics of a Text wrapped at width, and
// false for one on one line, whose baseline the whole box gives as it always has.
func (ui *UI) textBaseline(w *Widget, width, height float64) (TextBaseline, bool) {
	if !w.wraps() || ui.MeasureWidget == nil {
		return TextBaseline{}, false
	}
	_, measured, lines := ui.wrappedText(w, width)
	if lines <= 1 {
		return TextBaseline{}, false
	}
	pad := Edges{}
	if w.Flex != nil {
		pad = flexPadding(w, w.Flex.Padding)
	}
	line := (measured - pad.Top - pad.Bottom) / float64(lines)
	top := pad.Top + max(0, height-measured)/2
	return TextBaseline{Size: w.textSize(), Weight: w.Weight, LineHeight: line / ui.TextScale(), Top: top}, true
}

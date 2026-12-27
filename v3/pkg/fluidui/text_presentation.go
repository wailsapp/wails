package fluidui

import (
	"context"
	"image/color"
	"math"
	"runtime/trace"
	"strconv"
	"strings"
)

func maskPasswordText(value string) string {
	return strings.Repeat("•", len([]rune(value)))
}

// textRenderDisplay returns the current text including any IME composition,
// with password input replaced only in the shallow render copy. The widget's
// real Text remains available to editing and application code.
func (ui *UI) textRenderDisplay(w *Widget) *Widget {
	display := ui.textDisplay(w)
	if !display.Password || display.Kind != InputKind {
		return display
	}
	copy := *display
	copy.Text = maskPasswordText(copy.Text)
	return &copy
}

// textRow offsets address runes in the original value, including explicit line
// breaks. advances shares the same shaping measurements as the rendered text.
type textRow struct {
	start, end int
	byteStart  int
	newline    bool
	advances   []float64
	stops      []int
}

type textPresentation struct {
	value                 string
	width                 float64
	kind                  Kind
	font                  string
	scale                 float64
	fontSize, lineHeight  float64
	textScale             float64
	insets                Edges
	gutterWidth           float64
	borderless            bool
	lineOffset            float64
	rows                  []textRow
	measured              bool
	glyphWidths           map[rune]float64
	scrollX, scrollY      float64
	restoredScroll        bool
	reveal                bool
	preferredX            float64
	hasPreferredX         bool
	byteOffsets           []int
	caretRow, caretOffset int
}

// Rendering can measure rows directly; input callers still need provisional rows.
func (ui *UI) textPresentationState(w *Widget) (*textPresentation, bool) {
	p := w.textPresentation
	if p == nil {
		p = &textPresentation{textScale: ui.TextScale(), fontSize: 14, lineHeight: 20 * ui.TextScale(), caretRow: -1, caretOffset: -1}
		w.textPresentation = p
	}
	insets := Edges{Top: 1, Right: 13, Bottom: 1, Left: 13}
	if w.Kind == TextareaKind {
		insets.Top, insets.Bottom = 9, 9
	}
	if w.Kind == TimePickerKind {
		insets.Left, insets.Right = 38, 40
	}
	if (w.Kind == InputKind || w.Kind == TextareaKind) && w.Flex != nil && w.Flex.Padding != (Edges{}) {
		insets = w.Flex.Padding
	}
	groupInsets, borderless := ui.inputGroupInsets(w)
	lineOffset := 0.
	if borderless {
		insets = groupInsets
	} else {
		shape := ui.buttonGroupShape(w)
		if shape.NoLeftBorder {
			insets.Left--
		}
		if shape.NoTopBorder {
			insets.Top--
			lineOffset -= .5
		}
	}
	gutter := 0.
	if w.Kind == TextareaKind && w.LineNumbers {
		digits := len(strconv.Itoa(strings.Count(w.Text, "\n") + max(w.LineNumberStart, 1)))
		gutter = max(28, float64(digits)*p.effectiveFontSize()*.7+16)
		if w.LineMarks != nil {
			gutter += lineMarkRoom
		}
		insets.Left += gutter
	}
	geometryChanged := p.insets != insets || p.borderless != borderless || p.lineOffset != lineOffset
	p.insets, p.borderless, p.lineOffset, p.gutterWidth = insets, borderless, lineOffset, gutter
	return p, geometryChanged || p.value != w.Text || p.width != w.Bounds.W || p.kind != w.Kind || len(p.rows) == 0
}

func (ui *UI) textPresentationFor(w *Widget) *textPresentation {
	p, changed := ui.textPresentationState(w)
	if changed {
		measure := func(s string) float64 {
			var width float64
			for _, ch := range s {
				if advance, ok := p.glyphWidths[ch]; ok {
					width += advance
				} else {
					width += p.effectiveFontSize() / 2
				}
			}
			return width
		}
		p.layout(w, measure)
		// The following Draw replaces these temporary estimates with shaped
		// measurements. No native renderer handle survives into input handling.
		p.font = ""
	}
	return p
}

func (p *textPresentation) layout(w *Widget, measure func(string) float64) {
	p.value, p.width, p.kind = w.Text, w.Bounds.W, w.Kind
	p.caretRow, p.caretOffset = -1, -1
	p.rows = p.rows[:0]
	b := textBoundariesFor(w)
	value := b.runes
	p.byteOffsets = p.byteOffsets[:0]
	for i := range w.Text {
		p.byteOffsets = append(p.byteOffsets, i)
	}
	p.byteOffsets = append(p.byteOffsets, len(w.Text))
	if isSingleLineEditor(w) {
		p.appendRow(b, 0, len(value), false, measure)
		return
	}
	width := p.contentWidth(w)
	if w.Bounds.W <= 0 {
		width = math.Inf(1)
	}
	for start, end := range b.paragraphs() {
		if end == start {
			p.appendRow(b, start, end, end < len(value), measure)
		}
		for cursor := start; cursor < end; {
			stop := b.lineBreak(cursor, end, width, measure)
			p.appendRow(b, cursor, stop, stop == end && end < len(value), measure)
			cursor = stop
		}
	}
}

func (p *textPresentation) appendRow(b *textBoundaries, start, end int, newline bool, measure func(string) float64) {
	row := textRow{start: start, end: end, byteStart: p.byteOffsets[start], newline: newline, advances: make([]float64, end-start+1), stops: b.rowStops(start, end)}
	for offset := 1; offset < len(row.advances); offset++ {
		row.advances[offset] = measure(string(b.runes[start : start+offset]))
	}
	p.rows = append(p.rows, row)
}

func (ui *UI) prepareTextPresentation(r *Renderer, viewportWidth float64) {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.text-prepare").End()
	}
	for _, w := range ui.widgets {
		if !isTextEditor(w) || w.Kind == InputOTPKind || !ui.visible(w) {
			continue
		}
		w = ui.textRenderDisplay(w)
		p, changed := ui.textPresentationState(w)
		size, lineHeight := ui.editorTypography(w, viewportWidth)
		lineHeight *= r.TextScale()
		font := r.Font + "\x00" + r.fontFile + "\x00" + string(widgetFontFamily(w)) + "\x00" + string(widgetDirection(w))
		if r.gpu != nil {
			font += "\x00gpu"
		}
		if changed || p.font != font || p.scale != r.scale*r.TextScale() || p.fontSize != size || p.lineHeight != lineHeight {
			if p.fontSize != size {
				p.hasPreferredX = false
			}
			p.fontSize, p.lineHeight, p.textScale = size, lineHeight, r.TextScale()
			// The line-number gutter must use this frame's effective font size.
			p, _ = ui.textPresentationState(w)
			p.measure(r, w, font)
		}
		p.clampScroll(w)
		if p.reveal {
			p.revealCaret(w)
			p.reveal = false
		}
		p.restoredScroll = false
	}
}

func (p *textPresentation) measure(r *Renderer, w *Widget, font string) {
	size := p.fontSize
	reuseWidths := p.font == font && p.value == w.Text
	r.withWidgetText(w, func() {
		measure := func(s string) float64 { width, _ := r.Measure(s, size, 400); return width }
		p.layout(w, measure)
		p.font, p.scale, p.measured = font, r.scale*r.TextScale(), true
		if !reuseWidths || p.glyphWidths == nil {
			p.glyphWidths = make(map[rune]float64)
		} else {
			clear(p.glyphWidths)
		}
		for _, ch := range w.Text {
			if _, exists := p.glyphWidths[ch]; !exists {
				p.glyphWidths[ch] = measure(string(ch))
			}
		}
	})
}

func (p *textPresentation) rowAt(offset int) int {
	if p.caretOffset == offset && p.caretRow >= 0 && p.caretRow < len(p.rows) {
		row := p.rows[p.caretRow]
		if offset >= row.start && offset <= row.end {
			return p.caretRow
		}
	}
	for index, row := range p.rows {
		if offset < row.end || offset == row.end && (row.newline || index == len(p.rows)-1) {
			return index
		}
	}
	return len(p.rows) - 1
}

func (row textRow) x(offset int) float64 {
	return row.advances[max(0, min(len(row.advances)-1, offset-row.start))]
}

func (row textRow) closest(x float64) int {
	previous := row.start
	for _, next := range row.stops[1:] {
		if x < (row.x(previous)+row.x(next))/2 {
			return previous
		}
		previous = next
	}
	return row.end
}

func (p *textPresentation) clampScroll(w *Widget) {
	if isSingleLineEditor(w) {
		p.scrollX = clamp(p.scrollX, 0, math.Max(0, p.rows[0].x(p.rows[0].end)+1-p.contentWidth(w)))
		p.scrollY = 0
	} else {
		p.scrollX = 0
		p.scrollY = clamp(p.scrollY, 0, math.Max(0, float64(len(p.rows))*p.lineHeight-p.contentHeight(w)))
	}
}

func (p *textPresentation) revealCaret(w *Widget) {
	line := p.rowAt(w.cursor)
	if isSingleLineEditor(w) {
		x := p.rows[line].x(w.cursor)
		p.scrollX += revealDelta(x, 1, p.scrollX, p.contentWidth(w))
	} else {
		p.scrollY += revealDelta(float64(line)*p.lineHeight, p.lineHeight, p.scrollY, p.contentHeight(w))
	}
	p.clampScroll(w)
}

func (ui *UI) textEditReveal(w *Widget) {
	if w.Kind == InputOTPKind {
		return
	}
	p := ui.textPresentationFor(w)
	p.restoredScroll = false
	p.reveal = true
	p.revealCaret(w)
}

func (ui *UI) textEditResetColumn(w *Widget) {
	w.preferredColumn = -1
	if p := w.textPresentation; p != nil {
		p.hasPreferredX = false
	}
}

func (ui *UI) textEditVertical(w *Widget, delta int) int {
	p := ui.textPresentationFor(w)
	if !p.measured {
		old := w.cursor
		key := KeyDown
		if delta < 0 {
			key = KeyUp
		}
		moveVertical(w, []rune(w.Text), key)
		next := textBoundariesFor(w).snap(w.cursor, false)
		w.cursor = old
		return next
	}
	line := p.rowAt(w.cursor)
	if !p.hasPreferredX {
		p.preferredX, p.hasPreferredX = p.rows[line].x(w.cursor), true
	}
	target := max(0, min(len(p.rows)-1, line+delta))
	if target == line {
		return w.cursor
	}
	next := p.rows[target].closest(p.preferredX)
	p.caretRow, p.caretOffset = target, next
	return next
}

func (ui *UI) textEditHomeEnd(w *Widget, end bool) int {
	if w.Kind == InputOTPKind {
		if end {
			return len([]rune(w.Text))
		}
		return 0
	}
	p := ui.textPresentationFor(w)
	line := p.rowAt(w.cursor)
	next := p.rows[line].start
	if end {
		next = p.rows[line].end
	}
	p.caretRow, p.caretOffset = line, next
	return next
}

func (ui *UI) textCaretAt(w *Widget, x, y float64) int {
	x, y = ui.inputPoint(w, x, y)
	p := ui.textPresentationFor(w)
	b := ui.worldBounds(w)
	line := 0
	if w.Kind == TextareaKind {
		line = max(0, min(len(p.rows)-1, int(math.Floor((y-b.Y-p.insets.Top+p.scrollY)/p.lineHeight))))
	}
	offset := p.rows[line].closest(x - b.X - p.insets.Left + p.scrollX)
	p.caretRow, p.caretOffset = line, offset
	return offset
}

func (ui *UI) textPointerDown(w *Widget, x, y float64, extend bool) bool {
	if !isTextEditor(w) || !ui.available(w) {
		return false
	}
	if w.Kind == InputOTPKind {
		return ui.inputOTPPointerDown(w, x, y, extend)
	}
	if ui.lineMarkPress(w, x, y) || ui.textThumbPress(w, x, y) {
		return true
	}
	ui.textEditResetColumn(w)
	ui.textSelectAll = ""
	clicks := ui.textClickCount(w, x, y)
	if w.SelectOnFocus && !extend && ui.pressGaveFocus == w.ID && isSingleLineEditor(w) {
		// the press that focused the field selects all of it, as Tab does
		ui.pressGaveFocus = ""
		w.selectionAnchor, w.cursor = 0, len([]rune(w.Text))
		ui.textSelecting, ui.textSelectAll = w.ID, w.ID
		ui.textEditReveal(w)
		return true
	}
	if clicks >= 2 && !extend && isSingleLineEditor(w) {
		// a double-click in a single-line field selects all of its text
		w.selectionAnchor, w.cursor = 0, len([]rune(w.Text))
		ui.textSelecting, ui.textSelectAll = w.ID, w.ID
		ui.textEditReveal(w)
		return true
	}
	w.cursor = ui.textCaretAt(w, x, y)
	if !extend {
		w.selectionAnchor = w.cursor
	}
	ui.textSelecting = w.ID
	ui.textEditReveal(w)
	return true
}

// A press is part of a double-click when it comes within this long (seconds on
// the UI's animation clock) and this far (pixels) of the previous press on the
// same field.
const (
	textDoubleClickSeconds  = 0.5
	textDoubleClickDistance = 4.0
)

type textClickState struct {
	id    string
	at    float64
	x, y  float64
	count int
}

// textClickCount counts the presses in a row on field w, this one included.
func (ui *UI) textClickCount(w *Widget, x, y float64) int {
	c := &ui.textClick
	elapsed := ui.AnimationTime - c.at
	if c.id == w.ID && elapsed >= 0 && elapsed <= textDoubleClickSeconds &&
		math.Abs(x-c.x) <= textDoubleClickDistance && math.Abs(y-c.y) <= textDoubleClickDistance {
		c.count++
	} else {
		c.count = 1
	}
	c.id, c.at, c.x, c.y = w.ID, ui.AnimationTime, x, y
	return c.count
}

func (ui *UI) textPointerMove(x, y float64) bool {
	w := ui.byID[ui.textSelecting]
	if !isTextEditor(w) || !ui.available(w) {
		ui.textSelecting = ""
		return false
	}
	if w.Kind == InputOTPKind {
		return ui.inputOTPPointerMove(w, x, y)
	}
	if ui.textSelectAll == w.ID {
		return true // (the text a double-click selected stays selected)
	}
	if ui.textThumb == w.ID {
		_, y = ui.inputPoint(w, x, y)
		ui.textThumbMove(w, y)
		return true
	}
	w.cursor = ui.textCaretAt(w, x, y)
	ui.textEditReveal(w)
	return true
}

func (ui *UI) textPointerUp(x, y float64) bool {
	ui.textThumb = ""
	if ui.textSelecting == "" {
		return false
	}
	ui.textPointerMove(x, y)
	ui.textSelecting = ""
	ui.captured = ""
	return true
}

func (ui *UI) textWheel(w *Widget, dx, dy float64) bool {
	if !isTextEditor(w) || w.Kind == InputOTPKind || !ui.available(w) {
		return false
	}
	if w.Kind == TimePickerKind {
		if dy == 0 {
			return false
		}
		delta := -1
		if dy > 0 {
			delta = 1
		}
		ui.stepTimePicker(w, delta, true)
		return true
	}
	p := ui.textPresentationFor(w)
	dx, dy = ui.inputVector(w, dx, dy)
	oldX, oldY := p.scrollX, p.scrollY
	if w.Kind == TextareaKind {
		p.scrollY += dy
	} else {
		p.scrollX += dx
	}
	p.clampScroll(w)
	return oldX != p.scrollX || oldY != p.scrollY
}

func (r *Renderer) inputFrame(b Rect, s State, content func()) {
	r.inputFrameShape(b, s, controlShape{}, content)
}

func (r *Renderer) inputFrameShape(b Rect, s State, shape controlShape, content func()) {
	r.controlShapeFocus(b, r.Theme.Corner(RadiusMD), s, alpha(r.Theme.Ring, .5), shape, func() {
		if !s.GlassSurface {
			r.shadowXsShape(b, r.Theme.Corner(RadiusMD), false, shape)
		}
		border := r.Theme.Input
		border = mixColor(border, r.Theme.Ring, s.focusAmount())
		if s.Invalid {
			border = r.Theme.Destructive
		}
		var bg color.Color = color.NRGBA{}
		if r.Theme.Dark {
			bg = alpha(r.Theme.Input, .3)
		}
		if !s.GlassSurface {
			r.boxShape(b, r.Theme.Corner(RadiusMD), bg, border, shape)
		}
		content()
	})
}

// Input and Textarea use shadcn's text-base/md:text-sm styling. The breakpoint
// follows logical viewport pixels, independent of the backing surface density.
func (r *Renderer) editorTypography() (size, lineHeight float64) {
	return editorTypographyAtWidth(float64(r.width) / r.scale)
}

// editorTypography is the font size and unscaled line height of a text field's
// text, in a window viewportWidth wide: the field's own size, else the skin's,
// else what suits the window's width.
func (ui *UI) editorTypography(w *Widget, viewportWidth float64) (size, lineHeight float64) {
	size, lineHeight = editorTypographyAtWidth(viewportWidth)
	if w.Size > 0 {
		size, lineHeight = w.Size, w.Size*1.5
	} else if ui.skin != nil {
		if skinSize := ui.skin.Metrics().EditorFontSize; skinSize > 0 {
			size, lineHeight = skinSize, skinSize*1.5
		}
	}
	if ui.commandOwner(w) != nil {
		size, lineHeight = 14, 20
	}
	return size, lineHeight
}

func editorTypographyAtWidth(width float64) (size, lineHeight float64) {
	if width < 768 {
		return 16, 24
	}
	return 14, 20
}

func (r *Renderer) textareaFrame(b Rect, s State, content func()) {
	r.inputFrame(b, s, func() {
		content()
		r.resizer(b)
	})
}

func (ui *UI) drawTextControl(r *Renderer, w *Widget, s State) {
	p := ui.textPresentationFor(w)
	if p.borderless {
		r.WithOpacity(s.DisabledOpacity(.5), func() { ui.drawEditableText(r, w, p, s) })
		return
	}
	content := func() {
		ui.drawEditableText(r, w, p, s)
		if w.Kind == TextareaKind && w.AllowResize {
			r.resizer(w.Bounds)
		}
	}
	if ui.skinFrame(r, w, ControlState{State: s}) {
		r.WithOpacity(s.DisabledOpacity(.5), content)
		return
	}
	r.inputFrameShape(w.Bounds, s, ui.buttonGroupShape(w), content)
}

// Numbers follow the same wrapped rows and vertical offset as caret placement.
// Only the first visual row of a source line gets a number.
func (ui *UI) drawLineNumbers(r *Renderer, w *Widget, p *textPresentation) {
	b := w.Bounds
	gutter := Rect{b.X, b.Y + 1, p.gutterWidth, max(0, b.H-2)}
	r.clip(gutter, 0, func() {
		r.Fill(Rect{b.X + p.gutterWidth - 1, b.Y + 6, 1, max(0, b.H-12)}, 0, r.Theme.Border)
		line, first := max(w.LineNumberStart, 1), true
		// The line under the pointer shows the mark a click would give it, faintly.
		hovered := 0
		if w.LineMarks != nil && ui.hasPointer && ui.pointerActive {
			hovered, _ = ui.gutterLine(w, ui.pointerX, ui.pointerY)
		}
		for i, row := range p.rows {
			y := b.Y + p.insets.Top + float64(i)*p.lineHeight - p.scrollY
			if first && y+p.lineHeight >= gutter.Y && y <= gutter.Y+gutter.H {
				text := strconv.Itoa(line)
				width, _ := r.Measure(text, p.fontSize-1, 400)
				ink := r.Theme.MutedForeground
				if w.LineMarks[line]&LineStopped != 0 {
					ink = r.Theme.Foreground
				}
				r.Text(Rect{b.X + p.gutterWidth - width - 8, y, width, p.lineHeight}, text, p.fontSize-1, 400, ink, false)
				if mark := w.LineMarks[line]; mark != 0 {
					drawLineMark(r, Rect{b.X + 2, y, lineMarkRoom, p.lineHeight}, mark)
				} else if line == hovered {
					r.WithOpacity(.35, func() { drawLineMark(r, Rect{b.X + 2, y, lineMarkRoom, p.lineHeight}, LineBreakpoint) })
				}
			}
			first = row.newline
			if row.newline {
				line++
			}
		}
	})
}

func (ui *UI) drawEditableText(r *Renderer, w *Widget, p *textPresentation, s State) {
	b, value := w.Bounds, []rune(w.Text)
	clip := Rect{b.X + p.insets.Left, b.Y + 1, math.Max(0, b.W-p.insets.Left-p.insets.Right), math.Max(0, b.H-2)}
	if p.borderless {
		clip.Y, clip.H = b.Y, b.H
	}
	if w.Kind == TextareaKind {
		clip = b.Inset(1)
		if p.borderless {
			clip = b
		}
	}
	radius := 0.0
	if p.gutterWidth > 0 {
		ui.drawLineNumbers(r, w, p)
		clip.X += p.gutterWidth
		clip.W = max(0, clip.W-p.gutterWidth)
	}
	if w.Kind == TextareaKind && !p.borderless {
		radius = max(0, r.Theme.Corner(RadiusMD)-1)
	}
	r.clip(clip, radius, func() {
		if len(value) == 0 {
			if isSingleLineEditor(w) {
				r.Text(Rect{b.X + p.insets.Left, p.inputLineY(b), p.contentWidth(w), b.H}, w.Placeholder, p.fontSize, 400, r.Theme.MutedForeground, false)
			} else {
				for line, text := range r.WrapText(w.Placeholder, p.contentWidth(w), p.fontSize, 400) {
					r.Text(Rect{b.X + p.insets.Left, b.Y + p.insets.Top + float64(line)*p.lineHeight, p.contentWidth(w), p.lineHeight}, text, p.fontSize, 400, r.Theme.MutedForeground, false)
				}
			}
		} else {
			noteLine := max(w.LineNumberStart, 1)
			for index, row := range p.rows {
				if index > 0 && p.rows[index-1].newline {
					noteLine++
				}
				line := Rect{b.X + p.insets.Left - p.scrollX, b.Y + p.insets.Top + float64(index)*p.lineHeight - p.scrollY, p.contentWidth(w), p.lineHeight}
				if isSingleLineEditor(w) {
					line.Y, line.H = p.inputLineY(b), b.H
				}
				if line.Y+line.H < clip.Y || line.Y > clip.Y+clip.H {
					continue
				}
				if w.LineMarks[noteLine]&LineStopped != 0 {
					r.Fill(Rect{clip.X, line.Y, clip.W, line.H}, 0, stoppedLineInk(r.Theme))
				}
				ui.drawTextHighlights(r, w, row, line)
				ui.drawTextSelection(r, w, row, line, s)
				r.widgetSyntaxText(w, line, string(value[row.start:row.end]), row.byteStart, p.fontSize, 400, r.Theme.Foreground)
				ui.drawCompositionLine(r, w, p, row, line)
				if note := w.LineNotes[noteLine]; note != "" && (row.newline || index == len(p.rows)-1) {
					drawLineNote(r, line, row.x(row.end), note, p.fontSize)
				}
			}
		}
		if s.Focused && !s.Disabled && !w.noCaret && w.selectionAnchor == w.cursor && !ui.hostEdits(w) {
			r.Fill(textCaretBounds(w, p), 0, r.Theme.Foreground)
		}
	})
	if w.Kind == TextareaKind {
		ui.drawTextScrollbar(r, w)
	}
}

// TextHighlight is a run of a text field's text to mark, in rune offsets as
// Selection counts them. Strong marks one run out from the others, as a search
// does the match it is on. A run outside the text is not drawn.
type TextHighlight struct {
	Start, End int
	Strong     bool
}

func (ui *UI) drawTextHighlights(r *Renderer, w *Widget, row textRow, line Rect) {
	for _, mark := range w.TextHighlights {
		left, right := max(mark.Start, row.start), min(mark.End, row.end)
		if left >= right {
			continue
		}
		y, height := line.Y, w.textPresentation.lineHeight
		if isSingleLineEditor(w) {
			y = w.textPresentation.inputLineY(w.Bounds) + (w.Bounds.H-height)/2
		}
		box := Rect{line.X + row.x(left), y, row.x(right) - row.x(left), height}
		if mark.Strong {
			r.Fill(box, 2, alpha(r.Theme.Primary, .34))
			r.Border(box, 2, 1, r.Theme.Primary)
		} else {
			r.Fill(box, 2, alpha(r.Theme.Primary, .2))
		}
	}
}

func (ui *UI) drawTextSelection(r *Renderer, w *Widget, row textRow, line Rect, s State) {
	if !s.Focused || s.Disabled || w.selectionAnchor == w.cursor || ui.hostEdits(w) {
		return
	}
	start, end := min(w.selectionAnchor, w.cursor), max(w.selectionAnchor, w.cursor)
	left, right := max(start, row.start), min(end, row.end)
	newline := row.newline && end > row.end && start <= row.end
	if left >= right && !newline {
		return
	}
	x, width := row.x(left), row.x(right)-row.x(left)
	if newline {
		width += 4
	}
	y := line.Y
	height := w.textPresentation.lineHeight
	if isSingleLineEditor(w) {
		y = w.textPresentation.inputLineY(w.Bounds) + (w.Bounds.H-height)/2
	}
	r.Fill(Rect{line.X + x, y, math.Max(1, width), height}, 0, alpha(r.Theme.Primary, .22))
}

// StepTextSelection scrolls an active mouse selection while the pointer remains
// beyond the field's text viewport. Native adapters call it once per update.
func (ui *UI) StepTextSelection(seconds float64) {
	if !finite(seconds) || seconds <= 0 {
		return
	}
	w := ui.byID[ui.textSelecting]
	if w != nil && w.Kind == InputOTPKind {
		return
	}
	if !isTextEditor(w) || !ui.available(w) {
		ui.textSelecting = ""
		return
	}
	p := ui.textPresentationFor(w)
	b := ui.worldBounds(w)
	distance := func(value, start, end float64) float64 {
		if value < start {
			return value - start
		}
		if value > end {
			return value - end
		}
		return 0
	}
	step := math.Min(seconds, .05)
	x, y := ui.inputPoint(w, ui.pointerX, ui.pointerY)
	oldX, oldY := p.scrollX, p.scrollY
	if isSingleLineEditor(w) {
		p.scrollX += clamp(distance(x, b.X+p.insets.Left, b.X+b.W-p.insets.Right)*8, -600, 600) * step
	} else {
		p.scrollY += clamp(distance(y, b.Y+p.insets.Top, b.Y+b.H-p.insets.Bottom)*8, -600, 600) * step
	}
	p.clampScroll(w)
	if p.scrollX != oldX || p.scrollY != oldY {
		w.cursor = ui.textCaretAt(w, ui.pointerX, ui.pointerY)
	}
}

func (p *textPresentation) contentWidth(w *Widget) float64 {
	return math.Max(1, w.Bounds.W-p.insets.Left-p.insets.Right)
}
func (p *textPresentation) contentHeight(w *Widget) float64 {
	return math.Max(1, w.Bounds.H-p.insets.Top-p.insets.Bottom)
}
func (p *textPresentation) inputLineY(b Rect) float64 {
	return b.Y + (p.insets.Top-p.insets.Bottom)/2 + p.lineOffset
}

func (p *textPresentation) effectiveFontSize() float64 {
	if p.textScale == 0 {
		return p.fontSize
	}
	return p.fontSize * p.textScale
}

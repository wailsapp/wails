package fluidui

import (
	"image/color"
	"math"
)

// LineMark is what a Textarea's gutter shows beside a line. Marks combine: a line
// can have a breakpoint and be the one a debugger stopped at.
type LineMark uint8

const (
	// LineBreakpoint is a breakpoint: a filled dot.
	LineBreakpoint LineMark = 1 << iota
	// LineBreakpointOff is a breakpoint that will not stop, being turned off or not
	// placed by the debugger: a hollow dot.
	LineBreakpointOff
	// LineCondition is a breakpoint that stops only when something is so: a dot
	// with a bar across it.
	LineCondition
	// LineLog is a breakpoint that writes a message and does not stop: a diamond.
	LineLog
	// LineStopped is the line a debugger stopped at: an arrow, and the line lit up.
	LineStopped
)

// lineMarkRoom is the width the marks take, before the line numbers.
const lineMarkRoom = 14.

// lineNumberOf is the number a row's line shows: wrapped rows share their line's.
func (p *textPresentation) lineNumberOf(w *Widget, row int) int {
	line := max(w.LineNumberStart, 1)
	for i := 0; i < row && i < len(p.rows); i++ {
		if p.rows[i].newline {
			line++
		}
	}
	return line
}

// lineMarkPress makes a press on the line numbers of a Textarea with marks a
// GutterClick for that line. It reports whether it was one.
func (ui *UI) lineMarkPress(w *Widget, x, y float64) bool {
	line, on := ui.gutterLine(w, x, y)
	if on && line > 0 {
		ui.emit(w, GutterClick, line)
	}
	return on
}

// gutterLine is the line whose number is at a point of a Textarea with marks, and
// whether the point is on its numbers at all: past the last line it is, with no line.
func (ui *UI) gutterLine(w *Widget, x, y float64) (int, bool) {
	if w.Kind != TextareaKind || !w.LineNumbers || w.LineMarks == nil {
		return 0, false
	}
	x, y = ui.inputPoint(w, x, y)
	p := ui.textPresentationFor(w)
	b := ui.worldBounds(w)
	if p.gutterWidth <= 0 || x < b.X || x >= b.X+p.gutterWidth || y < b.Y || y > b.Y+b.H || len(p.rows) == 0 {
		return 0, false
	}
	row := int(math.Floor((y - b.Y - p.insets.Top + p.scrollY) / p.lineHeight))
	if row < 0 || row >= len(p.rows) {
		return 0, true // on the gutter, past the text: nothing to mark, and no caret to move
	}
	return p.lineNumberOf(w, row), true
}

// gutterMenu makes a secondary press on marked line numbers a GutterMenu.
func (ui *UI) gutterMenu(x, y float64) bool {
	order := ui.paintOrder()
	for i := len(order) - 1; i >= 0; i-- {
		w := order[i]
		if w.Kind != TextareaKind || w.LineMarks == nil || !ui.available(w) || !ui.pointVisible(w, x, y) || !ui.containsPoint(w, x, y) {
			continue
		}
		line, on := ui.gutterLine(w, x, y)
		if on && line > 0 {
			ui.emit(w, GutterMenu, line)
		}
		return on
	}
	return false
}

// stoppedLineInk lights the line a debugger stopped at, as editors do: amber, which
// says "here, for now" in either appearance.
func stoppedLineInk(t Theme) color.Color {
	a := uint8(46)
	if t.Dark {
		a = 40
	}
	return color.NRGBA{R: 245, G: 180, B: 0, A: a}
}

func drawLineMark(r *Renderer, b Rect, mark LineMark) {
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	size := min(10., b.H-4)
	dot := Rect{cx - size/2, cy - size/2, size, size}
	red := r.Theme.Destructive
	switch {
	case mark&LineLog != 0:
		half := size/2 + .5
		diamond := [][2]float64{{cx, cy - half}, {cx + half, cy}, {cx, cy + half}, {cx - half, cy}}
		if mark&LineBreakpointOff != 0 {
			r.Polygon(diamond, alpha(red, .35))
		} else {
			r.Polygon(diamond, red)
		}
	case mark&LineBreakpointOff != 0:
		r.Border(dot, size/2, 1.5, alpha(red, .8))
	case mark&(LineBreakpoint|LineCondition) != 0:
		r.Fill(dot, size/2, red)
		if mark&LineCondition != 0 {
			r.Fill(Rect{cx - size/4, cy - .75, size / 2, 1.5}, 0, r.Theme.DestructiveForeground)
		}
	}
	if mark&LineStopped != 0 {
		// An arrow pointing at the line, over the dot when there is one, as editors draw it.
		// A stem and a head: polygons are filled as convex shapes.
		amber := color.NRGBA{R: 245, G: 180, B: 0, A: 255}
		h, neck := size, b.X+b.W*.5
		r.Fill(Rect{b.X + 1, cy - h/4, neck - b.X - 1, h / 2}, 0, amber)
		r.Polygon([][2]float64{{neck - .5, cy - h/2 - .5}, {b.X + b.W, cy}, {neck - .5, cy + h/2 + .5}}, amber)
	}
}

// drawLineNote writes a line's note a little after its text, quieter than the code.
func drawLineNote(r *Renderer, line Rect, end float64, note string, size float64) {
	x := line.X + end + size*1.5
	width, _ := r.Measure(note, size-1, 400)
	box := Rect{x - size*.4, line.Y + line.H*.12, width + size*.8, line.H * .76}
	r.Fill(box, line.H*.2, alpha(r.Theme.Primary, .10))
	r.Text(Rect{x, line.Y, width + 2, line.H}, note, size-1, 400, r.Theme.MutedForeground, false)
}

// PointerPosition is where the pointer last was, in the UI's coordinates.
func (ui *UI) PointerPosition() (x, y float64) { return ui.pointerX, ui.pointerY }

// TextOffsetAt is the rune offset in a text field's text at a point, as a click there
// would place the caret, and whether the point is over its text rather than its
// border, gutter or the room past its last line. The caret does not move.
func (ui *UI) TextOffsetAt(id string, x, y float64) (int, bool) {
	w := ui.byID[id]
	if !isTextEditor(w) || !ui.available(w) || w.Kind == InputOTPKind {
		return 0, false
	}
	px, py := ui.inputPoint(w, x, y)
	p := ui.textPresentationFor(w)
	b := ui.worldBounds(w)
	if px < b.X+p.insets.Left || px > b.X+b.W-p.insets.Right || py < b.Y || py > b.Y+b.H || len(p.rows) == 0 {
		return 0, false
	}
	row := 0
	if w.Kind == TextareaKind {
		row = int(math.Floor((py - b.Y - p.insets.Top + p.scrollY) / p.lineHeight))
		if row < 0 || row >= len(p.rows) {
			return 0, false
		}
	}
	keepRow, keepOffset := p.caretRow, p.caretOffset
	offset := p.rows[row].closest(px - b.X - p.insets.Left + p.scrollX)
	p.caretRow, p.caretOffset = keepRow, keepOffset
	return offset, true
}

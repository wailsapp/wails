package fluidui

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type hoverCardLine struct {
	row    textRow
	bounds Rect
	weight int
}

type hoverCardText struct {
	title, body string
	width       float64
	value       []rune
	lines       []hoverCardLine
	height      float64
	measured    bool
	font        string
	scale       float64
}

func (ui *UI) prepareHoverCardText(w *Widget) {
	c, width := w.HoverCard, max(0, w.Bounds.W-34)
	title, body := collapseTooltipWhitespace(w.Text), collapseTooltipWhitespace(w.Content)
	measured := ui.MeasureWidget != nil
	if c.text.title == title && c.text.body == body && c.text.width == width && c.text.measured == measured && c.text.lines != nil {
		return
	}
	if c.text.title != title || c.text.body != body {
		c.selectionAnchor, c.caret, c.hasSelection = 0, 0, false
	}
	t := hoverCardText{title: title, body: body, width: width, measured: measured, lines: []hoverCardLine{}, font: c.text.font, scale: c.text.scale}
	text := title
	if title != "" && body != "" {
		text += "\n"
	}
	t.value = []rune(text + body)
	start, y := 0, 16.
	appendParagraph := func(value string, weight int) {
		for _, wrapped := range overlayTextLines(value, width, componentTextMeasurer(ui, nil, 14, weight)) {
			// The row shows and selects the line without the space it broke at.
			line := strings.TrimRight(wrapped, " ")
			characters := []rune(line)
			advances := make([]float64, len(characters)+1)
			for i := 1; i <= len(characters); i++ {
				advances[i] = float64(i) * 7
				if measured {
					advances[i], _ = ui.MeasureWidget(&Widget{Kind: TextKind, Text: string(characters[:i]), Size: 14, Weight: weight})
				}
			}
			stops := segmentText(line).stops
			for i := range stops {
				stops[i] += start
			}
			t.lines = append(t.lines, hoverCardLine{row: textRow{start: start, end: start + len(characters), advances: advances, stops: stops}, bounds: Rect{16, y, width, 20}, weight: weight})
			start += utf8.RuneCountInString(wrapped)
			y += 20
		}
	}
	appendParagraph(title, 600)
	if title != "" && body != "" {
		y += 4
	}
	// Offsets address the normalised selectable value, where a newline separates
	// the title and body.
	start = len([]rune(title))
	if title != "" && body != "" {
		start++
	}
	appendParagraph(body, 400)
	t.height = y - 16
	c.text = t
	c.selectionAnchor = min(max(0, c.selectionAnchor), len(t.value))
	c.caret = min(max(0, c.caret), len(t.value))
}

func (ui *UI) hoverCardTextContains(w *Widget, x, y float64) bool {
	if child := ui.hit(x, y); child != nil && child != w && ui.descendant(child, w.ID) {
		return false
	}
	ui.prepareHoverCardText(w)
	b := ui.worldBounds(w)
	x, y = ui.inputPoint(w, x, y)
	x, y = x-b.X-1, y-b.Y-1
	for _, line := range w.HoverCard.text.lines {
		if line.bounds.Contains(x, y) {
			return true
		}
	}
	return false
}

func (ui *UI) hoverCardTextIndex(w *Widget, x, y float64) int {
	ui.prepareHoverCardText(w)
	lines := w.HoverCard.text.lines
	if len(lines) == 0 {
		return 0
	}
	b := ui.worldBounds(w)
	x, y = ui.inputPoint(w, x, y)
	x, y = x-b.X-1, y-b.Y-1
	index := 0
	for index+1 < len(lines) && y >= (lines[index].bounds.Y+lines[index].bounds.H+lines[index+1].bounds.Y)/2 {
		index++
	}
	return lines[index].row.closest(x - lines[index].bounds.X)
}

func (ui *UI) drawHoverCardText(r *Renderer, w *Widget) {
	ui.prepareHoverCardText(w)
	c, b := w.HoverCard, ui.worldBounds(w)
	start, end := min(c.selectionAnchor, c.caret), max(c.selectionAnchor, c.caret)
	for _, line := range c.text.lines {
		bounds := line.bounds
		bounds.X += b.X + 1
		bounds.Y += b.Y + 1
		left, right := max(start, line.row.start), min(end, line.row.end)
		if left < right {
			x := line.row.x(left)
			r.Fill(Rect{bounds.X + x, bounds.Y, line.row.x(right) - x, bounds.H}, 0, alpha(r.Theme.Primary, .22))
		}
		r.Text(bounds, string(c.text.value[line.row.start:line.row.end]), 14, line.weight, r.Theme.PopoverForeground, false)
	}
}

// HoverCardSelectedText returns the built-in title/body selection. The returned
// value follows rendered whitespace and includes a newline between title and body.
func (ui *UI) HoverCardSelectedText(id string) string {
	w, err := ui.hoverCard(id)
	if err != nil {
		return ""
	}
	ui.prepareHoverCardText(w)
	c := w.HoverCard
	start, end := min(c.selectionAnchor, c.caret), max(c.selectionAnchor, c.caret)
	return string(c.text.value[start:end])
}

// SetHoverCardSelection sets rune offsets without moving keyboard focus.
func (ui *UI) SetHoverCardSelection(id string, anchor, caret int) error {
	w, err := ui.hoverCard(id)
	if err != nil {
		return err
	}
	ui.prepareHoverCardText(w)
	c := w.HoverCard
	c.selectionAnchor = min(max(0, anchor), len(c.text.value))
	c.caret = min(max(0, caret), len(c.text.value))
	c.hasSelection = c.selectionAnchor != c.caret
	if c.hasSelection {
		c.closing = false
	}
	return nil
}

// CopyHoverCardSelection copies selected preview text through the host clipboard.
func (ui *UI) CopyHoverCardSelection(id string) error {
	w, err := ui.hoverCard(id)
	if err != nil {
		return err
	}
	if !w.Open || !ui.hoverCardAvailable(w) {
		return fmt.Errorf("hover card %q is unavailable", id)
	}
	text := ui.HoverCardSelectedText(id)
	if text == "" {
		return nil
	}
	if ui.Clipboard == nil {
		return ErrClipboardUnavailable
	}
	return ui.Clipboard.WriteText(text)
}

func (ui *UI) hoverCardKey(key Key, mods Modifiers) (bool, error) {
	if key != KeyC || !(mods.Control || mods.Meta) || mods.Alt {
		return false, nil
	}
	for i := len(ui.overlays) - 1; i >= 0; i-- {
		w := ui.byID[ui.overlays[i]]
		if w.Kind != HoverCardKind || !w.Open || !ui.available(w) || ui.HoverCardSelectedText(w.ID) == "" {
			continue
		}
		err := ui.CopyHoverCardSelection(w.ID)
		if err != nil {
			ui.emit(w, ClipboardError, err)
		}
		return true, err
	}
	return false, nil
}

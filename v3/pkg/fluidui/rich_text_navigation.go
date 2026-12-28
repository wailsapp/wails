package fluidui

import "strings"

func (e *RichTextEditor) refreshLayout() {
	if e.ui == nil || e.content == nil {
		return
	}
	width := e.content.Bounds.W
	if e.layout != nil {
		width = e.layout.width
	}
	if width <= 0 {
		width = 640
	}
	if e.dirty || e.layout == nil || e.layoutCache == nil || e.layoutCache.textScale != e.ui.TextScale() {
		e.buildLayout(e.ui, width)
		e.dirty = false
	}
}

// revealOffset also serves accessibility scrolling; it does not change focus or
// selection. Measuring just this paragraph keeps distant seeks inexpensive.
func (e *RichTextEditor) revealOffset(offset int) {
	if e.ui == nil || e.root == nil || e.content == nil || e.root.Bounds.H <= 0 {
		return
	}
	e.refreshLayout()
	if e.layoutCache == nil {
		return
	}
	d := e.displayDocument()
	index, column := d.Location(offset)
	p := e.layoutParagraph(index, richTextMeasurement(e.ui))
	y := richTextPadding + e.layoutCache.top(d.root, index)
	line := p.lines[len(p.lines)-1]
	for _, candidate := range p.lines {
		_, end := candidate.columns()
		if column <= end {
			line = candidate
			break
		}
	}
	top, bottom := y+line.y, y+line.y+line.h
	viewport := e.root.Bounds.H
	old := e.root.ScrollY
	if top < old+richTextPadding {
		e.root.ScrollY = max(0, top-richTextPadding)
	}
	if bottom > e.root.ScrollY+viewport-richTextPadding {
		e.root.ScrollY = max(0, bottom-viewport+richTextPadding)
	}
	if old != e.root.ScrollY {
		e.dirty = true
	}
}

func (e *RichTextEditor) graphemeMove(offset int, forward bool) int {
	index, column := e.document.Location(offset)
	block := e.document.Block(index)
	var text strings.Builder
	for _, span := range block.Spans {
		text.WriteString(span.Text)
	}
	b := segmentText(text.String())
	if forward {
		if column == len(b.runes) {
			return min(e.document.Length(), offset+1)
		}
		return e.document.Start(index) + b.snap(column+1, true)
	}
	if column == 0 {
		return max(0, offset-1)
	}
	return e.document.Start(index) + b.snap(column-1, false)
}

func (e *RichTextEditor) snapOffset(offset int, forward bool) int {
	index, column := e.document.Location(offset)
	return e.document.Start(index) + segmentText(e.blockText(index)).snap(column, forward)
}

func (e *RichTextEditor) blockText(index int) string {
	var value strings.Builder
	for _, span := range e.document.Block(index).Spans {
		value.WriteString(span.Text)
	}
	return value.String()
}

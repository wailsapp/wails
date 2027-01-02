package fluidui

import "sort"

// Layout caches are view-owned: immutable documents can be displayed at different
// widths without sharing measured geometry. Only visible paragraphs are shaped.
type richTextLayoutCache struct {
	width      float64
	textScale  float64
	heights    map[*richBlockNode]float64
	paragraphs map[uint64]richParagraphLayout
}
type richParagraphLayout struct {
	lines   []richTextLine
	height  float64
	ordered int
}

func (c *richTextLayoutCache) height(n *richBlockNode) float64 {
	if n == nil {
		return 0
	}
	if h, ok := c.heights[n]; ok {
		return h
	}
	own := richTextLineHeight*c.textScale + richTextBlockGap
	if p, ok := c.paragraphs[n.priority]; ok {
		own = p.height + richTextBlockGap
	}
	h := c.height(n.left) + own + c.height(n.right)
	c.heights[n] = h
	return h
}
func (c *richTextLayoutCache) top(n *richBlockNode, index int) float64 {
	y := 0.0
	for n != nil {
		k := richCount(n.left)
		if index == k {
			return y + c.height(n.left)
		}
		if index < k {
			n = n.left
			continue
		}
		own := richTextLineHeight*c.textScale + richTextBlockGap
		if p, ok := c.paragraphs[n.priority]; ok {
			own = p.height + richTextBlockGap
		}
		y += c.height(n.left) + own
		index -= k + 1
		n = n.right
	}
	return y
}
func (c *richTextLayoutCache) at(n *richBlockNode, y float64) int {
	index := 0
	for n != nil {
		left := c.height(n.left)
		own := richTextLineHeight*c.textScale + richTextBlockGap
		if p, ok := c.paragraphs[n.priority]; ok {
			own = p.height + richTextBlockGap
		}
		if y < left {
			n = n.left
			continue
		}
		if y < left+own {
			return index + richCount(n.left)
		}
		y -= left + own
		index += richCount(n.left) + 1
		n = n.right
	}
	return max(0, index-1)
}
func (c *richTextLayoutCache) invalidatePath(n *richBlockNode, index int) {
	if n == nil {
		return
	}
	delete(c.heights, n)
	k := richCount(n.left)
	if index < k {
		c.invalidatePath(n.left, index)
	} else if index > k {
		c.invalidatePath(n.right, index-k-1)
	}
}
func (d richDocument) node(index int) *richBlockNode {
	n := d.root
	for n != nil {
		k := richCount(n.left)
		if index == k {
			return n
		}
		if index < k {
			n = n.left
		} else {
			index -= k + 1
			n = n.right
		}
	}
	return nil
}
func (e *RichTextEditor) layoutParagraph(index int, measure func(string, float64, int, FontFamily) float64) richParagraphLayout {
	c := e.layoutCache
	n := e.displayDocument().node(index)
	ordered := 0
	if n.block.Kind == RichTextList && n.block.Ordered {
		ordered = orderedTail(e.displayDocument().root, index, n.block.Indent) + 1
	}
	if p, ok := c.paragraphs[n.priority]; ok && p.ordered == ordered {
		return p
	}
	lines, h := layoutRichTextBlock(n.block, 0, 0, c.width, 0, ordered, c.textScale, measure)
	p := richParagraphLayout{lines: lines, height: h, ordered: ordered}
	c.paragraphs[n.priority] = p
	c.invalidatePath(e.displayDocument().root, index)
	return p
}
func (e *RichTextEditor) buildVisibleLayout(ui *UI, width float64) {
	c := e.layoutCache
	if c == nil || c.width != width || c.textScale != ui.TextScale() {
		c = &richTextLayoutCache{width: width, textScale: ui.TextScale(), heights: map[*richBlockNode]float64{}, paragraphs: map[uint64]richParagraphLayout{}}
		e.layoutCache = c
	}
	// Bound stale geometry left by editing and undo; retained document roots are
	// independent and need no cache entries to remain valid.
	if len(c.heights) > e.displayDocument().Len()*4+1024 {
		c.heights = map[*richBlockNode]float64{}
	}
	if len(c.paragraphs) > e.displayDocument().Len()*2+512 {
		c.paragraphs = map[uint64]richParagraphLayout{}
		c.heights = map[*richBlockNode]float64{}
	}
	measure := richTextMeasurement(ui)
	top, height := 0.0, 400.0
	if e.root != nil {
		top = e.root.ScrollY
		if e.root.Bounds.H > 0 {
			height = e.root.Bounds.H
		}
	}
	first := c.at(e.displayDocument().root, max(0, top-height/2-richTextPadding))
	lastY := top + height*1.5
	indices := []int{}
	for i := first; i < e.displayDocument().Len(); i++ {
		e.layoutParagraph(i, measure)
		indices = append(indices, i)
		if c.top(e.displayDocument().root, i)+richTextPadding > lastY {
			break
		}
	}
	// Keep the caret paragraph available for keyboard navigation and IME even
	// when an application moved the selection outside the viewport.
	caret, _ := e.displayDocument().Location(e.displayCaret())
	for i := max(0, caret-1); i <= min(e.displayDocument().Len()-1, caret+1); i++ {
		found := sort.SearchInts(indices, i)
		if found == len(indices) || indices[found] != i {
			e.layoutParagraph(i, measure)
			indices = append(indices, i)
			sort.Ints(indices)
		}
	}
	layout := &richTextLayout{width: width, padding: richTextPadding, size: richTextTextSize, lineHeight: richTextLineHeight}
	for _, i := range indices {
		p := e.layoutParagraph(i, measure)
		y := richTextPadding + c.top(e.displayDocument().root, i)
		offset := e.displayDocument().Start(i)
		for _, source := range p.lines {
			line := source
			line.block = i
			line.y += y
			line.docStart += offset
			line.docEnd += offset
			line.runs = append([]richTextRun(nil), source.runs...)
			for j := range line.runs {
				line.runs[j].offset += offset
			}
			layout.lines = append(layout.lines, line)
		}
	}
	layout.height = richTextPadding*2 + c.height(e.displayDocument().root) - richTextBlockGap
	e.layout = layout
	e.layoutScroll = top
	e.layoutViewport = height
}

// Painting measures the paragraphs a scroll brings into view, which changes how far the
// text scrolls.
func (e *RichTextEditor) stepLayout(_ *UI, _ *Widget) bool {
	return e.dirty || e.layout == nil || e.layoutCache == nil || e.layoutCache.textScale != e.ui.TextScale() || e.root.ScrollY != e.layoutScroll || e.root.Bounds.H != e.layoutViewport || e.layout.height != e.measuredHeight
}

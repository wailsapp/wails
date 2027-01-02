package fluidui

// markdownCodeChunk is a part of a line of code that fits the width of its block.
type markdownCodeChunk struct {
	text  string
	start int     // in bytes, from the start of the line
	w     float64 // as measured
}

// markdownCodeWrap is a line of code broken into chunks.
type markdownCodeWrap struct {
	width   float64 // of the block
	natural float64 // of the line in one piece
	chunks  []markdownCodeChunk
}

// markdownCodeWraps are the lines of code of one layout by their text, and what
// their widths depend on besides it. The next layouts take the lines that did not
// change from it, so that text added to a long block is all that is measured.
type markdownCodeWraps struct {
	measured typographyWrapKey
	lines    map[string]markdownCodeWrap
}

// codeWraps returns the lines of code of a new layout, followed by those of earlier
// layouts that still measure the same. There are two of those for the same reason
// that measure keeps two layouts. Only the renderer's measurements are known to stay
// the same, so nothing is taken over when the application measures text itself.
func (v *MarkdownView) codeWraps(ui *UI) []*markdownCodeWraps {
	added := &markdownCodeWraps{
		measured: ui.textWrapKey(typographyWrapKey{}),
		lines:    make(map[string]markdownCodeWrap),
	}
	wraps := []*markdownCodeWraps{added}
	if added.measured.renderer != nil {
		for _, kept := range v.wraps {
			if kept != nil && kept.measured == added.measured {
				wraps = append(wraps, kept)
			}
		}
	}
	v.wraps = [2]*markdownCodeWraps{added, v.wraps[0]}
	return wraps
}

// codeLine breaks a line of code into chunks no wider than width.
func (c *markdownLayoutContext) codeLine(source string, width float64) []markdownCodeChunk {
	if source == "" {
		return []markdownCodeChunk{{}}
	}
	wrap := markdownCodeWrap{natural: -1}
	for _, wraps := range c.wraps {
		kept, ok := wraps.lines[source]
		if !ok {
			continue
		}
		wrap = kept
		if wrap.width == width {
			break
		}
	}
	if wrap.width != width {
		if wrap.natural < 0 {
			wrap.natural = c.measureCode(source)
		}
		wrap.width = width
		wrap.chunks = wrapMarkdownCode(source, wrap.natural, width, c.measureCode)
	}
	if len(c.wraps) > 0 {
		c.wraps[0].lines[source] = wrap
	}
	return wrap.chunks
}

func (c *markdownLayoutContext) measureCode(text string) float64 {
	return c.measure(text, markdownCodeSize, markdownCodeWeight, MonospaceFont)
}

// wrapMarkdownCode breaks a line of code that is natural wide between graphemes.
// Each chunk is as long as fits width, and has at least one grapheme, even one wider
// than the block.
func wrapMarkdownCode(source string, natural, width float64, measure func(string) float64) []markdownCodeChunk {
	if natural <= width {
		return []markdownCodeChunk{{text: source, w: natural}}
	}
	b := segmentText(source)
	// Code is mostly equally wide characters, so a chunk ends close to where this
	// many of them do. A few measurements around it find the exact place.
	usual := int(width / natural * float64(len(b.stops)-1))
	var chunks []markdownCodeChunk
	byteStart := 0
	for first := 0; first < len(b.stops)-1; {
		// The chunk can end at stop last, and not at stop limit.
		last, limit := first+1, len(b.stops)
		w := -1.0
		for next, step := first+usual, 1; limit-last > 1; step *= 2 {
			if limit == len(b.stops) { // nothing was too wide yet
				next = min(max(next, last+1), limit-1)
			} else if next <= last || next >= limit {
				next = last + (limit-last)/2
			}
			if wide := measure(string(b.runes[b.stops[first]:b.stops[next]])); wide <= width {
				last, w = next, wide
				next += step
			} else {
				limit = next
				next -= step
			}
		}
		text := string(b.runes[b.stops[first]:b.stops[last]])
		if w < 0 {
			w = measure(text)
		}
		chunks = append(chunks, markdownCodeChunk{text: text, start: byteStart, w: w})
		byteStart += len(text)
		first = last
	}
	return chunks
}

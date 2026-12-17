package syntax

import (
	"sort"
	"strings"
)

type line struct {
	text    string
	start   int
	in, out state
	spans   []Span
}

// Document retains lexical state and tokens between edits. Its zero value is
// ready to use. Like a UI widget, a document is owned by one goroutine.
type Document struct {
	text     string
	language Language
	lines    []line
	scratch  []line
	parts    []string
}

// SetText updates the cache, reusing unchanged lines once their incoming lexical
// state agrees. It does no work or allocation when text and language match.
func (d *Document) SetText(text string, language Language) {
	if text == d.text && language == d.language {
		return
	}
	old := d.lines
	if language != d.language {
		old = nil
	}
	d.text, d.language = text, language
	if language == Plain || !language.Valid() {
		d.lines = nil
		d.scratch, d.parts = nil, nil
		return
	}
	clear(d.parts)
	texts := d.parts[:0]
	for rest := text; ; {
		part, tail, found := strings.Cut(rest, "\n")
		texts = append(texts, part)
		if !found {
			break
		}
		rest = tail
	}
	lines := d.scratch
	if cap(lines) < len(texts) {
		lines = make([]line, len(texts))
	} else {
		lines = lines[:len(texts)]
	}
	prefix := 0
	for prefix < len(old) && prefix < len(texts) && old[prefix].text == texts[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(old)-prefix && suffix < len(texts)-prefix && old[len(old)-1-suffix].text == texts[len(texts)-1-suffix] {
		suffix++
	}
	var s state
	start := 0
	for i, text := range texts {
		previous := -1
		if i < prefix {
			previous = i
		} else if i >= len(texts)-suffix {
			previous = i + len(old) - len(texts)
		}
		current := line{text: text, start: start, in: s}
		if previous >= 0 && old[previous].in == s {
			current.spans, current.out = old[previous].spans, old[previous].out
		} else {
			current.spans, current.out = scanLine(text, language, s)
		}
		lines[i], s = current, current.out
		start += len(text) + 1
	}
	clear(old)
	d.lines, d.scratch, d.parts = lines, old[:0], texts
}

// AppendSpans appends tokens intersecting [start,end), rebased relative to start.
// Ranges use bytes in the original document. Returned spans belong to dst.
func (d *Document) AppendSpans(dst []Span, start, end int) []Span {
	start, end = max(0, start), min(len(d.text), end)
	if start >= end {
		return dst
	}
	i := sort.Search(len(d.lines), func(i int) bool { return d.lines[i].start+len(d.lines[i].text) > start })
	for ; i < len(d.lines) && d.lines[i].start < end; i++ {
		line := &d.lines[i]
		first := sort.Search(len(line.spans), func(i int) bool { return line.spans[i].End > start-line.start })
		for _, span := range line.spans[first:] {
			if line.start+span.Start >= end {
				break
			}
			a, b := max(start, line.start+span.Start), min(end, line.start+span.End)
			if a < b {
				dst = append(dst, Span{a - start, b - start, span.Kind})
			}
		}
	}
	return dst
}

// Highlight returns all coloured source ranges. Reuse Document for live editing.
func Highlight(text string, language Language) []Span {
	var d Document
	d.SetText(text, language)
	return d.AppendSpans(nil, 0, len(text))
}

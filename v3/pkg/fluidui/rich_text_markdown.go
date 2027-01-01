package fluidui

import (
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ParseRichTextMarkdown reuses the native Markdown parser. Tables become tabbed
// paragraphs; other supported blocks retain their document structure.
func ParseRichTextMarkdown(source string) RichTextDocument {
	parsed := parseMarkdown(source)
	out := RichTextDocument{}
	var visit func([]markdownBlock, int, RichTextBlockKind, bool, markdownTask)
	// task is the list item's task box, which belongs to its first block.
	visit = func(blocks []markdownBlock, indent int, forced RichTextBlockKind, ordered bool, task markdownTask) {
		for i, b := range blocks {
			if i > 0 {
				task = markdownNoTask
			}
			if b.kind == markdownList {
				for _, item := range b.items {
					level := indent
					if forced == RichTextList {
						level++
					}
					visit(item.blocks, level, RichTextList, b.ordered, item.task)
				}
				continue
			}
			if b.kind == markdownTable && b.table != nil {
				rows := append([][]markdownTableCell{b.table.header}, b.table.rows...)
				for _, row := range rows {
					var cells []string
					for _, cell := range row {
						cells = append(cells, cell.text)
					}
					out.Blocks = append(out.Blocks, RichTextBlock{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: strings.Join(cells, "\t")}}})
				}
				continue
			}
			if b.kind == markdownQuote {
				visit(b.children, indent, RichTextQuote, false, markdownNoTask)
				continue
			}
			block := RichTextBlock{Kind: RichTextParagraph, Indent: indent}
			if forced != "" {
				block.Kind = forced
				block.Ordered = ordered
			}
			switch b.kind {
			case markdownHeading:
				block.Kind = RichTextHeading
				block.Level = b.level
			case markdownCode:
				block.Kind = RichTextCodeBlock
				block.Spans = []RichTextSpan{{Text: strings.Join(b.code, "\n")}}
			case markdownHTML:
				if d, err := ParseRichTextHTML(b.text); err == nil {
					out.Blocks = append(out.Blocks, d.Blocks...)
				}
				continue
			case markdownThematicBreak:
				continue
			}
			if b.kind != markdownCode {
				for _, s := range b.spans {
					span := RichTextSpan{Text: s.text}
					if s.bold {
						span.Marks |= RichTextBold
					}
					if s.italic {
						span.Marks |= RichTextItalic
					}
					if s.code {
						span.Marks |= RichTextCode
					}
					if s.strike {
						span.Marks |= RichTextStrike
					}
					if safeRichTextLink(s.link) {
						span.Attributes.Link = s.link
					}
					if s.image {
						span.Text = "\ufffc"
						span.Attributes.Attachment = RichTextAttachment{Source: s.imageSource, Name: s.text}
					}
					block.Spans = appendRichTextStyledSpan(block.Spans, span)
				}
			}
			if block.Kind == RichTextList && task != markdownNoTask {
				block.Kind = RichTextTask
				block.Checked = task == markdownTaskDone
			}
			out.Blocks = append(out.Blocks, block)
		}
	}
	visit(parsed.blocks, 0, "", false, markdownNoTask)
	return out.Normalized()
}

// Markdown exports the semantic subset representable in Markdown. Inline
// colours/fonts and paragraph alignment remain available through HTML/JSON.
func (d RichTextDocument) Markdown() string {
	var out strings.Builder
	blocks := d.Normalized().Blocks
	// level is how deeply the next list item may nest.
	level := 0
	for i := 0; i < len(blocks); i++ {
		b := blocks[i]
		prefix := ""
		suffix := "\n\n"
		indent := 0
		list := b.Kind == RichTextList || b.Kind == RichTextTask
		if list {
			// Only an item under another item can be indented: elsewhere the
			// spaces would make a code block.
			indent = min(b.Indent, level)
			level = indent + 1
			// A line straight after an item continues it, so a list ends
			// with a blank line.
			if i+1 < len(blocks) && (blocks[i+1].Kind == RichTextList || blocks[i+1].Kind == RichTextTask) {
				suffix = "\n"
			}
		} else {
			level = 0
		}
		switch b.Kind {
		case RichTextHeading:
			prefix = strings.Repeat("#", b.Level) + " "
		case RichTextQuote:
			prefix = "> "
		case RichTextList:
			prefix = "- "
			if b.Ordered {
				prefix = "1. "
			}
		case RichTextTask:
			prefix = "- [ ] "
			if b.Checked {
				prefix = "- [x] "
			}
		case RichTextCodeBlock:
			// The document holds one block for each line of code.
			var lines []string
			for ; i < len(blocks) && blocks[i].Kind == RichTextCodeBlock; i++ {
				var line strings.Builder
				for _, s := range blocks[i].Spans {
					line.WriteString(s.Text)
				}
				lines = append(lines, line.String())
			}
			i--
			writeRichMarkdownCode(&out, lines)
			continue
		}
		out.WriteString(strings.Repeat("  ", indent) + prefix)
		var body strings.Builder
		var previous string
		write := func(piece string) {
			joinRichMarkdown(&body, previous, piece)
			previous = piece
		}
		for _, s := range b.Spans {
			if s.Attributes.Attachment != (RichTextAttachment{}) {
				a := s.Attributes.Attachment
				write("![" + escapeRichMarkdown(a.Name) + "](" + strings.ReplaceAll(a.Source, ")", "%29") + ")")
				continue
			}
			// Emphasis markers beside a space are ordinary characters, so the
			// spaces at either end of a span go outside them.
			before, inner, after := "", s.Text, ""
			if s.Marks&(RichTextBold|RichTextItalic|RichTextStrike) != 0 {
				inner = strings.TrimSpace(s.Text)
				if inner == "" {
					write(escapeRichMarkdown(s.Text))
					continue
				}
				start := strings.Index(s.Text, inner)
				before, after = s.Text[:start], s.Text[start+len(inner):]
			}
			text := escapeRichMarkdown(inner)
			if s.Marks.Has(RichTextCode) {
				text = "`" + strings.ReplaceAll(inner, "`", "&#96;") + "`"
			}
			if s.Marks.Has(RichTextBold) {
				text = "**" + text + "**"
			}
			if s.Marks.Has(RichTextItalic) {
				text = "*" + text + "*"
			}
			if s.Marks.Has(RichTextStrike) {
				text = "~~" + text + "~~"
			}
			if s.Marks.Has(RichTextUnderline) {
				text = "<u>" + text + "</u>"
			}
			if safeRichTextLink(s.Attributes.Link) {
				text = "[" + text + "](" + strings.ReplaceAll(s.Attributes.Link, ")", "%29") + ")"
			}
			write(before + text + after)
		}
		if b.Kind == RichTextHeading {
			out.WriteString(escapeRichMarkdownHeading(body.String()))
		} else {
			out.WriteString(escapeRichMarkdownStart(body.String()))
		}
		out.WriteString(suffix)
	}
	return out.String()
}

// writeRichMarkdownCode writes lines as a fenced block, with a fence longer
// than any among them so that none of them closes it.
func writeRichMarkdownCode(out *strings.Builder, lines []string) {
	size := 3
	for _, line := range lines {
		if char, count, _, ok := markdownFence(line); ok && char == '`' {
			size = max(size, count+1)
		}
	}
	fence := strings.Repeat("`", size)
	out.WriteString(fence + "\n" + strings.Join(lines, "\n") + "\n" + fence + "\n\n")
}

// escapeRichMarkdownStart keeps the text of a paragraph or list item from
// reading as a heading, list or rule, and its leading spaces from being lost.
// Other block markers are already escaped as inline characters.
func escapeRichMarkdownStart(s string) string {
	switch {
	case s == "":
		return s
	case s[0] == ' ':
		return "&#32;" + s[1:]
	case s[0] == '\t':
		return "&#9;" + s[1:]
	}
	if _, _, ok := markdownATXHeading(s); ok {
		return "\\" + s
	}
	if marker, ok := markdownListMarker(s); ok {
		if !marker.ordered {
			return "\\" + s
		}
		// A digit cannot be escaped, so the "." or ")" after them is.
		end := strings.IndexAny(s, ".)")
		return s[:end] + "\\" + s[end:]
	}
	if markdownRule(s) {
		return "\\" + s
	}
	return s
}

// escapeRichMarkdownHeading keeps the spaces at either end of a heading, and
// hashes at its end that would read as closing it.
func escapeRichMarkdownHeading(s string) string {
	if hashes := strings.TrimRight(s, "#"); hashes != s && (hashes == "" || strings.HasSuffix(hashes, " ") || strings.HasSuffix(hashes, "\t")) {
		s = s[:len(s)-1] + "\\#"
	}
	if s != "" && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1] + "&#" + strconv.Itoa(int(s[len(s)-1])) + ";"
	}
	if s != "" && (s[0] == ' ' || s[0] == '\t') {
		s = "&#" + strconv.Itoa(int(s[0])) + ";" + s[1:]
	}
	return s
}

// joinRichMarkdown appends piece, which follows previous. An emphasis marker
// between punctuation and a letter or digit can neither open nor close, so the
// letter is then written as a character reference, which reads as punctuation.
func joinRichMarkdown(out *strings.Builder, previous, piece string) {
	word := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	punctuation := func(r rune) bool { return unicode.IsPunct(r) || unicode.IsSymbol(r) }
	reference := func(r rune) string { return "&#" + strconv.Itoa(int(r)) + ";" }
	const markers = "*~"
	rest := strings.TrimLeft(piece, markers)
	first, size := utf8.DecodeRuneInString(rest)
	if trimmed := strings.TrimRight(previous, markers); trimmed != previous && word(first) {
		if last, _ := utf8.DecodeLastRuneInString(trimmed); punctuation(last) {
			piece = piece[:len(piece)-len(rest)] + reference(first) + rest[size:]
		}
	}
	if trimmed := strings.TrimLeft(piece, markers); trimmed != piece {
		text := out.String()
		last, size := utf8.DecodeLastRuneInString(text)
		if next, _ := utf8.DecodeRuneInString(trimmed); word(last) && punctuation(next) {
			out.Reset()
			out.WriteString(text[:len(text)-size] + reference(last))
		}
	}
	out.WriteString(piece)
}

// richMarkdownReference matches what may read as a character reference.
var richMarkdownReference = regexp.MustCompile(`&#?[0-9A-Za-z]+;?`)

func escapeRichMarkdown(s string) string {
	// An ampersand the writer typed stays one, as in "&copy;".
	s = richMarkdownReference.ReplaceAllStringFunc(s, func(reference string) string {
		if html.UnescapeString(reference) == reference {
			return reference
		}
		return "&amp;" + reference[1:]
	})
	return strings.NewReplacer("\\", "\\\\", "*", "\\*", "_", "\\_", "~", "\\~", "`", "\\`", "[", "\\[", "]", "\\]", "<", "&lt;", ">", "&gt;").Replace(s)
}

package fluidui

import "strings"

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
	for _, b := range d.Normalized().Blocks {
		prefix := ""
		suffix := "\n\n"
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
			suffix = "\n"
		case RichTextTask:
			prefix = "- [ ] "
			if b.Checked {
				prefix = "- [x] "
			}
			suffix = "\n"
		case RichTextCodeBlock:
			out.WriteString("```\n")
			for _, s := range b.Spans {
				out.WriteString(s.Text)
			}
			out.WriteString("\n```\n\n")
			continue
		}
		out.WriteString(strings.Repeat("  ", b.Indent) + prefix)
		for _, s := range b.Spans {
			if s.Attributes.Attachment != (RichTextAttachment{}) {
				a := s.Attributes.Attachment
				out.WriteString("![" + escapeRichMarkdown(a.Name) + "](" + strings.ReplaceAll(a.Source, ")", "%29") + ")")
				continue
			}
			text := escapeRichMarkdown(s.Text)
			if s.Marks.Has(RichTextCode) {
				text = "`" + strings.ReplaceAll(s.Text, "`", "&#96;") + "`"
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
			out.WriteString(text)
		}
		out.WriteString(suffix)
	}
	return out.String()
}
func escapeRichMarkdown(s string) string {
	return strings.NewReplacer("\\", "\\\\", "*", "\\*", "_", "\\_", "`", "\\`", "[", "\\[", "]", "\\]", "<", "&lt;", ">", "&gt;").Replace(s)
}

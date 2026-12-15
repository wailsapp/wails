package fluidui

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"image/color"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

// RichTextClipboardFormat is the clipboard format FluidUI writes for rich text.
const RichTextClipboardFormat = "application/x-fluidui-rich-text+json"

// legacyRichTextClipboardFormat is what rich text was copied as before FluidUI had
// its name. It is still read, so text copied from an older build pastes.
const legacyRichTextClipboardFormat = "application/x-aurora-rich-text+json"

// RichClipboard atomically publishes multiple representations of the same
// selection. ReadFormats returns the first available requested format.
type RichClipboard interface {
	Clipboard
	ReadFormats(preferred []string) (format string, data []byte, err error)
	WriteFormats(data map[string][]byte) error
}

// AsyncRichClipboard is to RichClipboard what AsyncClipboard is to Clipboard.
type AsyncRichClipboard interface {
	RichClipboard
	ReadFormatsAsync(preferred []string, done func(format string, data []byte, err error))
}

// Slice copies the document range using rune offsets, including paragraph breaks.
func (d RichTextDocument) Slice(start, end int) RichTextDocument {
	starts := richTextStarts(d)
	n := richTextLength(d, starts)
	start = min(n, max(0, start))
	end = min(n, max(start, end))
	if start == end {
		return RichTextDocument{}.Normalized()
	}
	first, a := richTextLocation(d, starts, start)
	last, b := richTextLocation(d, starts, end)
	out := RichTextDocument{}
	for i := first; i <= last; i++ {
		block := d.Blocks[i]
		chars := richTextBlockChars(block)
		from, to := 0, len(chars)
		if i == first {
			from = a
		}
		if i == last {
			to = b
		}
		block.Spans = richTextCharsSpan(chars[from:to])
		block.ID = ""
		out.Blocks = append(out.Blocks, block)
	}
	return out
}

// HTML emits semantic HTML for interoperable clipboard exchange. Document IDs
// are intentionally excluded. Images remain references; export does not load them.
func (d RichTextDocument) HTML() string {
	var out strings.Builder
	listTag := ""
	for _, block := range d.Normalized().Blocks {
		nextList := ""
		if block.Kind == RichTextList {
			nextList = "ul"
			if block.Ordered {
				nextList = "ol"
			}
		}
		if nextList != listTag {
			if listTag != "" {
				out.WriteString("</" + listTag + ">\n")
			}
			if nextList != "" {
				out.WriteString("<" + nextList + ">\n")
			}
			listTag = nextList
		}
		tag := "p"
		switch block.Kind {
		case RichTextHeading:
			tag = "h" + strconv.Itoa(block.Level)
		case RichTextQuote:
			tag = "blockquote"
		case RichTextCodeBlock:
			tag = "pre"
		case RichTextList:
			tag = "li"

		case RichTextTask:
			tag = "p"
		}
		out.WriteString("<" + tag)
		style := ""
		if block.Align == RichTextAlignCenter {
			style = "text-align:center;"
		}
		if block.Align == RichTextAlignEnd {
			style = "text-align:right;"
		}
		if block.Indent > 0 {
			style += fmt.Sprintf("margin-left:%dpx;", block.Indent*24)
		}
		if style != "" {
			out.WriteString(` style="` + style + `"`)
		}
		if block.Kind == RichTextTask {
			out.WriteString(` data-task="true"`)
			if block.Checked {
				out.WriteString(` data-checked="true"`)
			}
		}
		out.WriteByte('>')
		for _, span := range block.Spans {
			out.WriteString(richTextSpanHTML(span))
		}
		out.WriteString("</" + tag + ">\n")
	}
	if listTag != "" {
		out.WriteString("</" + listTag + ">\n")
	}
	return out.String()
}
func richTextSpanHTML(s RichTextSpan) string {
	a := s.Attributes
	if a.Attachment != (RichTextAttachment{}) {
		image := a.Attachment
		return fmt.Sprintf(`<img src="%s" alt="%s" width="%g" height="%g"/>`, html.EscapeString(image.Source), html.EscapeString(image.Name), image.Width, image.Height)
	}
	text := html.EscapeString(s.Text)
	if s.Marks.Has(RichTextBold) {
		text = "<strong>" + text + "</strong>"
	}
	if s.Marks.Has(RichTextItalic) {
		text = "<em>" + text + "</em>"
	}
	if s.Marks.Has(RichTextCode) {
		text = "<code>" + text + "</code>"
	}
	if s.Marks.Has(RichTextUnderline) {
		text = "<u>" + text + "</u>"
	}
	if s.Marks.Has(RichTextStrike) {
		text = "<s>" + text + "</s>"
	}
	style := ""
	if a.Color.A != 0 {
		style += "color:" + richTextCSSColor(a.Color) + ";"
	}
	if a.Background.A != 0 {
		style += "background-color:" + richTextCSSColor(a.Background) + ";"
	}
	if a.Size != 0 {
		style += fmt.Sprintf("font-size:%gpx;", a.Size)
	}
	if a.Weight != 0 {
		style += fmt.Sprintf("font-weight:%d;", a.Weight)
	}
	if a.Family != "" {
		style += "font-family:" + string(a.Family) + ";"
	}
	if style != "" {
		text = `<span style="` + html.EscapeString(style) + `">` + text + `</span>`
	}
	if safeRichTextLink(a.Link) {
		text = `<a href="` + html.EscapeString(a.Link) + `">` + text + `</a>`
	}
	return text
}
func richTextCSSColor(c color.NRGBA) string {
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

// ParseRichTextHTML imports semantic blocks and inline formatting. Scripts,
// styles and embedded objects are ignored. It never executes or loads content.
func ParseRichTextHTML(source string) (RichTextDocument, error) {
	if len(source) > 32<<20 {
		return RichTextDocument{}, fmt.Errorf("rich HTML exceeds 32 MiB")
	}
	decoder := xml.NewDecoder(strings.NewReader("<fluidui-fragment>" + source + "</fluidui-fragment>"))
	decoder.Strict = false
	decoder.AutoClose = xml.HTMLAutoClose
	decoder.Entity = xml.HTMLEntity
	type state struct {
		tag       string
		marks     RichTextMark
		attrs     RichTextAttributes
		skip      bool
		list      string
		listDepth int
		context   RichTextBlock
	}
	stack := []state{{}}
	doc := RichTextDocument{}
	block := RichTextBlock{Kind: RichTextParagraph}
	active := false
	flush := func() {
		if active || len(block.Spans) > 0 {
			doc.Blocks = append(doc.Blocks, block)
		}
		block = RichTextBlock{Kind: RichTextParagraph}
		active = false
	}
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return RichTextDocument{}, fmt.Errorf("rich HTML: %w", err)
		}
		switch t := token.(type) {
		case xml.StartElement:
			tag := strings.ToLower(t.Name.Local)
			s := stack[len(stack)-1]
			s.tag = tag
			if tag == "script" || tag == "style" || tag == "object" || tag == "iframe" {
				s.skip = true
			}
			attrs := map[string]string{}
			for _, a := range t.Attr {
				attrs[strings.ToLower(a.Name.Local)] = a.Value
			}
			if !s.skip {
				switch tag {
				case "strong", "b":
					s.marks |= RichTextBold
				case "em", "i":
					s.marks |= RichTextItalic
				case "code":
					s.marks |= RichTextCode
				case "u":
					s.marks |= RichTextUnderline
				case "s", "strike", "del":
					s.marks |= RichTextStrike
				case "a":
					if safeRichTextLink(attrs["href"]) {
						s.attrs.Link = attrs["href"]
					}
				case "ul", "ol":
					s.list = tag
					s.listDepth++
				}
				if kind, ok := richHTMLBlock(tag); ok {
					if len(block.Spans) == 0 {
						active = false
					}
					flush()
					active = true
					block.Kind = kind
					if kind == RichTextParagraph && (s.context.Kind == RichTextQuote || s.context.Kind == RichTextList || s.context.Kind == RichTextTask) {
						block = s.context
					}
					if kind == RichTextHeading {
						block.Level = int(tag[1] - '0')
					}
					if kind == RichTextList {
						block.Ordered = s.list == "ol"
						block.Indent = max(0, s.listDepth-1)
					}
					if attrs["data-task"] == "true" {
						block.Kind = RichTextTask
						block.Checked = attrs["data-checked"] == "true"
					}
				}
				applyRichCSS(attrs["style"], &s.marks, &s.attrs, &block)
				if _, ok := richHTMLBlock(tag); ok {
					s.context = block
					s.context.Spans = nil
				}
				switch tag {
				case "br":
					saved := block
					saved.Spans = nil
					flush()
					block = saved
					active = true
				case "img":
					a := s.attrs
					a.Attachment = RichTextAttachment{Source: attrs["src"], Name: attrs["alt"]}
					a.Attachment.Width, _ = strconv.ParseFloat(attrs["width"], 64)
					a.Attachment.Height, _ = strconv.ParseFloat(attrs["height"], 64)
					block.Spans = appendRichTextStyledSpan(block.Spans, RichTextSpan{Text: "\ufffc", Attributes: a})
				}
			}
			stack = append(stack, s)
			if len(stack) > 512 {
				return RichTextDocument{}, fmt.Errorf("rich HTML nesting exceeds 512")
			}
		case xml.EndElement:
			s := stack[len(stack)-1]
			if !s.skip {
				if _, ok := richHTMLBlock(strings.ToLower(t.Name.Local)); ok {
					flush()
				}
			}
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			s := stack[len(stack)-1]
			if !s.skip {
				text := string(t)
				if s.context.Kind != RichTextCodeBlock {
					text = collapseRichHTMLSpace(text)
				}
				if !active && strings.TrimSpace(text) == "" {
					continue
				}
				if !active && s.context.Kind != "" {
					block = s.context
					active = true
				}
				block.Spans = appendRichTextStyledSpan(block.Spans, RichTextSpan{Text: text, Marks: s.marks, Attributes: s.attrs})
			}
		}
	}
	flush()
	return doc.Normalized(), nil
}
func richHTMLBlock(tag string) (RichTextBlockKind, bool) {
	switch tag {
	case "p", "div":
		return RichTextParagraph, true
	case "li":
		return RichTextList, true
	case "blockquote":
		return RichTextQuote, true
	case "pre":
		return RichTextCodeBlock, true
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return RichTextHeading, true
	}
	return "", false
}
func applyRichCSS(style string, marks *RichTextMark, a *RichTextAttributes, b *RichTextBlock) {
	for _, declaration := range strings.Split(style, ";") {
		key, value, ok := strings.Cut(declaration, ":")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		switch key {
		case "color":
			a.Color = richTextParseColor(value)
		case "background-color":
			a.Background = richTextParseColor(value)
		case "font-size":
			a.Size, _ = strconv.ParseFloat(strings.TrimSuffix(value, "px"), 64)
		case "font-weight":
			if value == "bold" {
				*marks |= RichTextBold
			} else {
				a.Weight, _ = strconv.Atoi(value)
			}
		case "font-style":
			if value == "italic" {
				*marks |= RichTextItalic
			}
		case "font-family":
			a.Family = FontFamily(strings.Trim(value, `"'`))
		case "text-decoration":
			if strings.Contains(value, "underline") {
				*marks |= RichTextUnderline
			}
			if strings.Contains(value, "line-through") {
				*marks |= RichTextStrike
			}
		case "text-align":
			if value == "center" {
				b.Align = RichTextAlignCenter
			}
			if value == "right" || value == "end" {
				b.Align = RichTextAlignEnd
			}
		case "margin-left":
			n, _ := strconv.ParseFloat(strings.TrimSuffix(value, "px"), 64)
			b.Indent = int(n / 24)
		}
	}
}
func richTextParseColor(s string) color.NRGBA {
	s = strings.ToLower(strings.TrimSpace(s))
	if len(s) == 4 && s[0] == '#' {
		s = fmt.Sprintf("#%c%c%c%c%c%c", s[1], s[1], s[2], s[2], s[3], s[3])
	}
	if len(s) == 7 || len(s) == 9 {
		var c color.NRGBA
		c.A = 255
		if _, err := fmt.Sscanf(s[:7], "#%02x%02x%02x", &c.R, &c.G, &c.B); err == nil {
			if len(s) == 9 {
				_, _ = fmt.Sscanf(s[7:], "%02x", &c.A)
			}
			return c
		}
	}
	if strings.HasPrefix(s, "rgb(") || strings.HasPrefix(s, "rgba(") {
		fields := strings.FieldsFunc(s[strings.IndexByte(s, '(')+1:], func(r rune) bool { return r == ',' || r == ')' || r == ' ' || r == '/' })
		if len(fields) == 3 || len(fields) == 4 {
			values := [4]uint8{0, 0, 0, 255}
			for i, field := range fields {
				number, err := strconv.ParseFloat(strings.TrimSuffix(field, "%"), 64)
				if err != nil {
					return color.NRGBA{}
				}
				if strings.HasSuffix(field, "%") {
					number = number * 255 / 100
				} else if i == 3 {
					number *= 255
				}
				values[i] = uint8(min(255, max(0, number)) + .5)
			}
			return color.NRGBA{R: values[0], G: values[1], B: values[2], A: values[3]}
		}
	}
	return color.NRGBA{}
}

func (e *RichTextEditor) replaceDocumentRange(start, end int, fragment RichTextDocument) bool {
	fragment = fragment.Normalized()

	n := e.document.Length()
	start = min(n, max(0, start))
	end = min(n, max(start, end))
	first, a := e.document.Location(start)
	last, b := e.document.Location(end)
	prefix := richTextBlockChars(e.document.Block(first))[:a]
	suffix := richTextBlockChars(e.document.Block(last))[b:]
	firstBlock := &fragment.Blocks[0]
	firstBlock.Spans = richTextCharsSpan(append(prefix, richTextBlockChars(*firstBlock)...))
	tail := &fragment.Blocks[len(fragment.Blocks)-1]
	tail.Spans = richTextCharsSpan(append(richTextBlockChars(*tail), suffix...))
	if a > 0 {
		style := e.document.Block(first)
		style.Spans = firstBlock.Spans
		*firstBlock = style
	}
	inserted := richTextLength(fragment, richTextStarts(fragment)) - len(prefix) - len(suffix)
	e.document.Splice(first, last+1, fragment.Blocks)
	e.anchor = start + inserted
	e.caret = e.anchor
	e.typingMarks = e.marksAt(e.caret)
	e.typingAttributes = e.attributesAtCaret(e.caret)
	e.dirty = true
	e.emitChange()
	return true
}

func (e *RichTextEditor) richClipboardCopy(cut bool) error {
	start, end := e.selectionBounds()
	if start == end {
		return nil
	}
	if e.ui.Clipboard == nil {
		return ErrClipboardUnavailable
	}
	revision := e.revision
	fragment := e.document.Slice(start, end)
	var err error
	if rich, ok := e.ui.Clipboard.(RichClipboard); ok {
		data, _ := json.Marshal(fragment)
		err = rich.WriteFormats(map[string][]byte{RichTextClipboardFormat: data, "text/html": []byte(fragment.HTML()), "text/plain": []byte(fragment.PlainText())})
	} else {
		err = e.ui.Clipboard.WriteText(fragment.PlainText())
	}
	if err != nil {
		return err
	}
	a, b := e.selectionBounds()
	if revision != e.revision || a != start || b != end || !e.registered() {
		return ErrClipboardChanged
	}
	if cut && !e.readOnly {
		e.recordSnapshot()
		e.replaceRange(start, end, "", 0)
	}
	return nil
}
func (e *RichTextEditor) richClipboardPaste() error {
	if e.readOnly {
		return nil
	}
	if e.ui.Clipboard == nil {
		return ErrClipboardUnavailable
	}
	start, end := e.selectionBounds()
	revision := e.revision
	formats := []string{RichTextClipboardFormat, legacyRichTextClipboardFormat, "text/html", "text/markdown", "text/plain"}
	// finish makes the document and puts it in. An editor that a person changed meanwhile
	// has other offsets, so what arrives late is refused like any other change.
	finish := func(doc RichTextDocument) error {
		a, b := e.selectionBounds()
		if revision != e.revision || a != start || b != end || !e.registered() {
			return ErrClipboardChanged
		}
		if doc.Empty() {
			return nil
		}
		e.recordSnapshot()
		e.replaceDocumentRange(start, end, doc)
		return nil
	}
	later := func(err error) {
		if err != nil && e.registered() {
			e.ui.emit(e.content, ClipboardError, err)
		}
	}
	switch clipboard := e.ui.Clipboard.(type) {
	case AsyncRichClipboard:
		clipboard.ReadFormatsAsync(formats, func(format string, data []byte, err error) {
			e.ui.Post(func() {
				doc, err := e.richClipboardDocument(format, data, err)
				if err == nil {
					err = finish(doc)
				}
				later(err)
			})
		})
		return nil
	case AsyncClipboard:
		e.ui.ReadClipboardText(func(value string, err error) {
			doc, err := e.richClipboardDocument("text/plain", []byte(value), err)
			if err == nil {
				err = finish(doc)
			}
			later(err)
		})
		return nil
	case RichClipboard:
		format, data, err := clipboard.ReadFormats(formats)
		doc, err := e.richClipboardDocument(format, data, err)
		if err != nil {
			return err
		}
		return finish(doc)
	default:
		value, err := e.ui.Clipboard.ReadText()
		doc, err := e.richClipboardDocument("text/plain", []byte(value), err)
		if err != nil {
			return err
		}
		return finish(doc)
	}
}

// richClipboardDocument is the document a clipboard read came to.
func (e *RichTextEditor) richClipboardDocument(format string, data []byte, err error) (RichTextDocument, error) {
	var doc RichTextDocument
	if err != nil {
		return doc, err
	}
	if len(data) > 32<<20 {
		return doc, fmt.Errorf("rich clipboard exceeds 32 MiB")
	}
	if !utf8.Valid(data) {
		return doc, fmt.Errorf("clipboard text is invalid UTF-8")
	}
	switch format {
	case RichTextClipboardFormat, legacyRichTextClipboardFormat:
		err = json.Unmarshal(data, &doc)
	case "text/html":
		doc, err = ParseRichTextHTML(string(data))
	case "text/markdown":
		doc = ParseRichTextMarkdown(string(data))
	default:
		doc = RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: string(data), Marks: e.typingMarks, Attributes: e.typingAttributes}}}}}
	}
	return doc, err
}

func collapseRichHTMLSpace(value string) string {
	var out strings.Builder
	space := false
	for _, r := range value {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' {
			if !space {
				out.WriteByte(' ')
			}
			space = true
		} else {
			out.WriteRune(r)
			space = false
		}
	}
	return out.String()
}

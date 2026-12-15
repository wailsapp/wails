package fluidui

import (
	"image/color"
	"sort"
	"strings"
	"unicode/utf8"
)

// RichTextMark is a bit mask of inline character formatting. Zero is plain
// text. Marks are intentionally platform-neutral so documents can be stored,
// compared and transferred without a renderer or a browser.
type RichTextMark uint8

const (
	RichTextBold RichTextMark = 1 << iota
	RichTextItalic
	RichTextCode
	RichTextUnderline
	RichTextStrike
)

// Has reports whether every bit in mark is set.
func (m RichTextMark) Has(mark RichTextMark) bool { return m&mark == mark }

// Toggle switches mark on or off and returns the result.
func (m RichTextMark) Toggle(mark RichTextMark) RichTextMark { return m ^ mark }

// String returns the mark names in a stable order, separated by "+".
func (m RichTextMark) String() string {
	var names []string
	if m.Has(RichTextBold) {
		names = append(names, "bold")
	}
	if m.Has(RichTextItalic) {
		names = append(names, "italic")
	}
	if m.Has(RichTextCode) {
		names = append(names, "code")
	}
	if m.Has(RichTextUnderline) {
		names = append(names, "underline")
	}
	if m.Has(RichTextStrike) {
		names = append(names, "strike")
	}
	return strings.Join(names, "+")
}

// RichTextBlockKind is the structural role of a block.
type RichTextBlockKind string

const (
	// RichTextParagraph is a block of prose without a list marker.
	RichTextParagraph RichTextBlockKind = "paragraph"
	// RichTextList is a bulleted or ordered list item.
	RichTextList      RichTextBlockKind = "list"
	RichTextHeading   RichTextBlockKind = "heading"
	RichTextQuote     RichTextBlockKind = "quote"
	RichTextCodeBlock RichTextBlockKind = "code"
	RichTextTask      RichTextBlockKind = "task"
)

// RichTextAttributes describes inline style. Zero values inherit the editor's style.
// Attachment represents one object-replacement character. The host resolves its
// Source to a bitmap; the document never performs network or file access.
type RichTextAttributes struct {
	Family     FontFamily         `json:"family,omitempty"`
	Size       float64            `json:"size,omitempty"`
	Weight     int                `json:"weight,omitempty"`
	Color      color.NRGBA        `json:"color,omitempty"`
	Background color.NRGBA        `json:"background,omitempty"`
	Link       string             `json:"link,omitempty"`
	Attachment RichTextAttachment `json:"attachment,omitempty"`
}

type RichTextAttachment struct {
	Source        string `json:"source,omitempty"`
	Name          string `json:"name,omitempty"`
	Width, Height float64
}

type RichTextAlignment uint8

const (
	RichTextAlignStart RichTextAlignment = iota
	RichTextAlignCenter
	RichTextAlignEnd
)

// RichTextSpan is a run of text sharing one set of inline marks. Spans hold no
// newlines; document structure is expressed by blocks instead.
type RichTextSpan struct {
	Text       string             `json:"text"`
	Marks      RichTextMark       `json:"marks,omitempty"`
	Attributes RichTextAttributes `json:"attributes,omitempty"`
}

// RichTextBlock is a paragraph or list item. Ordered is meaningful only for
// RichTextList blocks.
type RichTextBlock struct {
	Kind    RichTextBlockKind `json:"kind"`
	Ordered bool              `json:"ordered,omitempty"`
	ID      string            `json:"id,omitempty"`
	Level   int               `json:"level,omitempty"`
	Indent  int               `json:"indent,omitempty"`
	Checked bool              `json:"checked,omitempty"`
	Align   RichTextAlignment `json:"align,omitempty"`
	Spans   []RichTextSpan    `json:"spans,omitempty"`
}

// RichTextDocument is the serializable value edited by a RichTextEditor. Every
// text run belongs to exactly one block; blocks are separated by a logical
// newline. Adjacent spans with equal marks are merged by Normalized.
type RichTextDocument struct {
	Blocks []RichTextBlock `json:"blocks"`
}

// Clone returns a deep copy of the document.
func (d RichTextDocument) Clone() RichTextDocument {
	blocks := make([]RichTextBlock, len(d.Blocks))
	for i, block := range d.Blocks {
		blocks[i] = block
		blocks[i].Spans = append([]RichTextSpan(nil), block.Spans...)
	}
	return RichTextDocument{Blocks: blocks}
}

// Normalized returns a validated copy: paragraph and list blocks only, no
// newlines inside spans, empty spans removed, and adjacent spans merged.
// Newlines in supplied spans split their block. Empty documents keep one empty
// paragraph so there is always an editing position.
func (d RichTextDocument) Normalized() RichTextDocument {
	var out RichTextDocument
	for _, source := range d.Blocks {
		source = normalizeRichTextBlock(source)
		block := source
		block.Spans = nil
		flush := func(force bool) {
			if force || len(block.Spans) > 0 {
				out.Blocks = append(out.Blocks, block)
			}
			block = source
			block.ID = ""
			block.Spans = nil
		}
		empty := true
		for _, span := range source.Spans {
			span.Attributes = normalizeRichTextAttributes(span.Attributes)
			text := strings.ReplaceAll(strings.ReplaceAll(span.Text, "\r\n", "\n"), "\r", "\n")
			if span.Attributes.Attachment != (RichTextAttachment{}) {
				text = "\ufffc"
			}
			for index, part := range strings.Split(text, "\n") {
				if index > 0 {
					flush(true)
				}
				if part == "" {
					continue
				}
				empty = false
				block.Spans = appendRichTextStyledSpan(block.Spans, RichTextSpan{Text: part, Marks: span.Marks, Attributes: span.Attributes})
			}
		}
		flush(empty && len(block.Spans) == 0)
	}
	if len(out.Blocks) == 0 {
		out.Blocks = []RichTextBlock{{Kind: RichTextParagraph}}
	}
	return out
}

func appendRichTextSpan(spans []RichTextSpan, text string, marks RichTextMark) []RichTextSpan {
	return appendRichTextStyledSpan(spans, RichTextSpan{Text: text, Marks: marks})
}

func appendRichTextStyledSpan(spans []RichTextSpan, span RichTextSpan) []RichTextSpan {
	if span.Text == "" {
		return spans
	}
	if n := len(spans); n > 0 && spans[n-1].Marks == span.Marks && spans[n-1].Attributes == span.Attributes && span.Attributes.Attachment == (RichTextAttachment{}) {
		spans[n-1].Text += span.Text
		return spans
	}
	return append(spans, span)
}

func normalizeRichTextBlock(b RichTextBlock) RichTextBlock {
	switch b.Kind {
	case RichTextParagraph, RichTextList, RichTextHeading, RichTextQuote, RichTextCodeBlock, RichTextTask:
	default:
		b.Kind = RichTextParagraph
	}
	if b.Kind != RichTextList {
		b.Ordered = false
	}
	if b.Kind == RichTextHeading {
		b.Level = min(6, max(1, b.Level))
	} else {
		b.Level = 0
	}
	b.Indent = min(16, max(0, b.Indent))
	if b.Kind != RichTextTask {
		b.Checked = false
	}
	if b.Align > RichTextAlignEnd {
		b.Align = RichTextAlignStart
	}
	return b
}

func normalizeRichTextAttributes(a RichTextAttributes) RichTextAttributes {
	if !finite(a.Size) || a.Size < 0 {
		a.Size = 0
	}
	a.Size = min(512, a.Size)
	if a.Weight != 0 {
		a.Weight = min(1000, max(1, a.Weight))
	}
	if !finite(a.Attachment.Width) || a.Attachment.Width < 0 {
		a.Attachment.Width = 0
	}
	if !finite(a.Attachment.Height) || a.Attachment.Height < 0 {
		a.Attachment.Height = 0
	}
	a.Attachment.Width = min(8192, a.Attachment.Width)
	a.Attachment.Height = min(8192, a.Attachment.Height)
	return a
}

// PlainText returns block text in document order separated by newlines.
func (d RichTextDocument) PlainText() string {
	var text strings.Builder
	for i, block := range d.Blocks {
		if i > 0 {
			text.WriteByte('\n')
		}
		for _, span := range block.Spans {
			text.WriteString(span.Text)
		}
	}
	return text.String()
}

// Empty reports whether every block has no text.
func (d RichTextDocument) Empty() bool {
	for _, block := range d.Blocks {
		for _, span := range block.Spans {
			if span.Text != "" {
				return false
			}
		}
	}
	return true
}

// TextLength counts runes excluding the logical newlines between blocks.
func (d RichTextDocument) TextLength() int {
	total := 0
	for _, block := range d.Blocks {
		total += richTextBlockLength(block)
	}
	return total
}

func richTextBlockLength(block RichTextBlock) int {
	length := 0
	for _, span := range block.Spans {
		length += utf8.RuneCountInString(span.Text)
	}
	return length
}

// richTextChar is an editable character with its inline formatting.
type richTextChar struct {
	r          rune
	marks      RichTextMark
	attributes RichTextAttributes
}

func richTextBlockChars(block RichTextBlock) []richTextChar {
	var chars []richTextChar
	for _, span := range block.Spans {
		for _, r := range span.Text {
			chars = append(chars, richTextChar{r: r, marks: span.Marks, attributes: span.Attributes})
		}
	}
	return chars
}

func richTextCharsSpan(chars []richTextChar) []RichTextSpan {
	var spans []RichTextSpan
	var text strings.Builder
	var marks RichTextMark
	var attributes RichTextAttributes
	flush := func() {
		if text.Len() > 0 {
			spans = appendRichTextStyledSpan(spans, RichTextSpan{Text: text.String(), Marks: marks, Attributes: attributes})
			text.Reset()
		}
	}
	for i, char := range chars {
		if i > 0 && (char.marks != marks || char.attributes != attributes || char.attributes.Attachment != (RichTextAttachment{})) {
			flush()
		}
		marks = char.marks
		attributes = char.attributes
		text.WriteRune(char.r)
	}
	flush()
	return spans
}

// richTextStarts returns the document offset of every block. Blocks are joined
// by one logical newline; a caret at the end of a block and at the start of the
// next block therefore have distinct offsets.
func richTextStarts(doc RichTextDocument) []int {
	starts := make([]int, len(doc.Blocks))
	offset := 0
	for i, block := range doc.Blocks {
		starts[i] = offset
		offset += richTextBlockLength(block) + 1
	}
	return starts
}

func richTextLength(doc RichTextDocument, starts []int) int {
	if len(doc.Blocks) == 0 {
		return 0
	}
	last := len(doc.Blocks) - 1
	return starts[last] + richTextBlockLength(doc.Blocks[last])
}

// richTextLocation maps a document offset to a block and rune offset within it.
func richTextLocation(doc RichTextDocument, starts []int, offset int) (block, column int) {
	if len(doc.Blocks) == 0 {
		return 0, 0
	}
	offset = max(0, offset)
	i := sort.Search(len(starts), func(i int) bool { return starts[i] > offset }) - 1
	i = max(0, min(i, len(doc.Blocks)-1))
	return i, min(offset-starts[i], richTextBlockLength(doc.Blocks[i]))
}

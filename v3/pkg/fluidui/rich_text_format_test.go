package fluidui

import (
	"image/color"
	"reflect"
	"strings"
	"testing"
)

func TestRichTextStylesSurviveEditingUndoAndExchange(t *testing.T) {
	ui, e := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextHeading, Level: 2, Spans: []RichTextSpan{{Text: "Hello world"}}}}})
	_ = e.SetSelection(0, 5)
	e.ToggleMark(RichTextUnderline | RichTextStrike)
	want := RichTextAttributes{Size: 22, Weight: 600, Family: MonospaceFont, Color: color.NRGBA{R: 20, G: 80, B: 160, A: 255}, Background: color.NRGBA{R: 230, G: 240, B: 250, A: 255}}
	e.Format(func(a *RichTextAttributes) { *a = want })
	e.SetLink("https://example.com/notes?a=1&b=2")
	_ = e.SetSelection(5, 5)
	ui.TextInput("!")
	if got := e.Document().Blocks[0]; got.Kind != RichTextHeading || got.Level != 2 || got.Spans[0].Attributes.Link == "" || got.Spans[1].Attributes.Link != "" {
		t.Fatalf("typing destroyed paragraph style or extended link: %+v", got)
	}
	if !e.Undo() || e.PlainText() != "Hello world" {
		t.Fatal("undo failed")
	}
	before := e.Document()
	exported := before.HTML()
	restored, err := ParseRichTextHTML(exported)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, restored) {
		t.Fatalf("HTML roundtrip\n%s\nwant %+v\ngot %+v", exported, before, restored)
	}
	_ = e.SetSelection(0, 5)
	e.ToggleBold()
	if got := e.Document().Blocks[0]; got.Level != 2 || got.Spans[0].Attributes.Color != want.Color {
		t.Fatalf("mark edit discarded attributes: %+v", got)
	}
}

func TestRichTextParagraphCommandsAttachmentsAndReadOnly(t *testing.T) {
	ui, e := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "Title"}}}}})
	e.SetHeading(1)
	_ = e.SetSelection(5, 5)
	ui.KeyDown(KeyEnter, false)
	if d := e.Document(); len(d.Blocks) != 2 || d.Blocks[0].Kind != RichTextHeading || d.Blocks[1].Kind != RichTextParagraph {
		t.Fatalf("heading Enter: %+v", d)
	}
	e.SetTaskList()
	ui.TextInput("Review")
	e.ToggleTask(1)
	if !e.Document().Blocks[1].Checked {
		t.Fatal("task not checked")
	}
	ui.KeyDown(KeyEnter, false)
	if e.Document().Blocks[2].Checked {
		t.Fatal("new task inherited checked state")
	}
	attachment := RichTextAttachment{Source: "asset:diagram", Name: "Diagram", Width: 240, Height: 120}
	e.InsertAttachment(attachment)
	if !strings.HasSuffix(e.PlainText(), "\ufffc") {
		t.Fatal("attachment is not one character")
	}
	_ = e.SetSelection(0, 0)
	e.SetReadOnly(true)
	before := e.Document()
	ui.TextInput("ignored")
	ui.KeyDown(KeyDelete, false)
	e.ToggleBold()
	e.SetHeading(3)
	if !reflect.DeepEqual(e.Document(), before) {
		t.Fatal("read-only document changed")
	}
}

type richMemoryClipboard struct {
	data            map[string][]byte
	onRead, onWrite func()
}

func (c *richMemoryClipboard) ReadText() (string, error) { return string(c.data["text/plain"]), nil }
func (c *richMemoryClipboard) WriteText(s string) error {
	c.data = map[string][]byte{"text/plain": []byte(s)}
	return nil
}
func (c *richMemoryClipboard) ReadFormats(preferred []string) (string, []byte, error) {
	if c.onRead != nil {
		c.onRead()
	}
	for _, f := range preferred {
		if d, ok := c.data[f]; ok {
			return f, d, nil
		}
	}
	return "", nil, nil
}
func (c *richMemoryClipboard) WriteFormats(data map[string][]byte) error {
	c.data = data
	if c.onWrite != nil {
		c.onWrite()
	}
	return nil
}
func TestRichTextClipboardPreservesFormattingAndRejectsReentry(t *testing.T) {
	ui, e := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextQuote, Spans: []RichTextSpan{{Text: "Hello", Marks: RichTextBold}}}, {Kind: RichTextTask, Checked: true, Spans: []RichTextSpan{{Text: "done"}}}}})
	c := &richMemoryClipboard{}
	ui.Clipboard = c
	_ = e.SetSelection(0, 10)
	if err := e.copySelection(false); err != nil {
		t.Fatal(err)
	}
	original := e.Document()
	_ = e.SetSelection(0, 10)
	if err := e.paste(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(original, e.Document()) {
		t.Fatalf("rich paste lost styles: %+v", e.Document())
	}
	c.onRead = func() { _ = e.SetSelection(0, 0) }
	if err := e.paste(); err != ErrClipboardChanged {
		t.Fatalf("reentry accepted: %v", err)
	}
	c.onRead = nil
	c.onWrite = func() {
		_ = e.SetDocument(RichTextDocument{Blocks: []RichTextBlock{{Spans: []RichTextSpan{{Text: "replacement"}}}}})
	}
	_ = e.SetSelection(0, 5)
	if err := e.copySelection(true); err != ErrClipboardChanged {
		t.Fatalf("reentrant cut: %v", err)
	}
	if e.PlainText() != "replacement" {
		t.Fatal("cut erased replacement document")
	}
}
func TestRichTextHTMLUntrustedInputAndMarkdown(t *testing.T) {
	d, err := ParseRichTextHTML(`<h2>Heading</h2><p>Hello <b>bold</b><script>bad()</script><a href="javascript:alert(1)">safe text</a></p><p data-task="true" data-checked="true">done</p>`)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(d.PlainText(), "bad") || strings.Contains(d.HTML(), "javascript:") {
		t.Fatal("unsafe HTML imported")
	}
	if d.Blocks[0].Kind != RichTextHeading || d.Blocks[0].Level != 2 || d.Blocks[2].Kind != RichTextTask || !d.Blocks[2].Checked {
		t.Fatalf("HTML structures: %+v", d)
	}
	parsed := ParseRichTextMarkdown("# Title\n\n- [x] done\n- **bold** item\n\n> quoted\n")
	if parsed.Blocks[0].Kind != RichTextHeading || parsed.Blocks[1].Kind != RichTextTask || !parsed.Blocks[1].Checked {
		t.Fatalf("Markdown structure: %+v", parsed)
	}
	if !strings.Contains(parsed.Markdown(), "- [x] done") {
		t.Fatal("task export lost check")
	}
}

func TestRichTextHTMLNestedContainersAndLists(t *testing.T) {
	d, err := ParseRichTextHTML("<div><p>one</p><blockquote><p>quoted</p></blockquote><ol><li><p>first</p></li><li>second<ul><li>nested</li></ul></li></ol></div>")
	if err != nil {
		t.Fatal(err)
	}
	if d.PlainText() != "one\nquoted\nfirst\nsecond\nnested" {
		t.Fatalf("container whitespace: %q", d.PlainText())
	}
	if d.Blocks[1].Kind != RichTextQuote || !d.Blocks[2].Ordered || d.Blocks[4].Indent != 1 {
		t.Fatalf("lost nesting: %+v", d.Blocks)
	}
	html := d.HTML()
	if strings.Count(html, "<ol>") != 1 {
		t.Fatalf("list items were exported as separate lists: %s", html)
	}
	if got := richTextParseColor("rgba(10, 20, 30, 0.5)"); got != (color.NRGBA{R: 10, G: 20, B: 30, A: 128}) {
		t.Fatalf("CSS colour: %+v", got)
	}
}

func TestRichTextClipboardWritesNewFormatAndReadsOld(t *testing.T) {
	doc := RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextQuote, Spans: []RichTextSpan{{Text: "Hello", Marks: RichTextBold}}}}}
	ui, e := richTextTestEditor(t, doc)
	c := &richMemoryClipboard{}
	ui.Clipboard = c
	_ = e.SetSelection(0, 5)
	if err := e.copySelection(false); err != nil {
		t.Fatal(err)
	}
	if len(c.data["application/x-fluidui-rich-text+json"]) == 0 {
		t.Fatalf("copy did not write the FluidUI format: %v", c.data)
	}
	if _, old := c.data["application/x-aurora-rich-text+json"]; old {
		t.Fatal("copy still writes the old format")
	}

	// Text copied by a build from before the rename holds only the old format.
	c.data = map[string][]byte{
		"application/x-aurora-rich-text+json": c.data["application/x-fluidui-rich-text+json"],
		"text/plain":                          []byte("plain"),
	}
	_ = e.SetSelection(0, 5)
	if err := e.paste(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(doc, e.Document()) {
		t.Fatalf("old rich format did not paste with its styles: %+v", e.Document())
	}
}

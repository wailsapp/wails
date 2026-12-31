package fluidui

import (
	"fmt"
	"strings"
	"testing"
)

func richLargeDocument(n int) RichTextDocument {
	d := RichTextDocument{Blocks: make([]RichTextBlock, n)}
	for i := range d.Blocks {
		d.Blocks[i] = RichTextBlock{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "Paragraph text for viewport layout."}}}
	}
	return d
}
func TestRichTextVirtualParagraphsPersistentUndo(t *testing.T) {
	d := richLargeDocument(100000)
	ui, e := richTextTestEditor(t, d)
	if got := len(e.layoutCache.paragraphs); got > 60 {
		t.Fatalf("shaped %d paragraphs for a single viewport", got)
	}
	if len(e.layout.lines) > 100 {
		t.Fatal("offscreen lines retained in visible layout")
	}
	_ = e.SetSelection(0, 0)
	before := e.document
	e.ReplaceSelection("new ")
	if before.Block(0).Spans[0].Text != d.Blocks[0].Spans[0].Text {
		t.Fatal("edit mutated persistent snapshot")
	}
	if e.document.Block(99999).Spans[0].Text != d.Blocks[99999].Spans[0].Text {
		t.Fatal("edit lost tail")
	}
	if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	if len(e.layoutCache.paragraphs) > 80 {
		t.Fatal("edit shaped whole document")
	}
	if !e.Undo() || e.document.root != before.root {
		t.Fatal("undo did not restore original immutable root")
	}
	if !e.Redo() {
		t.Fatal("redo failed")
	}
	mid := e.document.Start(50000)
	_ = e.SetSelection(mid, mid)
	e.ReplaceSelection("middle ")
	if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	if len(e.layoutCache.paragraphs) > 100 {
		t.Fatal("offscreen caret edit shaped whole document")
	}
	if e.document.Block(50000).Spans[0].Text != "middle "+d.Blocks[50000].Spans[0].Text {
		t.Fatal("middle edit moved to wrong paragraph")
	}
	// Returned values remain detached from the editor and undo roots.
	external := e.Document()
	external.Blocks[0].Spans[0].Text = "corrupt"
	if e.document.Block(0).Spans[0].Text == "corrupt" {
		t.Fatal("document export aliases storage")
	}
}
func TestRichTextCompositionPreservesFormattingAndOneUndo(t *testing.T) {
	ui, e := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "hello ", Marks: RichTextBold}, {Text: "world", Marks: RichTextItalic}}}}})
	_ = e.SetSelection(6, 11)
	s := ui.BeginTextInput()
	if s == nil {
		t.Fatal("rich editor has no native IME session")
	}
	if !s.Update(TextComposition{Text: "日本", SelectionStart: 2, SelectionEnd: 2}) {
		t.Fatal("preedit rejected")
	}
	if e.PlainText() != "hello world" || e.CanUndo() {
		t.Fatal("preedit changed document/history")
	}
	context, ok := s.Context()
	if !ok || context.Before != "hello " || context.After != "" || context.CaretBounds.H <= 0 {
		t.Fatalf("IME context %+v %v", context, ok)
	}
	if !s.Commit(TextInputCommit{Before: context.Before, Text: "日本語", After: context.After}) {
		t.Fatal("commit rejected")
	}
	if e.PlainText() != "hello 日本語" || !e.Undo() || e.PlainText() != "hello world" || e.CanUndo() {
		t.Fatal("IME was not exactly one undo step")
	}
	_ = e.SetSelection(0, 5)
	s = ui.BeginTextInput()
	s.Update(TextComposition{Text: "draft"})
	s.Cancel()
	if e.PlainText() != "hello world" || e.CanUndo() {
		t.Fatal("cancel altered document")
	}
	s = ui.BeginTextInput()
	_ = e.SetSelection(1, 1)
	if s.Commit(TextInputCommit{Text: "stale"}) {
		t.Fatal("stale composition committed")
	}
}
func BenchmarkRichTextTypingViewport(b *testing.B) {
	for _, n := range []int{1000, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			ui := NewUI()
			e, err := ui.AddRichTextEditor(RichTextEditorOptions{ID: "editor", Document: richLargeDocument(n), Bounds: Rect{W: 480, H: 260}})
			if err != nil {
				b.Fatal(err)
			}
			_ = ui.Layout(Rect{W: 600, H: 400})
			_ = e.SetSelection(0, 0)
			e.buildLayout(ui, e.content.Bounds.W)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				e.ReplaceSelection("x")
				e.buildLayout(ui, e.content.Bounds.W)
				e.Undo()
			}
		})
	}
}

// Painting measures the paragraphs a scroll brings into view, which moves the end of the text.
func TestRichTextScrollToNewParagraphsTakesALayout(t *testing.T) {
	document := richLargeDocument(100)
	for i := range document.Blocks {
		document.Blocks[i].Spans[0].Text = strings.Repeat("A paragraph of several lines. ", 10)
	}
	ui, e := richTextTestEditor(t, document)
	r := testRenderer(t, 600, 400)
	for _, test := range []struct {
		y     float64
		grows bool
	}{{1000, true}, {1010, false}} {
		if err := ui.ScrollTo("rich", 0, test.y); err != nil {
			t.Fatal(err)
		}
		if ui.DrawPrepared(r); e.stepLayout(ui, nil) != test.grows {
			t.Errorf("at %g, asking for a layout is %t", test.y, !test.grows)
		}
		if len(e.AccessibilityText().Boxes) == 0 {
			t.Errorf("at %g, painting left the text without positions", test.y)
		}
		if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRichTextDistantNavigationGraphemesAndNumbering(t *testing.T) {
	ui, e := richTextTestEditor(t, richLargeDocument(1000))
	start := e.document.Start(500)
	_ = e.SetSelection(start, start)
	if e.root.ScrollY == 0 {
		t.Fatal("distant selection was not revealed")
	}
	if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	e.moveVertical(1, false)
	block, _ := e.document.Location(e.caret)
	if block != 501 {
		t.Fatalf("vertical navigation skipped missing paragraphs: %d", block)
	}
	beforeAnchor, beforeCaret := e.Selection()
	if !e.PerformAccessibilityTextRequest(AccessibilityRequest{Action: AccessibilityScrollIntoView, Start: 0}) || e.root.ScrollY != 0 {
		t.Fatal("accessibility did not reveal first paragraph")
	}
	if a, c := e.Selection(); a != beforeAnchor || c != beforeCaret {
		t.Fatal("scroll changed selection")
	}
	_ = e.SetDocument(RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "a👩‍💻éz"}}}}})
	_ = e.SetSelection(1, 1)
	e.moveHorizontal(1, false, false)
	if e.caret != 4 {
		t.Fatalf("caret split joined emoji: %d", e.caret)
	}
	e.deleteBackward(false)
	if e.PlainText() != "aéz" {
		t.Fatalf("deletion split emoji: %q", e.PlainText())
	}
	_ = e.SetSelection(1, 1)
	e.deleteForward(false)
	if e.PlainText() != "az" {
		t.Fatalf("deletion split combining cluster: %q", e.PlainText())
	}
	d := richLargeDocument(1000)
	for i := range d.Blocks {
		d.Blocks[i].Kind = RichTextList
		d.Blocks[i].Ordered = true
	}
	_ = e.SetDocument(d)
	_ = e.SetSelection(e.document.Start(500), e.document.Start(500))
	e.refreshLayout()
	if p := e.layoutParagraph(500, richTextMeasurement(ui)); p.ordered != 501 {
		t.Fatal("ordered index incorrect")
	}
	e.document.Splice(0, 0, []RichTextBlock{{Kind: RichTextList, Ordered: true, Spans: []RichTextSpan{{Text: "inserted"}}}})
	if p := e.layoutParagraph(501, richTextMeasurement(ui)); p.ordered != 502 {
		t.Fatal("cached marker stale after insertion")
	}
}

func TestRichTextAccessibleContentIsImmutableAndCached(t *testing.T) {
	_, e := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "formatted", Marks: RichTextBold}}}}})
	first := e.AccessibilityText()
	if first.Content == nil || len(first.Runs) != 0 {
		t.Fatal("rich accessibility did not use immutable content")
	}
	_ = e.SetSelection(2, 4)
	next := e.AccessibilityText()
	if first.Content != next.Content || next.Anchor != 2 || next.Caret != 4 {
		t.Fatal("selection copied document payload")
	}
	for style := range next.Styles() {
		attrs := style.Attributes()
		attrs["weight"] = "100"
	}
	for style := range e.AccessibilityText().Styles() {
		if style.Attribute("weight") != "700" {
			t.Fatal("caller mutated cached formatting")
		}
	}
	e.ReplaceSelection("new")
	changed := e.AccessibilityText()
	if changed.Content == first.Content || changed.Value == first.Value {
		t.Fatal("edit retained stale accessibility content")
	}
}

func TestRichTextAccessibilityDuringCompositionAndStaleLayout(t *testing.T) {
	ui, e := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "one"}}}}})
	_ = e.SetSelection(1, 1)
	s := ui.BeginTextInput()
	if !s.Update(TextComposition{Text: "長い未確定テキスト", SelectionStart: 9, SelectionEnd: 9}) {
		t.Fatal("preedit rejected")
	}
	if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	snapshot := e.AccessibilityText()
	if err := snapshot.Validate(); err != nil {
		t.Fatal(err)
	}
	if snapshot.Value != "one" || len(snapshot.Boxes) != 0 {
		t.Fatal("preedit geometry described committed text")
	}
	s.Cancel()
	_ = e.SetDocument(RichTextDocument{})
	stale := e.AccessibilityText()
	if err := stale.Validate(); err != nil {
		t.Fatalf("stale layout after replacement: %v", err)
	}
}

func TestRichTextTextScaleInvalidatesGeometryAndKeepsNominalFonts(t *testing.T) {
	ui, e := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextHeading, Level: 1, Spans: []RichTextSpan{{Text: "Heading"}}}, {Kind: RichTextTask, Spans: []RichTextSpan{{Text: "Task"}}}}})
	initial := e.layout.lines[0].h
	cache := e.layoutCache
	if err := ui.SetTextScale(2); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	if cache == e.layoutCache || e.layoutCache.textScale != 2 {
		t.Fatal("font scaling reused stale paragraph measurements")
	}
	if got := e.layout.lines[0].h; got != initial*2 {
		t.Fatalf("line height %g, want %g", got, initial*2)
	}
	if e.layout.lines[0].runs[0].size != 28 {
		t.Fatal("font size was pre-scaled before renderer")
	}
	if e.layout.lines[1].indent < richTextListIndent*2 {
		t.Fatal("task marker collided with enlarged text")
	}
}

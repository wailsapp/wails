package fluidui

import (
	"encoding/json"
	"reflect"
	"testing"
)

func richTextTestEditor(t *testing.T, document RichTextDocument) (*UI, *RichTextEditor) {
	t.Helper()
	ui := NewUI()
	editor, err := ui.AddRichTextEditor(RichTextEditorOptions{
		ID: "rich", Document: document, Bounds: Rect{W: 480, H: 260},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	if err = editor.Focus(); err != nil {
		t.Fatal(err)
	}
	return ui, editor
}

func TestRichTextDocumentSerializationAndNormalization(t *testing.T) {
	document := RichTextDocument{Blocks: []RichTextBlock{
		{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "Hello\nWorld", Marks: RichTextBold}, {Text: "!", Marks: RichTextBold}}},
		{Kind: RichTextList, Ordered: true, Spans: []RichTextSpan{{Text: "item"}}},
	}}
	normalized := document.Normalized()
	if len(normalized.Blocks) != 3 {
		t.Fatalf("normalized block count = %d, want 3", len(normalized.Blocks))
	}
	if got := normalized.Blocks[0].Spans; len(got) != 1 || got[0].Text != "Hello" || got[0].Marks != RichTextBold {
		t.Fatalf("first normalized block spans = %+v", got)
	}
	if normalized.Blocks[1].Spans[0].Text != "World!" {
		t.Fatalf("span merge across newline = %+v", normalized.Blocks[1].Spans)
	}
	if kind := normalized.Blocks[2].Kind; kind != RichTextList || !normalized.Blocks[2].Ordered {
		t.Fatalf("list block = %+v", normalized.Blocks[2])
	}
	if text := normalized.PlainText(); text != "Hello\nWorld!\nitem" {
		t.Fatalf("plain text = %q", text)
	}

	data, err := json.Marshal(normalized)
	if err != nil {
		t.Fatal(err)
	}
	var restored RichTextDocument
	if err = json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(restored, normalized) {
		t.Fatalf("JSON round trip = %+v, want %+v", restored, normalized)
	}

	empty := RichTextDocument{}.Normalized()
	if len(empty.Blocks) != 1 || empty.Blocks[0].Kind != RichTextParagraph || !empty.Empty() {
		t.Fatalf("empty document normalization = %+v", empty)
	}
}

func TestRichTextTypingFormattingAndUndoRedo(t *testing.T) {
	ui, editor := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{
		{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "Hello world"}}},
	}})

	if err := editor.SetSelection(0, 5); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyB, Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	document := editor.Document()
	if len(document.Blocks[0].Spans) != 2 {
		t.Fatalf("formatting did not split spans: %+v", document.Blocks[0].Spans)
	}
	if !document.Blocks[0].Spans[0].Marks.Has(RichTextBold) || document.Blocks[0].Spans[0].Text != "Hello" {
		t.Fatalf("bold span = %+v", document.Blocks[0].Spans[0])
	}
	if document.Blocks[0].Spans[1].Marks.Has(RichTextBold) {
		t.Fatalf("selection formatting leaked into the rest: %+v", document.Blocks[0].Spans[1])
	}

	if err := editor.SetSelection(5, 5); err != nil {
		t.Fatal(err)
	}
	if !editor.ActiveMarks().Has(RichTextBold) {
		t.Fatalf("caret did not inherit preceding bold marks: %v", editor.ActiveMarks())
	}
	ui.TextInput("!")
	if got := editor.PlainText(); got != "Hello! world" {
		t.Fatalf("typed text = %q", got)
	}
	document = editor.Document()
	if !document.Blocks[0].Spans[0].Marks.Has(RichTextBold) || document.Blocks[0].Spans[0].Text != "Hello!" {
		t.Fatalf("typed text did not inherit bold: %+v", document.Blocks[0].Spans)
	}

	if !editor.Undo() || editor.PlainText() != "Hello world" {
		t.Fatalf("undo text = %q", editor.PlainText())
	}
	if !editor.Redo() || editor.PlainText() != "Hello! world" {
		t.Fatalf("redo text = %q", editor.PlainText())
	}
	if !editor.Undo() || !editor.Undo() {
		t.Fatal("formatting step was not undoable")
	}
	document = editor.Document()
	if len(document.Blocks[0].Spans) != 1 || document.Blocks[0].Spans[0].Marks != 0 {
		t.Fatalf("undo did not restore formatting: %+v", document.Blocks[0].Spans)
	}
	if anchor, caret := editor.Selection(); anchor != 0 || caret != 5 {
		t.Fatalf("undo selection = (%d, %d), want (0, 5)", anchor, caret)
	}
	if !editor.Redo() || !editor.Redo() {
		t.Fatal("formatting and typing were not redoable")
	}
	if editor.PlainText() != "Hello! world" {
		t.Fatalf("redo chain text = %q", editor.PlainText())
	}
}

func TestRichTextBlocksListsAndEnter(t *testing.T) {
	ui, editor := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{
		{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "alpha"}}},
		{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "beta"}}},
	}})

	if err := editor.SetSelection(0, 0); err != nil {
		t.Fatal(err)
	}
	if !editor.SetList(false) {
		t.Fatal("toolbar callback did not set a list")
	}
	document := editor.Document()
	if document.Blocks[0].Kind != RichTextList || document.Blocks[0].Ordered {
		t.Fatalf("block after SetList = %+v", document.Blocks[0])
	}
	if !editor.SetList(true) {
		t.Fatal("toolbar callback did not switch to an ordered list")
	}
	if block := editor.Document().Blocks[0]; block.Kind != RichTextList || !block.Ordered {
		t.Fatalf("block after ordered SetList = %+v", block)
	}

	if err := editor.SetSelection(5, 5); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	document = editor.Document()
	if len(document.Blocks) != 3 {
		t.Fatalf("Enter produced %d blocks, want 3", len(document.Blocks))
	}
	if document.Blocks[0].Kind != RichTextList || document.Blocks[1].Kind != RichTextList {
		t.Fatalf("list was not continued: %+v", document.Blocks)
	}
	if anchor, caret := editor.Selection(); anchor != 6 || caret != 6 {
		t.Fatalf("caret after Enter = (%d, %d), want (6, 6)", anchor, caret)
	}

	// Enter on an empty list item leaves the list.
	ui.KeyDown(KeyEnter, false)
	if block := editor.Document().Blocks[1]; block.Kind != RichTextParagraph {
		t.Fatalf("empty list item did not become a paragraph: %+v", block)
	}
}

func TestRichTextSelectionDeletionAndBlockMerge(t *testing.T) {
	ui, editor := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{
		{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "ab"}}},
		{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "cd"}}},
	}})

	if err := editor.SetSelection(3, 3); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyBackspace, false)
	if got := editor.PlainText(); got != "abcd" {
		t.Fatalf("backspace at block start = %q", got)
	}
	if blocks := editor.Document().Blocks; len(blocks) != 1 {
		t.Fatalf("block merge produced %d blocks", len(blocks))
	}

	if err := editor.SetSelection(1, 3); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("X")
	if got := editor.PlainText(); got != "aXd" {
		t.Fatalf("selection replacement = %q", got)
	}

	ui.KeyDownWithModifiers(KeyA, Modifiers{Control: true})
	if editor.SelectedText() != "aXd" {
		t.Fatalf("select all = %q", editor.SelectedText())
	}
	ui.KeyDownWithModifiers(KeyB, Modifiers{Control: true})
	if editor.Document().Blocks[0].Spans[0].Marks != RichTextBold {
		t.Fatalf("select-all bold = %+v", editor.Document().Blocks[0].Spans)
	}
	ui.KeyDownWithModifiers(KeyB, Modifiers{Control: true})
	if editor.Document().Blocks[0].Spans[0].Marks != 0 {
		t.Fatalf("second toggle did not clear bold: %+v", editor.Document().Blocks[0].Spans)
	}
}

func TestRichTextKeyboardNavigation(t *testing.T) {
	ui, editor := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{
		{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "abc"}}},
		{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "def"}}},
	}})

	if err := editor.SetSelection(0, 0); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyRight, true)
	if anchor, caret := editor.Selection(); anchor != 1 || caret != 2 {
		t.Fatalf("shift-right selection = (%d, %d)", anchor, caret)
	}
	ui.KeyDown(KeyEnd, false)
	if anchor, caret := editor.Selection(); anchor != 3 || caret != 3 {
		t.Fatalf("End = (%d, %d)", anchor, caret)
	}
	ui.KeyDown(KeyDown, false)
	if anchor, caret := editor.Selection(); anchor != 7 || caret != 7 {
		t.Fatalf("Down = (%d, %d), want offset 7", anchor, caret)
	}
	ui.KeyDownWithModifiers(KeyHome, Modifiers{Control: true})
	if _, caret := editor.Selection(); caret != 0 {
		t.Fatalf("Ctrl+Home = %d", caret)
	}
	ui.KeyDownWithModifiers(KeyEnd, Modifiers{Control: true})
	if _, caret := editor.Selection(); caret != 7 {
		t.Fatalf("Ctrl+End = %d", caret)
	}
}

func TestRichTextClipboardAndReplaceDocument(t *testing.T) {
	ui, editor := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{
		{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "copy me"}}},
	}})
	clipboard := &testTextClipboard{}
	ui.Clipboard = clipboard
	if err := editor.SetSelection(0, 4); err != nil {
		t.Fatal(err)
	}
	ui.KeyDownWithModifiers(KeyC, Modifiers{Control: true})
	if clipboard.text != "copy" {
		t.Fatalf("copy wrote %q", clipboard.text)
	}
	if err := editor.SetSelection(7, 7); err != nil {
		t.Fatal(err)
	}
	ui.KeyDownWithModifiers(KeyV, Modifiers{Control: true})
	if got := editor.PlainText(); got != "copy mecopy" {
		t.Fatalf("paste = %q", got)
	}

	if err := editor.SetDocument(RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "reset"}}}}}); err != nil {
		t.Fatal(err)
	}
	if editor.CanUndo() {
		t.Fatal("SetDocument did not reset history")
	}
	if got := editor.PlainText(); got != "reset" {
		t.Fatalf("replacement document = %q", got)
	}
}

func TestRichTextPaintAndPointerHitTesting(t *testing.T) {
	backend := &recordingGPU{width: 480, height: 260, scale: 1, opacity: 1}
	r, err := newGPURenderer(480, 260, 1, NeutralDark(), backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	ui := NewUI()
	ui.MeasureWidget = r.MeasureWidget
	editor, err := ui.AddRichTextEditor(RichTextEditorOptions{
		ID: "rich-paint",
		Document: RichTextDocument{Blocks: []RichTextBlock{
			{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "Hello ", Marks: RichTextBold}, {Text: "code", Marks: RichTextCode}}},
			{Kind: RichTextList, Spans: []RichTextSpan{{Text: "item"}}},
		}},
		Bounds: Rect{W: 480, H: 260},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 480, H: 260}); err != nil {
		t.Fatal(err)
	}
	if err = editor.Focus(); err != nil {
		t.Fatal(err)
	}
	if err = editor.SetSelection(0, 5); err != nil {
		t.Fatal(err)
	}
	ui.Draw(r)
	if backend.texts == 0 || backend.fills == 0 {
		t.Fatalf("rich text paint dispatched %d texts and %d fills", backend.texts, backend.fills)
	}
	if editor.layout == nil || len(editor.layout.lines) != 2 {
		t.Fatalf("layout lines = %+v", editor.layout)
	}
	layout := editor.layout
	if offset := editor.selectionAt(layout.padding+1, layout.padding+1); offset != 0 {
		t.Fatalf("hit at first line start = %d, want 0", offset)
	}
	secondY := layout.lines[1].y + 1
	if offset := editor.selectionAt(layout.padding+richTextListIndent+1, secondY); offset != 11 {
		t.Fatalf("hit on list item = %d, want block start 11", offset)
	}
}

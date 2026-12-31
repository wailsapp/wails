package fluidui

import "testing"

// Word movement and deletion work on whole graphemes. The variation selector in
// an emoji is a mark, which counted as part of a word: the caret stopped inside
// the emoji, or a neighbouring word took the emoji with it.
func TestWordBoundaryKeepsGraphemesWhole(t *testing.T) {
	for name, tc := range map[string]struct {
		text     string
		at, want int
		forward  bool
	}{
		"back over an emoji":             {"I ❤️", 4, 2, false},
		"forward over an emoji":          {"❤️ you", 0, 3, true},
		"back over a word after emoji":   {"❤️ab", 4, 2, false},
		"forward over a flag sequence":   {"🏳️‍🌈 x", 0, 5, true},
		"back over a flag sequence":      {"x 🏳️‍🌈", 6, 2, false},
		"back over a decomposed accent":  {"cafe\u0301", 5, 0, false},
		"forward from inside a grapheme": {"❤️ab", 1, 2, true},
		"back from inside a grapheme":    {"ab ❤️", 4, 3, false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := wordBoundary(segmentText(tc.text), tc.at, tc.forward); got != tc.want {
				t.Fatalf("wordBoundary(%q, %d, %v) = %d, want %d", tc.text, tc.at, tc.forward, got, tc.want)
			}
		})
	}
}

func TestRichTextWordDeletionKeepsEmojiWhole(t *testing.T) {
	for name, tc := range map[string]struct {
		text, want string
		caret      int
		forward    bool
	}{
		"backspace after an emoji":        {"I ❤️", "I ", 4, false},
		"delete before an emoji":          {"❤️ you", "you", 0, true},
		"backspace a word after an emoji": {"❤️ab", "❤️", 4, false},
	} {
		t.Run(name, func(t *testing.T) {
			ui, e := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{
				{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: tc.text}}},
			}})
			if err := e.SetSelection(tc.caret, tc.caret); err != nil {
				t.Fatal(err)
			}
			key := KeyBackspace
			if tc.forward {
				key = KeyDelete
			}
			ui.KeyDownWithModifiers(key, Modifiers{Control: true})
			if got := e.PlainText(); got != tc.want {
				t.Fatalf("%q became %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}

func TestInputWordDeletionLeavesTheEmojiBeforeAWord(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "❤️ab")
	if err := ui.SetSelection("edit", 4, 4); err != nil {
		t.Fatal(err)
	}
	ui.deleteText(w, KeyBackspace, Modifiers{Control: true})
	if w.Text != "❤️" {
		t.Fatalf("Ctrl+Backspace left %q, want the emoji", w.Text)
	}
}

// Ctrl and Meta with Backspace or Delete did nothing in a rich text editor.
func TestRichTextEditorDeletesByWordAndToTheLineEdge(t *testing.T) {
	ctrl, meta := Modifiers{Control: true}, Modifiers{Meta: true}
	for name, tc := range map[string]struct {
		key       Key
		modifiers Modifiers
		readOnly  bool
		want      string
	}{
		"Ctrl+Backspace":           {KeyBackspace, ctrl, false, "one three"},
		"Ctrl+Delete":              {KeyDelete, ctrl, false, "one two "},
		"Meta+Backspace":           {KeyBackspace, meta, false, "three"},
		"Meta+Delete":              {KeyDelete, meta, false, "one two "},
		"read-only Ctrl+Backspace": {KeyBackspace, ctrl, true, "one two three"},
		"read-only Meta+Delete":    {KeyDelete, meta, true, "one two three"},
	} {
		t.Run(name, func(t *testing.T) {
			const text = "one two three"
			ui, e := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{
				{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: text}}},
			}})
			e.SetReadOnly(tc.readOnly)
			if err := e.SetSelection(8, 8); err != nil { // before "three"
				t.Fatal(err)
			}
			ui.KeyDownWithModifiers(tc.key, tc.modifiers)
			if got := e.PlainText(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			if !tc.readOnly {
				if !e.Undo() || e.PlainText() != text {
					t.Fatalf("undo gave %q", e.PlainText())
				}
				if anchor, caret := e.Selection(); anchor != 8 || caret != 8 {
					t.Fatalf("undo selected (%d, %d), want the caret back", anchor, caret)
				}
			}
		})
	}
}

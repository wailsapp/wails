package fluidui

import (
	"strings"
	"testing"
	"unicode/utf8"
)

const markdownSelectionFixture = "# Selection\n\n" +
	"First paragraph has words here.\n\n" +
	"Second paragraph ends here.\n\n" +
	"```go\n" +
	"func main() {\n" +
	"\tprintln(\"hi\")\n" +
	"}\n" +
	"```\n\n" +
	"Tail paragraph.\n"

type selectionClipboard struct{ text string }

func (c *selectionClipboard) ReadText() (string, error) { return c.text, nil }
func (c *selectionClipboard) WriteText(text string) error {
	c.text = text
	return nil
}

func markdownSelectIndex(t *testing.T, view *MarkdownView, substr string) int {
	t.Helper()
	if view.layout == nil {
		t.Fatal("markdown layout is missing")
	}
	for i, line := range view.layout.selectLines {
		if strings.Contains(line.text, substr) {
			return i
		}
	}
	t.Fatalf("no selectable line contains %q", substr)
	return -1
}

func markdownSelectPoint(ui *UI, view *MarkdownView, index, boundary int) (float64, float64) {
	origin := ui.worldBounds(view.content)
	line := view.layout.selectLines[index]
	return origin.X + markdownBoundaryX(line, boundary), origin.Y + line.y + line.h/2
}

func TestMarkdownMouseSelectionAcrossParagraphsAndCode(t *testing.T) {
	backend := &markdownPaintRecorder{recordingGPU: &recordingGPU{width: 640, height: 900, scale: 1, opacity: 1}}
	r, err := newGPURenderer(640, 900, 1, NeutralDark(), backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	ui := NewUI()
	ui.MeasureWidget = r.MeasureWidget
	view, err := ui.AddMarkdownView(MarkdownViewOptions{ID: "selection-mouse", Text: markdownSelectionFixture, Bounds: Rect{W: 620, H: 880}})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 640, H: 900}); err != nil {
		t.Fatal(err)
	}

	first := markdownSelectIndex(t, view, "First paragraph")
	code := markdownSelectIndex(t, view, "println")
	x1, y1 := markdownSelectPoint(ui, view, first, 0)
	x2, y2 := markdownSelectPoint(ui, view, code, utf8.RuneCountInString(view.layout.selectLines[code].text))
	ui.PointerDown(x1, y1)
	ui.PointerMove(x2, y2)
	ui.PointerUp(x2, y2)

	selected := view.SelectedText()
	if !strings.HasPrefix(selected, "First paragraph") || !strings.Contains(selected, "println") {
		t.Fatalf("selection = %q", selected)
	}
	anchor, caret := view.Selection()
	if anchor == caret || caret <= 0 {
		t.Fatalf("selection offsets = %d..%d", anchor, caret)
	}

	backend.fillRects = nil
	ui.Draw(r)
	origin := ui.worldBounds(view.content)
	line := view.layout.selectLines[first]
	found := false
	for _, rect := range backend.fillRects {
		if rect.Y == origin.Y+line.y && rect.H == line.h && rect.W > 0 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("selection highlight was not painted for line %+v", line)
	}
}

func TestMarkdownKeyboardSelectionAndCopyActions(t *testing.T) {
	ui := NewUI()
	clipboard := &selectionClipboard{}
	ui.Clipboard = clipboard
	view, err := ui.AddMarkdownView(MarkdownViewOptions{ID: "selection-keys", Text: markdownSelectionFixture, Bounds: Rect{W: 520, H: 800}})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 640, H: 900}); err != nil {
		t.Fatal(err)
	}
	// Clicking text focuses the document. UI.Focus intentionally accepts only
	// tab stops and controls, while the document content is a painted surface.
	index := markdownSelectIndex(t, view, "First paragraph")
	x, y := markdownSelectPoint(ui, view, index, 0)
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if ui.Focused() != view.content.ID {
		t.Fatalf("clicking the document focused %q, want %q", ui.Focused(), view.content.ID)
	}

	ui.KeyDownWithModifiers(KeyA, Modifiers{Control: true})
	if got := view.SelectedText(); got != view.layout.text {
		t.Fatalf("Ctrl+A selected %q, want the full plain text", got)
	}
	if err = ui.KeyDownWithModifiers(KeyC, Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	if clipboard.text != view.layout.text {
		t.Fatalf("Ctrl+C wrote %q", clipboard.text)
	}

	clipboard.text = ""
	if err = ui.KeyDownWithModifiers(KeyC, Modifiers{Control: true, Shift: true}); err != nil {
		t.Fatal(err)
	}
	if clipboard.text != strings.TrimSuffix(markdownSelectionFixture, "\n") {
		t.Fatalf("Ctrl+Shift+C wrote %q", clipboard.text)
	}

	view.SetSelection(0, 0)
	ui.KeyDownWithModifiers(KeyRight, Modifiers{Shift: true})
	if anchor, caret := view.Selection(); anchor != 0 || caret != 1 {
		t.Fatalf("Shift+Right = %d..%d, want 0..1", anchor, caret)
	}
	ui.KeyDownWithModifiers(KeyEnd, Modifiers{})
	if anchor, caret := view.Selection(); anchor != caret || caret == 0 {
		t.Fatalf("End collapsed to %d..%d", anchor, caret)
	}
}

func TestMarkdownSelectAllOffsetsAndMarkdownMapping(t *testing.T) {
	ui := NewUI()
	view, err := ui.AddMarkdownView(MarkdownViewOptions{ID: "selection-source", Text: markdownSelectionFixture})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 520, H: 800}); err != nil {
		t.Fatal(err)
	}
	view.SelectAll()
	md, ok := view.SelectedMarkdown()
	if !ok {
		t.Fatal("full selection has no source mapping")
	}
	if md != strings.TrimSuffix(markdownSelectionFixture, "\n") {
		t.Fatalf("full Markdown selection = %q", md)
	}

	// A selection inside the first paragraph expands to that paragraph's
	// source block and does not include the heading.
	index := markdownSelectIndex(t, view, "First paragraph")
	line := view.layout.selectLines[index]
	view.SetSelection(line.start+2, line.start+7)
	md, ok = view.SelectedMarkdown()
	if !ok {
		t.Fatal("paragraph selection has no source mapping")
	}
	if md != "First paragraph has words here." {
		t.Fatalf("paragraph Markdown = %q", md)
	}

	// A selection inside a nested list expands to the enclosing top-level list.
	listUI := NewUI()
	list, err := listUI.AddMarkdownView(MarkdownViewOptions{ID: "selection-list", Text: "- one\n  - nested\n- two\n"})
	if err != nil {
		t.Fatal(err)
	}
	if err = listUI.Layout(Rect{W: 400, H: 400}); err != nil {
		t.Fatal(err)
	}
	nested := markdownSelectIndex(t, list, "nested")
	line = list.layout.selectLines[nested]
	list.SetSelection(line.start, line.start+1)
	md, ok = list.SelectedMarkdown()
	if !ok || md != "- one\n  - nested\n- two" {
		t.Fatalf("list Markdown = %q, mapped=%v", md, ok)
	}
}

func TestMarkdownLinkActivationStaysDistinctFromDragging(t *testing.T) {
	ui := NewUI()
	opened := 0
	view, err := ui.AddMarkdownView(MarkdownViewOptions{
		ID: "selection-link", Text: "before [target](https://example.com) after",
		Bounds: Rect{W: 400, H: 200},
		OnLink: func(string) { opened++ },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 400, H: 240}); err != nil {
		t.Fatal(err)
	}
	if len(view.layout.links) != 1 || len(view.layout.links[0].rects) == 0 {
		t.Fatal("link did not lay out")
	}
	origin := ui.worldBounds(view.content)
	rect := view.layout.links[0].rects[0]
	x, y := origin.X+rect.X+rect.W/2, origin.Y+rect.Y+rect.H/2

	ui.PointerDown(x, y)
	ui.PointerMove(x+60, y)
	ui.PointerUp(x+60, y)
	if opened != 0 {
		t.Fatalf("dragging across a link activated it %d time(s)", opened)
	}
	if view.SelectedText() == "" {
		t.Fatal("dragging from a link did not start a selection")
	}

	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if opened != 1 {
		t.Fatalf("clicking a link activated it %d time(s)", opened)
	}
}

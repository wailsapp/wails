package fluidui

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestAccessibilityClipboardRangePreservesSelectionAndUndo(t *testing.T) {
	app, w := textEditFixture(t, TextareaKind, "A😀BC")
	clip := &testTextClipboard{}
	app.Clipboard = clip
	_ = app.SetSelection(w.ID, 3, 4)
	id := accessibleNode(t, app, w.ID).ID
	request := func(action AccessibilityAction, start, end int) bool {
		return app.PerformAccessibilityRequest(AccessibilityRequest{ID: id, Action: action, Start: start, End: end})
	}
	if !request(AccessibilityCopyText, 1, 2) || clip.text != "😀" || w.selectionAnchor != 3 || w.cursor != 4 {
		t.Fatal("copy changed the editing selection")
	}
	clip.writeErr = errors.New("unavailable")
	if request(AccessibilityCutText, 1, 2) || w.Text != "A😀BC" || w.selectionAnchor != 3 {
		t.Fatal("failed cut changed the editor")
	}
	clip.writeErr = nil
	if !request(AccessibilityCutText, 1, 2) || w.Text != "ABC" {
		t.Fatal("cut failed")
	}
	app.Undo(w.ID)
	if w.Text != "A😀BC" {
		t.Fatal("cut bypassed undo")
	}
	clip.text = "xy"
	if !request(AccessibilityPasteText, 1, 1) || w.Text != "Axy😀BC" {
		t.Fatal("paste offset")
	}
	w.Password = true
	if request(AccessibilityCopyText, 0, 1) || request(AccessibilityCutText, 0, 1) {
		t.Fatal("protected text exposed")
	}
}
func TestAccessibilityRichClipboardPreservesFormats(t *testing.T) {
	app, e := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "Bold", Marks: RichTextBold}}}}})
	clip := &richMemoryClipboard{}
	app.Clipboard = clip
	_ = e.SetSelection(2, 3)
	id := accessibleNode(t, app, e.content.ID).ID
	if !app.PerformAccessibilityRequest(AccessibilityRequest{ID: id, Action: AccessibilityCopyText, Start: 0, End: 4}) || len(clip.data[RichTextClipboardFormat]) == 0 {
		t.Fatal("rich formats not copied")
	}
	a, b := e.Selection()
	if a != 2 || b != 3 {
		t.Fatal("copy changed selection")
	}
	if !app.PerformAccessibilityRequest(AccessibilityRequest{ID: id, Action: AccessibilityPasteText, Start: 4, End: 4}) || e.PlainText() != "BoldBold" {
		t.Fatal("rich paste failed")
	}
	if !e.Document().Blocks[0].Spans[0].Marks.Has(RichTextBold) {
		t.Fatal("format lost")
	}
}
func TestAccessibilityScrollAndDetachedMetrics(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 400, H: 300}
	w := &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{W: 200, H: 100}, ContentHeight: 500}
	addWidget(t, app, w)
	n := accessibleNode(t, app, w.ID)
	if n.Scroll == nil || n.Scroll.MaxY != 400 {
		t.Fatal(n.Scroll)
	}
	copy := n.Clone()
	copy.Scroll.MaxY = 7
	if n.Scroll.MaxY != 400 {
		t.Fatal("metrics alias")
	}
	if !app.PerformAccessibilityRequest(AccessibilityRequest{ID: n.ID, Action: AccessibilitySetScroll, Y: 200}) || w.ScrollY != 200 {
		t.Fatal("set scroll")
	}
	if !app.PerformAccessibilityRequest(AccessibilityRequest{ID: n.ID, Action: AccessibilityScrollBy, Y: 300}) || w.ScrollY != 400 {
		t.Fatal("scroll clamp")
	}
	w.Hidden = true
	if app.PerformAccessibilityRequest(AccessibilityRequest{ID: n.ID, Action: AccessibilitySetScroll}) {
		t.Fatal("hidden scroll accepted")
	}
}
func TestAccessibilityEffectiveAttributeRangesIncludeGapsAndOverlaps(t *testing.T) {
	s := AccessibilityTextSnapshot{Value: "0123456789", Runs: []AccessibilityTextRun{{Start: 2, End: 8, Attributes: map[string]string{"weight": "700"}}, {Start: 4, End: 6, Attributes: map[string]string{"weight": "400"}}, {Start: 7, End: 7, Attributes: map[string]string{"weight": "900"}}}}
	var got []AccessibilityTextAttribute
	for run := range s.AttributeRanges(0, 10, "weight", "400") {
		got = append(got, run)
	}
	want := []AccessibilityTextAttribute{{0, 2, "400"}, {2, 4, "700"}, {4, 6, "400"}, {6, 8, "700"}, {8, 10, "400"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}

func TestAccessibilityTextareaScrollKeepsSelection(t *testing.T) {
	app, w := textEditFixture(t, TextareaKind, "0\n1\n2\n3\n4\n5\n6\n7\n8\n9")
	n := accessibleNode(t, app, w.ID)
	if n.Scroll == nil || n.Scroll.MaxY <= 0 {
		t.Fatal("textarea lacks scroll metrics")
	}
	anchor, caret := w.selectionAnchor, w.cursor
	if !app.PerformAccessibilityRequest(AccessibilityRequest{ID: n.ID, Action: AccessibilitySetScroll, Y: n.Scroll.MaxY}) {
		t.Fatal("textarea scroll rejected")
	}
	if w.selectionAnchor != anchor || w.cursor != caret || app.textPresentationFor(w).scrollY != n.Scroll.MaxY {
		t.Fatal("scroll changed selection or failed")
	}
}

// Text gets shorter under a scroll offset, in a frame before the offset catches up. What
// is published then must still be valid, or the window would be closed for it.
func TestAccessibilityTextareaThatShrankStaysValid(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "text", Kind: TextareaKind, Text: strings.Repeat("line\n", 200), Bounds: Rect{W: 200, H: 80}}
	addWidget(t, ui, w)
	if err := ui.Layout(Rect{W: 200, H: 80}); err != nil {
		t.Fatal(err)
	}
	p := ui.textPresentationFor(w)
	p.scrollY = 1e6
	for _, node := range ui.AccessibilityTree() {
		if err := node.Scroll.Validate(); err != nil {
			t.Fatalf("%v: %v", node.ID, err)
		}
	}
}

package fluidui

import (
	"strings"
	"testing"
	"time"
)

func mountReasoning(t *testing.T, props ReasoningProps) (*UI, *Reasoning) {
	t.Helper()
	ui := NewUI()
	r, _ := newFillRecorder(t, NeutralLight())
	ui.MeasureWidget = r.MeasureWidget
	var c *Reasoning
	if err := ui.AddTree(idFlexColumn("timeline", idNewReasoning("think", props).Into(&c)).Size(480, 800)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 480, 800)
	return ui, c
}

// longReasoning is reasoning far taller than the open row's bound.
func longReasoning(paragraphs int) string {
	return strings.Repeat("I should check where the defaults are applied before the file is read.\n\n", paragraphs)
}

func TestReasoningValidation(t *testing.T) {
	if idNewReasoning("", ReasoningProps{}).Err() == nil {
		t.Fatal("an empty ID was accepted")
	}
	if err := NewUI().AddTree(idNewReasoning("", ReasoningProps{Text: "x"})); err == nil {
		t.Fatal("AddTree took a reasoning row with no ID")
	}
	if idNewReasoning("think", ReasoningProps{}).Err() != nil {
		t.Fatal("an empty reasoning row is valid")
	}
}

func TestReasoningClosedIsOneCompactRow(t *testing.T) {
	ui, c := mountReasoning(t, ReasoningProps{Text: "**Checking** the `config` loader. " + strings.Repeat("More words. ", 80), Active: true})
	root, _ := ui.Bounds("think")
	header, _ := ui.Bounds("think::header")
	if root.H != 32 || header.H != 32 || root.W != 480 {
		t.Fatalf("root %+v header %+v: a closed row is one 32px line", root, header)
	}
	icon, _ := ui.Bounds("think::icon")
	label, _ := ui.Bounds("think::label")
	preview, _ := ui.Bounds("think::preview")
	chevron, _ := ui.Bounds("think::chevron")
	if icon.X != 10 || icon.W != 14 || label.X != reasoningIndent {
		t.Fatalf("icon %+v label %+v: the row should line up with a ToolCall's", icon, label)
	}
	if preview.X <= label.X+label.W-1 || preview.X+preview.W > chevron.X || chevron.X+chevron.W > root.W-10+.01 {
		t.Fatalf("label %+v preview %+v chevron %+v: a long preview is cut short before the chevron", label, preview, chevron)
	}
	if w, _ := ui.Lookup("think::label"); w.Text != "Thinking" {
		t.Fatalf("an active row says %q", w.Text)
	}
	if w, _ := ui.Lookup("think::preview"); !strings.HasPrefix(w.Text, "Checking the config loader. More words.") {
		t.Fatalf("preview %q", w.Text)
	}
	if ui.Visible("think::text") || c.Open() {
		t.Fatal("closed, the reasoning shows")
	}
	c.SetActive(false)
	if w, _ := ui.Lookup("think::label"); w.Text != "Thought" || c.Active() {
		t.Fatalf("a finished row says %q", w.Text)
	}
}

func TestReasoningPreviewFlattensMarkdown(t *testing.T) {
	for source, want := range map[string]string{
		"# Plan\n\nRead **the** file, then _edit_ it.":       "Plan Read the file, then edit it.",
		"See [the docs](https://example.com) and `go test`.": "See the docs and go test.",
		"- one\n- two\n\n> quoted   text":                    "one two quoted text",
		"```go\nfunc main() {}\n```\nafter":                  "func main() {} after",
		"Still **streaming":                                  "Still **streaming",
		"A half-open `code span":                             "A half-open `code span",
		"  \n\t  ":                                           "",
		"| a | b |\n|---|---|\n| 1 | 2 |":                    "a b 1 2",
	} {
		if got := reasoningPreview(source); got != want {
			t.Errorf("reasoningPreview(%q) = %q, want %q", source, got, want)
		}
	}
	long := reasoningPreview(strings.Repeat("é ", reasoningPreviewSource))
	if n := len([]rune(long)); n != reasoningPreviewRunes || !strings.HasPrefix(long, "é é") {
		t.Fatalf("a long preview is %d runes, want %d", n, reasoningPreviewRunes)
	}
	// A cut in the middle of a rune at the source bound must not leave half of it.
	cut := reasoningPreview(strings.Repeat("a", reasoningPreviewSource-1) + "é")
	if strings.ContainsRune(cut, '�') {
		t.Fatal("the source bound split a rune")
	}
}

func TestReasoningOpensWithPointerEnterAndSpace(t *testing.T) {
	var changes []bool
	ui, c := mountReasoning(t, ReasoningProps{Text: "Read the file.", OnOpenChange: func(open bool) { changes = append(changes, open) }})
	header, _ := ui.Bounds("think::header")
	ui.PointerDown(header.X+40, header.Y+16)
	ui.PointerUp(header.X+40, header.Y+16)
	layoutAt(t, ui, 480, 800)
	if !c.Open() || !ui.Visible("think::text") {
		t.Fatal("clicking the row did not open it")
	}
	if err := ui.Focus("think::header"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if c.Open() {
		t.Fatal("Enter did not close the row")
	}
	ui.KeyDown(KeySpace, false)
	if !c.Open() {
		t.Fatal("Space did not open the row")
	}
	if len(changes) != 3 || !changes[0] || changes[1] || !changes[2] {
		t.Fatalf("OnOpenChange heard %v", changes)
	}
	c.SetOpen(false)
	if c.Open() || len(changes) != 4 {
		t.Fatal("SetOpen(false)", changes)
	}
}

func TestReasoningBodyLinesUpUnderTheLabel(t *testing.T) {
	ui, c := mountReasoning(t, ReasoningProps{Text: "Short thought.", Open: true})
	layoutAt(t, ui, 480, 800)
	label, _ := ui.Bounds("think::label")
	header, _ := ui.Bounds("think::header")
	text, _ := ui.Bounds("think::text")
	if text.Y < header.Y+header.H {
		t.Fatalf("text %+v header %+v: the reasoning sits below the line", text, header)
	}
	if got := text.X + c.view.padding.Left; got != label.X {
		t.Fatalf("the reasoning starts at %v, want under the label at %v", got, label.X)
	}
	scroll, _ := ui.Bounds("think::scroll")
	if scroll.H != text.H || scroll.H > 60 {
		t.Fatalf("scroll %+v text %+v: short reasoning hugs its text", scroll, text)
	}
}

func TestReasoningScrollsBeyondItsBound(t *testing.T) {
	ui, _ := mountReasoning(t, ReasoningProps{Text: longReasoning(60), Open: true})
	layoutAt(t, ui, 480, 800)
	scroll, _ := ui.Bounds("think::scroll")
	text, _ := ui.Bounds("think::text")
	if scroll.H != reasoningHeight || text.H <= scroll.H {
		t.Fatalf("scroll %+v text %+v: long reasoning scrolls within %v", scroll, text, reasoningHeight)
	}
	if root, _ := ui.Bounds("think"); root.H > 32+2+reasoningHeight+6+.01 {
		t.Fatalf("the open row is %v tall", root.H)
	}
}

func TestReasoningFollowsTheNewestTextUnlessTheReaderScrollsUp(t *testing.T) {
	ui, c := mountReasoning(t, ReasoningProps{Text: longReasoning(30), Active: true, Open: true})
	layoutAt(t, ui, 480, 800)
	scroll, _ := ui.Lookup("think::scroll")
	atEnd := func() bool { return ui.scrollLimits(scroll).Y-scroll.ScrollY < 1 }
	if ui.scrollLimits(scroll).Y <= 0 || !atEnd() {
		t.Fatalf("open and active, the row starts at the newest text: %v of %v", scroll.ScrollY, ui.scrollLimits(scroll).Y)
	}
	c.AppendText(longReasoning(5))
	layoutAt(t, ui, 480, 800)
	if !atEnd() {
		t.Fatal("streamed text was not kept in view")
	}
	// The reader scrolls up to read: the row stays where they are.
	if err := ui.ScrollTo("think::scroll", 0, 40); err != nil {
		t.Fatal(err)
	}
	c.AppendText(longReasoning(5))
	layoutAt(t, ui, 480, 800)
	if scroll.ScrollY != 40 {
		t.Fatalf("the row moved to %v under a reader who had scrolled up", scroll.ScrollY)
	}
	// Back at the end, it follows again.
	if err := ui.ScrollTo("think::scroll", 0, ui.scrollLimits(scroll).Y-2); err != nil {
		t.Fatal(err)
	}
	c.AppendText(longReasoning(5))
	layoutAt(t, ui, 480, 800)
	if !atEnd() {
		t.Fatal("a reader back at the end does not follow the newest text")
	}
	// Done thinking, the row no longer moves.
	c.SetActive(false)
	if err := ui.ScrollTo("think::scroll", 0, 0); err != nil {
		t.Fatal(err)
	}
	c.AppendText("A last word.")
	layoutAt(t, ui, 480, 800)
	if scroll.ScrollY != 0 {
		t.Fatal("a finished row scrolled by itself")
	}
}

func TestReasoningShimmersOnlyWhileActive(t *testing.T) {
	ui, c := mountReasoning(t, ReasoningProps{Text: "Thinking it over.", Active: true})
	label, _ := ui.Lookup("think::label")
	ui.Update(time.Second / 60)
	if !ui.HasPendingTimers() || ui.textEffect(label) == nil {
		t.Fatal("an active row should shimmer")
	}
	ui.ReducedMotion = true
	ui.Update(time.Second / 60)
	if ui.HasPendingTimers() || ui.textEffect(label) != nil {
		t.Fatal("with reduced motion the label is drawn plainly, and asks for no frames")
	}
	ui.ReducedMotion = false
	c.SetActive(false)
	ui.Update(time.Second / 60)
	if ui.HasPendingTimers() || ui.textEffect(label) != nil {
		t.Fatal("a finished row should be still")
	}
}

func TestReasoningIsAKeyboardStopNamedByItsState(t *testing.T) {
	ui, c := mountReasoning(t, ReasoningProps{Text: "Read **config.go** first.", Active: true})
	stop := false
	for _, w := range ui.focusOrder() {
		stop = stop || w.ID == "think::header" && ui.tabStop(w)
	}
	if !stop {
		t.Fatal("the row is not a keyboard stop")
	}
	node := accessibleNode(t, ui, "think::header")
	if node.Role != AccessibilityButton || node.Name != "Thinking" || node.Description != "Read config.go first." || !node.Busy || node.Expanded != AccessibilityFalse {
		t.Fatalf("node %+v", node)
	}
	if !ui.PerformAccessibilityAction(node.ID, AccessibilityExpand) || !c.Open() {
		t.Fatal("the expand action did not open the row")
	}
	c.SetActive(false)
	if node := accessibleNode(t, ui, "think::header"); node.Name != "Thought" || node.Busy || node.Expanded != AccessibilityTrue {
		t.Fatalf("node %+v", node)
	}
}

func TestReasoningControllerBeforeAndAfterMount(t *testing.T) {
	var c *Reasoning
	open := NewProperty(false)
	element := idNewReasoning("think", ReasoningProps{Active: true}).Into(&c).BindOpen(open)
	c.SetText("First, ")
	c.AppendText("read the file.")
	c.AppendText("")
	c.SetOpen(true)
	ui := NewUI()
	if err := ui.AddTree(idFlexColumn("timeline", element).Size(400, 400)); err != nil {
		t.Fatal(err)
	}
	ui.Flush()
	if c.Text() != "First, read the file." || c.view.Text() != c.Text() {
		t.Fatalf("text before mounting: %q, view %q", c.Text(), c.view.Text())
	}
	if c.Root() == nil || c.Root().ID != "think" {
		t.Fatal("Root")
	}
	open.Set(true)
	ui.Flush()
	layoutAt(t, ui, 400, 400)
	if !c.Open() || !ui.Visible("think::text") {
		t.Fatal("BindOpen did not open the row")
	}
	c.AppendText(" Then edit it.")
	if c.view.Text() != "First, read the file. Then edit it." {
		t.Fatalf("a mounted view was not given the delta: %q", c.view.Text())
	}
	if w, _ := ui.Lookup("think::preview"); w.Text != "First, read the file. Then edit it." {
		t.Fatalf("preview %q", w.Text)
	}
	header, _ := ui.Bounds("think::header")
	ui.PointerDown(header.X+20, header.Y+16)
	ui.PointerUp(header.X+20, header.Y+16)
	if c.Open() || open.Get() {
		t.Fatal("closing the row did not reach the Ref")
	}
}

func TestReasoningWithNoTextIsStillARow(t *testing.T) {
	ui, c := mountReasoning(t, ReasoningProps{Active: true, Open: true})
	if w, _ := ui.Lookup("think::label"); w.Text != "Thinking" {
		t.Fatalf("label %q", w.Text)
	}
	if ui.Visible("think::scroll") {
		t.Fatal("empty reasoning shows an empty box")
	}
	if root, _ := ui.Bounds("think"); root.H > 32+2+6+.01 {
		t.Fatalf("empty and open, the row is %v tall", root.H)
	}
	c.AppendText("Now there is something.")
	layoutAt(t, ui, 480, 800)
	if !ui.Visible("think::scroll") {
		t.Fatal("the reasoning did not appear once it had text")
	}
}

func TestReasoningHeadingsAreBoldLines(t *testing.T) {
	ui, c := mountReasoning(t, ReasoningProps{Text: "## Plan\n\n- ### Nested\n\nBody text.", Open: true})
	check := func(when string) {
		t.Helper()
		var visit func([]markdownBlock)
		visit = func(blocks []markdownBlock) {
			for _, block := range blocks {
				if block.kind == markdownHeading {
					t.Fatalf("%s: a heading in reasoning is drawn as a title", when)
				}
				visit(block.children)
				for _, item := range block.items {
					visit(item.blocks)
				}
			}
		}
		visit(c.view.document.blocks)
		if first := c.view.document.blocks[0]; first.kind != markdownParagraph || len(first.spans) == 0 || !first.spans[0].bold {
			t.Fatalf("%s: the heading is not a bold line: %+v", when, first)
		}
	}
	check("built")
	c.AppendText("\n\n# More")
	layoutAt(t, ui, 480, 800)
	check("streamed")
	if c.Text() != "## Plan\n\n- ### Nested\n\nBody text.\n\n# More" {
		t.Fatal("the source changed")
	}
}

func TestReasoningASlowScrollUpLeavesTheEnd(t *testing.T) {
	ui, c := mountReasoning(t, ReasoningProps{Text: longReasoning(30), Active: true, Open: true})
	layoutAt(t, ui, 480, 800)
	scroll, _ := ui.Lookup("think::scroll")
	view := ui.scrollViewport(scroll)
	x, y := view.X+100, view.Y+100
	start := scroll.ScrollY
	// A slow swipe moves a pixel or so per event, inside the follow threshold,
	// while the model keeps streaming between the events.
	ui.HandleScroll(ScrollInput{X: x, Y: y, DeltaY: -1, Phase: ScrollBegin, Precise: true})
	layoutAt(t, ui, 480, 800)
	for range 20 {
		ui.HandleScroll(ScrollInput{X: x, Y: y, DeltaY: -1, Phase: ScrollUpdate, Precise: true})
		c.AppendText("more ")
		layoutAt(t, ui, 480, 800)
	}
	ui.HandleScroll(ScrollInput{X: x, Y: y, Phase: ScrollEnd, Precise: true})
	layoutAt(t, ui, 400, 800)
	if moved := start - scroll.ScrollY; moved < 20 {
		t.Fatalf("a slow swipe up moved %.0f pixels; it was snapped back to the end", moved)
	}
	// Swiping all the way back follows the newest text again.
	ui.HandleScroll(ScrollInput{X: x, Y: y, Phase: ScrollBegin, Precise: true})
	ui.HandleScroll(ScrollInput{X: x, Y: y, DeltaY: 400, Phase: ScrollUpdate, Precise: true})
	ui.HandleScroll(ScrollInput{X: x, Y: y, Phase: ScrollEnd, Precise: true})
	for range 120 {
		ui.StepScroll(1.0 / 60)
	}
	layoutAt(t, ui, 480, 800)
	c.AppendText(longReasoning(3))
	layoutAt(t, ui, 480, 800)
	if ui.scrollLimits(scroll).Y-scroll.ScrollY > 1 {
		t.Fatalf("back at the end, the row does not follow: %v of %v", scroll.ScrollY, ui.scrollLimits(scroll).Y)
	}
}

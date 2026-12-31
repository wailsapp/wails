package fluidui

import (
	"strings"
	"testing"
	"unicode/utf8"
)

const markdownReply = "Here is the plan.\n\n" +
	"1. Read `main.go`\n2. Fix the [handler](https://example.com/h)\n\n" +
	"| File | Change |\n| --- | --- |\n| main.go | +4 -1 |\n\n" +
	"```go\nfunc main() {}\n```\n"

// autoHeightReplies mounts AutoHeight views as messages of a MessageScroller.
func autoHeightReplies(t *testing.T, texts ...string) (*UI, *MessageScroller, []*MarkdownView) {
	t.Helper()
	ui := NewUI()
	views := make([]*MarkdownView, len(texts))
	messages := make([]Element, len(texts))
	for i, text := range texts {
		messages[i] = idNewMarkdownView("reply-"+string(rune('a'+i)), MarkdownViewOptions{Text: text, AutoHeight: true, OnLink: func(string) {}}).Into(&views[i])
	}
	var scroller *MessageScroller
	if err := ui.AddTree(idNewMessageScroller("chat", MessageScrollerOptions{Messages: messages}).Size(480, 300).Into(&scroller)); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 480, H: 300}); err != nil {
		t.Fatal(err)
	}
	return ui, scroller, views
}

func TestMarkdownAutoHeightHasNoScrollAreaAndHugsItsContent(t *testing.T) {
	ui, _, views := autoHeightReplies(t, "Short reply.", markdownReply)
	short, long := views[0], views[1]
	for _, view := range views {
		if view.Root().Kind == ScrollAreaKind {
			t.Fatal("an AutoHeight view made a scroll area of its own")
		}
		root, _ := ui.Bounds(view.Root().ID)
		content, _ := ui.Bounds(view.content.ID)
		if root.H != content.H || root.H != view.layout.height {
			t.Fatalf("%s: root %v, content %v, document %v: the view is not as tall as its document", view.Root().ID, root.H, content.H, view.layout.height)
		}
	}
	shortBounds, _ := ui.Bounds(short.Root().ID)
	longBounds, _ := ui.Bounds(long.Root().ID)
	if shortBounds.H > 60 || longBounds.H <= shortBounds.H*3 {
		t.Fatalf("heights short %v, long %v: a short reply should be a line, a long one many", shortBounds.H, longBounds.H)
	}
	if longBounds.Y < shortBounds.Y+shortBounds.H {
		t.Fatal("the second reply overlaps the first")
	}
}

func TestMarkdownAutoHeightMeasuresAgainOnWidthAndText(t *testing.T) {
	text := strings.Repeat("Wrapping words in a reply that is long enough to wrap. ", 6)
	ui := NewUI()
	var view *MarkdownView
	if err := ui.AddTree(idFlexColumn("host", idNewMarkdownView("md", MarkdownViewOptions{Text: text, AutoHeight: true}).Into(&view)).Fluid()); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 640, H: 400}); err != nil {
		t.Fatal(err)
	}
	wide, _ := ui.Bounds("md")
	if err := ui.Layout(Rect{W: 240, H: 400}); err != nil {
		t.Fatal(err)
	}
	narrow, _ := ui.Bounds("md")
	if narrow.H <= wide.H {
		t.Fatalf("narrow %v is not taller than wide %v", narrow.H, wide.H)
	}
	if err := view.SetText("One line."); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 240, H: 400}); err != nil {
		t.Fatal(err)
	}
	replaced, _ := ui.Bounds("md")
	if replaced.H >= narrow.H || replaced.H <= 0 {
		t.Fatalf("after SetText the height is %v, was %v", replaced.H, narrow.H)
	}
}

func TestMarkdownMaxWidthKeepsTheLayoutOfAnUnchangedView(t *testing.T) {
	ui := NewUI()
	var view *MarkdownView
	message := idNewMarkdownView("md", MarkdownViewOptions{Text: strings.Repeat("Some **Markdown** text. ", 40), AutoHeight: true}).Into(&view)
	if err := ui.AddTree(idNewMessageScroller("chat", MessageScrollerOptions{MaxWidth: 300, Messages: []Element{message}}).Size(640, 300)); err != nil {
		t.Fatal(err)
	}
	layout := func() *markdownLayout {
		t.Helper()
		if err := ui.Layout(Rect{W: 640, H: 300}); err != nil {
			t.Fatal(err)
		}
		if bounds, _ := ui.Bounds("md"); bounds.W != view.layout.width || bounds.H != view.layout.height {
			t.Fatalf("bounds %v, layout %v x %v", bounds, view.layout.width, view.layout.height)
		}
		return view.layout
	}
	first := layout()
	if layout() != first {
		t.Fatal("an unchanged view was laid out again")
	}
	if err := ui.SetTextScale(1.5); err != nil {
		t.Fatal(err)
	}
	scaled := layout()
	if scaled == first {
		t.Fatal("the layout of the old text scale was kept")
	}
	ui.MeasureWidget = func(w *Widget) (float64, float64) { return float64(len(w.Text)) * 20, 20 }
	if measured := layout(); measured == scaled || layout() != measured {
		t.Fatal("the layout of the old measurer was kept, or the new one was not")
	}
	if err := view.SetText("One line."); err != nil {
		t.Fatal(err)
	}
	if changed := layout(); changed == first || changed.height >= first.height {
		t.Fatalf("after SetText the height is %v, was %v", changed.height, first.height)
	}
}

func TestMarkdownAutoHeightKeepsLinksTablesSelectionAndAccessibility(t *testing.T) {
	backend := &markdownPaintRecorder{recordingGPU: &recordingGPU{width: 480, height: 600, scale: 1, opacity: 1}}
	r, err := newGPURenderer(480, 600, 1, NeutralLight(), backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	ui := NewUI()
	ui.MeasureWidget = r.MeasureWidget
	opened := ""
	var view *MarkdownView
	if err := ui.AddTree(idFlexColumn("host", idNewMarkdownView("md", MarkdownViewOptions{Text: markdownReply, AutoHeight: true, OnLink: func(url string) { opened = url }}).Into(&view)).Size(480, 600)); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 480, H: 600}); err != nil {
		t.Fatal(err)
	}
	if len(view.linkWidgets) != 1 || len(view.tableWidgets) != 1 || len(view.layout.code) != 1 {
		t.Fatalf("links %d, tables %d, code blocks %d", len(view.linkWidgets), len(view.tableWidgets), len(view.layout.code))
	}
	rect := view.layout.links[0].rects[0]
	world := ui.worldBounds(view.content)
	ui.PointerDown(world.X+rect.X+2, world.Y+rect.Y+rect.H/2)
	ui.PointerUp(world.X+rect.X+2, world.Y+rect.Y+rect.H/2)
	if opened != "https://example.com/h" {
		t.Fatalf("clicking the link opened %q", opened)
	}
	first := markdownSelectIndex(t, view, "Here is the plan")
	x1, y1 := markdownSelectPoint(ui, view, first, 0)
	x2, y2 := markdownSelectPoint(ui, view, first, utf8.RuneCountInString(view.layout.selectLines[first].text))
	ui.PointerDown(x1, y1)
	ui.PointerMove(x2, y2)
	ui.PointerUp(x2, y2)
	if got := view.SelectedText(); got != "Here is the plan." {
		t.Fatalf("selected %q", got)
	}
	var text, link, table bool
	for _, node := range ui.AccessibilityTree() {
		switch node.WidgetID {
		case view.content.ID:
			text = node.Name == "Here is the plan.\n1. Read main.go\n2. Fix the handler\nFile, Change\nmain.go, +4 -1\nfunc main() {}"
		case view.linkWidgets[0].ID:
			link = node.Role == AccessibilityLink
		case view.tableWidgets[0].ID:
			table = true
		}
	}
	if !text || !link || !table {
		t.Fatalf("accessibility: document %t, link %t, table %t", text, link, table)
	}
	ui.Draw(r)
	if len(backend.textLabels) == 0 {
		t.Fatal("nothing was painted")
	}
}

func TestMarkdownAutoHeightScrollsWithItsMessageScroller(t *testing.T) {
	long := strings.Repeat("A paragraph of the reply.\n\n", 30)
	ui, scroller, views := autoHeightReplies(t, long)
	root, _ := ui.Bounds(views[0].Root().ID)
	state := scroller.State()
	if root.H <= state.ViewportHeight || state.ContentHeight < root.H {
		t.Fatalf("reply %v tall in a %v viewport, content %v: the reply is clipped to a box", root.H, state.ViewportHeight, state.ContentHeight)
	}
	if err := scroller.ScrollToMessage(views[0].Root().ID); err != nil {
		t.Fatal(err)
	}
}

func TestMarkdownAutoHeightIgnoresAFixedHeight(t *testing.T) {
	ui := NewUI()
	if err := ui.AddTree(idFlexColumn("host", idNewMarkdownView("md", MarkdownViewOptions{Text: markdownReply, AutoHeight: true,
		Flex: &FlexStyle{Direction: Row, Width: Percent(100), Height: Px(20), MaxHeight: Px(20)}})).Fluid()); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 480, H: 800}); err != nil {
		t.Fatal(err)
	}
	if b, _ := ui.Bounds("md"); b.H <= 100 {
		t.Fatalf("height %v: a Height in Flex boxed the document in", b.H)
	}
}

// Padding replaces the default 16px inset: text starts at the left padding
// and the document is as tall as its text plus the top and bottom padding.
func TestMarkdownPaddingInsetsTheDocument(t *testing.T) {
	layout := func(padding *Edges) *markdownLayout {
		ui := NewUI()
		var view *MarkdownView
		if err := ui.AddTree(idNewMarkdownView("reply", MarkdownViewOptions{Text: "One short line.", AutoHeight: true, Padding: padding}).Into(&view).Size(400, 200)); err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(Rect{W: 400, H: 200}); err != nil {
			t.Fatal(err)
		}
		return view.layout
	}
	byDefault, flush := layout(nil), layout(&Edges{Top: 2, Right: 10, Bottom: 2, Left: 10})
	if x := byDefault.lines[0].runs[0].x; x != 16 {
		t.Fatalf("default inset puts text at x=%v, want 16", x)
	}
	if x := flush.lines[0].runs[0].x; x != 10 {
		t.Fatalf("Padding.Left 10 puts text at x=%v, want 10", x)
	}
	if got, want := byDefault.height-flush.height, 32.0-4; got != want {
		t.Fatalf("padding changed the height by %v, want %v", got, want)
	}
}

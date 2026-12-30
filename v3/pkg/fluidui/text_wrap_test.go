package fluidui

import (
	"math"
	"strings"
	"testing"
)

// The recording renderer measures 7px a character at the default 14px, and a line
// of default text is 20px tall.
func wrapView(t *testing.T, width, height float64, root Element) (*UI, *componentIconGPU) {
	t.Helper()
	r, gpu := componentRenderer(t, NeutralLight())
	view := NewUI()
	view.SetRendererMeasurer(r)
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: width, H: height}); err != nil {
		t.Fatal(err)
	}
	gpu.labels = nil
	view.Draw(r)
	return view, gpu
}

func drawn(gpu *componentIconGPU) []string {
	var out []string
	for _, l := range gpu.labels {
		out = append(out, l.text)
	}
	return out
}

func TestTextWrapsInAColumnAndPushesWhatFollows(t *testing.T) {
	view, gpu := wrapView(t, 100, 400, idFlexColumn("root",
		idText("long", "aaaa bbbb cccc dddd"),
		idText("after", "next"),
	).Width(Px(100)).Gap(4))
	long, after := view.byID["long"], view.byID["after"]
	if long.Bounds.H != 40 || long.Bounds.W != 100 {
		t.Fatalf("wrapped text is %+v, want two 20px lines across 100px", long.Bounds)
	}
	if after.Bounds.Y != 44 {
		t.Fatalf("what follows starts at %v, want 44", after.Bounds.Y)
	}
	if got := drawn(gpu); len(got) != 3 || got[0] != "aaaa bbbb " || got[1] != "cccc dddd" || got[2] != "next" {
		t.Fatalf("painted %q", got)
	}
	if gpu.labels[0].bounds.Y != 0 || gpu.labels[1].bounds.Y != 20 || gpu.labels[1].bounds.H != 20 {
		t.Fatalf("lines at %+v and %+v", gpu.labels[0].bounds, gpu.labels[1].bounds)
	}
}

// Text that fits is one line, measured and painted exactly as before wrapping.
func TestTextThatFitsStaysOneLineAndHugs(t *testing.T) {
	view, gpu := wrapView(t, 300, 200, idFlexColumn("root",
		idText("short", "short"),
		idText("sized", "sized").FontSize(16),
	).Width(Px(300)).Align(AlignStart))
	if b := view.byID["short"].Bounds; b.W != 35 || b.H != 20 {
		t.Fatalf("short text is %+v, want 35×20", b)
	}
	if b := view.byID["sized"].Bounds; b.W != 40 || b.H != 22 {
		t.Fatalf("16px text is %+v, want 40×22", b)
	}
	if len(gpu.labels) != 2 || gpu.labels[0].bounds != view.byID["short"].Bounds {
		t.Fatalf("one-line text painted %+v", gpu.labels)
	}
}

// In a row a Text gives way to what is beside it, and the row grows to its lines.
func TestTextWrapsInARowAndTheRowTakesItsHeight(t *testing.T) {
	view, _ := wrapView(t, 400, 400, idFlexColumn("root",
		idFlexRow("row",
			idText("long", "aaaa bbbb cccc dddd"),
			idFlexColumn("side").Width(Px(100)).NoShrink(),
		).Width(Px(200)),
		idText("below", "below"),
	))
	if b := view.byID["long"].Bounds; b.W != 100 || b.H != 40 {
		t.Fatalf("text in the row is %+v, want 100×40", b)
	}
	if b := view.byID["row"].Bounds; b.H != 40 {
		t.Fatalf("row is %+v, want its text's two lines", b)
	}
	if y := view.byID["below"].Bounds.Y; y != 40 {
		t.Fatalf("below the row at %v, want 40", y)
	}
}

// A Card with a maximum width wraps its text there, as a chat bubble does.
func TestTextWrapsInsideAMaxWidthCard(t *testing.T) {
	text := strings.Repeat("word ", 20) // 100 characters: 700px on one line
	view, _ := wrapView(t, 400, 600, idFlexColumn("root",
		idFlexRow("row", idCard("bubble", idText("text", text)).Padding(10, 14).MaxWidth(Px(200))).Width(Percent(100)),
	))
	bubble, inner := view.byID["bubble"].Bounds, view.byID["text"].Bounds
	if bubble.W != 200 || inner.W >= 200 || inner.W < 160 {
		t.Fatalf("bubble %+v, text %+v: want the bubble 200 wide and the text inside it", bubble, inner)
	}
	lines := len(view.textLines(view.byID["text"], inner.W))
	if lines < 4 || inner.H != float64(lines)*20 || bubble.H != inner.H+2*(inner.Y-bubble.Y) {
		t.Fatalf("%d lines: text %+v in bubble %+v", lines, inner, bubble)
	}
}

// A set width gives way to a minimum and a maximum, so text wraps and pushes what follows
// at the width the box ends up with, not the one it asked for.
func TestTextWrapsAtASetWidthWithinItsLimits(t *testing.T) {
	const text = "aaaa bbbb cccc dddd" // 133px on one line, and two lines at 100
	for _, test := range []struct {
		name string
		box  Element
	}{
		{"row at most", idFlexRow("box", idFlexColumn("cell", idText("text", text)).Grow(1).Basis(Px(0))).Wrap().Width(Percent(100)).MaxWidth(Px(100))},
		{"column at most", idFlexColumn("box", idText("text", text)).Width(Percent(100)).MaxWidth(Px(100))},
		{"text at most", idText("box", text).Width(Percent(100)).MaxWidth(Px(100))},
		{"column at least", idFlexColumn("box", idText("text", text)).Width(Px(40)).MinWidth(Px(100))},
	} {
		t.Run(test.name, func(t *testing.T) {
			view, _ := wrapView(t, 400, 400, idFlexColumn("root", test.box, idText("below", "below")).Align(AlignStart))
			if b := view.byID["box"].Bounds; b.W != 100 || b.H != 40 {
				t.Errorf("box is %+v, want 100×40", b)
			}
			if y := view.byID["below"].Bounds.Y; y != 40 {
				t.Errorf("what follows is at %v, want 40", y)
			}
		})
	}
}

func TestTruncatedTextStaysOneLine(t *testing.T) {
	view, gpu := wrapView(t, 100, 400, idFlexColumn("root",
		idText("cut", "aaaa bbbb cccc dddd").Truncate(),
		idNewText("props", "aaaa bbbb cccc dddd", TextProps{Truncate: true}),
	).Width(Px(100)))
	for _, id := range []string{"cut", "props"} {
		if b := view.byID[id].Bounds; b.H != 20 {
			t.Fatalf("%s: truncated text is %+v, want one line", id, b)
		}
	}
	for _, l := range gpu.labels {
		if !strings.HasSuffix(l.text, "…") || l.bounds.W != 100 {
			t.Fatalf("truncated text painted %+v", l)
		}
	}
	if !view.byID["cut"].Truncate || idText("t", "").Truncate().Truncate(false).Widget.Truncate {
		t.Fatal("Truncate does not set and clear")
	}
}

// A word longer than the line breaks between characters instead of overflowing.
func TestTextBreaksAWordLongerThanItsLine(t *testing.T) {
	view, gpu := wrapView(t, 70, 400, idFlexColumn("root", idText("word", strings.Repeat("a", 25))).Width(Px(70)))
	if b := view.byID["word"].Bounds; b.H != 60 {
		t.Fatalf("long word is %+v, want three lines", b)
	}
	if got := drawn(gpu); len(got) != 3 || got[0] != strings.Repeat("a", 10) || got[2] != strings.Repeat("a", 5) {
		t.Fatalf("painted %q", got)
	}
}

func TestTextKeepsItsLineBreaks(t *testing.T) {
	view, gpu := wrapView(t, 300, 400, idFlexColumn("root", idText("lines", "one\ntwo\n\nfour")).Width(Px(300)).Align(AlignStart))
	if b := view.byID["lines"].Bounds; b.H != 80 || b.W != 28 {
		t.Fatalf("four lines are %+v, want 28×80", b)
	}
	if got := drawn(gpu); strings.Join(got, "|") != "one|two||four" {
		t.Fatalf("painted %q", got)
	}
	// Measured for its content, with no width to wrap at, it is still four lines.
	if width, height := view.naturalText(view.byID["lines"], math.Inf(1)); width != 28 || height != 80 {
		t.Fatalf("unbounded, four lines measure %v×%v", width, height)
	}
}

func TestTextAlignPlacesEachLine(t *testing.T) {
	for _, test := range []struct {
		align      TextAlign
		rtl        bool
		x0, x1, w1 float64 // first line's x, second line's x and width
	}{
		{TextAlignStart, false, 0, 0, 100},
		// "aaaa bbbb " and "cccc dddd": 63px each, without the space a line breaks on.
		{TextAlignCenter, false, 18.5, 18.5, 63},
		{TextAlignEnd, false, 37, 37, 63},
		// Right to left the start is the right, which the backend finds in the whole
		// width; the end is the left.
		{TextAlignStart, true, 0, 0, 100},
		{TextAlignEnd, true, 0, 0, 63},
	} {
		root := idFlexColumn("root", idText("text", "aaaa bbbb cccc dddd").TextAlign(test.align)).Width(Px(100))
		if test.rtl {
			root = idNewDirection("root-dir", RightToLeft, root)
		}
		_, gpu := wrapView(t, 100, 400, root)
		if len(gpu.labels) != 2 {
			t.Fatalf("%+v: painted %+v", test, gpu.labels)
		}
		first, second := gpu.labels[0].bounds, gpu.labels[1].bounds
		if first.X != test.x0 || second.X != test.x1 || second.W != test.w1 {
			t.Fatalf("%+v: lines at %+v and %+v", test, first, second)
		}
	}
	if idNewText("t", "", TextProps{Align: TextAlignEnd}).Widget.TextAlign != TextAlignEnd {
		t.Fatal("TextProps.Align is not the widget's")
	}
}

// Arabic and Latin share a line and wrap at spaces in either direction.
func TestTextWrapsMixedScripts(t *testing.T) {
	text := "Hello مرحبا بالعالم world"
	for _, rtl := range []bool{false, true} {
		var root Element = idFlexColumn("root", idText("text", text)).Width(Px(84))
		if rtl {
			root = idNewDirection("dir", RightToLeft, root)
		}
		view, gpu := wrapView(t, 84, 400, root)
		got := drawn(gpu)
		if len(got) < 2 || strings.Join(got, "") != text || view.byID["text"].Bounds.H != float64(len(got))*20 {
			t.Fatalf("rtl %v: painted %q in %+v", rtl, got, view.byID["text"].Bounds)
		}
		for _, line := range got {
			if float64(len([]rune(strings.TrimRight(line, " "))))*7 > 84 {
				t.Fatalf("rtl %v: line %q is wider than 84px", rtl, line)
			}
		}
	}
}

// A box one line tall that is too narrow shows its text as it always has, on that
// line; one with room for some lines ends the last it shows with an ellipsis.
func TestTextInAFixedBox(t *testing.T) {
	_, gpu := wrapView(t, 400, 400, idFlexColumn("root",
		idText("one", "aaaa bbbb cccc dddd").Width(Px(70)).Height(Px(20)),
	).Align(AlignStart))
	if got := drawn(gpu); len(got) != 1 || got[0] != "aaaa bbbb cccc dddd" {
		t.Fatalf("one-line box painted %q", got)
	}
	_, gpu = wrapView(t, 400, 400, idFlexColumn("root",
		idText("two", "aaaa bbbb cccc dddd eeee").Width(Px(70)).Height(Px(40)),
	).Align(AlignStart))
	if got := drawn(gpu); len(got) != 2 || got[0] != "aaaa bbbb " || got[1] != "cccc dddd…" && got[1] != "cccc ddd…" || gpu.labels[1].bounds.Y != 20 {
		t.Fatalf("two-line box painted %q at %+v", got, gpu.labels)
	}
}

// Flex arithmetic that leaves a row a fraction short does not wrap its text.
func TestTextAFractionShortStaysOneLine(t *testing.T) {
	view, _ := wrapView(t, 400, 400, idFlexColumn("root",
		idFlexRow("row", idText("text", "abcdef"), idFlexColumn("side").Width(Px(100.3)).NoShrink()).Width(Px(142)),
	))
	if b := view.byID["text"].Bounds; b.H != 20 {
		t.Fatalf("text %+v wrapped for a fraction of a pixel", b)
	}
}

// Baseline alignment uses a wrapped Text's first line, not the middle of its block.
func TestWrappedTextBaselineIsItsFirstLine(t *testing.T) {
	view, _ := wrapView(t, 400, 400, idFlexColumn("root",
		idFlexRow("row",
			idText("label", "Name"),
			idText("long", "aaaa bbbb cccc dddd").Width(Px(100)),
		).Align(AlignBaseline).Width(Px(300)),
	).Align(AlignStart))
	label, long := view.byID["label"].Bounds, view.byID["long"].Bounds
	if long.H != 40 || label.Y != long.Y {
		t.Fatalf("label %+v beside wrapped %+v: want both at the top", label, long)
	}
}

func TestEmptyTextKeepsOneLine(t *testing.T) {
	view, _ := wrapView(t, 100, 400, idFlexColumn("root", idText("empty", "")).Width(Px(100)))
	if b := view.byID["empty"].Bounds; b.H != 20 {
		t.Fatalf("empty text is %+v, want one line", b)
	}
}

// Measuring again at the same width, as layout does, wraps once.
func TestTextWrapIsCached(t *testing.T) {
	r, _ := componentRenderer(t, NeutralLight())
	view := NewUI()
	calls := 0
	view.MeasureWidget = func(w *Widget) (float64, float64) {
		calls++
		return r.MeasureWidget(w)
	}
	if err := view.AddTree(idFlexColumn("root", idText("text", strings.Repeat("word ", 40))).Width(Px(100))); err != nil {
		t.Fatal(err)
	}
	w := view.byID["text"]
	view.naturalText(w, 100)
	first := calls
	for range 10 {
		view.naturalText(w, 100)
	}
	if again := calls - first; again > 10 {
		t.Fatalf("measuring again took %d calls, after %d the first time", again, first)
	}
}

// In a column a Text is measured at the width it will have: within its maximum, and
// less its margins.
func TestTextInAColumnWrapsAtItsOwnWidth(t *testing.T) {
	view, _ := wrapView(t, 200, 400, idFlexColumn("root",
		idText("max", "aaaa bbbb cccc dddd").MaxWidth(Px(70)),
		idText("margin", "aaaa bbbb cccc dddd").Margin(0, 50),
		idNewTypography("prose", "aaaa bbbb cccc dddd", TypographyProps{}).MaxWidth(Px(70)),
	).Width(Px(200)))
	if b := view.byID["max"].Bounds; b.W != 70 || b.H != 40 {
		t.Fatalf("text with a maximum width is %+v, want 70×40", b)
	}
	if b := view.byID["margin"].Bounds; b.X != 50 || b.W != 100 || b.H != 40 {
		t.Fatalf("text with margins is %+v, want 100×40 at 50", b)
	}
	prose := view.byID["prose"]
	if want := float64(len(view.textLinesForTypography(prose))) * 28; prose.Bounds.H != want || want < 56 {
		t.Fatalf("typography with a maximum width is %+v, want %v tall", prose.Bounds, want)
	}
}

func (ui *UI) textLinesForTypography(w *Widget) []string {
	return componentTextLinesForWidget(ui, w, w.Text, w.Bounds.W, 16, 400)
}

// A window that takes its height from its content, at a width it was given, is as
// tall as its text wraps to there.
func TestContentSizeFollowsWrappedText(t *testing.T) {
	view, _ := wrapView(t, 100, 400, idFlexColumn("root", idText("long", "aaaa bbbb cccc dddd"), idText("short", "end")))
	if width, height := view.contentSize(100, 0); width != 100 || height != 60 {
		t.Fatalf("content at 100 wide is %v×%v, want 100×60", width, height)
	}
	if _, height := view.contentSize(0, 0); height != 40 {
		t.Fatalf("content with no width is %v tall, want each text on one line", height)
	}
}

package fluidui

import (
	"strings"
	"testing"
)

const wordSelectText = "hello wörld, again\n\nsecond line 中文"

// textareaPoint returns a point inside the grapheme that follows rune offset at,
// in its left or right half.
func textareaPoint(ui *UI, w *Widget, at int, right bool) (x, y float64) {
	p := ui.textPresentationFor(w)
	index := 0
	for i, row := range p.rows {
		if at >= row.start {
			index = i
		}
	}
	row := p.rows[index]
	f := .25
	if right {
		f = .75
	}
	x = p.insets.Left + row.x(at) + f*(row.x(at+1)-row.x(at))
	return x, p.insets.Top + (float64(index)+.5)*p.lineHeight
}

func wordSelectArea(t *testing.T) (*UI, *Widget) {
	t.Helper()
	ui, w := textEditFixture(t, TextareaKind, wordSelectText)
	w.Bounds = Rect{0, 0, 400, 200}
	ui.AnimationTime = 10
	return ui, w
}

func pressTimes(ui *UI, x, y float64, n int) {
	for range n {
		ui.AnimationTime += .1
		press(ui, x, y)
	}
}

func TestDoubleClickSelectsTheWordUnderThePointerInATextarea(t *testing.T) {
	for name, tc := range map[string]struct {
		at    int
		right bool
		want  string
	}{
		"first letter, left half": {0, false, "hello"},
		"last letter, right half": {4, true, "hello"},
		"space":                   {5, true, " "},
		"accented word":           {7, false, "wörld"},
		"punctuation":             {11, false, ","},
		"end of a line":           {17, true, "again"},
		"ideograph":               {32, true, "中"},
	} {
		t.Run(name, func(t *testing.T) {
			ui, w := wordSelectArea(t)
			x, y := textareaPoint(ui, w, tc.at, tc.right)
			pressTimes(ui, x, y, 2)
			if got := ui.SelectedText("edit"); got != tc.want {
				t.Fatalf("selected %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDoubleClickPastALineAndOnAnEmptyLineOfATextarea(t *testing.T) {
	ui, w := wordSelectArea(t)
	_, y := textareaPoint(ui, w, 0, false)
	pressTimes(ui, 390, y, 2)
	if got := ui.SelectedText("edit"); got != "again" {
		t.Fatalf("past the line: selected %q", got)
	}
	ui.AnimationTime += 2
	pressTimes(ui, 100, y+ui.textPresentationFor(w).lineHeight, 2)
	expectSelection(t, ui, 19, 19)
}

func TestTripleClickSelectsTheParagraphInATextarea(t *testing.T) {
	ui, w := wordSelectArea(t)
	x, y := textareaPoint(ui, w, 2, false)
	pressTimes(ui, x, y, 3)
	if got := ui.SelectedText("edit"); got != "hello wörld, again" {
		t.Fatalf("selected %q", got)
	}
}

func TestDragAfterDoubleClickSelectsByWordsInATextarea(t *testing.T) {
	ui, w := wordSelectArea(t)
	x, y := textareaPoint(ui, w, 7, false) // wörld
	pressTimes(ui, x, y, 1)
	ui.AnimationTime += .1
	ui.PointerDown(x, y)
	ui.PointerMove(x+1, y) // too little to be a drag
	if got := ui.SelectedText("edit"); got != "wörld" {
		t.Fatalf("selected %q", got)
	}
	ex, ey := textareaPoint(ui, w, 14, false) // inside "again"
	ui.PointerMove(ex, ey)
	expectSelection(t, ui, 6, 18)
	bx, by := textareaPoint(ui, w, 1, false) // back, inside "hello"
	ui.PointerMove(bx, by)
	expectSelection(t, ui, 11, 0)
	ui.PointerUp(bx, by)
	expectSelection(t, ui, 11, 0)
}

func TestShiftClickAfterAClickDoesNotSelectAWord(t *testing.T) {
	ui, w := wordSelectArea(t)
	x, y := textareaPoint(ui, w, 7, false)
	pressTimes(ui, x, y, 1)
	ui.AnimationTime += .1
	ui.PointerDownWithModifiers(x, y, Modifiers{Shift: true})
	ui.PointerUp(x, y)
	expectSelection(t, ui, 7, 7)
}

func TestRichTextDoubleAndTripleClick(t *testing.T) {
	backend := &recordingGPU{width: 480, height: 260, scale: 1, opacity: 1}
	r, err := newGPURenderer(480, 260, 1, NeutralDark(), backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	ui := NewUI()
	ui.MeasureWidget = r.MeasureWidget
	editor, err := ui.AddRichTextEditor(RichTextEditorOptions{
		ID: "rich", Bounds: Rect{W: 480, H: 260},
		Document: RichTextDocument{Blocks: []RichTextBlock{
			{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "Hello ", Marks: RichTextBold}, {Text: "there, friend"}}},
			{Kind: RichTextList, Spans: []RichTextSpan{{Text: "second item"}}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 480, H: 260}); err != nil {
		t.Fatal(err)
	}
	ui.Draw(r)
	// point returns a point near the right edge of the rune at offset at.
	point := func(line, at int) (float64, float64) {
		l := editor.layout.lines[line]
		for _, run := range l.runs {
			if i := at - run.offset; i >= 0 && i+1 < len(run.advances) {
				return run.x + run.advances[i] + .75*(run.advances[i+1]-run.advances[i]), l.y + l.h/2
			}
		}
		t.Fatalf("no rune %d on line %d", at, line)
		return 0, 0
	}
	expect := func(want string) {
		t.Helper()
		if got := editor.SelectedText(); got != want {
			t.Fatalf("selected %q, want %q", got, want)
		}
	}
	ui.AnimationTime = 10
	x, y := point(0, 4) // the last letter of Hello
	pressTimes(ui, x, y, 2)
	expect("Hello")
	ui.AnimationTime += 2
	pressTimes(ui, x, y, 3)
	expect("Hello there, friend")

	ui.AnimationTime += 2
	start := len("Hello there, friend\n")
	x, y = point(1, start+1)
	pressTimes(ui, x, y, 1)
	ui.AnimationTime += .1
	ui.PointerDown(x, y)
	expect("second")
	x, y = point(0, 7) // drag up into "there"
	ui.PointerMove(x, y)
	ui.PointerUp(x, y)
	expect(strings.Join([]string{"there, friend", "second"}, "\n"))

	ui.AnimationTime += 2
	pressTimes(ui, x, y, 1)
	expect("")
}

func TestWordDragSurvivesTheTextBeingReplaced(t *testing.T) {
	ui, w := wordSelectArea(t)
	x, y := textareaPoint(ui, w, 25, false) // inside "line"
	pressTimes(ui, x, y, 1)
	ui.AnimationTime += .1
	ui.PointerDown(x, y)
	w.Text = "hi"
	ui.PointerMove(x+40, y)
	ui.PointerUp(x+40, y)
	if a, c, _ := ui.Selection("edit"); a > 2 || c > 2 {
		t.Fatalf("selection (%d, %d) is outside the text", a, c)
	}
}

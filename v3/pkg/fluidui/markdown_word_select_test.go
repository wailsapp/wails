package fluidui

import (
	"strings"
	"testing"
	"unicode/utf8"
)

const markdownWordSource = "# Title here\n\n" +
	"Alpha beta **gam**ma, delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron.\n\n" +
	"| Head | Other |\n|---|---|\n| cell | more |\n\n" +
	"Tail words."

func markdownWordView(t *testing.T) (*UI, *MarkdownView) {
	t.Helper()
	backend := &markdownPaintRecorder{recordingGPU: &recordingGPU{width: 320, height: 900, scale: 1, opacity: 1}}
	r, err := newGPURenderer(320, 900, 1, NeutralDark(), backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	ui := NewUI()
	ui.MeasureWidget = r.MeasureWidget
	view, err := ui.AddMarkdownView(MarkdownViewOptions{ID: "words", Text: markdownWordSource, Bounds: Rect{W: 260, H: 880}})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 320, H: 900}); err != nil {
		t.Fatal(err)
	}
	ui.AnimationTime = 10
	return ui, view
}

// markdownWordPoint returns a point on the first letter of substr.
func markdownWordPoint(t *testing.T, ui *UI, view *MarkdownView, substr string) (float64, float64) {
	t.Helper()
	index := markdownSelectIndex(t, view, substr)
	text := view.layout.selectLines[index].text
	at := utf8.RuneCountInString(text[:strings.Index(text, substr)])
	x, y := markdownSelectPoint(ui, view, index, at)
	return x + 1, y
}

func TestMarkdownDoubleClickSelectsAWordAndTripleClickAParagraph(t *testing.T) {
	ui, view := markdownWordView(t)
	x, y := markdownWordPoint(t, ui, view, "beta")

	pressTimes(ui, x, y, 2)
	if got := view.SelectedText(); got != "beta" {
		t.Fatalf("double-click selected %q", got)
	}
	pressTimes(ui, x, y, 1)
	got := view.SelectedText()
	if !strings.HasPrefix(got, "Alpha beta gamma,") || !strings.HasSuffix(got, "omicron.") || strings.Contains(got, "\n") {
		t.Fatalf("triple-click selected %q", got)
	}

	// A word styled in two parts is still one word.
	ui.AnimationTime += 5
	x, y = markdownWordPoint(t, ui, view, "gam")
	pressTimes(ui, x, y, 2)
	if got := view.SelectedText(); got != "gamma" {
		t.Fatalf("double-click on a part-bold word selected %q", got)
	}
}

func TestMarkdownDragAfterDoubleClickExtendsByWords(t *testing.T) {
	ui, view := markdownWordView(t)
	x, y := markdownWordPoint(t, ui, view, "delta")
	pressTimes(ui, x, y, 1)
	ui.AnimationTime += .1
	ui.PointerDown(x, y)
	toX, toY := markdownWordPoint(t, ui, view, "lambda")
	ui.PointerMove(toX, toY)
	ui.PointerUp(toX, toY)
	if got := view.SelectedText(); !strings.HasPrefix(got, "delta ") || !strings.HasSuffix(got, " lambda") {
		t.Fatalf("forward drag selected %q", got)
	}

	ui.AnimationTime += 5
	pressTimes(ui, x, y, 1)
	ui.AnimationTime += .1
	ui.PointerDown(x, y)
	toX, toY = markdownWordPoint(t, ui, view, "beta")
	ui.PointerMove(toX, toY)
	ui.PointerUp(toX, toY)
	if got := view.SelectedText(); got != "beta gamma, delta" {
		t.Fatalf("backward drag selected %q", got)
	}
}

// The cells of a table row are level with one another, so the pointer's height
// alone does not say which one it is on.
func TestMarkdownSelectionInASecondTableColumn(t *testing.T) {
	ui, view := markdownWordView(t)
	for _, word := range []string{"Other", "more"} {
		ui.AnimationTime += 5
		x, y := markdownWordPoint(t, ui, view, word)
		pressTimes(ui, x, y, 2)
		if got := view.SelectedText(); got != word {
			t.Fatalf("double-click on %q selected %q", word, got)
		}
	}

	// A drag within the second column stays there.
	ui.AnimationTime += 5
	index := markdownSelectIndex(t, view, "more")
	x1, y1 := markdownSelectPoint(ui, view, index, 0)
	x2, y2 := markdownSelectPoint(ui, view, index, 4)
	ui.PointerDown(x1, y1)
	ui.PointerMove(x2, y2)
	ui.PointerUp(x2, y2)
	if got := view.SelectedText(); got != "more" {
		t.Fatalf("drag across the second column selected %q", got)
	}

	// The padding around a cell belongs to its column too.
	line := view.layout.selectLines[index]
	if got := view.selectionAt(line.boundaries[0]+1, line.y-2); got < line.start || got > line.start+4 {
		t.Fatalf("offset above the second column = %d, want in %d..%d", got, line.start, line.start+4)
	}
}

func TestMarkdownDoubleClickBetweenBlocksSelectsNothing(t *testing.T) {
	ui, view := markdownWordView(t)
	heading := view.layout.selectLines[markdownSelectIndex(t, view, "Title")]
	origin := ui.worldBounds(view.content)
	pressTimes(ui, origin.X+heading.boundaries[0]+10, origin.Y+heading.y+heading.h+1, 2)
	if got := view.SelectedText(); got != "" {
		t.Fatalf("double-click under the heading selected %q", got)
	}
}

package fluidui

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type graphemeFixture struct {
	Name, Text string
	Stops      []int
}

func graphemeFixtures(t *testing.T) []graphemeFixture {
	t.Helper()
	data, err := os.ReadFile("testdata/text-graphemes.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []graphemeFixture
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

func TestGraphemeEditingBrowserFixtures(t *testing.T) {
	for _, kind := range []Kind{InputKind, TextareaKind} {
		for _, fixture := range graphemeFixtures(t) {
			t.Run(string(kind)+"/"+fixture.Name, func(t *testing.T) {
				ui, w := textEditFixture(t, kind, fixture.Text)
				if err := ui.SetSelection(w.ID, 0, 0); err != nil {
					t.Fatal(err)
				}
				for _, at := range fixture.Stops[1:] {
					ui.KeyDown(KeyRight, false)
					expectSelection(t, ui, at, at)
				}
				for _, at := range slices.Backward(fixture.Stops[:len(fixture.Stops)-1]) {
					ui.KeyDown(KeyLeft, false)
					expectSelection(t, ui, at, at)
				}
				for _, at := range fixture.Stops[1:] {
					ui.KeyDown(KeyRight, true)
					expectSelection(t, ui, 0, at)
				}
				end := fixture.Stops[len(fixture.Stops)-1]
				_ = ui.SetSelection(w.ID, end, end)
				for _, at := range slices.Backward(fixture.Stops[:len(fixture.Stops)-1]) {
					ui.KeyDown(KeyLeft, true)
					expectSelection(t, ui, end, at)
				}
				_ = ui.SetSelection(w.ID, 1, 1)
				ui.KeyDown(KeyDelete, false)
				if w.Text != "az" {
					t.Fatalf("Delete left %q", w.Text)
				}
				expectSelection(t, ui, 1, 1)
				if !ui.Undo(w.ID) || w.Text != fixture.Text {
					t.Fatal("Undo did not restore the deleted grapheme")
				}
				expectSelection(t, ui, 1, 1)
				if !ui.Redo(w.ID) || w.Text != "az" {
					t.Fatal("Redo did not remove the grapheme")
				}
			})
		}
	}
}

func TestGraphemeSelectionRetainsExplicitRuneOffsets(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "aéz")
	_ = ui.SetSelection(w.ID, 3, 2)
	expectSelection(t, ui, 3, 2)
	if selected := ui.SelectedText(w.ID); selected != "́" {
		t.Fatalf("explicit rune selection = %q", selected)
	}
	ui.TextInput("̀")
	if w.Text != "aèz" {
		t.Fatalf("replacement changed more than the selected rune: %q", w.Text)
	}
	if !ui.Undo(w.ID) || w.Text != "aéz" {
		t.Fatal("Undo did not restore the accent")
	}
	expectSelection(t, ui, 3, 2)
	ui.KeyDown(KeyLeft, false)
	expectSelection(t, ui, 1, 1)
	_ = ui.SetSelection(w.ID, 2, 2)
	ui.KeyDown(KeyRight, false)
	expectSelection(t, ui, 3, 3)
	_ = ui.SetSelection(w.ID, 2, 2)
	ui.KeyDown(KeyDelete, false)
	if w.Text != "az" {
		t.Fatalf("Delete from inside a cluster left %q", w.Text)
	}
}

func TestGraphemeBoundariesFollowExternalTextChanges(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "abcz")
	first := textBoundariesFor(w)
	if first != textBoundariesFor(w) {
		t.Fatal("unchanged text rebuilt the boundary cache")
	}
	w.Text = "aéz" // Same rune length, different grapheme boundaries.
	ui.KeyDown(KeyLeft, false)
	expectSelection(t, ui, 3, 3)
	ui.KeyDown(KeyLeft, false)
	expectSelection(t, ui, 1, 1)
	if first == textBoundariesFor(w) {
		t.Fatal("external text assignment retained stale boundaries")
	}
	w.Text = ""
	ui.KeyDown(KeyLeft, false)
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyDelete, false)
	expectSelection(t, ui, 0, 0)
}

func TestGraphemeWordMovementDoesNotSplitClusters(t *testing.T) {
	for _, key := range []Key{KeyLeft, KeyRight, KeyBackspace, KeyDelete} {
		ui, w := textEditFixture(t, InputKind, "✈️ ")
		start, want := 3, 0
		if key == KeyRight || key == KeyDelete {
			start, want = 0, 3 // past the space, as after any other word
		}
		_ = ui.SetSelection(w.ID, start, start)
		if err := ui.KeyDownWithModifiers(key, Modifiers{Control: true}); err != nil {
			t.Fatal(err)
		}
		if key == KeyLeft || key == KeyRight {
			expectSelection(t, ui, want, want)
		} else if strings.ContainsAny(w.Text, "✈️") {
			t.Fatalf("word deletion %v left a partial cluster: %q", key, w.Text)
		}
	}
}

func TestGraphemeWrappingAndPointerPlacement(t *testing.T) {
	measure := func(s string) float64 { return float64(len([]rune(s))) * 10 }
	for _, fixture := range graphemeFixtures(t) {
		for _, width := range []float64{1, 19, 39, 400} {
			t.Run(fmt.Sprintf("%s/%g", fixture.Name, width), func(t *testing.T) {
				ui, w := textEditFixture(t, TextareaKind, fixture.Text)
				w.Bounds.W = width + 26
				p := ui.textPresentationFor(w)
				p.layout(w, measure)
				p.measured = true
				p.scrollY = 0
				var lines []string
				for index, row := range p.rows {
					if !slices.Contains(fixture.Stops, row.start) || !slices.Contains(fixture.Stops, row.end) {
						t.Fatalf("wrapped inside a grapheme at %d..%d", row.start, row.end)
					}
					lines = append(lines, string([]rune(w.Text)[row.start:row.end]))
					for x := -5.; x < row.x(row.end)+5; x++ {
						at := ui.textCaretAt(w, p.insets.Left+x, p.insets.Top+(float64(index)+.5)*p.lineHeight)
						if !slices.Contains(fixture.Stops, at) {
							t.Fatalf("pointer placed caret inside a grapheme at %d", at)
						}
					}
				}
				if strings.Join(lines, "") != fixture.Text {
					t.Fatalf("wrapping lost or repeated text: %q", lines)
				}
				if got := wrapMeasuredText(w.Text, width, measure); !reflect.DeepEqual(got, lines) {
					t.Fatalf("painted lines %q differ from editor lines %q", got, lines)
				}
			})
		}
	}
}

func TestGraphemeVerticalNavigationUsesWholeCharacterStops(t *testing.T) {
	ui, w := textEditFixture(t, TextareaKind, "xxx\na👩🏽‍💻z\nxxx")
	p := ui.textPresentationFor(w)
	p.layout(w, func(s string) float64 { return float64(len([]rune(s))) * 10 })
	p.measured = true
	_ = ui.SetSelection(w.ID, 3, 3)
	ui.KeyDown(KeyDown, true)
	expectSelection(t, ui, 3, 9)
	ui.KeyDown(KeyDown, true)
	expectSelection(t, ui, 3, 14)
	ui.KeyDown(KeyUp, false)
	expectSelection(t, ui, 9, 9)
}

func TestGraphemeCRLFAndInvalidUTF8(t *testing.T) {
	ui, w := textEditFixture(t, TextareaKind, "é\r\n\r\nx")
	_ = ui.SetSelection(w.ID, 2, 2)
	ui.KeyDown(KeyRight, false)
	expectSelection(t, ui, 4, 4)
	ui.KeyDown(KeyDelete, false)
	if w.Text != "é\r\nx" {
		t.Fatalf("Delete split CRLF: %q", w.Text)
	}
	measure := func(s string) float64 { return float64(len([]rune(s))) }
	if got := wrapMeasuredText("é\r\n\r\nx\n", 100, measure); !reflect.DeepEqual(got, []string{"é", "", "x", ""}) {
		t.Fatalf("CRLF wrapping = %q", got)
	}
	w.Text = "a\xffz"
	_ = ui.SetSelection(w.ID, 1, 1)
	ui.KeyDown(KeyDelete, false)
	if w.Text != "az" {
		t.Fatalf("invalid UTF-8 deletion = %q", w.Text)
	}
}

func TestGraphemeVerticalNavigationBeforeFirstDraw(t *testing.T) {
	ui, w := textEditFixture(t, TextareaKind, "a👩🏽‍💻z\nq\nabcdef")
	_ = ui.SetSelection(w.ID, 5, 5)
	ui.KeyDown(KeyDown, false)
	expectSelection(t, ui, 8, 8)
	ui.KeyDown(KeyDown, false)
	expectSelection(t, ui, 11, 11)
	ui.KeyDown(KeyUp, false)
	ui.KeyDown(KeyUp, false)
	expectSelection(t, ui, 5, 5)
}

func TestGraphemePointerDragSelectsWholeCharacters(t *testing.T) {
	ui, w := textEditFixture(t, InputKind, "aéz")
	p := ui.textPresentationFor(w)
	p.layout(w, func(s string) float64 { return float64(len([]rune(s))) * 10 })
	ui.PointerDown(25, 15) // Just inside the accented character's leading edge.
	ui.PointerMove(41, 15)
	ui.PointerUp(41, 15)
	expectSelection(t, ui, 1, 3)
	if got := ui.SelectedText(w.ID); got != "é" {
		t.Fatalf("drag selected %q", got)
	}
}

func TestGraphemeHoverCardPointerSelection(t *testing.T) {
	ui, w := newHoverCardTest(t)
	w.Text = "aéz"
	ui.prepareHoverCardText(w)
	line := w.HoverCard.text.lines[0]
	for x := 0.; x <= line.row.x(line.row.end); x++ {
		if at := line.row.closest(x); at == 2 {
			t.Fatal("hover-card caret split a combining sequence")
		}
	}
}

package fluidui

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// Fourteen pixels a character, so a width is a whole number of characters.
func overlayColumns(w *Widget) (float64, float64) {
	return float64(utf8.RuneCountInString(w.Text)) * 14, 20
}

func TestModalHeaderTextWrapsWhereTheScriptAllows(t *testing.T) {
	ui := &UI{MeasureWidget: overlayColumns}
	for _, test := range []struct {
		name, text, want string
	}{
		{"Japanese", "これは本です。次", "これは本で|す。次"},
		{"a long word", "abcdefghijklmn", "abcdef|ghijkl|mn"},
		{"a non-breaking space", "see 100\u00a0km", "see|100\u00a0km"},
		{"collapsed whitespace", " one\n\ttwo  six ", "one|two|six"},
		{"nothing", " \n ", ""},
	} {
		if got := strings.Join(ui.modalTextLines(test.text, 6*14, 14, 400), "|"); got != test.want {
			t.Errorf("%s: %q wrapped to %q, want %q", test.name, test.text, got, test.want)
		}
	}
}

func TestHoverCardTextWrapsAndKeepsSelectionOffsets(t *testing.T) {
	ui := &UI{MeasureWidget: overlayColumns}
	w := &Widget{Kind: HoverCardKind, Text: "これは本です。次", Content: "abcdefgh ij", HoverCard: &HoverCardOptions{}}
	w.Bounds.W = 6*14 + 34
	ui.prepareHoverCardText(w)
	text := w.HoverCard.text
	var got []string
	for _, line := range text.lines {
		got = append(got, string(text.value[line.row.start:line.row.end]))
	}
	if want := "これは本で|す。次|abcdef|gh ij"; strings.Join(got, "|") != want {
		t.Errorf("lines are %q, want %q", strings.Join(got, "|"), want)
	}
	// Selecting everything copies the text, with nothing lost where it wrapped.
	if value := string(text.value); value != "これは本です。次\nabcdefgh ij" {
		t.Errorf("selectable value is %q", value)
	}
}

func TestVideoCaptionsWrapWhereTheScriptAllows(t *testing.T) {
	r, err := NewRenderer(200, 100, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	const size = 20
	text := strings.Repeat("字幕", 20)
	width, _ := r.Measure("abcdefghij", size, 500)
	for _, caption := range []string{strings.Repeat("abcdefghij", 3), text} {
		lines := videoCaptionLines(r, caption, width, size)
		if len(lines) < 2 {
			t.Fatalf("%q was left on %d line", caption, len(lines))
		}
		for _, line := range lines {
			if got, _ := r.Measure(line, size, 500); got > width {
				t.Errorf("line %q is %v wide, over %v", line, got, width)
			}
		}
	}
}

func TestALongVideoCaptionKeepsItsFirstLines(t *testing.T) {
	const width, height = 640, 360
	r, err := NewRenderer(width, height, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	caption := "one\ntwo\nthree\nfour\nfive"
	for _, skin := range []bool{false, true} {
		v := &Video{options: VideoOptions{Skin: VideoSkinFloating, Controls: VideoDefaultControls}, captionText: caption, skinVisible: skin}
		r.Clear()
		v.paintSkinOverlay(r, Rect{W: width, H: height})
		// The first of the five lines has its own box above the other four.
		size := 20.0 // width/32
		bottom := float64(height - 24)
		if skin {
			bottom -= 76
		}
		y := int(bottom - 5*size*1.45 + 2)
		if c := r.Image().RGBAAt(width/2-12, y); c.R > 100 {
			t.Errorf("controls shown %v: no caption box for the first line, got %v", skin, c)
		}
	}
}

func TestAVideoCaptionTallerThanThePictureStaysInIt(t *testing.T) {
	lines := []string{"a", "b", "c", "d", "e", "f"}
	for _, test := range []struct {
		room float64
		want int
	}{{200, 6}, {100, 5}, {20, 3}, {-50, 3}} {
		if got := videoCaptionFit(lines, test.room, 20); len(got) != test.want || got[len(got)-1] != "f" {
			t.Errorf("room %v: got %q, want the last %d lines", test.room, got, test.want)
		}
	}
}

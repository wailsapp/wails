package animations

import (
	"testing"
)

func TestSplitGraphemesKeepsClusters(t *testing.T) {
	text := "a👩‍👩‍👧‍👦🇬🇧e\u0301"
	units := Split(text, SplitGraphemes)
	if len(units) != 4 {
		t.Fatalf("units = %d (%+v)", len(units), units)
	}
	joined := ""
	for _, u := range units {
		if text[u.Start:u.End] != u.Text {
			t.Fatalf("bad offsets for %q", u.Text)
		}
		joined += u.Text
	}
	if joined != text {
		t.Fatalf("joined %q != %q", joined, text)
	}
	if got := UnitCount(text, SplitGraphemes); got != len(units) {
		t.Fatalf("UnitCount = %d, want %d", got, len(units))
	}
}

func TestSplitWordsAttachesWhitespace(t *testing.T) {
	text := "Hello,  world\nagain"
	units := Split(text, SplitWords)
	if len(units) != 3 {
		t.Fatalf("units = %+v", units)
	}
	if units[0].Text != "Hello,  " || units[1].Text != "world\n" || units[2].Text != "again" {
		t.Fatalf("words = %+v", units)
	}
	if Split("", SplitWords) != nil {
		t.Fatal("empty text must have no units")
	}
}

func TestSplitLinesKeepsNewlines(t *testing.T) {
	text := "a\nbb\r\nc"
	units := Split(text, SplitLines)
	want := []string{"a\n", "bb\r\n", "c"}
	if len(units) != len(want) {
		t.Fatalf("units = %+v", units)
	}
	joined := ""
	for i, u := range units {
		if u.Text != want[i] {
			t.Fatalf("line %d = %q, want %q", i, u.Text, want[i])
		}
		joined += u.Text
	}
	if joined != text {
		t.Fatalf("joined %q != %q", joined, text)
	}
}

func TestSplitNone(t *testing.T) {
	units := Split("one string", SplitNone)
	if len(units) != 1 || units[0].Text != "one string" {
		t.Fatalf("units = %+v", units)
	}
	if UnitCount("", SplitNone) != 0 {
		t.Fatal("empty must have no units")
	}
}

func TestStagger(t *testing.T) {
	near(t, Stagger(3, .05, 1), .15, 1e-9)
	near(t, Stagger(3, .05, -1), -.15, 1e-9)
	times := StaggerTimes(3, .1, .2)
	if len(times) != 3 || times[0] != .2 || times[2] != .4 {
		t.Fatalf("times = %v", times)
	}
	fractions := StaggerFractions(3, .3)
	near(t, fractions[0], 0, 1e-9)
	near(t, fractions[2], .3, 1e-9)
}

func TestSplitWordsPreservesLeadingAndTrailingSpace(t *testing.T) {
	text := "  hello world  "
	units := Split(text, SplitWords)
	joined := ""
	for _, u := range units {
		joined += u.Text
	}
	if joined != text {
		t.Fatalf("joined %q != %q (%+v)", joined, text, units)
	}
}

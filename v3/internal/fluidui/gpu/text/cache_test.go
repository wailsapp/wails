package text

import (
	"bytes"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

func TestTextCacheScroll(t *testing.T) {
	lines := newTextCache[int, int](32)
	images := newCache[int, int](32)
	for tick := int64(1); tick <= 20; tick++ {
		for _, c := range []*cache[int, int]{lines, images} {
			// A heading and one new screen of rows each tick.
			c.getOrCreateAt(tick, 0, func() (int, bool) {
				if tick != 1 {
					t.Fatal("lost a hot entry")
				}
				return 0, true
			})
			for i := range 40 {
				key := int(tick)*40 + i
				c.getOrCreateAt(tick, key, func() (int, bool) { return key, true })
			}
		}
	}
	if got := len(lines.values); got != 5*40+1 {
		t.Fatalf("retained %d entries, want five screens and heading", got)
	}
	if got := len(images.values); got != 20*40+1 {
		t.Fatalf("shortened the image cache lifetime, got %d entries", got)
	}
}

func TestTextCacheKeepsSmallWorkingSet(t *testing.T) {
	c := newTextCache[int, int](32)
	c.getOrCreateAt(1, 1, func() (int, bool) { return 1, true })
	c.getOrCreateAt(100, 2, func() (int, bool) { return 2, true })
	if len(c.values) != 2 {
		t.Fatal("evicted a line below the soft limit")
	}
}

func TestCachedGlyphsReferToShapingOutput(t *testing.T) {
	source, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	face := &GoTextFace{Source: source, Size: 14}
	const line = "Café"
	cached := source.outputCacheValue(line, face)
	gs := cached.ensureGlyphs(source, line, face)
	source.glyphs("Another line", face)
	if len(gs) != 4 || gs[3].startIndex != 3 || gs[3].endIndex != len(line) {
		t.Fatalf("unexpected glyph ranges: %+v", gs)
	}
	n := 0
	for _, out := range cached.outputs {
		for j := range out.Glyphs {
			if gs[n].shapingGlyph != &out.Glyphs[j] {
				t.Fatalf("copied glyph %d", n)
			}
			n++
		}
	}
	if n != len(gs) {
		t.Fatalf("found %d glyphs, expected %d", n, len(gs))
	}
}

func TestWholeLineAdvanceWithoutCaretTable(t *testing.T) {
	source, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	face := &GoTextFace{Source: source, Size: 14}
	for _, line := range []string{"123", "A…", "Café", "hi שלום", "go\u0301"} {
		v := source.outputCacheValue(line, face)
		width := v.advanceAt(line, len(line))
		if v.advances != nil {
			t.Fatalf("whole-line measurement cached byte positions for %q", line)
		}
		ref := buildAdvances(v.outputs, line)
		if width != ref[len(line)] || v.advanceAt(line, len(line)+1) != width {
			t.Fatalf("wrong width for %q", line)
		}
		for i := range line {
			if got := v.advanceAt(line, i); got != ref[i] {
				t.Fatalf("advance %q at %d = %v, want %v", line, i, got, ref[i])
			}
		}
	}
}

func TestFallbackClustersKeepSequencesTogether(t *testing.T) {
	primary, other := &GoTextFace{}, &GoTextFace{}
	f := &FallbackFace{primary: primary, resolve: func(cluster []rune) *GoTextFace {
		switch string(cluster) {
		case "…", "a\u0301", "1\ufe0f\u20e3":
			return other
		}
		return nil
	}}
	if faces := f.clusterFaces([]rune("Item 34")); faces != nil {
		t.Fatal("allocated per-rune faces for an all-primary label")
	}
	for _, cluster := range []string{"…", "a\u0301", "1\ufe0f\u20e3"} {
		runes := []rune("{" + cluster + "}")
		faces := f.clusterFaces(runes)
		if len(faces) != len(runes) || faces[0] != primary || faces[len(faces)-1] != primary {
			t.Fatalf("wrong faces for %q", cluster)
		}
		for _, face := range faces[1 : len(faces)-1] {
			if face != other {
				t.Fatalf("split cluster %q", cluster)
			}
		}
	}
}

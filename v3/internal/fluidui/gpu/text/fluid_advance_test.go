package text_test

import (
	"bytes"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/goregular"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
)

func advanceTestFace(t testing.TB, data []byte) *text.GoTextFace {
	source, err := text.NewGoTextFaceSource(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return &text.GoTextFace{Source: source, Size: 17}
}

// The width of a line is stored when it is shaped. It must still be the sum of
// the glyph advances, on the single-face path and on the fallback path.
func TestWholeLineAdvanceMatchesGlyphAdvances(t *testing.T) {
	data, err := os.ReadFile("testdata/MPLUS1p-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	primary := advanceTestFace(t, goregular.TTF)
	other := advanceTestFace(t, data)
	fallback, err := text.NewFallbackFace(primary, func(cluster []rune) *text.GoTextFace {
		if cluster[0] >= 0x3000 {
			return other
		}
		return primary
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, face := range []text.Face{primary, fallback} {
		for _, line := range []string{"", "plain line", "a\u65e5b\u672cc", strings.Repeat("a\u65e5", 64)} {
			var want float64
			for _, g := range text.AppendLazyGlyphs(nil, line, face, nil) {
				want += g.AdvanceX
			}
			if got := text.Advance(line, face); math.Abs(got-want) > 1e-6 {
				t.Errorf("%T %.40q: Advance = %v, want %v", face, line, got, want)
			}
		}
	}
}

// A line of alternating scripts is shaped into many runs. Measuring it again
// must not take longer the more runs it has.
func BenchmarkAdvanceCachedMixedLine(b *testing.B) {
	face := advanceTestFace(b, goregular.TTF)
	for _, repeat := range []int{1, 64, 512} {
		line := strings.Repeat("a\u65e5", repeat)
		b.Run(strconv.Itoa(repeat), func(b *testing.B) {
			for b.Loop() {
				text.AdvanceAt(line, len(line), face)
			}
		})
	}
}

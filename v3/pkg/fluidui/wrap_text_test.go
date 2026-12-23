package fluidui

import (
	"strings"
	"testing"
)

func TestWrapTextPreservesRunesAndNewlines(t *testing.T) {
	r := testRenderer(t, 160, 40)
	for _, width := range []float64{0, 24, 300} {
		text := "one  two\n\n界abc\n"
		lines := r.WrapText(text, width, 14, 400)
		if strings.Join(lines, "") != strings.ReplaceAll(text, "\n", "") {
			t.Fatalf("wrap lost characters at width %g: %q", width, lines)
		}
		if lines[len(lines)-1] != "" {
			t.Fatal("wrap lost trailing explicit newline")
		}
		if width == 300 && len(lines) != 4 {
			t.Fatalf("explicit empty paragraph lost: %q", lines)
		}
	}
}

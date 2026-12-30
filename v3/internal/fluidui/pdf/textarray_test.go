package pdf

import (
	"math"
	"testing"
)

// A number in a TJ array moves the text position by -n/1000 text space units,
// scaled by the font size and horizontal scale. Character spacing follows
// glyphs, not these adjustments.
func TestShowArrayAdjustment(t *testing.T) {
	r := &renderer{}
	r.state.fontSize, r.state.hScale, r.state.charSpacing = 12, 0.5, 3
	r.text.matrix = matrix{2, 0, 0, 2, 10, 20}
	r.showArray([]*Object{{kind: objNumber, num: -250}})
	// 250/1000 * 12 * 0.5 = 1.5 text units, doubled by the text matrix.
	if got := r.text.matrix.e; math.Abs(got-13) > 1e-9 || r.text.matrix.f != 20 {
		t.Fatalf("text position = %v, %v; want 13, 20", got, r.text.matrix.f)
	}
}

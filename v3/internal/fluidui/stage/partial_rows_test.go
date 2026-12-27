package stage

import (
	"image"
	"math/rand"
	"testing"
)

// firstDifferenceByPixel is firstDifference as it was before it skipped alike rows, every
// pixel looked at.
func firstDifferenceByPixel(a, b []byte, width int, area image.Rectangle) (x, y, n int) {
	x, y = -1, -1
	for py := area.Min.Y; py < area.Max.Y; py++ {
		for px := area.Min.X; px < area.Max.X; px++ {
			i := 4 * (py*width + px)
			if i < 0 || i+4 > len(a) || i+4 > len(b) {
				continue
			}
			for k := 0; k < 4; k++ {
				if a[i+k] != b[i+k] {
					if n == 0 {
						x, y = px, py
					}
					n++
				}
			}
		}
	}
	return
}

func TestFirstDifferenceSkipsAlikeRowsOnly(t *testing.T) {
	const width, height = 61, 37
	rng := rand.New(rand.NewSource(324))
	a := make([]byte, 4*width*height)
	rng.Read(a)
	areas := []image.Rectangle{
		image.Rect(0, 0, width, height),
		image.Rect(5, 3, 40, 30),
		image.Rect(-3, -2, width+4, height+3), // outside the picture on every side
		image.Rect(10, 10, 10, 20),            // empty
		image.Rect(0, height-1, width, height+2),
	}
	edits := []map[int]byte{
		nil,
		{4*(width*7+12) + 1: 1},
		{0: 5, len(a) - 1: 7},
		{4*(width*3+5) + 0: 9, 4*(width*29+39) + 3: 9, 4*(width*20+2) + 2: 9},
	}
	for ai, area := range areas {
		for ei, edit := range edits {
			b := append([]byte(nil), a...)
			for i, d := range edit {
				b[i] += d
			}
			for _, short := range []bool{false, true} {
				bb := b
				if short {
					bb = b[:len(b)-4*width-8] // a picture that ends mid-row
				}
				wx, wy, wn := firstDifferenceByPixel(a, bb, width, area)
				x, y, n := firstDifference(a, bb, width, area)
				if x != wx || y != wy || n != wn {
					t.Errorf("area %d edit %d short %v: got (%d,%d) n=%d, want (%d,%d) n=%d", ai, ei, short, x, y, n, wx, wy, wn)
				}
			}
		}
	}
}

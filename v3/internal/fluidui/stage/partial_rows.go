package stage

import (
	"bytes"
	"image"
)

// rowsAlike reports whether row py of area holds the same bytes in a and b, with the whole row
// inside both: firstDifference then skips it in one memory compare instead of a byte at a
// time, and counts what it would have counted.
func rowsAlike(a, b []byte, width, py int, area image.Rectangle) bool {
	lo, hi := 4*(py*width+area.Min.X), 4*(py*width+area.Max.X)
	return lo >= 0 && lo <= hi && hi <= len(a) && hi <= len(b) && bytes.Equal(a[lo:hi], b[lo:hi])
}

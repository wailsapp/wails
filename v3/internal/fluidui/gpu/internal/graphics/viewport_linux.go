//go:build !android

package graphics

// ViewportSize is the width or height of the viewport to draw to an internal image of
// this size with, which OpenGL clips to the image.
//
// Where a corner falls between pixels is rounded on its way through the viewport, by an
// amount that depends on the size of it. An antialiased edge then differs by a step
// between targets of different sizes, and by more where faded groups overlap, so part of
// a picture drawn again would not match the whole. Targets of up to 4096 pixels
// therefore share one viewport, and larger ones have a power of two.
func ViewportSize(internalSize int) int {
	r := 4096
	for r < internalSize {
		r <<= 1
	}
	if r > 16384 { // a driver may allow a viewport no larger than its largest texture
		return internalSize
	}
	return r
}

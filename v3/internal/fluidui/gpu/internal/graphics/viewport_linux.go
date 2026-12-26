//go:build !android

package graphics

import "sync/atomic"

var (
	maxViewportWidth  atomic.Int64
	maxViewportHeight atomic.Int64
)

// SetMaxViewportDims records the driver's GL_MAX_VIEWPORT_DIMS limit so the
// shared viewport size and projection matrix never exceed what the driver allows.
func SetMaxViewportDims(width, height int) {
	maxViewportWidth.Store(int64(width))
	maxViewportHeight.Store(int64(height))
}

// ViewportSize is the width or height of the viewport to draw to an internal image of
// this size with, which OpenGL clips to the image.
//
// Where a corner falls between pixels is rounded on its way through the viewport, by an
// amount that depends on the size of it. An antialiased edge then differs by a step
// between targets of different sizes, and by more where faded groups overlap, so part of
// a picture drawn again would not match the whole. Targets of up to 4096 pixels
// therefore share one viewport, and larger ones have a power of two.
func ViewportSize(internalSize int) int {
	return viewportSizeWithLimit(internalSize, 0)
}

// ViewportSizeXY returns the viewport width and height for an off-screen internal
// image, falling back to the target's own size along any axis where the rounded
// shared viewport would exceed the recorded GL_MAX_VIEWPORT_DIMS limit.
func ViewportSizeXY(internalWidth, internalHeight int) (int, int) {
	return viewportSizeWithLimit(internalWidth, int(maxViewportWidth.Load())),
		viewportSizeWithLimit(internalHeight, int(maxViewportHeight.Load()))
}

func viewportSizeWithLimit(internalSize, maxDim int) int {
	r := 4096
	for r < internalSize {
		r <<= 1
	}
	if r > 16384 || (maxDim > 0 && r > maxDim) {
		return internalSize
	}
	return r
}

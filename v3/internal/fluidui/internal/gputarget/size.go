// Package gputarget shares bounded storage sizing for GPU render and presentation targets.
package gputarget

import "image"

// MaxSurfacePixels supports a 4096x2160 logical window at 2x density.
const MaxSurfacePixels = (4096 * 2) * (2160 * 2)

// ValidSize reports whether a target fits the application GPU allocation limits.
func ValidSize(width, height int) bool {
	return width > 0 && height > 0 && width <= 16384 && height <= 16384 && int64(width)*int64(height) <= MaxSurfacePixels
}

// Capacity amortizes drag resizing without retaining an arbitrarily large
// surface after a substantial shrink. The visible view always has exact bounds.
func Capacity(width, height int, previous image.Point) image.Point {
	const bucket = 128
	next := image.Pt((width+bucket-1)/bucket*bucket, (height+bucket-1)/bucket*bucket)
	if !ValidSize(next.X, next.Y) {
		next = image.Pt(width, height)
	}
	if int64(previous.X)*int64(previous.Y) > 4*int64(next.X)*int64(next.Y) {
		return next
	}
	grown := image.Pt(max(previous.X, next.X), max(previous.Y, next.Y))
	if ValidSize(grown.X, grown.Y) && int64(grown.X)*int64(grown.Y) <= 4*int64(next.X)*int64(next.Y) {
		return grown
	}
	return next
}

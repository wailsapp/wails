//go:build !linux || android

package graphics

// SetMaxViewportDims is a no-op on platforms that always use the target's own size.
func SetMaxViewportDims(width, height int) {}

// ViewportSize is the size of the internal image itself. Some browsers and older drivers
// reject a viewport larger than what it draws to, and the others have not been tried.
func ViewportSize(internalSize int) int { return internalSize }

// ViewportSizeXY returns the target's own internal width and height.
func ViewportSizeXY(internalWidth, internalHeight int) (int, int) {
	return internalWidth, internalHeight
}

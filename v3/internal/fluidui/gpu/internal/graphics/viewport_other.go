//go:build !linux || android

package graphics

// ViewportSize is the size of the internal image itself. Some browsers and older drivers
// reject a viewport larger than what it draws to, and the others have not been tried.
func ViewportSize(internalSize int) int { return internalSize }

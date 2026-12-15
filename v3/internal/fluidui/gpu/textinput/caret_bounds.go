package textinput

import "image"

// UpdateCaretBounds moves the candidate anchor without ending composition.
// Call it on the same Update goroutine as Composer.Update.
func (c *Composer) UpdateCaretBounds(bounds image.Rectangle) error {
	if c.s == nil || c.s.IsClosed() {
		return nil
	}
	c.s.caretBounds = bounds
	nativeBounds := caretBoundsInClientNativePixels(bounds)
	if nativeBounds == c.caretBoundsNative {
		return nil
	}
	if backend, ok := theTextInput.backend().(interface{ updateCaretBounds(image.Rectangle) error }); ok {
		if err := backend.updateCaretBounds(bounds); err != nil {
			return err
		}
	}
	c.caretBoundsNative = nativeBounds
	return nil
}

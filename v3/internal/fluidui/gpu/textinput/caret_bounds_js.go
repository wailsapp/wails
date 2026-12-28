//go:build js

package textinput

import (
	"fmt"
	"image"
)

func (t *textInputImpl) updateCaretBounds(bounds image.Rectangle) error {
	t.positionCaret(caretBoundsInClientNativePixels(bounds))
	return nil
}

// Move only geometry: resetting value, selection or focus would interrupt the
// browser's active composition and its operating-system candidate window.
func (t *textInputImpl) positionCaret(bounds image.Rectangle) {
	style := t.textareaElement.Get("style")
	style.Set("left", fmt.Sprintf("%dpx", bounds.Min.X))
	style.Set("top", fmt.Sprintf("%dpx", bounds.Min.Y))
	style.Set("width", fmt.Sprintf("%dpx", bounds.Dx()))
	style.Set("height", fmt.Sprintf("%dpx", bounds.Dy()))
	style.Set("font-size", fmt.Sprintf("%dpx", bounds.Dy()))
	style.Set("line-height", fmt.Sprintf("%dpx", bounds.Dy()))
}

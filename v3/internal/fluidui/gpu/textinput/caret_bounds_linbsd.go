//go:build freebsd || (linux && !android) || netbsd

package textinput

import "image"

func (t *textInputImpl) updateCaretBounds(bounds image.Rectangle) error {
	t.updateIMEState(bounds)
	return nil
}

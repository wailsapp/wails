//go:build windows

package textinput

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
	"image"
)

func (t *textInputImpl) updateCaretBounds(bounds image.Rectangle) error {
	bounds = caretBoundsInClientNativePixels(bounds)
	var err error
	gpu.RunOnMainThread(func() {
		if ui.Get().HostedTextInputCaret(bounds.Min.X, bounds.Min.Y, bounds.Dx(), bounds.Dy()) {
			return
		}
		err = t.start(bounds)
	})
	return err
}

//go:build darwin && !ios

package textinput

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
	"image"
)

func (t *textInputImpl) updateCaretBounds(bounds image.Rectangle) error {
	bounds = caretBoundsInClientNativePixels(bounds)
	gpu.RunOnMainThread(func() {
		if ui.Get().HostedTextInputCaret(bounds.Min.X, bounds.Min.Y, bounds.Dx(), bounds.Dy()) {
			return
		}
		t.positionCaret(bounds)
		if context := getTextInputClient().Send(sel_inputContext); context != 0 {
			context.Send(objc.RegisterName("invalidateCharacterCoordinates"))
		}
	})
	return nil
}

func (t *textInputImpl) positionCaret(bounds image.Rectangle) {
	window := idNSApplication.Send(sel_sharedApplication).Send(sel_mainWindow)
	contentView := window.Send(sel_contentView)
	r := objc.Send[nsRect](contentView, sel_frame)
	getTextInputClient().Send(sel_setFrame, nsRect{
		origin: nsPoint{x: float64(bounds.Min.X + 6), y: float64(int(r.size.height) - bounds.Max.Y)},
		size:   nsSize{width: float64(bounds.Dx()), height: float64(bounds.Dy())},
	})
}

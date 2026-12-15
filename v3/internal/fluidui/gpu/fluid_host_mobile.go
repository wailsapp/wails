//go:build android || ios

package gpu

import (
	"image"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
)

// SetFluidUIHostTextBounds keeps the text that the host edits, at bounds in logical
// units, out of what the software keyboard covers: visible is what it leaves of the
// view, in pixels. The rendering shifts up for it, as for text input of the game's own.
func SetFluidUIHostTextBounds(bounds, visible image.Rectangle) {
	ui.Get().SetVirtualKeyboardVisibleRegion(visible, true)
	ui.Get().SetTextInputCaretBounds(bounds)
}

// ClearFluidUIHostTextBounds ends what SetFluidUIHostTextBounds began.
func ClearFluidUIHostTextBounds() { ui.Get().ClearTextInputCaretBounds() }

// HostKeyboardShift is how far the last frame was shifted down, in pixels, which is
// never more than nothing.
func HostKeyboardShift() float64 { return ui.Get().HostedKeyboardShift() }

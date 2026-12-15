//go:build android || ios

package gpu

import (
	"image"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
)

// SetGPUUIHostTextBounds keeps the text that the host edits, at bounds in logical
// units, out of what the software keyboard covers: visible is what it leaves of the
// view, in pixels. The rendering shifts up for it, as for text input of the game's own.
func SetGPUUIHostTextBounds(bounds, visible image.Rectangle) {
	ui.Get().SetVirtualKeyboardVisibleRegion(visible, true)
	ui.Get().SetTextInputCaretBounds(bounds)
}

// ClearGPUUIHostTextBounds ends what SetGPUUIHostTextBounds began.
func ClearGPUUIHostTextBounds() { ui.Get().ClearTextInputCaretBounds() }

// HostKeyboardShift is how far the last frame was shifted down, in pixels, which is
// never more than nothing.
func HostKeyboardShift() float64 { return ui.Get().HostedKeyboardShift() }

//go:build android

package gpu

import (
	"fmt"
	"image"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
)

// HostedGLGame draws with OpenGL ES into a surface a Wails Android host owns. All
// methods run on the host's GL thread, with its context current.
type HostedGLGame struct{ renderer *ui.HostedGLGame }

// NewHostedGLGame attaches to the context current on this thread.
func NewHostedGLGame(game Game, host Host) (*HostedGLGame, error) {
	if game == nil {
		return nil, fmt.Errorf("fluidui hosted game is required")
	}
	renderer, err := ui.Get().NewHostedGLGame(newGameForUI(game, false), host)
	if err != nil {
		return nil, err
	}
	return &HostedGLGame{renderer: renderer}, nil
}

// Frame updates and draws the surface once.
func (g *HostedGLGame) Frame() error {
	err := g.renderer.Frame()
	if ui.IsNormalTermination(err, Termination) {
		return Termination
	}
	return err
}

// Activate selects this game's host for APIs used by session cleanup.
func (g *HostedGLGame) Activate() { g.renderer.Activate() }

// SaveGPUResources asks the next frame to copy what the game has on the GPU into
// memory, so that a new context can be given it. After that frame, frames update
// and draw nothing until RestoreGPUResources or Resume.
func (g *HostedGLGame) SaveGPUResources() { g.renderer.SaveGPUResources() }

// GPUResourcesSaved reports whether a frame has saved them.
func (g *HostedGLGame) GPUResourcesSaved() bool { return g.renderer.GPUResourcesSaved() }

// RestoreGPUResources puts what was saved into the context now current, in the
// next frame. It reports whether anything was saved.
func (g *HostedGLGame) RestoreGPUResources() bool { return g.renderer.RestoreGPUResources() }

// Resume lets frames go on in the context that was kept, discarding what was saved.
func (g *HostedGLGame) Resume() { g.renderer.Resume() }

// Capture is not available on Android.
func (g *HostedGLGame) Capture() (*image.RGBA, error) { return g.renderer.Capture() }

// Close drains GPU work while the context is still current. It is idempotent.
func (g *HostedGLGame) Close() error {
	err := g.renderer.Close()
	isRunGameEnded_.Store(true)
	return err
}

// TextInputDriver is the host's text editor: a hidden view serving the input
// method, which exp/textinput seeds and reads through the functions below.
type TextInputDriver = ui.TextInputDriver

// SetFluidUITextInputDriver makes driver the editor text input starts.
func SetFluidUITextInputDriver(driver TextInputDriver) { ui.Get().SetTextInputDriver(driver) }

// UpdateFluidUITextInputState reports the editor's text, selection and composition,
// in UTF-16 units. A composition range is negative when there is none.
func UpdateFluidUITextInputState(text string, selectionStart, selectionEnd, composingStart, composingEnd int, passthroughKey bool, generation int) {
	ui.Get().UpdateTextInputState(text, selectionStart, selectionEnd, composingStart, composingEnd, passthroughKey, generation)
}

// DispatchFluidUITextInputEndByUser reports that the person ended text input, such
// as by hiding the keyboard.
func DispatchFluidUITextInputEndByUser() { ui.Get().DispatchTextInputEndByUser() }

// UpdateFluidUIVirtualKeyboard reports the software keyboard: whether it is shown,
// and what it leaves visible of the view, in pixels.
func UpdateFluidUIVirtualKeyboard(shown bool, visible image.Rectangle) {
	ui.Get().UpdateVirtualKeyboardState(shown, visible)
}

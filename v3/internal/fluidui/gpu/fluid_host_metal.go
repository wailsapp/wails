//go:build darwin && !ios

package gpu

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
	"image"
)

// HostedMetalGame draws into a Wails-owned NSWindow using a shared Metal
// device and one layer per window. All methods run on the window thread.
type HostedMetalGame struct{ renderer *ui.HostedMetalGame }

// NewHostedMetalGame attaches without creating a window or an event loop.
func NewHostedMetalGame(game Game, host Host) (*HostedMetalGame, error) {
	if game == nil {
		return nil, fmt.Errorf("fluidui hosted game is required")
	}
	renderer, err := ui.Get().NewHostedMetalGame(newGameForUI(game, false), host)
	if err != nil {
		return nil, err
	}
	return &HostedMetalGame{renderer: renderer}, nil
}

// Frame updates and presents this window once.
func (g *HostedMetalGame) Frame() error {
	err := g.renderer.Frame()
	if ui.IsNormalTermination(err, Termination) {
		return Termination
	}
	return err
}

// Activate selects this window's host for APIs used by session cleanup.
func (g *HostedMetalGame) Activate() { g.renderer.Activate() }

// Capture returns the final physical-pixel image before presentation.
func (g *HostedMetalGame) Capture() (*image.RGBA, error) { return g.renderer.Capture() }

// Close drains GPU work while the context is still alive. It is idempotent.
func (g *HostedMetalGame) Close() error {
	err := g.renderer.Close()
	if err != nil && !ui.Get().IsRunning() {
		isRunGameEnded_.Store(true)
	}
	return err
}

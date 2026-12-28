//go:build windows

package gpu

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
	"image"
)

// HostedDirectXGame draws into a Wails-owned HWND using a shared Direct3D 11
// device and one swap chain per window. All methods run on the window thread.
type HostedDirectXGame struct{ renderer *ui.HostedDirectXGame }

// NewHostedDirectXGame attaches without creating a window or an event loop.
func NewHostedDirectXGame(game Game, host Host) (*HostedDirectXGame, error) {
	if game == nil {
		return nil, fmt.Errorf("fluidui hosted game is required")
	}
	renderer, err := ui.Get().NewHostedDirectXGame(newGameForUI(game, false), host)
	if err != nil {
		return nil, err
	}
	return &HostedDirectXGame{renderer: renderer}, nil
}

// Frame updates and presents this window once.
func (g *HostedDirectXGame) Frame() error {
	err := g.renderer.Frame()
	if ui.IsNormalTermination(err, Termination) {
		return Termination
	}
	return err
}

// Activate selects this window's host for APIs used by session cleanup.
func (g *HostedDirectXGame) Activate() { g.renderer.Activate() }

// Capture returns the final physical-pixel image before presentation.
func (g *HostedDirectXGame) Capture() (*image.RGBA, error) { return g.renderer.Capture() }

// Close drains GPU work while the context is still alive. It is idempotent.
func (g *HostedDirectXGame) Close() error {
	err := g.renderer.Close()
	if err != nil && !ui.Get().IsRunning() {
		isRunGameEnded_.Store(true)
	}
	return err
}

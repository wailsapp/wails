//go:build ios

package gpu

import (
	"fmt"
	"image"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
)

// HostedMetalGame draws into a Wails-owned UIView. NativeWindow on the host is
// that view. All methods run on the UIKit main thread.
type HostedMetalGame struct{ renderer *ui.HostedMetalGame }

// NewHostedMetalGame attaches without creating a view controller or a loop.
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

// Frame updates and presents the view once.
func (g *HostedMetalGame) Frame() error {
	err := g.renderer.Frame()
	if ui.IsNormalTermination(err, Termination) {
		return Termination
	}
	return err
}

// Activate selects this game's host for APIs used by session cleanup.
func (g *HostedMetalGame) Activate() { g.renderer.Activate() }

// Capture is not available on iOS.
func (g *HostedMetalGame) Capture() (*image.RGBA, error) { return g.renderer.Capture() }

// Close drains GPU work while the view is still alive. It is idempotent.
func (g *HostedMetalGame) Close() error {
	err := g.renderer.Close()
	isRunGameEnded_.Store(true)
	return err
}

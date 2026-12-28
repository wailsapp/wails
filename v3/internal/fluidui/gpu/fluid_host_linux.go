//go:build linux && !android

package gpu

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
)

// HostedOpenGLGame draws into a native host's current OpenGL framebuffer.
// Creation, Frame and Close must run on the same OS thread with the host's
// context current. Every instance must use the exact same native GL context.
// The host owns frame scheduling and presentation.
type HostedOpenGLGame struct{ renderer *ui.HostedOpenGLGame }

// NewHostedOpenGLGame attaches without creating a window or an event loop.
// useES must describe the current context, rather than the installed libraries.
func NewHostedOpenGLGame(game Game, host Host, useES bool) (*HostedOpenGLGame, error) {
	if game == nil {
		return nil, fmt.Errorf("fluidui hosted game is required")
	}
	renderer, err := ui.Get().NewHostedOpenGLGame(newGameForUI(game, false), host, useES)
	if err != nil {
		return nil, err
	}
	return &HostedOpenGLGame{renderer: renderer}, nil
}

// Frame submits one frame to framebuffer. GTK may replace that framebuffer
// without changing its dimensions, so callers must supply it on every render.
func (g *HostedOpenGLGame) Frame(framebuffer uint32) error {
	err := g.renderer.Frame(framebuffer)
	if ui.IsNormalTermination(err, Termination) {
		return Termination
	}
	return err
}

// Poll updates the game without drawing it, and reports whether a Frame is due.
// framebuffer is the one given to the last Frame.
func (g *HostedOpenGLGame) Poll(framebuffer uint32) (paint bool, err error) {
	paint, err = g.renderer.Poll(framebuffer)
	if ui.IsNormalTermination(err, Termination) {
		return false, Termination
	}
	return paint, err
}

// Activate selects this window's host for APIs used by session cleanup.
func (g *HostedOpenGLGame) Activate() { g.renderer.Activate() }

// RestoreGraphicsState invalidates bindings after a host operation that ran a
// nested native event loop while a game update was in progress.
func (g *HostedOpenGLGame) RestoreGraphicsState(framebuffer uint32) error {
	return g.renderer.RestoreGraphicsState(framebuffer)
}

// Close drains GPU work while the context is still alive. It is idempotent.
func (g *HostedOpenGLGame) Close() error {
	err := g.renderer.Close()
	if err != nil && !ui.Get().IsRunning() {
		isRunGameEnded_.Store(true)
	}
	return err
}

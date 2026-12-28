//go:build linux && !android

package ui

import (
	stdcontext "context"
	"fmt"
	"runtime/trace"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/atlas"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/opengl"
)

// HostedOpenGLGame belongs to the host's GL thread, including teardown.
type HostedOpenGLGame struct {
	*hostedWindow
	graphics *opengl.Graphics
}

// Hosted windows share one actual native GL context, not merely a share group.
// All entry points are serialized by the host.
var hostedOpenGL struct {
	graphics *opengl.Graphics
	useES    bool
}

func (u *UserInterface) NewHostedOpenGLGame(game Game, host Host, useES bool) (*HostedOpenGLGame, error) {
	if host == nil || host.NativeWindow() == 0 {
		return nil, fmt.Errorf("fluidui host requires a native window")
	}
	if hostedOpenGL.graphics == nil {
		if err := u.claimHostedRenderer(); err != nil {
			return nil, err
		}
		graphics, err := opengl.NewHostedGraphics(useES)
		if err != nil {
			hostedStarted.Store(false)
			return nil, err
		}
		hostedOpenGL.graphics, hostedOpenGL.useES = graphics, useES
	} else if hostedOpenGL.useES != useES {
		return nil, fmt.Errorf("fluidui hosted windows must share the same OpenGL context")
	}
	b := newHostBackend(u, host, hostedOpenGL.graphics, GraphicsLibraryOpenGL)
	g := &HostedOpenGLGame{hostedWindow: newHostedWindow(b, game), graphics: hostedOpenGL.graphics}
	// GTK creates the game inside the window's own first draw, so selecting it at
	// once cannot interrupt another window's frame.
	g.activate()
	return g, nil
}

// Activate selects this window for window APIs, IME and session teardown.
func (g *HostedOpenGLGame) Activate() { g.activate() }

// RestoreGraphicsState repairs toolkit bindings after a nested native event loop.
func (g *HostedOpenGLGame) RestoreGraphicsState(framebuffer uint32) error {
	if g.closed {
		return fmt.Errorf("fluidui hosted renderer is closed")
	}
	return g.graphics.BeginHostedFrame(framebuffer)
}

func (g *HostedOpenGLGame) Frame(framebuffer uint32) error {
	if trace.IsEnabled() {
		defer trace.StartRegion(stdcontext.Background(), "fluidui.engine").End()
	}
	state, err := g.beginFrame()
	if err != nil {
		return err
	}
	if state.Width <= 0 || state.Height <= 0 || state.PixelWidth <= 0 || state.PixelHeight <= 0 {
		return nil
	}
	if err := g.graphics.BeginHostedFrame(framebuffer); err != nil {
		return err
	}
	// GTK's frame clock schedules this method, and GtkGLArea owns its framebuffer's
	// life, so the final composition is forced every frame; the application's
	// retained offscreen drawing remains reusable.
	region := trace.StartRegion(stdcontext.Background(), "fluidui.engine-frame")
	_, err = g.update(g.graphics, state, unpaintedPresents)
	region.End()
	if err != nil {
		return err
	}
	region = trace.StartRegion(stdcontext.Background(), "fluidui.flush")
	err = atlas.FlushCommands(g.graphics, true)
	region.End()
	return err
}

// Poll updates the game between renders and reports whether it now has something to paint,
// for the host to ask for a render. GtkGLArea gives each render a framebuffer to fill, so
// unlike elsewhere a frame cannot find that out once it has begun. framebuffer is the one
// of the last render, and is not drawn to.
func (g *HostedOpenGLGame) Poll(framebuffer uint32) (paint bool, err error) {
	state, err := g.beginFrame()
	if err != nil {
		return false, err
	}
	if state.Width <= 0 || state.Height <= 0 || state.PixelWidth <= 0 || state.PixelHeight <= 0 {
		return true, nil
	}
	if err := g.graphics.BeginHostedFrame(framebuffer); err != nil {
		return false, err
	}
	if _, err := g.update(g.graphics, state, unpaintedPolls); err != nil {
		return false, err
	}
	return g.context.paintDue, atlas.FlushCommands(g.graphics, false)
}

func (g *HostedOpenGLGame) Close() error {
	if g.closed {
		return g.closeErr
	}
	if g.close(g.graphics) {
		// Termination is final for Ebitengine's process-wide command queue.
		hostedOpenGL.graphics = nil
	}
	return g.closeErr
}

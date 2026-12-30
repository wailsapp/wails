//go:build darwin && !ios

package ui

import (
	"fmt"
	"image"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/metal"
)

type HostedMetalGame struct {
	*hostedWindow
	capture *image.RGBA
}

var hostedMetal *metal.HostedGraphics

func (u *UserInterface) NewHostedMetalGame(game Game, host Host) (*HostedMetalGame, error) {
	if host == nil || host.NativeWindow() == 0 {
		return nil, fmt.Errorf("fluidui host requires an NSWindow")
	}
	if hostedMetal == nil {
		if err := u.claimHostedRenderer(); err != nil {
			return nil, err
		}
		graphics, err := metal.NewHostedGraphics()
		if err != nil {
			hostedStarted.Store(false)
			return nil, err
		}
		hostedMetal = graphics
	}
	b := newHostBackend(u, host, hostedMetal, GraphicsLibraryMetal)
	return &HostedMetalGame{hostedWindow: newHostedWindow(b, game)}, nil
}

func (g *HostedMetalGame) Activate() { g.activate() }

func (g *HostedMetalGame) Frame() error {
	state, err := g.beginFrame()
	if err != nil {
		return err
	}
	if !state.Visible || state.Minimized || state.PixelWidth <= 0 || state.PixelHeight <= 0 {
		return nil
	}
	b := g.backend
	if err := hostedMetal.SelectWindow(b.host.NativeWindow(), b.host.Dispatch); err != nil {
		return err
	}
	if hostTransparent(b.host) {
		hostedMetal.SetScreenTransparent()
	}
	present, err := g.update(hostedMetal, state, unpaintedFor(state, g.capture))
	if err != nil {
		return err
	}
	return submitHostedFrame(hostedMetal, g.capture, present)
}

// Capture draws a fresh final frame and reads its back buffer before Present.
// It is an explicit diagnostic operation, never part of ordinary presentation.
func (g *HostedMetalGame) Capture() (*image.RGBA, error) {
	capture, err := g.captureImage()
	if err != nil {
		return nil, err
	}
	g.activate()
	if err := hostedMetal.SelectWindow(g.backend.host.NativeWindow(), g.backend.host.Dispatch); err != nil {
		return nil, err
	}
	hostedMetal.SetCapture(true)
	defer hostedMetal.SetCapture(false)
	g.capture = capture
	defer func() { g.capture = nil }()
	err = g.Frame()
	return capture, err
}

func (g *HostedMetalGame) Close() error {
	if g.closed {
		return g.closeErr
	}
	g.activate()
	graphics := hostedMetal
	ended := g.close(graphics)
	graphics.ReleaseWindow(g.backend.host.NativeWindow())
	if ended {
		hostedMetal = nil
	}
	return g.closeErr
}

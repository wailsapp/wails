//go:build windows

package ui

import (
	"fmt"
	"image"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/directx"
)

type HostedDirectXGame struct {
	*hostedWindow
	capture *image.RGBA
}

var hostedDirectX *directx.HostedGraphics

func (u *UserInterface) NewHostedDirectXGame(game Game, host Host) (*HostedDirectXGame, error) {
	if host == nil || host.NativeWindow() == 0 {
		return nil, fmt.Errorf("fluidui host requires an HWND")
	}
	if hostedDirectX == nil {
		if err := u.claimHostedRenderer(); err != nil {
			return nil, err
		}
		graphics, err := directx.NewHostedGraphics()
		if err != nil {
			hostedStarted.Store(false)
			return nil, err
		}
		hostedDirectX = graphics
	}
	b := newHostBackend(u, host, hostedDirectX, GraphicsLibraryDirectX)
	return &HostedDirectXGame{hostedWindow: newHostedWindow(b, game)}, nil
}

func (g *HostedDirectXGame) Activate() { g.activate() }

func (g *HostedDirectXGame) Frame() error {
	state, err := g.beginFrame()
	if err != nil {
		return err
	}
	if !state.Visible || state.Minimized || state.PixelWidth <= 0 || state.PixelHeight <= 0 {
		return nil
	}
	if err := hostedDirectX.SelectWindow(g.backend.host.NativeWindow()); err != nil {
		return err
	}
	hostedDirectX.SetPage(state.Page)
	present, err := g.update(hostedDirectX, state, unpaintedFor(state, g.capture))
	if err != nil {
		return err
	}
	return submitHostedFrame(hostedDirectX, g.capture, present)
}

// Capture draws a fresh final frame and reads its back buffer before Present.
// It is an explicit diagnostic operation, never part of ordinary presentation.
func (g *HostedDirectXGame) Capture() (*image.RGBA, error) {
	capture, err := g.captureImage()
	if err != nil {
		return nil, err
	}
	g.capture = capture
	defer func() { g.capture = nil }()
	err = g.Frame()
	return capture, err
}

func (g *HostedDirectXGame) Close() error {
	if g.closed {
		return g.closeErr
	}
	g.activate()
	graphics := hostedDirectX
	ended := g.close(graphics)
	graphics.ReleaseWindow(g.backend.host.NativeWindow())
	if ended {
		hostedDirectX = nil
	}
	return g.closeErr
}

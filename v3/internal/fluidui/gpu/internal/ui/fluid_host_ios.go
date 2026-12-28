//go:build ios

package ui

import (
	"fmt"
	"image"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/color"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/metal"
)

// HostedMetalGame draws into a host-owned UIView with Metal. Every method runs on
// the UIKit main thread, where UIKit lays the view out.
type HostedMetalGame struct{ game *hostedMobileGame }

func (u *UserInterface) NewHostedMetalGame(game Game, host Host) (*HostedMetalGame, error) {
	if host == nil || host.NativeWindow() == 0 {
		return nil, fmt.Errorf("fluidui host requires a UIView")
	}
	// Refuse a second game before the view it draws in becomes this process's.
	if hostedMobile != nil {
		return nil, fmt.Errorf("fluidui hosted renderer supports one game per process on mobile")
	}
	driver, err := metal.NewGraphics(color.ColorSpaceSRGB)
	if err != nil {
		return nil, err
	}
	graphics := driver.(*metal.Graphics)
	view := host.NativeWindow()
	graphics.SetUIView(view)
	if hostTransparent(host) {
		graphics.SetTransparent(true)
	}
	u.uiView.Store(view)
	u.refreshDisplayInfo()
	g, err := u.startHostedMobile(game, host, graphics, GraphicsLibraryMetal)
	if err != nil {
		return nil, err
	}
	return &HostedMetalGame{game: g}, nil
}

// Activate selects this game. There is only one on iOS.
func (g *HostedMetalGame) Activate() {}

// Frame updates and presents the view once.
func (g *HostedMetalGame) Frame() error {
	return g.game.frame(func(HostFrame) { theUI.refreshDisplayInfo() })
}

// Capture is not available on iOS: diagnostic captures run on the desktop.
func (g *HostedMetalGame) Capture() (*image.RGBA, error) {
	return nil, fmt.Errorf("fluidui hosted capture is not available on iOS")
}

// Close drains GPU work while the view still exists.
func (g *HostedMetalGame) Close() error { return g.game.close() }

// WakeHostedFrame asks the host for a frame, on the main thread, where it is
// hosted. UIKit gives a text view's edits to the text view, not to the host, so
// a host that draws when something happens does not know that they came.
func (u *UserInterface) WakeHostedFrame() {
	if g := hostedMobile; g != nil {
		if w, ok := g.host.(interface{ WakeFrame() }); ok {
			w.WakeFrame()
		}
	}
}

func (u *UserInterface) setHostedKeyDispatchers() {
	key := func(key Key, down bool) {
		u.hostedKey(key, down)
		u.WakeHostedFrame()
	}
	u.SetKeyPressDispatcher(func(k Key) { key(k, true); key(k, false) })
	u.SetKeyEventDispatchers(func(k Key) { key(k, true) }, func(k Key) { key(k, false) })
}

func (u *UserInterface) clearHostedKeyDispatchers() {
	u.SetKeyPressDispatcher(nil)
	u.SetKeyEventDispatchers(nil, nil)
}

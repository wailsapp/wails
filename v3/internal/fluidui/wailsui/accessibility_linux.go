//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server

package wailsui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/atspi"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"log"
	"time"
)

func attachAccessibility(game gpu.Game, provider fluidui.AccessibilityProvider, host *surface) (gpu.Game, func() error, error) {
	if provider == nil {
		return game, func() error { return nil }, nil
	}
	geometry := func() atspi.Geometry {
		m := host.metrics()
		// GTK/Wayland does not expose a reliable desktop origin. Publish the
		// content-relative geometry rather than inventing screen coordinates.
		return atspi.Geometry{Width: float64(m.Width), Height: float64(m.Height), Scale: m.Scale}
	}
	adapter, err := atspi.New(atspi.Options{Name: host.options.Window.Title, Geometry: geometry(), Active: host.window.IsFocused()})
	if err != nil {
		// Accessibility buses are optional desktop services; an unavailable bus
		// should not prevent the application opening its native window.
		log.Printf("FluidUI accessibility unavailable: %v", err)
		return game, func() error { return nil }, nil
	}
	adapter.SetWake(host.schedule.wake)
	// GTK window notifications also arrive while hidden or asleep. Publish native
	// activation there instead of waiting for a GPU frame that may never run.
	host.accessibilityActive = func(active bool) { _ = adapter.SetActive(active) }
	wrapped := &accessibleGame{Game: game, bridge: adapter, scrollInterval: time.Second / 15, provider: provider, dispatch: func(f func()) {
		_ = adapter.SetGeometry(geometry())
		_ = adapter.SetActive(host.window.IsFocused())
		f()
	}}
	return wrapped, func() error {
		host.accessibilityActive = nil
		return wrapped.closeAccessibility(adapter.Close)
	}, nil
}

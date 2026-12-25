//go:build windows && !server

package wailsui

import (
	winaccess "github.com/wailsapp/wails/v3/internal/fluidui/accessibility/windows"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"log"
	"time"
)

func attachAccessibility(game gpu.Game, provider fluidui.AccessibilityProvider, host *surface) (gpu.Game, func() error, error) {
	if provider == nil {
		return game, func() error { return nil }, nil
	}
	adapter, err := winaccess.New(host.hwnd)
	if err != nil {
		// UI Automation is amd64 only so far. A window without it still has to
		// open, as it does on Linux when the desktop has no accessibility bus.
		log.Printf("FluidUI accessibility unavailable: %v", err)
		return game, func() error { return nil }, nil
	}
	adapter.SetWake(host.schedule.wake)
	wrapped := &accessibleGame{Game: game, bridge: adapter, scrollInterval: time.Second / 15, provider: provider, dispatch: func(f func()) { f() }}
	return wrapped, func() error { return wrapped.closeAccessibility(adapter.Close) }, nil
}

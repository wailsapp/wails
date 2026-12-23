//go:build darwin && !ios

package wailsui

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/macos"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func attachAccessibility(game gpu.Game, provider fluidui.AccessibilityProvider, host *surface) (gpu.Game, func() error, error) {
	if provider == nil {
		return game, func() error { return nil }, nil
	}
	adapter, err := macos.New(uintptr(host.view))
	if err != nil {
		return nil, nil, err
	}
	host.accessibility = adapter
	close := func() error { host.accessibility = nil; return adapter.Close() }
	adapter.SetWake(host.schedule.wake)
	wrapped := &accessibleGame{Game: game, bridge: adapter, provider: provider, dispatch: host.Dispatch}
	return wrapped, func() error { return wrapped.closeAccessibility(close) }, nil
}

// AppKit asks its first responder to resolve the focused semantic descendant.
func accessibilityFocusedUIElement(self objc.ID, cmd objc.SEL) objc.ID {
	if s := viewSurface(self); s != nil && s.accessibility != nil {
		if element, err := s.accessibility.FocusedElement(); err == nil && element != 0 {
			return objc.ID(element)
		}
	}
	return objc.SendSuper[objc.ID](self, cmd)
}

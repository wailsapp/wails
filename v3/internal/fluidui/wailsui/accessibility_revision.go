//go:build (windows && !server) || darwin || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview) || (android && cgo)

package wailsui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func accessibilitySnapshotVersion(game gpu.Game, provider fluidui.AccessibilityProvider) (uint64, bool) {
	if source, ok := game.(interface {
		AccessibilitySnapshotVersion(fluidui.AccessibilityProvider) (uint64, bool)
	}); ok {
		return source.AccessibilitySnapshotVersion(provider)
	}
	return 0, false
}

func (g *accessibleGame) AccessibilitySnapshotVersion(provider fluidui.AccessibilityProvider) (uint64, bool) {
	return accessibilitySnapshotVersion(g.Game, provider)
}
func (g *webviewGame) AccessibilitySnapshotVersion(provider fluidui.AccessibilityProvider) (uint64, bool) {
	return accessibilitySnapshotVersion(g.Game, provider)
}

func (g *accessibleGame) Invalidate() {
	g.published = false
	if target, ok := g.Game.(interface{ Invalidate() }); ok {
		target.Invalidate()
	}
}
func (g *webviewGame) Invalidate() {
	if target, ok := g.Game.(interface{ Invalidate() }); ok {
		target.Invalidate()
	}
}

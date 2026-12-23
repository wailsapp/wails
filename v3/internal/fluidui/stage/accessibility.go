package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// AccessibilityAdapter publishes detached semantics and queues native requests
// for the UI goroutine. The host creates and attaches the native adapter, updates
// its window geometry, and closes it before destroying the native window.
// Adapters with OS thread requirements must marshal Publish appropriately.
type AccessibilityAdapter interface {
	Publish([]fluidui.AccessibilityNode) error
	DrainActions(fluidui.AccessibilityProvider) int
}

func (g *Stage) drainAccessibility() error {
	if err := g.accessibilityPublication.invocations.Begin(g.UI, g.Accessibility); err != nil {
		return err
	}
	if g.Accessibility != nil && g.Accessibility.DrainActions(g.UI) > 0 {
		g.Invalidate()
	}
	return nil
}

func (g *Stage) settleUpdate() error {
	if g.Reactive != nil {
		g.Reactive.Flush()
	}
	if !g.frameValid {
		g.accessibilityPublication.version++
	}
	if g.Accessibility == nil {
		return nil
	}
	if err := g.prepareLayout(); err != nil {
		return err
	}
	if err := g.publishAccessibility(); err != nil {
		return fmt.Errorf("publish accessibility: %w", err)
	}
	return nil
}

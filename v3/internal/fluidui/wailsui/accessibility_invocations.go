//go:build (windows && !server) || darwin || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview) || (android && cgo)

package wailsui

import "github.com/wailsapp/wails/v3/pkg/fluidui"

func (g *accessibleGame) consumesInvocations() bool {
	_, ok := g.bridge.(interface {
		PublishInvocations([]fluidui.AccessibilityInvocation) error
	})
	return ok
}
func (g *accessibleGame) beginInvocations() error {
	// Other native adapters do not consume this optional stream. Avoid a second
	// geometry dispatch and journal capture for their unchanged publication path.
	if !g.consumesInvocations() {
		return nil
	}
	begin := g.invocations.PrepareBegin(g.provider, g.bridge)
	var err error
	g.dispatch(func() { err = begin() })
	return err
}
func (g *accessibleGame) captureInvocations() func() error {
	if !g.consumesInvocations() {
		return nil
	}
	return g.invocations.PreparePublish(g.provider, g.bridge)
}

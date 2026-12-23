package gpudraw

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// SynchronousDrawingScopes accepts this backend alone, so promoted methods on
// wrappers do not silently promise synchronous lifetime for overridden scopes.
func (b *Backend) SynchronousDrawingScopes(backend uihost.Backend[fluidui.Rect]) bool {
	return backend == b
}

package window

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// sharedFontCache is shared by every FluidUI window in the process. It stores
// weak references to immutable fallback font tables, so sharing it does not
// extend font lifetimes beyond the renderers that use them.
var sharedFontCache = &gpudraw.FontCache{}

// fontHandoff keeps cached fallback tables alive between closing an old
// renderer and painting its replacement. It belongs to the render thread.
type fontHandoff struct {
	retain  func() func()
	pending func()
}

func (h *fontHandoff) create(factory func() (*fluidui.Renderer, error)) (*fluidui.Renderer, error) {
	release := h.retain()
	renderer, err := factory()
	if err != nil {
		release()
		return renderer, err
	}
	// A second replacement can arrive before either renderer paints. Acquire
	// its lease before dropping the previous one so there is no GC gap.
	h.release()
	h.pending = release
	return renderer, nil
}

func (h *fontHandoff) release() {
	if h.pending != nil {
		h.pending()
		h.pending = nil
	}
}

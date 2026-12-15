package main

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// fontHandoff keeps lazy fallback tables alive between closing the old renderer
// and painting its replacement. It belongs to the game's UI goroutine.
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

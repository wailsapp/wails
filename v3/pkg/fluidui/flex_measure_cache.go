package fluidui

import "sync"

var flexMeasureCaches = sync.Pool{New: func() any { return make(map[flexMeasureKey]ElementSize) }}

// Drop oversized maps instead of pooling the high-water mark of a large tree.
func releaseFlexMeasureCache(cache map[flexMeasureKey]ElementSize) {
	if len(cache) <= 4096 {
		clear(cache)
		flexMeasureCaches.Put(cache)
	}
}

// Flex subtree sizes are shared during the layout tree walk, or one standalone
// natural-size query. The cache expires before post-layout callbacks and never
// survives into the next layout. Leaf components are still measured directly
// at their final allocation, preserving their cached paint geometry.
type flexMeasureKey struct {
	widget        *Widget
	width, height float64
}

func (ui *UI) measuredFlex(w *Widget, width, height float64) (float64, float64) {
	if ui.flexMeasureCache == nil {
		ui.flexMeasureCache = make(map[flexMeasureKey]ElementSize)
		defer func() { ui.flexMeasureCache = nil }()
	}
	key := flexMeasureKey{w, width, height}
	if size, ok := ui.flexMeasureCache[key]; ok {
		return size.Width, size.Height
	}
	x, y := ui.intrinsicFlex(w, width, height)
	ui.flexMeasureCache[key] = ElementSize{x, y}
	return x, y
}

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
	offered := height
	height = ui.flexMeasureHeight(w, height) // layout_height_free.go
	key := flexMeasureKey{w, width, height}
	size, ok := ui.flexMeasureCache[key]
	if !ok {
		size.Width, size.Height = ui.intrinsicFlex(w, width, height)
		ui.flexMeasureCache[key] = size
	}
	if verifyHeightFree && height != offered {
		ui.verifyHeightFreeMeasure(w, width, offered, size.Width, size.Height)
	}
	return size.Width, size.Height
}

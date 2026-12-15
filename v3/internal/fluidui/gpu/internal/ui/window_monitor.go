//go:build !android && !ios && !js

package ui

import "image"

// Prefer the display containing most of a window when the platform cannot
// identify its presentation display. Keep the previous choice at an exact tie
// so a window straddling two refresh rates does not alternate between them.
func (m *monitors) monitorFromWindowBounds(bounds image.Rectangle, previous *Monitor) *Monitor {
	m.mu.Lock()
	defer m.mu.Unlock()
	var selected *Monitor
	var largest int64
	for _, monitor := range m.monitors {
		overlap := bounds.Intersect(monitor.boundsInGLFWPixels)
		area := int64(overlap.Dx()) * int64(overlap.Dy())
		if area > largest || area > 0 && area == largest && monitor == previous {
			selected, largest = monitor, area
		}
	}
	return selected
}

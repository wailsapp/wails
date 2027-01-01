//go:build linux && gtk3 && !android && !server

package application

func (w *linuxWebviewWindow) zoomIn() {
	w.setZoom(w.getZoom() * zoomInFactor)
}

func (w *linuxWebviewWindow) zoomOut() {
	w.setZoom(w.getZoom() * (1.0 / zoomInFactor))
}

// unregisterMenuItemAccelerator does nothing on GTK3: each item's accelerator
// is a closure on the item widget, which GTK disconnects when the menu bar
// holding the item is destroyed (windowDetachMenuBar).
func unregisterMenuItemAccelerator(_ uint) {}

// screenWorkArea is not determined on GTK3, which leaves tray windows positioned
// against the full monitor.
func screenWorkArea() (area Rect, rootWidth int, ok bool) {
	return Rect{}, 0, false
}

func setWindowMenuActions(window pointer, enabled bool) {
	if enabled {
		windowAddMenuAccelGroup(window)
	} else {
		windowRemoveMenuAccelGroup(window)
	}
}

// NewCalloc creates a new allocator. Returns a pointer so the allocation
// pool is shared across calls without copying.
func NewCalloc() *Calloc {
	return &Calloc{}
}

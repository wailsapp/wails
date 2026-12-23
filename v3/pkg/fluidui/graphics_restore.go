package fluidui

// GraphicsResourceInvalidator discards cached GPU-derived pixels after the
// graphics device has recreated its resources. Source uploads remain available.
type GraphicsResourceInvalidator interface {
	InvalidateGraphicsResources()
}

// InvalidateGraphicsResources rebuilds derived layers and backend raster caches
// without changing the widget tree, editing state, fonts or application theme.
// Hosts call it on the rendering goroutine before the first recovered frame.
func (r *Renderer) InvalidateGraphicsResources() {
	for _, layer := range r.layers {
		layer.Close()
	}
	r.layers = nil
	r.motionGPU = motionGPUCache{}
	if backend, ok := r.gpu.(GraphicsResourceInvalidator); ok {
		backend.InvalidateGraphicsResources()
	}
}

package fluidui

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

type gpuBackend = uihost.Backend[Rect]

// gpuSynchronousScopes optionally permits reuse of transient paint snapshots.
// True promises all scopes of the queried backend finish before returning and
// never retain callbacks, including optional composition/transform/text scopes.
// Accept only the exact backend instance covered by that promise: an embedded
// method must not accidentally opt an overriding wrapper in.
type gpuSynchronousScopes interface {
	SynchronousDrawingScopes(backend gpuBackend) bool
}

// gpuBackendResizer optionally retains backend resources when its physical
// viewport changes. An error must leave the existing viewport usable.
type gpuBackendResizer interface {
	Resize(width, height int) error
}

// Resize changes a GPU renderer's physical dimensions, preserving its scale,
// theme and retained layers. Call between frames, then redraw before presenting.
// CPU reference renderers and GPU backends without resize support return errors.
func (r *Renderer) Resize(width, height int) error {
	if r == nil || r.gpu == nil {
		return fmt.Errorf("resize requires an open GPU renderer")
	}
	if width <= 0 || height <= 0 || width > 16384 || height > 16384 || int64(width)*int64(height) > 32*1024*1024 {
		return fmt.Errorf("invalid GPU renderer dimensions")
	}
	backend, ok := r.gpu.(gpuBackendResizer)
	if !ok {
		return fmt.Errorf("GPU backend does not support retained resize")
	}
	if width == r.width && height == r.height {
		return nil
	}
	if err := backend.Resize(width, height); err != nil {
		return err
	}
	r.width, r.height = width, height
	return nil
}

// newGPURenderer keeps the widget API independent of the GPU window adapter.
// Ownership of backend transfers to the renderer only on success.
func newGPURenderer(width, height int, scale float64, theme Theme, backend gpuBackend) (*Renderer, error) {
	if backend == nil || width <= 0 || height <= 0 || width > 16384 || height > 16384 || !finite(scale) || scale <= 0 {
		return nil, fmt.Errorf("GPU renderer requires a backend and valid dimensions/scale")
	}
	if err := theme.Validate(); err != nil {
		return nil, err
	}
	return &Renderer{gpu: backend, width: width, height: height, scale: scale, Theme: theme, Font: "Inter"}, nil
}

// GPU reports whether all painting uses the GPU backend. Image deliberately
// refuses GPU readback; use the backend's render target for presentation.
func (r *Renderer) GPU() bool { return r != nil && r.gpu != nil }

// withGPU paints external GPU content within the current clipping and opacity
// state. The callback borrows the backend; it must not close or retain it.
func (r *Renderer) withGPU(paint func(gpuBackend) error) error {
	if r == nil || r.gpu == nil || paint == nil {
		return fmt.Errorf("external GPU painting requires an open GPU renderer and callback")
	}
	return paint(r.gpu)
}

func (r *Renderer) Flush() {
	if r.gpu != nil {
		r.gpu.Flush()
	}
}

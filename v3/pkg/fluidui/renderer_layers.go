package fluidui

import (
	"fmt"
	"math"
)

// layer retains a small, named set of render targets. Dimensions are physical
// pixels; drawing into the returned renderer uses the parent's logical scale.
// Matching dimensions reuse the same storage. GPU backends with retained resize
// support reuse a layer across dimension changes; other backends replace it.
// Closing the parent closes every layer it owns.
func (r *Renderer) layer(name string, width, height int) (*Renderer, error) {
	if !r.open() {
		return nil, fmt.Errorf("layer requires an open renderer")
	}
	if name == "" || width <= 0 || height <= 0 || width > 16384 || height > 16384 {
		return nil, fmt.Errorf("invalid layer name or dimensions")
	}
	previous := r.layers[name]
	if previous != nil && previous.open() && previous.width == width && previous.height == height {
		previous.Theme, previous.Font, previous.textScale = r.Theme, r.Font, r.textScale
		return previous, nil
	}
	if previous == nil && len(r.layers) >= 8 {
		return nil, fmt.Errorf("renderer layer limit reached")
	}
	if previous != nil && previous.open() {
		if _, ok := previous.gpu.(gpuBackendResizer); ok {
			// Finish sampling the old view before its backing storage changes.
			r.Flush()
			if err := previous.Resize(width, height); err != nil {
				return nil, err
			}
			previous.Theme, previous.Font, previous.textScale = r.Theme, r.Font, r.textScale
			return previous, nil
		}
	}
	var next *Renderer
	var err error
	if r.gpu != nil {
		backend, createErr := r.gpu.NewLayer(width, height)
		if createErr != nil {
			return nil, createErr
		}
		next, err = newGPURenderer(width, height, r.scale, r.Theme, backend)
		if err != nil {
			backend.Close()
			return nil, err
		}
		next.Font = r.Font
	} else if r.skia != nil {
		surface, createErr := r.skia.NewSibling(width, height)
		if createErr != nil {
			return nil, createErr
		}
		if err = surface.FontReady(r.fontFile); err != nil {
			surface.Close()
			return nil, err
		}
		surface.Scale(r.scale)
		next = &Renderer{skia: surface, fontFile: r.fontFile, width: width, height: height, scale: r.scale, Theme: r.Theme, Font: r.Font, skin: r.skin}
		next.updatePalette()
	} else {
		next, err = NewRenderer(width, height, r.scale, r.Theme)
		if err != nil {
			return nil, err
		}
		next.Font = r.Font
	}
	if previous != nil {
		// Submit any queued sampling before disposing its source target.
		r.Flush()
		previous.Close()
	}
	if r.layers == nil {
		r.layers = make(map[string]*Renderer)
	}
	next.textScale = r.textScale
	r.layers[name] = next
	return next, nil
}

func (r *Renderer) open() bool {
	return r != nil && (r.gpu != nil || r.skia != nil || r.context != 0)
}

// drawLayer samples an existing native surface with bilinear filtering. It does
// not read back, duplicate, or rerender the source's pixels.
func (r *Renderer) drawLayer(bounds Rect, layer *Renderer, fit ImageFit, radius float64) error {
	if !r.open() || !layer.open() {
		return fmt.Errorf("layer draw requires open renderers")
	}
	if r == layer || (r.gpu != nil) != (layer.gpu != nil) || (r.skia != nil) != (layer.skia != nil) {
		return fmt.Errorf("layer draw requires distinct renderers with matching backends")
	}
	for _, value := range [...]float64{bounds.X, bounds.Y, bounds.W, bounds.H, bounds.X + bounds.W, bounds.Y + bounds.H, radius} {
		if !finite(value) || math.Abs(value) > math.MaxFloat32 {
			return fmt.Errorf("layer bounds and radius must be finite")
		}
	}
	if bounds.W <= 0 || bounds.H <= 0 {
		return nil
	}
	source, destination, err := bitmapRects(bounds, layer.width, layer.height, fit)
	if err != nil {
		return err
	}
	for _, value := range [...]float64{destination.X, destination.Y, destination.W, destination.H, destination.X + destination.W, destination.Y + destination.H} {
		if !finite(value) || math.Abs(value) > math.MaxFloat32 {
			return fmt.Errorf("fitted layer bounds exceed the native coordinate range")
		}
	}
	r.clip(bounds, math.Max(0, radius), func() {
		if r.gpu != nil {
			err = r.gpu.DrawLayer(layer.gpu, source, destination)
			return
		}
		if r.skia != nil {
			err = r.skia.DrawSurface(layer.skia, skiaBox(source), skiaBox(destination))
			return
		}
		r.clip(destination, 0, func() {
			native.c.Translate(r.context, destination.X, destination.Y)
			native.c.Scale(r.context, destination.W/source.W, destination.H/source.H)
			native.c.SourceSurface(r.context, layer.surface, -source.X, -source.Y)
			pattern := native.c.GetSource(r.context)
			native.c.PatternFilter(pattern, 4) // CAIRO_FILTER_BILINEAR.
			native.c.PatternExtend(pattern, 3) // CAIRO_EXTEND_PAD.
			native.c.Paint(r.context)
		})
	})
	return err
}

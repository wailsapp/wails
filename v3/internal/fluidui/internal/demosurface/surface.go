// Package demosurface manages the native demos' density-aware GPU targets.
package demosurface

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Surface retains caches during ordinary resizes and replaces the renderer on
// density changes. Its owning stage.Stage retires the previous renderer.
type Surface struct {
	Options  gpudraw.Options
	Theme    fluidui.Theme
	Backend  *gpudraw.Backend
	Renderer *fluidui.Renderer
	scale    float64
}

// Rebuild makes the next Resize create a new backend from the current Options,
// for example after fallback fonts arrive. The theme and text settings carry over.
func (s *Surface) Rebuild() { s.scale = 0 }

func (s *Surface) Resize(width, height int, scale float64) (*fluidui.Renderer, error) {
	// Round up so fractional display densities never clip the final pixel.
	w, h := int(math.Ceil(float64(width)*scale)), int(math.Ceil(float64(height)*scale))
	if s.Renderer != nil && scale == s.scale {
		if err := s.Renderer.Resize(w, h); err != nil {
			return nil, err
		}
		return s.Renderer, nil
	}
	theme := s.Theme
	if s.Renderer != nil {
		theme = s.Renderer.Theme
	}
	backend, err := gpudraw.NewWithOptions(w, h, scale, s.Options)
	if err != nil {
		return nil, err
	}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, w, h, scale, theme, backend)
	if err != nil {
		backend.Close()
		return nil, err
	}
	if s.Renderer != nil {
		renderer.Font = s.Renderer.Font
		_ = renderer.SetTextScale(s.Renderer.TextScale())
	}
	s.Backend, s.Renderer, s.scale = backend, renderer, scale
	return renderer, nil
}

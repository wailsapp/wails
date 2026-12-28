package stage

import (
	"math"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

// DefaultRenderScale selects the current monitor's density, limited to 0.5–2
// to bound render-target allocations. A missing monitor uses 1. Call before
// RunGame or from the game loop. Applications may expose a fixed scale override.
func DefaultRenderScale() float64 {
	return validRenderScale(displayScale(), 1)
}

func displayScale() float64 {
	if monitor := gpu.Monitor(); monitor != nil {
		return monitor.DeviceScaleFactor()
	}
	return 0
}

func validRenderScale(scale, fallback float64) float64 {
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return fallback
	}
	return min(2, max(.5, scale))
}

func (g *Stage) targetRenderScale() float64 {
	fallback := g.renderScale
	if fallback == 0 {
		fallback = 1
	}
	if g.RenderScale != 0 {
		return validRenderScale(g.RenderScale, fallback)
	}
	read := g.DeviceScaleFactor
	if read == nil {
		read = g.monitorScale
	}
	if read == nil {
		read = displayScale
	}
	return validRenderScale(read(), fallback)
}

// scaleState is the density the renderer draws at and where it comes from.
type scaleState struct {
	renderScale    float64
	monitorScale   func() float64
	windowAnchored bool
	retryAnchorAt  time.Time
}

package gpu

import "github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"

// GraphicsContextGeneration increments after WebGL restoration. Uploaded image
// pixels and shader programs are restored automatically. Applications must
// redraw GPU-derived render targets and invalidate raster caches on a change.
// Read it on the game's update/draw goroutine. Native hosts return zero.
func GraphicsContextGeneration() uint64 { return ui.Get().GraphicsContextGeneration() }

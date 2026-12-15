package stage

import "github.com/wailsapp/wails/v3/internal/fluidui/gpu"

func (g *Stage) restoreGraphicsResources() error {
	generation := gpu.GraphicsContextGeneration()
	if g.graphicsGeneration == generation {
		return nil
	}
	g.graphicsGeneration = generation
	if g.Renderer != nil {
		g.Renderer.InvalidateGraphicsResources()
	}
	g.partialBase = false
	g.Invalidate()
	if g.OnGraphicsRestored != nil {
		return g.OnGraphicsRestored()
	}
	return nil
}

package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
)

type resizeRequest struct {
	width, height int
	scale         float64
	pending       bool
}

// RebuildRenderer asks the next frame to call ResizeRenderer or
// ResizeRendererWithScale even though the size is unchanged, and to lay out
// again. Use it after changing what the callback builds, such as the renderer's
// fonts. Call it on the UI update goroutine.
func (g *Stage) RebuildRenderer() {
	g.rebuild = true
	g.Invalidate()
}

// Keep only the latest requested dimensions; no timer or background jobs queue up.
func (g *Stage) queueResize(width, height int) {
	if g.renderScale == 0 && g.Renderer != nil {
		g.renderScale = validRenderScale(g.Renderer.Scale(), 1)
	}
	if g.ResizeRendererWithScale != nil && g.RenderScale != 0 && (g.RenderScale < 0 || math.IsNaN(g.RenderScale) || math.IsInf(g.RenderScale, 0)) {
		g.layoutError = fmt.Errorf("invalid render scale %g", g.RenderScale)
		return
	}
	g.resize = resizeRequest{width: width, height: height, pending: width != g.Width || height != g.Height || g.rebuild}
	if g.ResizeRendererWithScale != nil {
		g.resize.scale = g.targetRenderScale()
		g.resize.pending = g.resize.pending || g.resize.scale != g.renderScale
	}
}

func (g *Stage) layout(outsideWidth, outsideHeight int) (int, int) {
	width, height := g.Width, g.Height
	if g.ResizeRenderer != nil || g.ResizeRendererWithScale != nil {
		width, height = max(1, outsideWidth), max(1, outsideHeight)
		g.queueResize(width, height)
	} else {
		g.resize = resizeRequest{}
	}
	// Continuous applications may mutate public widgets between frames. Static
	// applications explicitly invalidate, avoiding any layout on unchanged frames.
	if !g.OnDemand && !g.PaintOnDemand {
		g.layoutReady = false
	}
	if g.layoutError == nil {
		g.layoutError = g.flushResize()
	}
	if g.layoutError == nil {
		g.layoutError = g.prepareLayout()
	}
	return width, height
}

func (g *Stage) flushResize() error {
	request := g.resize
	if !request.pending || g.ResizeRenderer == nil && g.ResizeRendererWithScale == nil {
		return nil
	}
	var renderer *fluidui.Renderer
	var err error
	if g.ResizeRendererWithScale != nil {
		renderer, err = g.ResizeRendererWithScale(request.width, request.height, request.scale)
	} else {
		renderer, err = g.ResizeRenderer(request.width, request.height)
	}
	if err != nil {
		return err
	}
	if renderer == nil {
		return fmt.Errorf("resize renderer returned a nil surface")
	}
	if g.ResizeRendererWithScale != nil && renderer.Scale() != request.scale {
		if renderer != g.Renderer {
			renderer.Close()
		}
		return fmt.Errorf("resize renderer scale %g does not match requested %g", renderer.Scale(), request.scale)
	}
	old := g.Renderer
	g.Renderer, g.Width, g.Height = renderer, request.width, request.height
	g.renderScale = request.scale
	g.rebuild = false
	g.resize = resizeRequest{}
	g.Invalidate()
	// prepareLayout refreshes pointer hit tests. Keep the last logical pointer
	// position so a stationary pointer does not invalidate the new layout again.
	if old != nil && old != renderer {
		old.Close()
	}
	if g.UI != nil {
		g.UI.SetRendererMeasurer(renderer)
		g.UI.MeasureTextBaseline = renderer.MeasureTextBaseline
	}
	return g.prepareLayout()
}

func (g *Stage) prepareLayout() error {
	if g.layoutReady || g.UI == nil {
		return nil
	}
	if g.UI.MeasureWidget == nil && g.Renderer != nil {
		g.UI.SetRendererMeasurer(g.Renderer)
	}
	if g.UI.MeasureTextBaseline == nil && g.Renderer != nil {
		g.UI.MeasureTextBaseline = g.Renderer.MeasureTextBaseline
	}
	revision := g.invalidations
	if err := g.UI.Layout(fluidui.Rect{W: float64(g.Width), H: float64(g.Height)}); err != nil {
		return err
	}
	g.layoutReady = revision == g.invalidations
	g.pointerLayoutReady = false
	return nil
}

// InvalidatePaint requests painting on the next frame and leaves the layout as it is: for a
// change that only draws (the pixels of an application surface). Call it on the UI update
// goroutine, from Tick or after programmatic changes when OnDemand is enabled.
func (g *Stage) InvalidatePaint() {
	g.invalidations++
	g.frameValid = false
}

// Invalidate requests layout and painting on the next frame. Call it on the UI
// update goroutine after programmatic changes when OnDemand is enabled.
func (g *Stage) Invalidate() {
	g.invalidations++
	g.frameValid = false
	g.layoutReady = false
	g.fullPending = true
}

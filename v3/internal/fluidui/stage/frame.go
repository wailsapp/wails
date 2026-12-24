package stage

import (
	"context"
	"fmt"
	"image"
	"runtime/trace"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gputarget"
)

func (g *Stage) submitFrame() error {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.submit").End()
	}
	if g.GPUFrame == nil {
		return fmt.Errorf("GPU frame provider is required")
	}
	target := g.GPUFrame()
	if target == nil {
		return fmt.Errorf("GPU renderer returned no frame")
	}
	if g.PresentTarget {
		g.texture, g.frameSize = target, image.Pt(g.Width, g.Height)
		if g.Renderer != nil {
			g.frameScale = g.Renderer.Scale()
		}
		return nil
	}
	bounds := target.Bounds()
	if !gputarget.ValidSize(bounds.Dx(), bounds.Dy()) || g.Width <= 0 || g.Height <= 0 {
		return fmt.Errorf("GPU renderer returned invalid frame dimensions")
	}
	var previous image.Point
	if g.frameBacking != nil {
		previous = g.frameBacking.Bounds().Size()
	}
	size := gputarget.Capacity(bounds.Dx(), bounds.Dy(), previous)
	backing := g.frameBacking
	if size != previous {
		// This is already a reusable, bucketed render target. Packing it
		// into an atlas would round both axes up again and pin the page.
		backing = gpu.NewImageWithOptions(image.Rectangle{Max: size}, &gpu.NewImageOptions{Unmanaged: true})
	}
	frame := backing.SubImage(image.Rect(0, 0, bounds.Dx(), bounds.Dy())).(*gpu.Image)
	// Copy on the GPU after all drawing commands. Copy blending also replaces
	// transparent pixels, so a new frame cannot retain stale opaque content.
	// A retained frame drawn in part changed only its regions of the copy before.
	if regions, ok := g.copyRegions(backing, frame); ok {
		for _, r := range regions {
			part := r.Intersect(bounds)
			if part.Empty() {
				continue
			}
			op := &gpu.DrawImageOptions{Blend: gpu.BlendCopy}
			op.GeoM.Translate(float64(part.Min.X-bounds.Min.X), float64(part.Min.Y-bounds.Min.Y))
			frame.DrawImage(target.SubImage(part).(*gpu.Image), op)
		}
	} else {
		frame.DrawImage(target, &gpu.DrawImageOptions{Blend: gpu.BlendCopy})
	}
	g.copied = frame.Bounds().Size()
	if g.frameBacking != nil && backing != g.frameBacking {
		g.frameBacking.Dispose()
	}
	g.frameBacking, g.texture = backing, frame
	g.frameSize = image.Pt(g.Width, g.Height)
	if g.Renderer != nil {
		g.frameScale = g.Renderer.Scale()
	}
	return nil
}

// Close releases the retained GPU frame and the current renderer. Call it after
// RunGame returns, on the same goroutine that owns the game.
func (g *Stage) Close() {
	g.closeOrderedInput()
	if g.touchSync.busy {
		g.touchSync.closed, g.touchSync.closePending = true, true
		if g.touchSync.dispose != nil {
			g.touchSync.dispose()
			g.touchSync.dispose = nil
		}
		return
	}
	g.touchSync.busy = true
	defer g.leaveTouchOperation()
	g.touchSync.closed = true
	if g.touchSync.dispose != nil {
		g.touchSync.dispose()
		g.touchSync.dispose = nil
	}

	g.accessibilityPublication = accessibilityPublication{}
	g.Preferences.close()
	g.activePreferences.close()
	g.endTextInput(false)
	g.textInput = nil
	if g.Reactive != nil {
		g.Reactive.Dispose()
	}
	if g.frameBacking != nil {
		g.frameBacking.Dispose()
		g.frameBacking, g.texture = nil, nil
	}
	if g.Renderer != nil {
		g.Renderer.Close()
	}
	g.frameValid, g.partialBase = false, false
}

// copyRegions reports the parts of the frame to copy when the retained frame was drawn in part
// on the picture the copy already holds: false, copy all of it.
func (g *Stage) copyRegions(backing, frame *gpu.Image) ([]image.Rectangle, bool) {
	if !g.retainedPartial || backing != g.frameBacking || frame.Bounds().Size() != g.copied {
		return nil, false
	}
	return g.retainedRegions, true
}

// frameState is what Stage keeps of the frames it has drawn: the copy it presents, its size and density, and how many it drew.
type frameState struct {
	frames        int
	quiet         int // frames in a row that painted nothing
	paintedUpdate int
	texture       *gpu.Image
	frameBacking  *gpu.Image
	frameSize     image.Point
	frameScale    float64
	frameValid    bool
	frameStats    frameStats
}

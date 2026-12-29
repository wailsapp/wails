// Maintained by fluidui's Ebitengine preparation script.
//go:build darwin

package metal

import (
	"fmt"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/metal/mtl"
)

const failedFrameDrainTimeout = 250 * time.Millisecond

type failedFrameBuffer interface {
	Status() mtl.CommandBufferStatus
}

// DrainFailedFrame retires frame storage after a terminal failure. The caller
// must stop submission and call this on the render thread. This does not destroy
// images, shaders, or the view, and does not permit rendering to resume.
func (g *Graphics) DrainFailedFrame() error {
	if g.cb != (mtl.CommandBuffer{}) || g.rce != (mtl.RenderCommandEncoder{}) {
		return fmt.Errorf("metal: failed-frame drain refuses active command encoding")
	}
	var buffers []failedFrameBuffer
	for _, frame := range g.frameToCB {
		for _, cb := range frame {
			buffers = append(buffers, cb)
		}
	}
	if err := waitForFailedFrameBuffers(buffers, time.Now, time.Sleep); err != nil {
		return err
	}
	g.releaseFailedFrameStorage()
	return nil
}

func waitForFailedFrameBuffers(buffers []failedFrameBuffer, now func() time.Time, sleep func(time.Duration)) error {
	deadline := now().Add(failedFrameDrainTimeout)
	for {
		pending := false
		for _, cb := range buffers {
			switch status := cb.Status(); status {
			case mtl.CommandBufferStatusCompleted, mtl.CommandBufferStatusError:
				// Both states are terminal: the GPU no longer runs this buffer.
				// https://developer.apple.com/documentation/metal/mtlcommandbuffer/status
			case mtl.CommandBufferStatusCommitted, mtl.CommandBufferStatusScheduled:
				pending = true
			default:
				return fmt.Errorf("metal: failed-frame drain cannot retire command buffer status %d", status)
			}
		}
		if !pending {
			return nil
		}
		remaining := deadline.Sub(now())
		if remaining <= 0 {
			return fmt.Errorf("metal: failed-frame drain timed out after %s", failedFrameDrainTimeout)
		}
		sleep(min(time.Millisecond, remaining))
	}
}

// releaseFailedFrameStorage runs only after every submitted buffer is terminal.
// vb/ib alias entries in buffers or unusedBuffers and own no extra retain.
func (g *Graphics) releaseFailedFrameStorage() {
	for _, frame := range g.frameToCB {
		for _, cb := range frame {
			cb.Release()
		}
	}
	g.frameToCB = nil
	for _, frame := range g.buffers {
		for _, buffer := range frame {
			buffer.Release()
		}
	}
	g.buffers = nil
	for buffer := range g.unusedBuffers {
		buffer.Release()
	}
	g.unusedBuffers = nil
	g.vb, g.ib = mtl.Buffer{}, mtl.Buffer{}
	for _, texture := range g.tmpTextures {
		texture.Release()
	}
	g.tmpTextures = nil
}

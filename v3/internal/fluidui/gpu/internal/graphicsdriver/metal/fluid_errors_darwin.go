// Maintained by fluidui's Ebitengine preparation script.
//go:build darwin

package metal

import (
	"errors"
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/metal/mtl"
)

type commandBufferErrorSource interface {
	Status() mtl.CommandBufferStatus
	Error() error
}

// CheckGraphicsError observes native execution without waiting or submitting.
// It is render-thread-only. The first Go-owned snapshot remains stable after
// native command buffers and NSError objects are released.
func (g *Graphics) CheckGraphicsError() error {
	if g.commandBufferError == nil {
		g.commandBufferError = trackedCommandBufferError(g.frameToCB)
	}
	return g.commandBufferError
}

func trackedCommandBufferError[T commandBufferErrorSource](frames map[int64][]T) error {
	var failed T
	var oldest int64
	found := false
	for frame, buffers := range frames {
		if found && frame >= oldest {
			continue
		}
		for _, cb := range buffers {
			if cb.Status() == mtl.CommandBufferStatusError {
				failed, oldest, found = cb, frame, true
				break
			}
		}
	}
	if !found {
		return nil
	}
	return nativeCommandBufferError(failed, fmt.Sprintf("frame %d", oldest))
}

func nativeCommandBufferError(buffer commandBufferErrorSource, operation string) error {
	cause := buffer.Error()
	if cause == nil {
		cause = errors.New("command buffer reached error status without native error details")
	}
	return fmt.Errorf("metal: %s execution failed: %w", operation, cause)
}

// The local readback buffer is autoreleased by End's pool. Copy its native error
// before returning from the command, while that owner is still alive.
func (g *Graphics) checkReadbackError(buffer commandBufferErrorSource) error {
	if g.commandBufferError == nil && buffer.Status() == mtl.CommandBufferStatusError {
		g.commandBufferError = nativeCommandBufferError(buffer, "readback")
	}
	return g.commandBufferError
}

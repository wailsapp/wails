// Maintained by fluidui's Ebitengine preparation script.
package graphicscommand

import (
	"errors"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
)

// terminate requires command production to have stopped, including any enqueue
// or flush already in progress. Its callback barrier then transfers current to
// the render thread for shutdown only. It is not safe to race with a producer.
func (c *commandQueueManager) terminate(graphicsDriver graphicsdriver.Graphics) error {
	// A stopped render thread can discard Call. Preserve an already published
	// error in that case, without touching storage whose safety is unproven.
	err := c.error()
	runOnRenderThread(func() {
		c.observeGraphicsError(graphicsDriver)
		err = c.drainFailedFrame(graphicsDriver)
	}, true)
	return err
}

// observeGraphicsError runs after the callback barrier. Publishing a native
// failure does not transfer or release any current or pending queue ownership.
func (c *commandQueueManager) observeGraphicsError(graphicsDriver graphicsdriver.Graphics) {
	if c.error() != nil {
		return
	}
	checker, ok := graphicsDriver.(graphicsdriver.GraphicsErrorChecker)
	if !ok {
		return
	}
	if err := checker.CheckGraphicsError(); err != nil {
		c.failure.CompareAndSwap(nil, &commandQueueError{err: err})
	}
}

// drainFailedFrame runs only on the render thread, after the shutdown barrier.
func (c *commandQueueManager) drainFailedFrame(graphicsDriver graphicsdriver.Graphics) error {
	failure := c.error()
	if failure == nil || c.failedFrameDrained {
		return failure
	}
	drainer, ok := graphicsDriver.(graphicsdriver.FailedFrameDrainer)
	if !ok {
		return failure
	}
	if err := drainer.DrainFailedFrame(); err != nil {
		return errors.Join(failure, err)
	}

	// Successful proof permits one retirement. Detach ownership before running
	// finalizers, and never return failed or skipped queues to the reusable pool.
	pending, current := c.pending, c.current
	c.pending, c.current = nil, nil
	c.failedFrameDrained = true
	for _, q := range pending {
		q.releaseFrameResources()
	}
	if current != nil {
		current.releaseFrameResources()
	}
	return failure
}

//go:build (freebsd || linux || netbsd) && !android

package glfw

import "sync/atomic"

// Invalidation can come from the main thread; applying the interval happens
// only on the render thread. Keep the requested generation atomic and the
// applied state local to that render thread.
type swapIntervalCache struct {
	generation        atomic.Uint64
	appliedGeneration uint64
	interval          int
	valid             bool
}

func (c *swapIntervalCache) invalidate() { c.generation.Add(1) }

func (c *swapIntervalCache) apply(interval int, setter func() error) (bool, error) {
	generation := c.generation.Load()
	if c.valid && c.interval == interval && c.appliedGeneration == generation {
		return false, nil
	}
	if err := setter(); err != nil {
		return false, err
	}
	c.interval, c.appliedGeneration, c.valid = interval, generation, true
	return true, nil
}

func invalidateSwapInterval(window *Window) {
	if window != nil {
		window.platform.swapInterval.invalidate()
	}
}

func applySwapInterval(window *Window, interval int, stage string, setter func() error) error {
	changed, err := window.platform.swapInterval.apply(interval, func() error {
		defer tracePresentation(stage, window)()
		return setter()
	})
	if !changed && err == nil {
		tracePresentation(stage+"-skipped", window)()
	}
	return err
}

package ui

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicscommand"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
)

type resizeRedrawDriver struct {
	graphicsdriver.Graphics
	redraw    bool
	consumed  bool
	immediate bool
	noRedraw  bool
}

func (*resizeRedrawDriver) Begin() error         { return nil }
func (*resizeRedrawDriver) SetVsyncEnabled(bool) {}
func (*resizeRedrawDriver) NewImage(int, int) (graphicsdriver.Image, error) {
	return nil, nil
}
func (g *resizeRedrawDriver) End(mode graphicsdriver.FlushMode) error {
	g.redraw = mode == graphicsdriver.FlushModePresent && !g.noRedraw
	return nil
}
func (g *resizeRedrawDriver) ConsumeResizeRedraw() bool {
	g.consumed = true
	redraw := g.redraw
	g.redraw = false
	return redraw
}

func (g *resizeRedrawDriver) ConsumeImmediatePresent() bool {
	immediate := g.immediate
	g.immediate = false
	return immediate
}

func TestImmediateResizePresentIsPacedAtRefreshRate(t *testing.T) {
	graphicscommand.SetVsyncEnabled(true)
	defer graphicscommand.SetVsyncEnabled(false)
	graphicscommand.NewImage(1, 1, false, "")
	driver := &resizeRedrawDriver{immediate: true, noRedraw: true}
	last := time.Now()
	c := context{lastSwapBufferTime: last, vsyncIgnoredCount: 29}
	if err := c.flushCommandsAndWait(true, driver, true, 100); err != nil {
		t.Fatal(err)
	}
	if driver.immediate {
		t.Fatal("immediate present was not consumed after flushing")
	}
	if c.vsyncIgnoredCount != 0 || c.vsyncIgnored {
		t.Fatalf("immediate present counted as ignored vsync: count=%d ignored=%t", c.vsyncIgnoredCount, c.vsyncIgnored)
	}
	if got := c.lastSwapBufferTime.Sub(last); got != 10*time.Millisecond {
		t.Fatalf("immediate present paced by %v, want the 100 Hz refresh interval", got)
	}
	if time.Since(last) < 10*time.Millisecond {
		t.Fatal("immediate present did not wait for the refresh interval")
	}
	// A frame that already took longer than the refresh interval is not delayed further.
	driver.immediate = true
	c.lastSwapBufferTime = time.Now().Add(-time.Second)
	before := time.Now()
	if err := c.flushCommandsAndWait(true, driver, true, 60); err != nil {
		t.Fatal(err)
	}
	if c.lastSwapBufferTime.Before(before) || time.Since(before) > 5*time.Millisecond {
		t.Fatal("late immediate present was delayed")
	}
}

func TestDiscardedResizeFrameBypassesPresentationPacing(t *testing.T) {
	graphicscommand.SetVsyncEnabled(true)
	defer graphicscommand.SetVsyncEnabled(false)
	graphicscommand.NewImage(1, 1, false, "")
	driver := &resizeRedrawDriver{}
	deadline := time.Now().Add(20 * time.Millisecond)
	c := context{lastSwapBufferTime: deadline, vsyncIgnoredCount: 29}
	if err := c.flushCommandsAndWait(true, driver, true, 60); err != nil {
		t.Fatal(err)
	}
	if !driver.consumed || driver.redraw {
		t.Fatal("resize redraw was not consumed after flushing")
	}
	if c.vsyncIgnoredCount != 0 || c.vsyncIgnored || c.lastSwapBufferTime != deadline {
		t.Fatalf("discarded frame advanced presentation pacing: count=%d ignored=%t last=%v", c.vsyncIgnoredCount, c.vsyncIgnored, c.lastSwapBufferTime)
	}
}

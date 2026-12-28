// Maintained by fluidui's Ebitengine preparation script.
//go:build darwin

package metal

import (
	"errors"
	"image"
	"os"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/cocoa"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/metal/mtl"
)

type observedCommandBuffer struct {
	status     mtl.CommandBufferStatus
	detail     *mtl.CommandBufferError
	errorCalls int
	released   bool
}

func (b *observedCommandBuffer) Status() mtl.CommandBufferStatus { return b.status }

func (b *observedCommandBuffer) Error() error {
	if b.released {
		panic("metadata read after native owner release")
	}
	b.errorCalls++
	if b.detail == nil {
		return nil
	}
	copy := *b.detail
	return &copy
}

func TestMetalCommandBufferHealthyStatuses(t *testing.T) {
	for _, status := range []mtl.CommandBufferStatus{
		mtl.CommandBufferStatusNotEnqueued, mtl.CommandBufferStatusEnqueued,
		mtl.CommandBufferStatusCommitted, mtl.CommandBufferStatusScheduled,
		mtl.CommandBufferStatusCompleted,
	} {
		buffer := &observedCommandBuffer{status: status}
		if err := trackedCommandBufferError(map[int64][]*observedCommandBuffer{0: {buffer}}); err != nil {
			t.Errorf("status %d produced error: %v", status, err)
		}
		if buffer.errorCalls != 0 {
			t.Errorf("status %d queried native error metadata", status)
		}
	}
}

func TestMetalCommandBufferTracksOldestFailedFrame(t *testing.T) {
	older := &observedCommandBuffer{status: mtl.CommandBufferStatusError, detail: &mtl.CommandBufferError{Domain: "old", Code: -5, Description: "first"}}
	later := &observedCommandBuffer{status: mtl.CommandBufferStatusError, detail: &mtl.CommandBufferError{Domain: "later"}}
	completed := &observedCommandBuffer{status: mtl.CommandBufferStatusCompleted}
	frames := map[int64][]*observedCommandBuffer{12: {later}, 3: {completed, older, later}, 1: {completed}}
	for range 20 {
		err := trackedCommandBufferError(frames)
		var detail *mtl.CommandBufferError
		if !errors.As(err, &detail) || detail.Domain != "old" || detail.Code != -5 || !strings.Contains(err.Error(), "frame 3") {
			t.Fatalf("oldest retained failure = %v", err)
		}
	}
	if later.errorCalls != 0 || completed.errorCalls != 0 {
		t.Fatal("observation copied metadata from an unselected buffer")
	}
}

func TestMetalCommandBufferTransitionAndCopiedLifetime(t *testing.T) {
	buffer := &observedCommandBuffer{status: mtl.CommandBufferStatusScheduled, detail: &mtl.CommandBufferError{Domain: "test", Code: 42, Description: "original"}}
	var g Graphics
	if err := g.checkReadbackError(buffer); err != nil {
		t.Fatal(err)
	}
	buffer.status = mtl.CommandBufferStatusError
	first := g.checkReadbackError(buffer)
	if first == nil {
		t.Fatal("execution failure was not observed")
	}
	buffer.detail.Description = "mutated native storage"
	buffer.released = true
	if got := g.checkReadbackError(buffer); got != first {
		t.Fatal("first failure was replaced or re-read after release")
	}
	if got := g.CheckGraphicsError(); got != first || buffer.errorCalls != 1 {
		t.Fatal("cached failure was not stable across frame observation")
	}
	var detail *mtl.CommandBufferError
	if !errors.As(first, &detail) || detail.Description != "original" || detail.Code != 42 {
		t.Fatalf("copied metadata changed after native release: %v", first)
	}
}

func TestMetalCommandBufferMissingNativeDetails(t *testing.T) {
	buffer := &observedCommandBuffer{status: mtl.CommandBufferStatusError}
	var g Graphics
	err := g.checkReadbackError(buffer)
	if err == nil || !strings.Contains(err.Error(), "without native error details") {
		t.Fatalf("terminal Error without NSError = %v", err)
	}
	if g.checkReadbackError(buffer) != err || buffer.errorCalls != 1 {
		t.Fatal("generic failure was not retained exactly once")
	}
}

func TestMetalCommandBufferCachedFailureNative(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for offscreen Metal validation")
	}
	g, cb, _ := failedFrameNativeFixture(t)
	want := errors.New("injected already observed execution failure")
	g.commandBufferError = want
	if err := g.Begin(); err != want || g.pool.ID != 0 {
		t.Fatal("failed Begin created an autorelease pool or lost its error")
	}
	// Create the ordinary frame pool after the fixture's independent outer pool.
	// End must close CPU encoding before draining this pool, without committing.
	g.pool = cocoa.NSAutoreleasePool_new()
	if err := g.End(graphicsdriver.FlushModeEndFrame); err != want {
		t.Fatalf("failed End = %v", err)
	}
	if g.rce != (mtl.RenderCommandEncoder{}) || g.pool.ID != 0 || g.cb != cb || cb.Status() != mtl.CommandBufferStatusNotEnqueued {
		t.Fatal("failed End submitted, lost the active buffer, or retained its encoder/pool")
	}
	if err := (&Image{graphics: g}).ReadPixels(nil); err != want {
		t.Fatalf("cached-error readback attempted synchronization: %v", err)
	}
	if err := g.DrainFailedFrame(); err == nil || len(g.frameToCB) != 1 || len(g.buffers) != 1 {
		t.Fatal("shutdown accepted or released uncommitted work")
	}
}

func TestMetalCommandBufferHealthyNative(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for offscreen Metal validation")
	}
	g, cb, texture := failedFrameNativeFixture(t)
	g.cq = systemDefaultDevice.NewCommandQueue()
	t.Cleanup(g.cq.Release)
	g.pool = cocoa.NSAutoreleasePool_new()
	if err := g.End(graphicsdriver.FlushModeEndFrame); err != nil {
		t.Fatal(err)
	}
	if g.pool.ID != 0 || g.cb != (mtl.CommandBuffer{}) || g.rce != (mtl.RenderCommandEncoder{}) {
		t.Fatal("healthy End retained active frame state")
	}
	cb.WaitUntilCompleted()
	if err := g.CheckGraphicsError(); err != nil {
		t.Fatal(err)
	}
	pixels := make([]byte, 4*4*4)
	i := &Image{graphics: g, texture: texture, width: 4, height: 4}
	if err := i.ReadPixels([]graphicsdriver.PixelsArgs{{Pixels: pixels, Region: image.Rect(0, 0, 4, 4)}}); err != nil {
		t.Fatal(err)
	}
	for n := 0; n < len(pixels); n += 4 {
		if pixels[n] != 255 || pixels[n+1] != 0 || pixels[n+2] != 0 || pixels[n+3] != 255 {
			t.Fatalf("healthy observed readback pixel %d = %v", n/4, pixels[n:n+4])
		}
	}
	if err := g.DrainFailedFrame(); err != nil {
		t.Fatal(err)
	}
}

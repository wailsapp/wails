package graphicscommand

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/thread"
)

type frameResourceDriver struct {
	graphicsdriver.Graphics
	frames, presents int
	end              func(graphicsdriver.FlushMode)
	failure          error
}

func (*frameResourceDriver) Begin() error         { return nil }
func (*frameResourceDriver) SetVsyncEnabled(bool) {}
func (d *frameResourceDriver) End(mode graphicsdriver.FlushMode) error {
	if d.end != nil {
		d.end(mode)
	}
	if mode != graphicsdriver.FlushModeIntermediate {
		d.frames++
	}
	if mode == graphicsdriver.FlushModePresent {
		d.presents++
	}
	return d.failure
}

type frameResourceCommand struct{ sync bool }

func (frameResourceCommand) String() string                                         { return "frame resources test" }
func (c frameResourceCommand) NeedsSync() bool                                      { return c.sync }
func (frameResourceCommand) Exec(*commandQueue, graphicsdriver.Graphics, int) error { return nil }

type frameResourceAllocation struct {
	queue    *commandQueue
	uniforms []uint32
	value    uint32
}

func allocateFrameResource(c *commandQueueManager, value uint32, synchronous bool, finalize func()) frameResourceAllocation {
	c.enqueueCommand(frameResourceCommand{sync: synchronous})
	q := c.current
	uniforms := q.uint32sBuffer.alloc(16)
	for i := range uniforms {
		uniforms[i] = value
	}
	q.addFinalizer(finalize)
	return frameResourceAllocation{q, uniforms, value}
}

func checkFrameResourcesHeld(t *testing.T, resources []frameResourceAllocation) {
	t.Helper()
	seen := make(map[*commandQueue]bool)
	for _, resource := range resources {
		if seen[resource.queue] {
			t.Fatal("intermediate queue was reused before frame completion")
		}
		seen[resource.queue] = true
		if len(resource.queue.finalizers) != 1 || len(resource.queue.uint32sBuffer.buf) != 16 {
			t.Fatal("intermediate flush retired frame resources")
		}
		for _, value := range resource.uniforms {
			if value != resource.value {
				t.Fatal("live uniform storage was overwritten")
			}
		}
	}
}

func checkFrameResourcesRetired(t *testing.T, resources []frameResourceAllocation) {
	t.Helper()
	for _, resource := range resources {
		if len(resource.queue.finalizers) != 0 || len(resource.queue.uint32sBuffer.buf) != 0 {
			t.Fatal("completed frame still retains finalizers or allocated uniforms")
		}
		for _, finalize := range resource.queue.finalizers[:cap(resource.queue.finalizers)] {
			if finalize != nil {
				t.Fatal("retired finalizer remains reachable through slice capacity")
			}
		}
	}
}

func TestFrameResourcesManagerRetiresIntermediateQueues(t *testing.T) {
	var manager commandQueueManager
	var driver frameResourceDriver
	var finalized atomic.Int32
	const frames = 12
	for frame := range frames {
		var resources []frameResourceAllocation
		for flush := range 3 {
			resource := allocateFrameResource(&manager, uint32(frame*3+flush+1), true, func() { finalized.Add(1) })
			resources = append(resources, resource)
			if err := manager.flush(&driver, graphicsdriver.FlushModeIntermediate); err != nil {
				t.Fatal(err)
			}
			if got := finalized.Load(); got != int32(frame*3) {
				t.Fatalf("frame %d: intermediate flush finalized %d resources", frame, got)
			}
		}
		// The final queue is empty: readback can already have submitted every
		// command before the frame's presentation/completion flush.
		mode := graphicsdriver.FlushModeEndFrame
		if frame%2 != 0 {
			mode = graphicsdriver.FlushModePresent
		}
		if err := manager.flush(&driver, mode); err != nil {
			t.Fatal(err)
		}
		runOnRenderThread(func() {}, true)
		if got := finalized.Load(); got != int32((frame+1)*3) {
			t.Fatalf("frame %d: completion finalized %d resources, want %d", frame, got, (frame+1)*3)
		}
		checkFrameResourcesRetired(t, resources)
		manager.pool.m.Lock()
		// The completing queue may already be current again. An asynchronous
		// submission can need one more queue while End is still running.
		reusable := map[*commandQueue]bool{manager.current: true}
		for _, q := range manager.pool.cache {
			if reusable[q] {
				t.Error("a queue is available twice")
			}
			reusable[q] = true
		}
		if reusable[nil] || len(reusable) < 4 || len(reusable) > 5 {
			t.Errorf("unexpected reusable queues: %v", reusable)
		}
		for _, r := range resources {
			if !reusable[r.queue] {
				t.Error("intermediate queue was not returned")
			}
		}
		manager.pool.m.Unlock()
	}
	if driver.frames != frames || driver.presents != frames/2 {
		t.Fatalf("completed %d frames / %d presentations", driver.frames, driver.presents)
	}
}

func TestFrameResourcesManagerKeepsIntermediateUniforms(t *testing.T) {
	var manager commandQueueManager
	var driver frameResourceDriver
	var resources []frameResourceAllocation
	for flush := range 3 {
		resources = append(resources, allocateFrameResource(&manager, uint32(flush+1), true, func() {}))
		if err := manager.flush(&driver, graphicsdriver.FlushModeIntermediate); err != nil {
			t.Fatal(err)
		}
		checkFrameResourcesHeld(t, resources)
	}
	if err := manager.flush(&driver, graphicsdriver.FlushModeEndFrame); err != nil {
		t.Fatal(err)
	}
	runOnRenderThread(func() {}, true)
	checkFrameResourcesRetired(t, resources)
}

func frameResourceRenderThread(t *testing.T) {
	t.Helper()
	old := theRenderThread
	old.Call(func() {})
	render := thread.NewOSThread()
	theRenderThread = render
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); _ = render.Loop(ctx) }()
	t.Cleanup(func() {
		render.Call(func() {})
		cancel()
		<-done
		theRenderThread = old
	})
}

func TestFrameResourcesAsyncCompletionDoesNotReusePendingQueues(t *testing.T) {
	frameResourceRenderThread(t)
	var manager commandQueueManager
	var driver frameResourceDriver
	var finalized atomic.Int32
	var resources []frameResourceAllocation
	for flush := range 3 {
		resources = append(resources, allocateFrameResource(&manager, uint32(flush+1), false, func() { finalized.Add(1) }))
		if err := manager.flush(&driver, graphicsdriver.FlushModeIntermediate); err != nil {
			t.Fatal(err)
		}
	}
	runOnRenderThread(func() {}, true)
	checkFrameResourcesHeld(t, resources)
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	var blockOnce sync.Once
	driver.end = func(mode graphicsdriver.FlushMode) {
		if mode == graphicsdriver.FlushModeEndFrame {
			blockOnce.Do(func() { close(entered); <-release })
		}
	}
	completing := manager.current
	if err := manager.flush(&driver, graphicsdriver.FlushModeEndFrame); err != nil {
		t.Fatal(err)
	}
	<-entered
	next := allocateFrameResource(&manager, 99, false, func() { finalized.Add(1) })
	if next.queue == completing {
		t.Fatal("completing queue reused while driver.End is blocked")
	}
	checkFrameResourcesHeld(t, append(resources, next))
	if got := finalized.Load(); got != 0 {
		t.Fatalf("finalized %d resources before driver.End returned", got)
	}
	unblock()
	runOnRenderThread(func() {}, true)
	if got := finalized.Load(); got != 3 {
		t.Fatalf("completion finalized %d resources, want 3", got)
	}
	checkFrameResourcesRetired(t, resources)
	checkFrameResourcesHeld(t, []frameResourceAllocation{next})
	if err := manager.flush(&driver, graphicsdriver.FlushModeEndFrame); err != nil {
		t.Fatal(err)
	}
	runOnRenderThread(func() {}, true)
	if got := finalized.Load(); got != 4 {
		t.Fatalf("next frame finalized %d resources, want 4", got)
	}
	checkFrameResourcesRetired(t, []frameResourceAllocation{next})
}

func TestFrameResourcesFailedCompletionKeepsResources(t *testing.T) {
	var manager commandQueueManager
	var driver frameResourceDriver
	var finalized atomic.Int32
	var resources []frameResourceAllocation
	for flush := range 3 {
		resources = append(resources, allocateFrameResource(&manager, uint32(flush+1), true, func() { finalized.Add(1) }))
		if err := manager.flush(&driver, graphicsdriver.FlushModeIntermediate); err != nil {
			t.Fatal(err)
		}
	}
	resources = append(resources, allocateFrameResource(&manager, 4, true, func() { finalized.Add(1) }))
	driver.failure = errors.New("frame completion failed")
	if err := manager.flush(&driver, graphicsdriver.FlushModeEndFrame); !errors.Is(err, driver.failure) {
		t.Fatalf("completion error = %v", err)
	}
	if got := finalized.Load(); got != 0 {
		t.Fatalf("failed completion finalized %d resources", got)
	}
	checkFrameResourcesHeld(t, resources)
}

func TestCompletedQueueReusedInline(t *testing.T) {
	var manager commandQueueManager
	var driver frameResourceDriver
	first := allocateFrameResource(&manager, 1, true, func() {})
	if err := manager.flush(&driver, graphicsdriver.FlushModeEndFrame); err != nil {
		t.Fatal(err)
	}
	second := allocateFrameResource(&manager, 2, true, func() {})
	if second.queue != first.queue || &second.uniforms[0] != &first.uniforms[0] {
		t.Fatal("allocated another queue for a completed synchronous draw")
	}
	if err := manager.flush(&driver, graphicsdriver.FlushModeEndFrame); err != nil {
		t.Fatal(err)
	}
}

func TestFinalizerCanQueueNextFrame(t *testing.T) {
	var manager commandQueueManager
	var driver frameResourceDriver
	var next frameResourceAllocation
	first := allocateFrameResource(&manager, 1, true, func() {
		next = allocateFrameResource(&manager, 2, true, func() {})
	})
	if err := manager.flush(&driver, graphicsdriver.FlushModeEndFrame); err != nil {
		t.Fatal(err)
	}
	if next.queue == nil || next.queue == first.queue || manager.current != next.queue {
		t.Fatal("lost work submitted during retirement")
	}
	checkFrameResourcesHeld(t, []frameResourceAllocation{next})
	if err := manager.flush(&driver, graphicsdriver.FlushModeEndFrame); err != nil {
		t.Fatal(err)
	}
}

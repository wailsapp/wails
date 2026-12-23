// Maintained by fluidui's Ebitengine preparation script.
package graphicscommand

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/thread"
)

type frameDrainDriver struct {
	frameErrorDriver
	calls       atomic.Int32
	drainError  error
	beforeDrain func()
}

func (d *frameDrainDriver) DrainFailedFrame() error {
	d.calls.Add(1)
	if d.beforeDrain != nil {
		d.beforeDrain()
	}
	return d.drainError
}

// The four allocations model intermediate, failed, skipped, and unsubmitted
// queues. Existing frame-error tests cover their submission transitions.
func frameDrainFixture(finalized *atomic.Int32) (*commandQueueManager, []weakFrameErrorResource, error) {
	manager := &commandQueueManager{}
	resources := make([]weakFrameErrorResource, 4)
	queues := make([]*commandQueue, 4)
	for i := range resources {
		resources[i] = weakFrameErrorAllocation(manager, finalized)
		queues[i] = manager.current
		manager.current = nil
	}
	manager.current = queues[3]
	failure := errors.New("original rendering failure")
	runOnRenderThread(func() {
		manager.pending = append(manager.pending, queues[0])
		manager.quarantine(queues[1], failure)
		manager.quarantine(queues[2], failure)
	}, true)
	return manager, resources, failure
}

func checkFrameDrainHeld(t *testing.T, resources []weakFrameErrorResource, finalized *atomic.Int32) {
	t.Helper()
	for range 2 {
		runtime.GC()
	}
	for _, resource := range resources {
		q := resource.queue.Value()
		if q == nil || resource.payload.Value() == nil {
			t.Fatal("unproven drain lost ownership of live frame storage")
		}
		if len(q.finalizers) != 1 || len(q.uint32sBuffer.buf) != 16 || q.uint32sBuffer.buf[0] != 77 {
			t.Fatal("unproven drain retired or overwrote frame storage")
		}
	}
	if finalized.Load() != 0 {
		t.Fatal("unproven drain ran finalizers")
	}
}

func TestFrameDrainRetiresOnceWithoutRecoveryOrPooling(t *testing.T) {
	var finalized atomic.Int32
	manager, resources, failure := frameDrainFixture(&finalized)
	driver := &frameDrainDriver{}
	for range 2 {
		if err := manager.terminate(driver); err != failure {
			t.Fatalf("termination lost original error: %v", err)
		}
	}
	if driver.calls.Load() != 1 || finalized.Load() != 4 {
		t.Fatalf("drains=%d finalizers=%d", driver.calls.Load(), finalized.Load())
	}
	if manager.current != nil || manager.pending != nil || len(manager.pool.cache) != 0 {
		t.Fatal("successful drain retained or pooled failed queues")
	}
	manager.enqueueCommand(frameResourceCommand{})
	if manager.current != nil || manager.flush(driver, graphicsdriver.FlushModeEndFrame) != failure {
		t.Fatal("successful shutdown drain enabled rendering recovery")
	}
	for range 2 {
		runtime.GC()
	}
	for _, resource := range resources {
		if resource.queue.Value() != nil || resource.payload.Value() != nil {
			t.Fatal("retired queue or payload remains strongly owned")
		}
	}
	runtime.KeepAlive(manager)
}

func TestFrameDrainUnsupportedAndFailureRetainOwnership(t *testing.T) {
	drainFailure := errors.New("backend could not prove completion")
	for _, tc := range []struct {
		name       string
		driver     graphicsdriver.Graphics
		drainError error
	}{
		{"nil", nil, nil},
		{"unsupported", &frameResourceDriver{}, nil},
		{"failed", &frameDrainDriver{drainError: drainFailure}, drainFailure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var finalized atomic.Int32
			manager, resources, failure := frameDrainFixture(&finalized)
			current := manager.current
			err := manager.terminate(tc.driver)
			if !errors.Is(err, failure) || tc.drainError != nil && !errors.Is(err, tc.drainError) {
				t.Fatalf("lost original or drain error: %v", err)
			}
			if tc.drainError == nil && err != failure {
				t.Fatal("unsupported drain invented an error")
			}
			if manager.current != current || len(manager.pending) != 3 || manager.failedFrameDrained || len(manager.pool.cache) != 0 {
				t.Fatal("unproven drain changed queue ownership")
			}
			checkFrameDrainHeld(t, resources, &finalized)
			runtime.KeepAlive(manager)
		})
	}
}

func TestFrameDrainNoFailurePreservesSuccessPath(t *testing.T) {
	var manager commandQueueManager
	var finalized atomic.Int32
	driver := &frameDrainDriver{}
	pending := allocateFrameResource(&manager, 1, true, func() { finalized.Add(1) })
	if err := manager.flush(driver, graphicsdriver.FlushModeIntermediate); err != nil {
		t.Fatal(err)
	}
	current := allocateFrameResource(&manager, 2, true, func() { finalized.Add(1) })
	if err := manager.terminate(driver); err != nil {
		t.Fatal(err)
	}
	if driver.calls.Load() != 0 || finalized.Load() != 0 || manager.current != current.queue || len(manager.pending) != 1 {
		t.Fatal("failure-only shutdown changed successful frame lifetime")
	}
	checkFrameResourcesHeld(t, []frameResourceAllocation{pending, current})
}

func TestFrameDrainWaitsForProofBeforeRetirement(t *testing.T) {
	frameResourceRenderThread(t)
	var finalized atomic.Int32
	manager, resources, failure := frameDrainFixture(&finalized)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	driver := &frameDrainDriver{beforeDrain: func() { close(entered); <-release }}
	result := make(chan error, 1)
	go func() { result <- manager.terminate(driver) }()
	<-entered
	checkFrameDrainHeld(t, resources, &finalized)
	unblock()
	if err := <-result; err != failure {
		t.Fatalf("termination error: %v", err)
	}
	if finalized.Load() != 4 {
		t.Fatal("proven drain did not retire all resources")
	}
}

func TestFrameDrainBarrierObservesUnreportedAsyncFailure(t *testing.T) {
	frameResourceRenderThread(t)
	oldVsync := vsyncState.Swap(vsyncDisabledApplied)
	t.Cleanup(func() { vsyncState.Store(oldVsync) })
	var manager commandQueueManager
	var finalized atomic.Int32
	failure := errors.New("delayed final frame failure")
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	driver := &frameDrainDriver{}
	driver.endError = failure
	driver.beforeEnd = func(graphicsdriver.FlushMode) { close(entered); <-release }
	allocateFrameResource(&manager, 1, false, func() { finalized.Add(1) })
	if err := manager.flush(driver, graphicsdriver.FlushModeEndFrame); err != nil {
		t.Fatal(err)
	}
	<-entered
	// This is the final producer action. Termination below does not race enqueue.
	allocateFrameResource(&manager, 2, false, func() { finalized.Add(1) })
	if manager.error() != nil {
		t.Fatal("failure was published before blocked End returned")
	}
	result := make(chan error, 1)
	go func() { result <- manager.terminate(driver) }()
	if driver.calls.Load() != 0 || finalized.Load() != 0 {
		t.Fatal("drain ran before render callback completion")
	}
	unblock()
	if err := <-result; !errors.Is(err, failure) || err != manager.error() {
		t.Fatalf("termination swallowed delayed failure: %v", err)
	}
	if driver.calls.Load() != 1 || finalized.Load() != 2 {
		t.Fatal("shutdown did not drain failed and current queues")
	}
}

func TestFrameDrainStoppedThreadPreservesErrorAndOwnership(t *testing.T) {
	var finalized atomic.Int32
	manager, resources, failure := frameDrainFixture(&finalized)
	old := theRenderThread
	stopped := thread.NewNoopThread()
	_ = stopped.LoopAndStop(context.Background())
	theRenderThread = stopped
	t.Cleanup(func() { theRenderThread = old })
	driver := &frameDrainDriver{}
	if err := manager.terminate(driver); err != failure {
		t.Fatalf("discarded callback swallowed error: %v", err)
	}
	if driver.calls.Load() != 0 {
		t.Fatal("stopped thread ran drain")
	}
	checkFrameDrainHeld(t, resources, &finalized)
	runtime.KeepAlive(manager)
}

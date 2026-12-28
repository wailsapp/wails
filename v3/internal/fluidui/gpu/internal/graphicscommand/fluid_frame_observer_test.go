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

type frameObserverDriver struct {
	frameErrorDriver
	nativeError error
	checks      int
}

func (d *frameObserverDriver) CheckGraphicsError() error {
	d.checks++
	return d.nativeError
}

type frameObserverDrainer struct {
	frameObserverDriver
	drainError error
	drains     int
}

func (d *frameObserverDrainer) DrainFailedFrame() error {
	d.drains++
	return d.drainError
}

func TestFrameObserverLateErrorAfterFinalAsyncCallback(t *testing.T) {
	frameResourceRenderThread(t)
	oldVsync := vsyncState.Swap(vsyncDisabledApplied)
	t.Cleanup(func() { vsyncState.Store(oldVsync) })
	var manager commandQueueManager
	var finalized atomic.Int32
	want := errors.New("native execution failed after End sampled pending")
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	driver := &frameObserverDrainer{}
	driver.beforeEnd = func(graphicsdriver.FlushMode) {
		close(entered)
		<-release
		// End itself still succeeds. The native status becomes observable only
		// after its last pending sample, before the shutdown callback barrier.
		driver.nativeError = want
	}
	manager.enqueueCommand(frameResourceCommand{})
	if err := manager.flush(driver, graphicsdriver.FlushModeEndFrame); err != nil {
		t.Fatal(err)
	}
	<-entered
	allocateFrameResource(&manager, 1, false, func() { finalized.Add(1) })
	// Production has stopped before termination transfers current ownership.
	result := make(chan error, 1)
	go func() { result <- manager.terminate(driver) }()
	if manager.error() != nil || driver.checks != 0 || driver.drains != 0 || finalized.Load() != 0 {
		t.Fatal("observation or retirement crossed the unfinished callback")
	}
	unblock()
	if err := <-result; err != want || manager.error() != want {
		t.Fatalf("late native failure lost: %v", err)
	}
	if driver.checks != 1 || driver.drains != 1 || finalized.Load() != 1 || manager.current != nil {
		t.Fatal("late failure did not enter terminal shutdown cleanup")
	}
	driver.nativeError = errors.New("later diagnostic")
	if err := manager.terminate(driver); err != want || driver.checks != 1 || driver.drains != 1 {
		t.Fatal("repeated termination replaced the first cause or repeated retirement")
	}
}

func TestFrameObserverUnprovenDrainRetainsQueues(t *testing.T) {
	for _, supported := range []bool{false, true} {
		t.Run(map[bool]string{false: "unsupported", true: "failed"}[supported], func(t *testing.T) {
			var manager commandQueueManager
			var finalized atomic.Int32
			want, drainFailure := errors.New("native execution failure"), errors.New("still in flight")
			observer := &frameObserverDrainer{drainError: drainFailure}
			pending := weakFrameErrorAllocation(&manager, &finalized)
			if err := manager.flush(observer, graphicsdriver.FlushModeIntermediate); err != nil {
				t.Fatal(err)
			}
			runOnRenderThread(func() {}, true)
			current := weakFrameErrorAllocation(&manager, &finalized)
			observer.nativeError = want
			var driver graphicsdriver.Graphics = &observer.frameObserverDriver
			if supported {
				driver = observer
			}
			err := manager.terminate(driver)
			if !errors.Is(err, want) || supported && !errors.Is(err, drainFailure) {
				t.Fatalf("missing native/drain failure: %v", err)
			}
			if manager.error() != want || manager.failedFrameDrained || len(manager.pending) != 1 || manager.current == nil {
				t.Fatal("observation changed unproven queue ownership")
			}
			checkFrameDrainHeld(t, []weakFrameErrorResource{pending, current}, &finalized)
			runtime.KeepAlive(&manager)
		})
	}
}

func TestFrameObserverNilDoesNotProvePendingWork(t *testing.T) {
	var manager commandQueueManager
	var finalized atomic.Int32
	driver := &frameObserverDrainer{}
	pending := allocateFrameResource(&manager, 1, true, func() { finalized.Add(1) })
	if err := manager.flush(driver, graphicsdriver.FlushModeIntermediate); err != nil {
		t.Fatal(err)
	}
	current := allocateFrameResource(&manager, 2, true, func() { finalized.Add(1) })
	if err := manager.terminate(driver); err != nil {
		t.Fatal(err)
	}
	if driver.checks != 1 || driver.drains != 0 || finalized.Load() != 0 || manager.failedFrameDrained {
		t.Fatal("nil status observation was treated as completion proof")
	}
	checkFrameResourcesHeld(t, []frameResourceAllocation{pending, current})
}

func TestFrameObserverExistingFailureTakesPrecedence(t *testing.T) {
	var finalized atomic.Int32
	manager, _, failure := frameDrainFixture(&finalized)
	driver := &frameObserverDrainer{}
	driver.nativeError = errors.New("secondary native error")
	if err := manager.terminate(driver); err != failure || driver.checks != 0 || driver.drains != 1 {
		t.Fatalf("native observation replaced first manager cause: %v", err)
	}
}

func TestFrameObserverStoppedThreadDoesNotInspectOrRelease(t *testing.T) {
	var manager commandQueueManager
	var finalized atomic.Int32
	resource := allocateFrameResource(&manager, 1, true, func() { finalized.Add(1) })
	driver := &frameObserverDrainer{}
	driver.nativeError = errors.New("native error cannot be read off render thread")
	old := theRenderThread
	stopped := thread.NewNoopThread()
	_ = stopped.LoopAndStop(context.Background())
	theRenderThread = stopped
	t.Cleanup(func() { theRenderThread = old })
	if err := manager.terminate(driver); err != nil {
		t.Fatal(err)
	}
	if driver.checks != 0 || driver.drains != 0 || finalized.Load() != 0 {
		t.Fatal("discarded callback ran backend work")
	}
	checkFrameResourcesHeld(t, []frameResourceAllocation{resource})
}

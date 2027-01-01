// Maintained by fluidui's Ebitengine preparation script.
package graphicscommand

import (
	"errors"
	"fmt"
	"image"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"weak"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphics"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
)

func TestFrameErrorsAsyncFailureReachesNextFlush(t *testing.T) {
	frameResourceRenderThread(t)
	var manager commandQueueManager
	want := errors.New("injected asynchronous frame completion failure")
	driver := frameResourceDriver{failure: want}
	manager.enqueueCommand(frameResourceCommand{})
	failed := manager.current
	if err := manager.flush(&driver, graphicsdriver.FlushModeEndFrame); err != nil {
		t.Fatalf("asynchronous dispatch returned before completion with %v", err)
	}
	runOnRenderThread(func() {}, true)
	if got := failed.err.Load(); got == nil || !errors.Is(got.(error), want) {
		t.Fatalf("failed queue did not store driver failure: %v", got)
	}
	driver.failure = nil
	for frame := range 3 {
		manager.enqueueCommand(frameResourceCommand{sync: true})
		if err := manager.flush(&driver, graphicsdriver.FlushModeEndFrame); !errors.Is(err, want) {
			t.Errorf("follow-up frame %d lost prior driver error: got %v", frame, err)
		}
	}
}

type frameErrorDriver struct {
	frameResourceDriver
	beginError, commandError, endError error
	begins, commands, ends, vsync      int
	beforeEnd                          func(graphicsdriver.FlushMode)
}

func (d *frameErrorDriver) Begin() error         { d.begins++; return d.beginError }
func (d *frameErrorDriver) SetVsyncEnabled(bool) { d.vsync++ }
func (d *frameErrorDriver) End(mode graphicsdriver.FlushMode) error {
	d.ends++
	if d.beforeEnd != nil {
		d.beforeEnd(mode)
	}
	return d.endError
}

type frameErrorCommand struct {
	frameResourceCommand
	driver       *frameErrorDriver
	checkingSync func()
}

func (c frameErrorCommand) NeedsSync() bool {
	if c.checkingSync != nil {
		c.checkingSync()
	}
	return c.sync
}
func (c frameErrorCommand) Exec(*commandQueue, graphicsdriver.Graphics, int) error {
	c.driver.commands++
	return c.driver.commandError
}

func TestFrameErrorsEveryFailureIsSticky(t *testing.T) {
	frameResourceRenderThread(t)
	oldVsync := vsyncState.Swap(vsyncDisabledApplied)
	t.Cleanup(func() { vsyncState.Store(oldVsync) })
	for _, synchronous := range []bool{false, true} {
		for _, mode := range []graphicsdriver.FlushMode{graphicsdriver.FlushModeIntermediate, graphicsdriver.FlushModeEndFrame, graphicsdriver.FlushModePresent} {
			for _, phase := range []string{"begin", "command", "end", "joined"} {
				t.Run(fmt.Sprintf("sync=%v/mode=%d/%s", synchronous, mode, phase), func(t *testing.T) {
					checkFrameError(t, synchronous, mode, phase)
				})
			}
		}
	}
}

func checkFrameError(t *testing.T, synchronous bool, mode graphicsdriver.FlushMode, phase string) {
	t.Helper()
	want, cleanup := errors.New("first graphics failure"), fmt.Errorf("cleanup: %w", errors.ErrUnsupported)
	driver := &frameErrorDriver{}
	switch phase {
	case "begin":
		driver.beginError = want
	case "command":
		driver.commandError = want
	case "end":
		driver.endError = want
	case "joined":
		driver.commandError, driver.endError = want, cleanup
	}
	var manager commandQueueManager
	var finalized atomic.Int32
	pending := allocateFrameResource(&manager, 1, true, func() { finalized.Add(1) })
	if err := manager.flush(&frameResourceDriver{}, graphicsdriver.FlushModeIntermediate); err != nil {
		t.Fatal(err)
	}
	failed := allocateFrameResource(&manager, 2, false, func() { finalized.Add(1) })
	manager.enqueueCommand(frameErrorCommand{frameResourceCommand: frameResourceCommand{sync: synchronous}, driver: driver})
	err := manager.flush(driver, mode)
	if synchronous && !errors.Is(err, want) || !synchronous && err != nil {
		t.Fatalf("dispatch error = %v", err)
	}
	runOnRenderThread(func() {}, true)
	first := manager.error()
	if !errors.Is(first, want) || phase == "joined" && !errors.Is(first, cleanup) {
		t.Fatalf("stored error = %v", first)
	}
	checkFrameErrorRemainsTerminal(t, &manager, driver, first)
	if finalized.Load() != 0 {
		t.Fatal("failed frame ran resource finalizers")
	}
	checkFrameResourcesHeld(t, []frameResourceAllocation{pending, failed})
	if phase == "begin" && (driver.commands != 0 || driver.ends != 0) {
		t.Fatal("Begin failure executed commands or End")
	}
}

func checkFrameErrorRemainsTerminal(t *testing.T, manager *commandQueueManager, driver *frameErrorDriver, first error) {
	t.Helper()
	current := manager.current
	commands, uniforms := len(current.commands), len(current.uint32sBuffer.buf)
	begins, executions, ends, vsync := driver.begins, driver.commands, driver.ends, driver.vsync
	driver.beginError, driver.commandError, driver.endError = nil, nil, nil
	for range 3 {
		manager.enqueueCommand(frameResourceCommand{sync: true})
		// A poisoned manager must not inspect drawing inputs or allocate uniforms.
		manager.enqueueDrawTrianglesCommand(nil, [graphics.ShaderSrcImageCount]*Image{}, nil, nil, graphicsdriver.Blend{}, image.Rectangle{}, [graphics.ShaderSrcImageCount]image.Rectangle{}, nil, nil)
		if got := manager.flush(driver, graphicsdriver.FlushModeEndFrame); got != first {
			t.Fatalf("sticky error changed: %v", got)
		}
	}
	if manager.current != current || len(current.commands) != commands || len(current.uint32sBuffer.buf) != uniforms {
		t.Fatal("terminal calls allocated or replaced the current queue")
	}
	if driver.begins != begins || driver.commands != executions || driver.ends != ends || driver.vsync != vsync {
		t.Fatal("terminal calls reached the graphics driver")
	}
}

func TestFrameErrorsFirstFailureAcceptsDifferentConcreteTypes(t *testing.T) {
	var manager commandQueueManager
	first := errors.New("first")
	second := fmt.Errorf("different concrete type: %w", errors.ErrUnsupported)
	queues := []*commandQueue{{}, {}}
	runOnRenderThread(func() {
		manager.quarantine(queues[0], first)
		manager.quarantine(queues[1], second)
	}, true)
	if manager.error() != first || len(manager.pending) != 2 {
		t.Fatal("later failure replaced first error or lost a queue")
	}
}

func TestFrameErrorsSubmissionQueuedBehindFailure(t *testing.T) {
	for _, synchronous := range []bool{false, true} {
		t.Run(fmt.Sprintf("sync=%v", synchronous), func(t *testing.T) {
			checkFrameErrorQueuedSubmission(t, synchronous)
		})
	}
}

func checkFrameErrorQueuedSubmission(t *testing.T, synchronous bool) {
	t.Helper()
	frameResourceRenderThread(t)
	oldVsync := vsyncState.Load()
	t.Cleanup(func() { vsyncState.Store(oldVsync) })
	var manager commandQueueManager
	var finalized atomic.Int32
	want := errors.New("blocked completion failure")
	driver := &frameErrorDriver{endError: want}
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	driver.beforeEnd = func(graphicsdriver.FlushMode) { close(entered); <-release }
	failed := allocateFrameResource(&manager, 1, false, func() { finalized.Add(1) })
	if err := manager.flush(driver, graphicsdriver.FlushModeEndFrame); err != nil {
		t.Fatal(err)
	}
	<-entered
	vsyncCalls := driver.vsync
	SetVsyncEnabled(false)
	skipped := allocateFrameResource(&manager, 2, false, func() { finalized.Add(1) })
	checking := make(chan struct{})
	manager.enqueueCommand(frameErrorCommand{frameResourceCommand: frameResourceCommand{sync: synchronous}, driver: driver, checkingSync: func() { close(checking) }})
	result := make(chan error, 1)
	go func() { result <- manager.flush(driver, graphicsdriver.FlushModeEndFrame) }()
	// NeedsSync runs after manager preflight and the queue swap, proving this
	// submission cannot rely on the caller's error check alone.
	<-checking
	unblock()
	got := <-result
	if synchronous && !errors.Is(got, want) || !synchronous && got != nil {
		t.Fatalf("queued dispatch error = %v", got)
	}
	runOnRenderThread(func() {}, true)
	if !errors.Is(manager.error(), want) || driver.begins != 1 || driver.ends != 1 || driver.commands != 0 || driver.vsync != vsyncCalls {
		t.Fatal("queued submission ran after an earlier failure")
	}
	if finalized.Load() != 0 {
		t.Fatal("failed or skipped queue finalized")
	}
	checkFrameResourcesHeld(t, []frameResourceAllocation{failed, skipped})
	checkFrameErrorRemainsTerminal(t, &manager, driver, manager.error())
}

type frameErrorPayload struct{ data [1024]byte }

type weakFrameErrorResource struct {
	queue   weak.Pointer[commandQueue]
	payload weak.Pointer[frameErrorPayload]
}

func weakFrameErrorAllocation(manager *commandQueueManager, finalized *atomic.Int32) weakFrameErrorResource {
	payload := &frameErrorPayload{}
	allocation := allocateFrameResource(manager, 77, false, func() {
		finalized.Add(1)
		runtime.KeepAlive(payload)
	})
	return weakFrameErrorResource{weak.Make(allocation.queue), weak.Make(payload)}
}

func TestFrameErrorsQuarantineAndCurrentSurviveGC(t *testing.T) {
	var manager commandQueueManager
	var finalized atomic.Int32
	pending := weakFrameErrorAllocation(&manager, &finalized)
	if err := manager.flush(&frameResourceDriver{}, graphicsdriver.FlushModeIntermediate); err != nil {
		t.Fatal(err)
	}
	runOnRenderThread(func() {}, true)
	failed := weakFrameErrorAllocation(&manager, &finalized)
	// The following queue belongs to the enqueue goroutine while completion is
	// blocked; it must remain owned even though subsequent enqueue calls stop.
	frameResourceRenderThread(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	driver := &frameErrorDriver{endError: errors.New("failed completion"), beforeEnd: func(graphicsdriver.FlushMode) { close(entered); <-release }}
	if err := manager.flush(driver, graphicsdriver.FlushModeEndFrame); err != nil {
		t.Fatal(err)
	}
	<-entered
	current := weakFrameErrorAllocation(&manager, &finalized)
	unblock()
	runOnRenderThread(func() {}, true)
	if manager.flush(driver, graphicsdriver.FlushModeEndFrame) == nil {
		t.Fatal("lost completion error")
	}
	for range 3 {
		runtime.GC()
	}
	for _, resource := range []weakFrameErrorResource{pending, failed, current} {
		q := resource.queue.Value()
		if q == nil || resource.payload.Value() == nil {
			t.Fatal("manager lost a quarantined/current allocation during GC")
		}
		if len(q.uint32sBuffer.buf) != 16 || len(q.finalizers) != 1 || q.uint32sBuffer.buf[0] != 77 {
			t.Fatal("quarantined storage was reset or reused")
		}
	}
	if finalized.Load() != 0 {
		t.Fatal("GC caused early resource finalization")
	}
	runtime.KeepAlive(&manager)
}

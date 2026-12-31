// Maintained by fluidui's Ebitengine preparation script.
//go:build darwin

package mtl

import (
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/cocoa"
)

var statusCarrierID atomic.Uint64

func TestCommandBufferStatusDispatch(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := cocoa.NSAutoreleasePool_new()
	defer pool.Release()
	var status uintptr
	class, err := objc.RegisterClass(
		fmt.Sprintf("StatusCarrier%d", statusCarrierID.Add(1)),
		objc.GetClass("NSObject"), nil, nil,
		[]objc.MethodDef{{Cmd: sel_status, Fn: func(objc.ID, objc.SEL) uintptr { return status }}},
	)
	if err != nil {
		t.Fatal(err)
	}
	carrier := objc.ID(class).Send(sel_new)
	defer carrier.Send(sel_release)
	cb := CommandBuffer{commandBuffer: carrier}
	// Exercise every Metal state and an unknown value; do not cache the result.
	for _, value := range []uintptr{0, 1, 2, 3, 4, 5, 255, 0} {
		status = value
		want := CommandBufferStatus(carrier.Send(sel_status))
		if got := cb.Status(); got != want || got != CommandBufferStatus(value) {
			t.Fatalf("status %d: got %d, generic dispatch %d", value, got, want)
		}
	}
	if got := (CommandBuffer{}).Status(); got != CommandBufferStatusNotEnqueued {
		t.Fatalf("nil receiver status = %d", got)
	}
}

func TestCommandBufferNativeStatusAllocations(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native Metal validation")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := cocoa.NSAutoreleasePool_new()
	defer pool.Release()
	device, err := CreateSystemDefaultDevice()
	if err != nil {
		t.Fatal(err)
	}
	defer device.device.Send(sel_release)
	queue := device.NewCommandQueue()
	defer queue.Release()
	cb := queue.CommandBuffer()
	cb.Retain()
	defer cb.Release()
	if cb.Status() != CommandBufferStatusNotEnqueued {
		t.Fatal("new native buffer must be unsubmitted")
	}
	cb.Commit()
	cb.WaitUntilCompleted()
	if got := cb.Status(); got != CommandBufferStatusCompleted {
		t.Fatalf("benign native buffer status = %d", got)
	}
	allocs := testing.AllocsPerRun(1000, func() {
		if cb.Status() != CommandBufferStatusCompleted {
			t.Fatal("completed buffer changed state")
		}
	})
	// SyscallN's escaping two-word argument slice costs one allocation. Keep
	// that bound without relying on unsafe escape-analysis or runtime bypasses.
	if allocs > 1 {
		t.Fatalf("native status polling exceeds one allocation/call: %g", allocs)
	}
}

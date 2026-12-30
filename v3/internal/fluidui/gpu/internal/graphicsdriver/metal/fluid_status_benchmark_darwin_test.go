// Maintained by fluidui's Ebitengine preparation script.
//go:build darwin

package metal

import (
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/cocoa"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/metal/mtl"
)

// BenchmarkHealthyNativeStatus measures CPU observation, not GPU/frame time.
// Buffers have genuinely completed; creation, submission and waits are untimed.
func BenchmarkHealthyNativeStatus(b *testing.B) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		b.Skip("set FLUIDUI_NATIVE_TESTS=1 for native Metal benchmarks")
	}
	for _, count := range []int{0, 1, 8, 32} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			pool := cocoa.NSAutoreleasePool_new()
			defer pool.Release()
			queue := systemDefaultDevice.NewCommandQueue()
			defer queue.Release()
			g := Graphics{frameToCB: map[int64][]mtl.CommandBuffer{}}
			for i := 0; i < count; i++ {
				cb := queue.CommandBuffer()
				cb.Retain()
				defer cb.Release()
				cb.Commit()
				cb.WaitUntilCompleted()
				if cb.Status() != mtl.CommandBufferStatusCompleted {
					b.Fatal("benign buffer did not complete")
				}
				g.frameToCB[int64(i/4)] = append(g.frameToCB[int64(i/4)], cb)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := g.CheckGraphicsError(); err != nil {
					b.Fatal(err)
				}
			}
			b.StopTimer()
		})
	}
}

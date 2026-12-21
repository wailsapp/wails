//go:build darwin && !ios

package objcblock

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func invoke(block objc.Block, arg int) uintptr {
	p := uintptr(block)
	fn := (*(**literal)(unsafe.Pointer(&p))).invoke
	result, _, _ := purego.SyscallN(fn, p, uintptr(arg))
	return result
}

func live() int {
	mu.Lock()
	defer mu.Unlock()
	return len(functions)
}

func TestInvokeAndDispose(t *testing.T) {
	base := 40
	block := New(func(_ objc.Block, n int) int { return base + n })
	if got := invoke(block, 2); got != 42 {
		t.Fatalf("invoke = %d, want 42", got)
	}
	extra := block.Copy()
	block.Release()
	runtime.GC() // only the block still refers to the function
	if got := invoke(extra, 3); got != 43 {
		t.Fatalf("invoke after first release = %d, want 43", got)
	}
	before := live()
	extra.Release()
	if after := live(); after != before-1 {
		t.Fatalf("function not dropped on final release: %d then %d", before, after)
	}
}

// TestArgumentAndResultTypes covers the shapes Wails uses: an event monitor
// returns the object it was given, and a completion handler takes a BOOL.
func TestArgumentAndResultTypes(t *testing.T) {
	monitor := New(func(_ objc.Block, event objc.ID) objc.ID { return event })
	defer monitor.Release()
	if got := invoke(monitor, 0x1234); got != 0x1234 {
		t.Fatalf("returned object = %#x, want 0x1234", got)
	}

	var granted bool
	handler := New(func(_ objc.Block, value bool) { granted = value })
	defer handler.Release()
	for _, want := range []bool{true, false} {
		invoke(handler, map[bool]int{true: 1, false: 0}[want])
		if granted != want {
			t.Fatalf("BOOL argument = %v, want %v", granted, want)
		}
	}
}

//go:noinline
func deep(n int, f func()) byte {
	var pad [128]byte
	pad[n%128] = byte(n)
	if n == 0 {
		f()
		return pad[0]
	}
	return deep(n-1, f) + pad[(n*7)%128]
}

//go:noinline
func scribble(n int) byte {
	var pad [512]byte
	for i := range pad {
		pad[i] = 0x41
	}
	if n == 0 {
		return pad[n%512]
	}
	return scribble(n-1) + pad[(n*13)%512]
}

// TestNewWhileStacksMove creates blocks at every stack depth, so that some have
// their stack grown part way through, while other goroutines reuse freed stacks.
// The same loop with objc.NewBlock produces corrupt blocks and crashes.
func TestNewWhileStacksMove(t *testing.T) {
	stop := make(chan struct{})
	defer close(stop)
	for i := 0; i < runtime.NumCPU(); i++ {
		go func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				done := make(chan byte)
				go func() { done <- scribble(40) }()
				<-done
			}
		}()
	}

	var bad atomic.Int64
	for round := 0; round < 100; round++ {
		var wg sync.WaitGroup
		for depth := 0; depth < 200; depth++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				deep(depth, func() {
					block := New(func(_ objc.Block, n int) int { return n + depth })
					if block == 0 || invoke(block, 1) != uintptr(depth+1) {
						bad.Add(1)
						return
					}
					block.Release()
				})
			}()
		}
		wg.Wait()
	}
	if n := bad.Load(); n != 0 {
		t.Fatalf("%d of 20000 blocks were wrong", n)
	}
}

package stage

import (
	"github.com/ebitengine/purego"
	"sync"
	"time"
)

const hasThreadCPU = true

var threadCPUClock struct {
	sync.Once
	now func(uint32) uint64
}

func threadCPU() time.Duration {
	threadCPUClock.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY)
		if err != nil {
			panic(err)
		}
		purego.RegisterLibFunc(&threadCPUClock.now, lib, "clock_gettime_nsec_np")
	})
	return time.Duration(threadCPUClock.now(16)) // CLOCK_THREAD_CPUTIME_ID from Darwin's _time.h.
}

package window

import (
	"runtime"
	"runtime/debug"
	"sync"
	"time"
)

// Opening a window takes several times the memory that showing it does: images are decoded,
// documents parsed and pictures rasterised. Go returns that after a later collection, and
// an interface at rest allocates nothing that would bring one on. So a window that has
// come to rest has it done.

const (
	// restDelay is how long a window has to have painted nothing.
	restDelay = 2 * time.Second
	// restInterval is the least time between two returns, for a window that works in bursts.
	restInterval = time.Minute
	// restExcess is what has to be held beyond what is in use to be worth a collection.
	restExcess = 32 << 20
)

// resting is shared by the process's windows, since they share its heap.
var resting restTimer

type restTimer struct {
	sync.Mutex
	timer *time.Timer
	last  time.Time
}

// rest is called as a window stops painting, and busy as one paints.
func (r *restTimer) rest() {
	r.Lock()
	defer r.Unlock()
	if r.timer == nil && time.Since(r.last) >= restInterval {
		r.timer = time.AfterFunc(restDelay, r.release)
	}
}

func (r *restTimer) busy() {
	r.Lock()
	defer r.Unlock()
	if r.timer != nil {
		r.timer.Stop()
		r.timer = nil
	}
}

// release runs on a goroutine of its own, and the application goes on meanwhile.
func (r *restTimer) release() {
	r.Lock()
	r.timer = nil
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	excess := heapExcess(&m)
	if excess {
		r.last = time.Now()
	}
	r.Unlock()
	if excess {
		debug.FreeOSMemory()
	}
}

// heapExcess reports whether the heap holds much more than was in use after the last
// collection. That is not reported, but the next is due when it has doubled, unless the
// application set another growth, which this then judges a little early or late.
func heapExcess(m *runtime.MemStats) bool {
	held, live := m.HeapSys-m.HeapReleased, m.NextGC/2
	return held > live+live/2+restExcess
}

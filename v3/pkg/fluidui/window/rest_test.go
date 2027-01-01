package window

import (
	"runtime"
	"testing"
)

func TestHeapExcessIsJudgedAgainstWhatIsInUse(t *testing.T) {
	const mb = 1 << 20
	for _, tc := range []struct {
		name              string
		sys, released, gc uint64
		want              bool
	}{
		{"a small application", 20 * mb, 2 * mb, 10 * mb, false},
		{"after a heavy start", 146 * mb, 6 * mb, 120 * mb, true},
		{"already returned", 146 * mb, 80 * mb, 120 * mb, false},
		{"large and in use", 500 * mb, 0, 800 * mb, false},
	} {
		m := runtime.MemStats{HeapSys: tc.sys, HeapReleased: tc.released, NextGC: tc.gc}
		if got := heapExcess(&m); got != tc.want {
			t.Errorf("%s: %v", tc.name, got)
		}
	}
}

func TestRestWaitsForQuietAndForAnInterval(t *testing.T) {
	var r restTimer
	r.rest()
	first := r.timer
	if first == nil {
		t.Fatal("a window at rest was not waited for")
	}
	if r.rest(); r.timer != first {
		t.Fatal("a second window at rest started another wait")
	}
	if r.busy(); r.timer != nil {
		t.Fatal("a window that painted was still taken to be at rest")
	}
}

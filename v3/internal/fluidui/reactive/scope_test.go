package reactive

import (
	"reflect"
	"sync"
	"testing"
)

func TestConditionalDependenciesAndBatching(t *testing.T) {
	s := New()
	defer s.Dispose()
	left := NewSignal(s, true)
	a := NewSignal(s, 1)
	b := NewSignal(s, 10)
	var got []int
	s.Effect(func() {
		if left.Get() {
			got = append(got, a.Get())
		} else {
			got = append(got, b.Get())
		}
	})
	a.Set(2)
	a.Set(3)
	s.Flush()
	left.Set(false)
	s.Flush()
	a.Set(4)
	s.Flush()
	b.Set(11)
	b.Set(11)
	s.Flush()
	if !reflect.DeepEqual(got, []int{1, 3, 10, 11}) {
		t.Fatal(got)
	}
}

func TestMemoDiamondAlwaysReadsSettledInputs(t *testing.T) {
	s := New()
	defer s.Dispose()
	a := NewSignal(s, 1)
	b := NewMemo(s, func() int { return a.Get() * 2 })
	c := NewMemo(s, func() int { return a.Get() + 10 })
	d := NewMemo(s, func() int { return b.Get() + c.Get() })
	var got []int
	s.Effect(func() { got = append(got, d.Get()) })
	for i := 2; i < 100; i++ {
		a.Set(i)
		s.Flush()
		if got[len(got)-1] != i*3+10 {
			t.Fatal(got)
		}
	}
	if len(got) != 99 {
		t.Fatalf("duplicate effects: %d", len(got))
	}
}

func TestDisposeDropsQueuedEffectsPostsAndSubscriptions(t *testing.T) {
	s := New()
	child := s.Child()
	value := NewSignal(s, 0)
	runs, cleanups := 0, 0
	child.Effect(func() { value.Get(); runs++ })
	child.Cleanup(func() { cleanups++ })
	value.Set(1)
	child.Post(func() { t.Fatal("disposed post ran") })
	child.Dispose()
	child.Dispose()
	s.Flush()
	value.Set(2)
	s.Flush()
	if runs != 1 || cleanups != 1 || len(value.source.readers) != 0 {
		t.Fatalf("runs=%d cleanups=%d readers=%d", runs, cleanups, len(value.source.readers))
	}
	if child.Post(func() {}) {
		t.Fatal("post accepted after disposal")
	}
	s.Dispose()
}

func TestConcurrentPostAndDispose(t *testing.T) {
	s := New()
	child := s.Child()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				child.Post(func() {})
			}
		})
	}
	child.Dispose()
	wg.Wait()
	s.Flush()
	s.Dispose()
}

func TestPostsAreBoundedPerFlushAndNestedFlushIsIgnored(t *testing.T) {
	s := New()
	defer s.Dispose()
	runs := 0
	var post func()
	post = func() { runs++; s.Post(post); s.Flush() }
	s.Post(post)
	s.Flush()
	if runs != 1 {
		t.Fatal(runs)
	}
	s.Flush()
	if runs != 2 {
		t.Fatal(runs)
	}
}

func TestEffectPanicRestoresTracking(t *testing.T) {
	s := New()
	defer s.Dispose()
	func() { defer func() { recover() }(); s.Effect(func() { panic("application") }) }()
	if s.g.current != nil {
		t.Fatal("tracking leaked after panic")
	}
	x := NewSignal(s, 1)
	x.Get()
	if len(x.source.readers) != 0 {
		t.Fatal("unrelated read subscribed")
	}
}

func TestCleanupOrderAndIndependentRoots(t *testing.T) {
	a, b := New(), New()
	defer b.Dispose()
	var got []int
	a.Cleanup(func() { got = append(got, 1) })
	a.Cleanup(func() { got = append(got, 2) })
	a.Child().Cleanup(func() { got = append(got, 3) })
	a.Dispose()
	if !reflect.DeepEqual(got, []int{3, 2, 1}) {
		t.Fatal(got)
	}
	if b.Closed() {
		t.Fatal("independent root closed")
	}
}

func TestLargeIndependentBatchAndDisposedQueueSettle(t *testing.T) {
	s := New()
	defer s.Dispose()
	group := s.Child()
	x := NewSignal(s, 0)
	runs := 0
	for range 10001 {
		group.Effect(func() { x.Get(); runs++ })
	}
	runs = 0
	x.Set(1)
	if got := s.Flush(); got != 10001 || runs != 10001 {
		t.Fatalf("independent batch: flush=%d runs=%d", got, runs)
	}
	x.Set(2)
	group.Dispose()
	if got := s.Flush(); got != 0 || runs != 10001 {
		t.Fatalf("disposed batch: flush=%d runs=%d", got, runs)
	}
}

func TestFeedbackLoopIsBounded(t *testing.T) {
	s := New()
	defer s.Dispose()
	x := NewSignal(s, 0)
	s.Effect(func() { x.Set(x.Get() + 1) })
	defer func() {
		if recover() == nil {
			t.Fatal("unbounded feedback did not panic")
		}
		if s.g.flushing {
			t.Fatal("panic left scheduler flushing")
		}
	}()
	s.Flush()
}

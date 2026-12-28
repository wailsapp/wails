package fluidui

import (
	"sync"
	"testing"
	"time"
)

// Update loses no change when many goroutines add to one value at once, where
// Get followed by Set would.
func TestPropertyUpdateIsAtomic(t *testing.T) {
	count := NewProperty(0)
	var heard int
	var mu sync.Mutex
	count.Watch(func(int) { mu.Lock(); heard++; mu.Unlock() })
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				count.Update(func(n int) int { return n + 1 })
			}
		}()
	}
	wg.Wait()
	if got := count.Get(); got != 5000 {
		t.Fatalf("count = %d, want 5000", got)
	}
	if heard != 5000 {
		t.Fatalf("watchers heard %d changes, want 5000", heard)
	}
	count.Update(func(n int) int { return n })
	if heard != 5000 {
		t.Fatal("an equal result notified watchers")
	}
}

// A change that panics leaves the property usable.
func TestPropertyUpdateUnlocksWhenChangePanics(t *testing.T) {
	p := NewProperty(1)
	func() {
		defer func() { _ = recover() }()
		p.Update(func(int) int { panic("boom") })
	}()
	done := make(chan int, 1)
	go func() { done <- p.Get() }()
	select {
	case v := <-done:
		if v != 1 {
			t.Fatalf("value = %d, want 1", v)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Get hung: the panic left the property locked")
	}
}

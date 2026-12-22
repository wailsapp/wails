package fluidui

import (
	"sync"
	"testing"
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

//go:build darwin && !ios

package macos

import (
	"sync"
	"testing"

	"github.com/ebitengine/purego/objc"
)

func TestSelectorCacheMatchesRuntimeColdAndWarm(t *testing.T) {
	var cache selectorCache
	for _, name := range []string{"new", "setAccessibilityLabel:", "setAccessibilityFrameInParentSpace:", "accessibilityCellForColumn:row:", "fluiduiSelectorCacheTest:"} {
		want := objc.RegisterName(name)
		for attempt := 0; attempt < 3; attempt++ {
			if got := cache.lookup(name); got != want {
				t.Fatalf("%q lookup %d = %#x, runtime = %#x", name, attempt, got, want)
			}
		}
	}
	if got := len(cache.names); got != 5 {
		t.Fatalf("cached selector count = %d, want 5", got)
	}
}

func TestSelectorCacheConcurrentColdAndWarm(t *testing.T) {
	var cache selectorCache
	names := []string{"fluiduiConcurrentSelectorCacheTest:", "setAccessibilityValue:", "accessibilitySelectedTextRange"}
	want := make([]objc.SEL, len(names))
	for i, name := range names {
		want[i] = objc.RegisterName(name)
	}
	start := make(chan struct{})
	var workers sync.WaitGroup
	for worker := 0; worker < 16; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			for iteration := 0; iteration < 32; iteration++ {
				for i, name := range names {
					if got := cache.lookup(name); got != want[i] {
						t.Errorf("%q selector = %#x, runtime = %#x", name, got, want[i])
					}
				}
			}
		}()
	}
	close(start)
	workers.Wait()
	if got := len(cache.names); got != len(names) {
		t.Fatalf("cached selector count = %d, want %d", got, len(names))
	}
}

package gpudraw

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
	"weak"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
)

func TestFontCacheRetainBridgesLazyReplacement(t *testing.T) {
	loads := 0
	c := FontCache{loader: func(FontFile) (*font.Font, error) {
		loads++
		return new(font.Font), nil
	}}
	pointer, release := retainedFontCacheFixture(t, &c)
	defer release()
	runtime.GC()
	consumer, err := c.load(FontFile{Path: "font.ttf"}, 0)
	if err != nil || consumer == nil || consumer != pointer.Value() || loads != 1 {
		t.Fatalf("lazy replacement reloaded retained tables: loads=%d err=%v", loads, err)
	}
	release()
	runtime.GC()
	if pointer.Value() != consumer {
		t.Fatal("lease release invalidated the replacement's font")
	}
	runtime.KeepAlive(consumer)
}

func TestFontCacheRetainReleaseDropsReachableClosureReferences(t *testing.T) {
	c := FontCache{loader: func(FontFile) (*font.Font, error) { return new(font.Font), nil }}
	pointer, release := retainedFontCacheFixture(t, &c)
	runtime.GC()
	if pointer.Value() == nil {
		t.Fatal("unreleased snapshot did not retain its font")
	}
	release()
	release()
	assertRetainedFontCollected(t, pointer)
	runtime.KeepAlive(release)
}

func TestFontCacheRetainIndependentSnapshots(t *testing.T) {
	c := FontCache{loader: func(FontFile) (*font.Font, error) { return new(font.Font), nil }}
	pointer, first := retainedFontCacheFixture(t, &c)
	second := c.Retain()
	defer second()
	first()
	runtime.GC()
	if pointer.Value() == nil {
		t.Fatal("one snapshot release invalidated another snapshot")
	}
	second()
	assertRetainedFontCollected(t, pointer)
	runtime.KeepAlive(first)
	runtime.KeepAlive(second)
}

func TestFontCacheRetainConcurrentRelease(t *testing.T) {
	c := FontCache{loader: func(FontFile) (*font.Font, error) { return new(font.Font), nil }}
	pointer, release := retainedFontCacheFixture(t, &c)
	var workers sync.WaitGroup
	for range 16 {
		workers.Go(release)
	}
	workers.Wait()
	assertRetainedFontCollected(t, pointer)
	runtime.KeepAlive(release)
}

func TestFontCacheRetainExcludesLaterLoads(t *testing.T) {
	loads := 0
	c := FontCache{loader: func(FontFile) (*font.Font, error) {
		loads++
		return new(font.Font), nil
	}}
	empty := c.Retain()
	defer empty()
	if loads != 0 || len(c.entries) != 0 {
		t.Fatal("retaining an empty cache loaded a font")
	}
	pointer, release := retainedFontCacheFixture(t, &c)
	defer release()
	later := retainedFontCacheWeakKey(t, &c, FontFile{Path: "later.ttf"})
	assertRetainedFontCollected(t, later)
	if pointer.Value() == nil || loads != 2 {
		t.Fatal("snapshot changed its original font set or loaded extra fonts")
	}
	release()
	assertRetainedFontCollected(t, pointer)
	runtime.KeepAlive(empty)
	runtime.KeepAlive(release)
}

func TestFontCacheRetainDoesNotRestoreClearedLookups(t *testing.T) {
	loads := 0
	c := FontCache{loader: func(FontFile) (*font.Font, error) {
		loads++
		return new(font.Font), nil
	}}
	pointer, release := retainedFontCacheFixture(t, &c)
	defer release()
	c.Clear()
	runtime.GC()
	if pointer.Value() == nil || len(c.entries) != 0 {
		t.Fatal("Clear invalidated a lease or retained a lookup")
	}
	newer := retainedFontCacheWeakKey(t, &c, FontFile{Path: "font.ttf"})
	if newer == pointer || loads != 2 {
		t.Fatal("lease restored a cleared font instead of loading it again")
	}
	assertRetainedFontCollected(t, newer)
	release()
	assertRetainedFontCollected(t, pointer)
	if len(c.entries) != 1 {
		t.Fatal("release mutated the newer lookup entry")
	}
	runtime.KeepAlive(release)
}

func TestFontCacheRetainExcludesEvictedLookups(t *testing.T) {
	c := FontCache{loader: func(FontFile) (*font.Font, error) { return new(font.Font), nil }}
	excluded, included, release := retainedFontCacheEvictionFixture(t, &c)
	defer release()
	assertRetainedFontCollected(t, excluded)
	if included.Value() == nil {
		t.Fatal("snapshot lost a currently cached font")
	}
	release()
	assertRetainedFontCollected(t, included)
	runtime.KeepAlive(release)
}

func retainedFontCacheFixture(t *testing.T, c *FontCache) (weak.Pointer[font.Font], func()) {
	t.Helper()
	parsed, err := c.load(FontFile{Path: "font.ttf"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	release := c.Retain()
	return weak.Make(parsed), release
}

func retainedFontCacheWeakKey(t *testing.T, c *FontCache, file FontFile) weak.Pointer[font.Font] {
	t.Helper()
	parsed, err := c.load(file, 0)
	if err != nil {
		t.Fatal(err)
	}
	return weak.Make(parsed)
}

func retainedFontCacheEvictionFixture(t *testing.T, c *FontCache) (weak.Pointer[font.Font], weak.Pointer[font.Font], func()) {
	t.Helper()
	var live []*font.Font
	for i := 0; i <= fontCacheEntries; i++ {
		parsed, err := c.load(FontFile{Path: fmt.Sprintf("font-%d.ttf", i)}, 0)
		if err != nil {
			t.Fatal(err)
		}
		live = append(live, parsed)
	}
	release := c.Retain()
	return weak.Make(live[0]), weak.Make(live[len(live)-1]), release
}

func assertRetainedFontCollected(t *testing.T, pointer weak.Pointer[font.Font]) {
	t.Helper()
	for range 10 {
		runtime.GC()
		if pointer.Value() == nil {
			return
		}
	}
	t.Fatal("released font remained alive")
}

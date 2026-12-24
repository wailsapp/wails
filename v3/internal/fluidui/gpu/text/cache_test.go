package text

import "testing"

func TestTextCacheScroll(t *testing.T) {
	lines := newTextCache[int, int](32)
	images := newCache[int, int](32)
	for tick := int64(1); tick <= 20; tick++ {
		for _, c := range []*cache[int, int]{lines, images} {
			// A heading and one new screen of rows each tick.
			c.getOrCreateAt(tick, 0, func() (int, bool) {
				if tick != 1 {
					t.Fatal("lost a hot entry")
				}
				return 0, true
			})
			for i := range 40 {
				key := int(tick)*40 + i
				c.getOrCreateAt(tick, key, func() (int, bool) { return key, true })
			}
		}
	}
	if got := len(lines.values); got != 5*40+1 {
		t.Fatalf("retained %d entries, want five screens and heading", got)
	}
	if got := len(images.values); got != 20*40+1 {
		t.Fatalf("shortened the image cache lifetime, got %d entries", got)
	}
}

func TestTextCacheKeepsSmallWorkingSet(t *testing.T) {
	c := newTextCache[int, int](32)
	c.getOrCreateAt(1, 1, func() (int, bool) { return 1, true })
	c.getOrCreateAt(100, 2, func() (int, bool) { return 2, true })
	if len(c.values) != 2 {
		t.Fatal("evicted a line below the soft limit")
	}
}

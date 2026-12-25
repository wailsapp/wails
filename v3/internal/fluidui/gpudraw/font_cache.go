package gpudraw

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"weak"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/fontscan"
)

const fontCacheEntries = 256

// FontCache reuses immutable fallback font tables across backends. Its zero
// value is ready to use. Pass the same pointer in Options.FontCache when
// creating windows or replacing a renderer. Do not copy it after first use.
//
// The cache holds weak references, so it does not keep font tables alive after
// their consumers release them. Reuse after garbage collection is not promised.
// At most 256 exact path/index/instance keys are retained; this bounds lookup
// metadata, not the memory of fonts in live renderers. Mutable faces, shaping
// caches, primary fonts and GPU resources are not shared by this cache.
//
// Cache operations are safe for concurrent use and serialise first loads.
// Backend methods still belong to their application's UI goroutine.
type FontCache struct {
	mu      sync.Mutex
	entries map[fontTableKey]fontTableEntry
	clock   uint64
	loader  func(FontFile) (*font.Font, error)
}

type fontTableKey struct {
	FontFile
	instance  uint16
	directory string
}

type fontTableEntry struct {
	font weak.Pointer[font.Font]
	used uint64
}

// Clear forgets cached lookups, including fonts whose files have changed.
// Existing backends and layers keep their fonts; future loads can read the
// updated files. No Close is needed because the cache owns no strong font
// references or open files. Clear does not refresh the system discovery index.
func (c *FontCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = nil
	c.clock = 0
}

// Retain holds the font tables currently reachable through this cache and
// returns a release function. Acquire before closing an old renderer, then
// release after the replacement has first measured and painted its text.
// This bridges lazy font loading even if garbage collection runs in between.
// Always release on failed creation or shutdown when no paint will occur.
//
// The snapshot neither loads fonts nor includes later loads or evicted keys.
// Clear still forgets lookups; retaining does not restore cleared entries.
// Each snapshot is independent. Its release is idempotent and concurrent-safe.
func (c *FontCache) Retain() func() {
	c.mu.Lock()
	defer c.mu.Unlock()
	fonts := make([]*font.Font, 0, len(c.entries))
	for _, entry := range c.entries {
		if parsed := entry.font.Value(); parsed != nil {
			fonts = append(fonts, parsed)
		}
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			runtime.KeepAlive(fonts)
			fonts = nil
		})
	}
}

func (c *FontCache) load(file FontFile, instance uint16) (*font.Font, error) {
	key, resolved, err := fontTableLocation(file, instance)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if entry, ok := c.entries[key]; ok {
		if parsed := entry.font.Value(); parsed != nil {
			c.remember(key, parsed)
			return parsed, nil
		}
	}
	loader := c.loader
	if loader == nil {
		loader = loadFontTables
	}
	parsed, err := loader(resolved)
	if err != nil {
		return nil, err
	}
	if parsed == nil {
		return nil, fmt.Errorf("font loader returned no font for %q", file.Path)
	}
	c.remember(key, parsed)
	return parsed, nil
}

func fontTableLocation(file FontFile, instance uint16) (fontTableKey, FontFile, error) {
	key := fontTableKey{FontFile: file, instance: instance}
	if file.Path == "" || filepath.IsAbs(file.Path) {
		return key, file, nil
	}
	directory, err := os.Getwd()
	if err != nil {
		return key, file, err
	}
	key.directory = directory
	file.Path = filepath.Join(directory, file.Path)
	return key, file, nil
}

func (c *FontCache) remember(key fontTableKey, parsed *font.Font) {
	if c.entries == nil {
		c.entries = make(map[fontTableKey]fontTableEntry)
	}
	if _, exists := c.entries[key]; !exists && len(c.entries) >= fontCacheEntries {
		c.evict()
	}
	c.clock++
	c.entries[key] = fontTableEntry{font: weak.Make(parsed), used: c.clock}
}

// evict drops a dead lookup first, otherwise the least recently used lookup.
// A renderer retaining the font is unaffected by either choice.
func (c *FontCache) evict() {
	var oldest fontTableKey
	used := ^uint64(0)
	for key, entry := range c.entries {
		if entry.font.Value() == nil {
			delete(c.entries, key)
			return
		}
		if entry.used < used {
			oldest, used = key, entry.used
		}
	}
	delete(c.entries, oldest)
}

func loadFontTables(file FontFile) (*font.Font, error) {
	resource, err := openFontFile(file.Path)
	if err != nil {
		return nil, err
	}
	source, err := loadFontSource(resource, file.Index)
	if err != nil {
		return nil, err
	}
	return source.UnsafeInternal().(*font.Face).Font, nil
}

func (c *FontCache) systemFont(location fontscan.Location) (*font.Font, error) {
	return c.load(FontFile{Path: location.File, Index: int(location.Index)}, location.Instance)
}

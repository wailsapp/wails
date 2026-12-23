package gpudraw

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"weak"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
)

func TestFontCacheExactKeysAndRetry(t *testing.T) {
	var calls int
	wantErr := errors.New("font load failure")
	c := FontCache{loader: func(FontFile) (*font.Font, error) {
		calls++
		if calls == 1 {
			return nil, wantErr
		}
		if calls == 2 {
			return nil, nil
		}
		return new(font.Font), nil
	}}
	file := FontFile{Path: "font.ttc"}
	if parsed, err := c.load(file, 0); parsed != nil || !errors.Is(err, wantErr) {
		t.Fatalf("loader failure changed: font=%v err=%v", parsed != nil, err)
	}
	if parsed, err := c.load(file, 0); parsed != nil || err == nil {
		t.Fatal("nil loader result was accepted or previous error was cached")
	}
	keys := []fontTableKey{
		{FontFile: file},
		{FontFile: FontFile{Path: file.Path, Index: 1}},
		{FontFile: file, instance: 1},
		{FontFile: FontFile{Path: "./font.ttc"}},
	}
	var live []*font.Font
	for _, key := range keys {
		parsed, err := c.load(key.FontFile, key.instance)
		if err != nil {
			t.Fatal(err)
		}
		live = append(live, parsed)
		if again, err := c.load(key.FontFile, key.instance); err != nil || again != parsed {
			t.Fatal("exact font key did not reuse its live parsed font")
		}
	}
	if calls != len(keys)+2 || len(c.entries) != len(keys) {
		t.Fatalf("path/index/instance keys were aliased: calls=%d entries=%d", calls, len(c.entries))
	}
	runtime.KeepAlive(live)
}

func TestFontCacheConcurrentLoadsOnce(t *testing.T) {
	var calls atomic.Int32
	entered, release := make(chan struct{}), make(chan struct{})
	parsed := new(font.Font)
	c := FontCache{loader: func(FontFile) (*font.Font, error) {
		if calls.Add(1) == 1 {
			close(entered)
		}
		<-release
		return parsed, nil
	}}
	type result struct {
		font *font.Font
		err  error
	}
	const workers = 16
	results := make(chan result, workers)
	for range workers {
		go func() {
			got, err := c.load(FontFile{Path: "font.ttf"}, 0)
			results <- result{got, err}
		}()
	}
	<-entered
	close(release)
	for range workers {
		got := <-results
		if got.err != nil || got.font != parsed {
			t.Fatalf("concurrent cache load changed identity: err=%v", got.err)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("concurrent first users loaded the same font %d times", calls.Load())
	}
}

func TestFontCacheRelativePathTracksWorkingDirectory(t *testing.T) {
	firstDir, secondDir := t.TempDir(), t.TempDir()
	var opened []string
	c := FontCache{loader: func(file FontFile) (*font.Font, error) {
		opened = append(opened, file.Path)
		return new(font.Font), nil
	}}
	file := FontFile{Path: "font.ttf"}
	t.Chdir(firstDir)
	first, err := c.load(file, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(secondDir)
	second, err := c.load(file, 0)
	if err != nil || first == second {
		t.Fatal("relative filename reused a different working directory's font")
	}
	t.Chdir(firstDir)
	if again, err := c.load(file, 0); err != nil || again != first {
		t.Fatal("returning to the same working directory lost its live cached font")
	}
	if len(opened) != 2 || opened[0] != filepath.Join(firstDir, file.Path) || opened[1] != filepath.Join(secondDir, file.Path) {
		t.Fatalf("loader did not receive a captured absolute filename: %v", opened)
	}
	runtime.KeepAlive(second)
}

func TestFontCacheClearWithInFlightLoad(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	parsed := new(font.Font)
	c := FontCache{loader: func(FontFile) (*font.Font, error) {
		close(entered)
		<-release
		return parsed, nil
	}}
	loaded := make(chan *font.Font, 1)
	go func() {
		got, _ := c.load(FontFile{Path: "font.ttf"}, 0)
		loaded <- got
	}()
	<-entered
	cleared := make(chan struct{})
	go func() {
		c.Clear()
		close(cleared)
	}()
	close(release)
	if got := <-loaded; got != parsed {
		t.Fatal("concurrent Clear invalidated an accepted load")
	}
	<-cleared
	if len(c.entries) != 0 {
		t.Fatal("in-flight load repopulated the cleared cache")
	}
}

func TestFontCacheBoundsLiveLookupMetadata(t *testing.T) {
	var calls int
	c := FontCache{loader: func(FontFile) (*font.Font, error) {
		calls++
		return new(font.Font), nil
	}}
	var live []*font.Font
	for i := 0; i <= fontCacheEntries; i++ {
		parsed, err := c.load(FontFile{Path: fmt.Sprintf("font-%d.ttf", i)}, 0)
		if err != nil {
			t.Fatal(err)
		}
		live = append(live, parsed)
		if len(c.entries) > fontCacheEntries {
			t.Fatal("font-cache lookup metadata exceeded its documented bound")
		}
	}
	for i := range live {
		if _, err := c.load(FontFile{Path: fmt.Sprintf("font-%d.ttf", i)}, 0); err != nil {
			t.Fatal(err)
		}
	}
	if calls <= len(live) || len(c.entries) != fontCacheEntries {
		t.Fatal("bounded metadata did not evict and reload a live lookup")
	}
	runtime.KeepAlive(live)
}

func TestFontCacheReleasesUnusedTables(t *testing.T) {
	var calls int
	c := FontCache{loader: func(FontFile) (*font.Font, error) {
		calls++
		return new(font.Font), nil
	}}
	pointer := fontCacheWeakFixture(t, &c)
	for range 10 {
		runtime.GC()
		if pointer.Value() == nil {
			break
		}
	}
	if pointer.Value() != nil {
		t.Fatal("cache retained unused parsed font tables strongly")
	}
	if _, err := c.load(FontFile{Path: "font.ttf"}, 0); err != nil || calls != 2 {
		t.Fatalf("expired weak lookup did not reload: calls=%d err=%v", calls, err)
	}
}

func fontCacheWeakFixture(t *testing.T, c *FontCache) weak.Pointer[font.Font] {
	t.Helper()
	parsed, err := c.load(FontFile{Path: "font.ttf"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	return weak.Make(parsed)
}

func fontCacheTestBackend(t *testing.T, cache *FontCache) *Backend {
	t.Helper()
	options := fallbackTestOptions()
	options.FontCache = cache
	b, err := NewWithOptions(100, 80, 1.25, options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return b
}

func TestFontCacheIndependentBackendsShareOnlyFallbackTables(t *testing.T) {
	var cache FontCache
	first, second := fontCacheTestBackend(t, &cache), fontCacheTestBackend(t, &cache)
	if first.text == second.text || first.text.source.UnsafeInternal().(*font.Face).Font == second.text.source.UnsafeInternal().(*font.Face).Font {
		t.Fatal("fallback cache unexpectedly shared primary fonts or mutable renderer caches")
	}
	for i, a := range first.text.fallback.explicit {
		b := second.text.fallback.explicit[i]
		af, bf := a.UnsafeInternal().(*font.Face), b.UnsafeInternal().(*font.Face)
		if a == b || af == bf || af.Font != bf.Font {
			t.Fatal("independent backends did not isolate mutable sources and faces while sharing tables")
		}
	}
	const label = "AV مرحبا 日本語"
	wantWidth, wantHeight := second.Measure(label, 14.5, 400)
	first.Measure(label, 31.25, 900)
	if width, height := second.Measure(label, 14.5, 400); width != wantWidth || height != wantHeight {
		t.Fatal("independent backend's variation/size settings changed cached layout")
	}
	if len(cache.entries) != len(fallbackTestOptions().FallbackFonts) {
		t.Fatal("fallback cache retained unexpected primary font entries")
	}
}

func TestFontCacheClearPreservesLiveBackendsAndLayers(t *testing.T) {
	var cache FontCache
	parent := fontCacheTestBackend(t, &cache)
	layer, err := parent.NewLayer(80, 60)
	if err != nil {
		t.Fatal(err)
	}
	child := layer.(*Backend)
	t.Cleanup(child.Close)
	const label = "AV مرحبا 日本語"
	wantWidth, wantHeight := child.Measure(label, 14.5, 400)
	oldFont := child.text.fallback.explicit[0].UnsafeInternal().(*font.Face).Font
	parent.Close()
	cache.Clear()
	if len(cache.entries) != 0 {
		t.Fatal("Clear retained lookup metadata")
	}
	next := fontCacheTestBackend(t, &cache)
	if next.text.fallback.explicit[0].UnsafeInternal().(*font.Face).Font == oldFont {
		t.Fatal("Clear retained an old lookup for the replacement backend")
	}
	if width, height := child.Measure(label, 14.5, 400); width != wantWidth || height != wantHeight {
		t.Fatal("Clear or parent closure invalidated a live layer's parsed fonts")
	}
	if width, height := next.Measure(label, 14.5, 400); width != wantWidth || height != wantHeight {
		t.Fatal("cleared cache changed replacement backend's logical text layout")
	}
}

func TestFontCacheNilOptionKeepsIndependentFallbackTables(t *testing.T) {
	first, second := fontCacheTestBackend(t, nil), fontCacheTestBackend(t, nil)
	for i, a := range first.text.fallback.explicit {
		b := second.text.fallback.explicit[i]
		if a.UnsafeInternal().(*font.Face).Font == b.UnsafeInternal().(*font.Face).Font {
			t.Fatal("nil cache option unexpectedly opted into global table sharing")
		}
	}
}

package maps

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func writePNG(w io.Writer, img image.Image) error { return png.Encode(w, img) }

func solidImage(c color.NRGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 256, 256))
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			img.Set(x, y, c)
		}
	}
	return img
}

func TestTileSourceURL(t *testing.T) {
	source := TileSource{
		Template:   "https://{s}.example.test/{z}/{x}/{y}.png",
		Subdomains: []string{"a", "b"},
	}
	url := source.URL(TileID{Z: 4, X: 5, Y: 6})
	if url != "https://b.example.test/4/5/6.png" {
		t.Fatalf("url = %q", url)
	}
	if got := source.URL(TileID{Z: 4, X: 99, Y: 6}); got != "" {
		t.Fatalf("invalid tile url = %q", got)
	}
	osm := OpenStreetMap()
	if osm.URL(TileID{Z: 1, X: 0, Y: 1}) == "" || osm.Attribution == "" {
		t.Fatal("OpenStreetMap source is incomplete")
	}
	if osm.TileZoom(19.9) != 19 || osm.TileZoom(0) != 0 {
		t.Fatalf("source zoom limits: %d %d", osm.TileZoom(0), osm.TileZoom(19.9))
	}
}

func waitFor(t *testing.T, timeout time.Duration, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("condition was not met before the timeout")
}

func TestTileLoaderLoadsAsynchronously(t *testing.T) {
	var calls atomic.Int32
	red := solidImage(color.NRGBA{R: 200, A: 255})
	provider := TileProviderFunc(func(context.Context, TileID) (image.Image, error) {
		calls.Add(1)
		return red, nil
	})
	loader := NewTileLoader(provider, TileLoaderOptions{Parallel: 2, MaxTiles: 8})
	defer loader.Close()
	ids := []TileID{{Z: 2, X: 1, Y: 1}, {Z: 2, X: 2, Y: 1}}
	for _, id := range ids {
		loader.Request(id)
	}
	waitFor(t, 2*time.Second, func() bool { return loader.Ready(ids) == len(ids) })
	if !loader.Poll() {
		t.Fatal("completed tiles did not report a version change")
	}
	if loader.Poll() {
		t.Fatal("poll reported the same version twice")
	}
	if calls.Load() != 2 {
		t.Fatalf("provider calls = %d", calls.Load())
	}
	if img := loader.Image(ids[0]); img == nil {
		t.Fatal("cached tile is missing")
	}
	loader.Request(ids[0])
	time.Sleep(10 * time.Millisecond)
	if calls.Load() != 2 {
		t.Fatal("cached tile was requested again")
	}
}

func TestTileLoaderErrorsRetry(t *testing.T) {
	var calls atomic.Int32
	provider := TileProviderFunc(func(context.Context, TileID) (image.Image, error) {
		calls.Add(1)
		return nil, errors.New("offline")
	})
	loader := NewTileLoader(provider, TileLoaderOptions{
		Parallel: 1, MaxTiles: 4, ErrorRetry: time.Hour,
	})
	defer loader.Close()
	id := TileID{Z: 3, X: 1, Y: 2}
	loader.Request(id)
	waitFor(t, time.Second, func() bool { return loader.Error(id) != nil })
	// A request marks the tile as loading before it returns, if it is to be fetched.
	loader.Request(id)
	loader.mu.Lock()
	entry := loader.entries[id]
	retried := entry.loading
	entry.fetched = entry.fetched.Add(-loader.options.ErrorRetry)
	loader.mu.Unlock()
	if retried || calls.Load() != 1 {
		t.Fatalf("failed tile retried before the retry window: %d", calls.Load())
	}
	loader.Request(id)
	waitFor(t, time.Second, func() bool { return calls.Load() >= 2 })
}

func TestTileLoaderFetchAndEvict(t *testing.T) {
	red := solidImage(color.NRGBA{R: 200, A: 255})
	provider := ImageTiles{{Z: 1, X: 0, Y: 0}: red}
	loader := NewTileLoader(provider, TileLoaderOptions{MaxTiles: 1})
	img, err := loader.Fetch(context.Background(), TileID{Z: 1, X: 0, Y: 0})
	if err != nil || img == nil {
		t.Fatalf("fetch: %v", err)
	}
	if _, err := loader.Fetch(context.Background(), TileID{Z: 1, X: 1, Y: 0}); !errors.Is(err, ErrTileUnavailable) {
		t.Fatalf("missing tile error = %v", err)
	}
	loader.Apply(TileID{Z: 1, X: 0, Y: 1}, red, nil)
	loader.Apply(TileID{Z: 1, X: 1, Y: 1}, red, nil)
	if got := loader.Len(); got > 1 {
		t.Fatalf("loader kept %d entries with a one-tile limit", got)
	}
}

func TestOSMProviderHTTP(t *testing.T) {
	var userAgent string
	tile := solidImage(color.NRGBA{G: 160, A: 255})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userAgent = r.Header.Get("User-Agent")
		if r.URL.Path != "/4/5/6.png" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_ = writePNG(w, tile)
	}))
	defer server.Close()
	provider := NewOSMProvider(TileSource{
		Template: server.URL + "/{z}/{x}/{y}.png", UserAgent: "FluidUIMapTest/1.0",
	})
	provider.Client = server.Client()
	img, err := provider.Tile(context.Background(), TileID{Z: 4, X: 5, Y: 6})
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 256 || userAgent != "FluidUIMapTest/1.0" {
		t.Fatalf("image or user agent wrong: %dx%d %q", img.Bounds().Dx(), img.Bounds().Dy(), userAgent)
	}
	if _, err := provider.Tile(context.Background(), TileID{Z: 4, X: 9, Y: 9}); err == nil {
		t.Fatal("missing tile did not fail")
	}
}

func TestTileLoaderNilProvider(t *testing.T) {
	loader := NewTileLoader(nil, TileLoaderOptions{Parallel: 1})
	defer loader.Close()
	id := TileID{Z: 1, X: 0, Y: 0}
	loader.Request(id)
	waitFor(t, time.Second, func() bool { return loader.Error(id) != nil })
	if !errors.Is(loader.Error(id), ErrTileUnavailable) {
		t.Fatalf("nil provider error = %v", loader.Error(id))
	}
	if _, err := loader.Fetch(context.Background(), id); !errors.Is(err, ErrTileUnavailable) {
		t.Fatalf("nil provider fetch = %v", err)
	}
}

func TestImageTilesConcurrentAccess(t *testing.T) {
	red := solidImage(color.NRGBA{R: 200, A: 255})
	loader := NewTileLoader(ImageTiles{{Z: 0, X: 0, Y: 0}: red}, TileLoaderOptions{Parallel: 4})
	defer loader.Close()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			loader.Request(TileID{Z: 0, X: 0, Y: 0})
			_ = loader.Poll()
			_ = loader.Image(TileID{Z: 0, X: 0, Y: 0})
		}()
	}
	wg.Wait()
	waitFor(t, time.Second, func() bool { return loader.Image(TileID{Z: 0, X: 0, Y: 0}) != nil })
}

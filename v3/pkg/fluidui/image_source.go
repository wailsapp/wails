package fluidui

import (
	"fmt"
	"runtime"
	"slices"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// An image's source is loaded off the UI thread, once, and kept by the UI for every
// widget that names it, so a long list of rows with pictures decodes each file once
// and never on the thread that draws.

const (
	// imageCacheBytes is how much decoded picture a UI keeps that no widget may be
	// showing. A widget keeps its own picture whatever the cache lets go.
	imageCacheBytes = 256 << 20
	// failedImageBytes is what a failure costs the cache, so that failures go too.
	failedImageBytes = 4 << 10
)

// imageLoads limits the decodes running at once across all UIs.
var imageLoads = make(chan struct{}, max(2, min(8, runtime.NumCPU())))

// imageEntry is one source: loading, loaded or failed.
type imageEntry struct {
	source string
	// Written by the loading goroutine under imageCache.mu.
	bitmap *Bitmap
	err    error
	done   bool
	used   uint64
	size   int64
	// On the UI thread only: the widgets waiting for it, and whether a failure has
	// been reported.
	waiting  []string
	reported bool
}

// imageCache is a UI's loader and what it has loaded. It is reached from the loading
// goroutines, so it is kept in the UI's sharedState, never in UI itself.
type imageCache struct {
	load func(string) (*Bitmap, error)

	mu      sync.Mutex
	entries map[string]*imageEntry
	bytes   int64
	clock   uint64
	pending int
}

func newImageCache(load func(string) (*Bitmap, error)) *imageCache {
	if load == nil {
		load = loadImageSource
	}
	return &imageCache{load: load, entries: map[string]*imageEntry{}}
}

// loadImageSource is the loader of a UI that has not been given one: what a
// Markdown view allows by default, a file under the working directory or a
// data:image URL. Nothing is downloaded.
func loadImageSource(source string) (*Bitmap, error) {
	options, err := MarkdownImageOptions{}.normalized()
	if err != nil {
		return nil, err
	}
	if err := validateMarkdownImageSource(source, options); err != nil {
		return nil, err
	}
	return loadMarkdownImage(options, source)
}

// SetImageLoader says how this UI loads the ImageSource of an image or avatar, which
// is how a view loads the pictures beside it. load runs off the UI thread, several at
// once, and must be safe for that. Each source is loaded once and kept, so a new
// loader starts afresh, and a source that failed is not tried again until then. nil
// restores the default: a file under the working directory, or a data:image URL.
// Nothing is downloaded unless load does it. Call it on the UI thread.
func (ui *UI) SetImageLoader(load func(source string) (*Bitmap, error)) {
	shared := ui.shared()
	shared.mu.Lock()
	shared.images = newImageCache(load)
	shared.mu.Unlock()
}

// images returns the UI's cache, making the default one the first time.
func (ui *UI) images() *imageCache {
	shared := ui.shared()
	shared.mu.Lock()
	defer shared.mu.Unlock()
	if shared.images == nil {
		shared.images = newImageCache(nil)
	}
	return shared.images
}

// imagesBusy reports whether a picture is still loading.
func (ui *UI) imagesBusy() bool {
	cache := ui.images()
	cache.mu.Lock()
	defer cache.mu.Unlock()
	return cache.pending > 0
}

// lookup returns the entry for a source, and whether this call made it, in which case
// the caller starts the load. done and bitmap are read under the lock.
func (c *imageCache) lookup(source string) (entry *imageEntry, done bool, bitmap *Bitmap, created bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clock++
	if entry = c.entries[source]; entry != nil {
		entry.used = c.clock
		return entry, entry.done, entry.bitmap, false
	}
	entry = &imageEntry{source: source, used: c.clock}
	c.entries[source] = entry
	c.pending++
	return entry, false, nil, true
}

// fetch loads an entry, and posts what it found to the UI thread.
func (c *imageCache) fetch(entry *imageEntry, shared *sharedState, loaded func()) {
	imageLoads <- struct{}{}
	bitmap, err := c.decode(entry.source)
	<-imageLoads
	c.mu.Lock()
	entry.bitmap, entry.err, entry.done = bitmap, err, true
	entry.size = failedImageBytes
	if width, height := bitmap.Size(); width > 0 {
		entry.size = int64(width) * int64(height) * 4
	}
	c.bytes += entry.size
	c.pending--
	c.trim()
	c.mu.Unlock()
	shared.post(loaded)
}

func (c *imageCache) decode(source string) (bitmap *Bitmap, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			bitmap, err = nil, fmt.Errorf("image load failed: %v", recovered)
		}
	}()
	bitmap, err = c.load(source)
	if err == nil && bitmap == nil {
		err = fmt.Errorf("the image loader returned no picture")
	}
	if err != nil {
		bitmap = nil
	}
	return bitmap, err
}

// trim lets the least recently used pictures go once the cache holds too much.
// Widgets keep what they show. Called with mu held.
func (c *imageCache) trim() {
	for c.bytes > imageCacheBytes {
		var oldest *imageEntry
		for _, entry := range c.entries {
			if entry.done && (oldest == nil || entry.used < oldest.used) {
				oldest = entry
			}
		}
		if oldest == nil {
			return
		}
		delete(c.entries, oldest.source)
		c.bytes -= oldest.size
	}
}

// showImageSource shows a widget's source if it is ready, and otherwise loads it,
// leaving what the widget shows until it has. On the UI thread.
func (ui *UI) showImageSource(w *Widget) {
	if w == nil || w.ImageSource == "" || ui.staging || w.Kind != ImageKind && w.Kind != AvatarKind {
		return
	}
	cache := ui.images()
	entry, done, bitmap, created := cache.lookup(w.ImageSource)
	if done {
		w.Image = bitmap
		return
	}
	if !slices.Contains(entry.waiting, w.ID) {
		entry.waiting = append(entry.waiting, w.ID)
	}
	if created {
		go cache.fetch(entry, ui.shared(), func() { ui.imageLoaded(cache, entry) })
	}
}

// imageLoaded shows a loaded picture on the widgets still asking for it, on the UI
// thread. A failure is reported once, not on every frame or for every widget.
func (ui *UI) imageLoaded(cache *imageCache, entry *imageEntry) {
	waiting := entry.waiting
	entry.waiting = nil
	if ui.images() != cache {
		// The loader changed while this was loading: ask the new one.
		for _, id := range waiting {
			ui.showImageSource(ui.byID[id])
		}
		return
	}
	cache.mu.Lock()
	bitmap, err := entry.bitmap, entry.err
	cache.mu.Unlock()
	for _, id := range waiting {
		if w := ui.byID[id]; w != nil && w.ImageSource == entry.source {
			w.Image = bitmap
		}
	}
	if err != nil && !entry.reported && len(waiting) > 0 {
		entry.reported = true
		ui.failed(waiting[0]+" image", fmt.Errorf("%q: %w", entry.source, err))
	}
}

// applyImageSource is BindImage's Apply.
func applyImageSource(view *UI, w *Widget, source string) error {
	if w.ImageSource == source {
		return nil
	}
	w.ImageSource = source
	if source == "" {
		w.Image = nil
		return nil
	}
	view.showImageSource(w)
	return nil
}

// BindImage shows the picture r names on an Image or Avatar, one way: what the UI's
// image loader makes of it, as ImageSource is. The picture shown stays until the new
// one has loaded, so changing r never flickers, and a fixed-size image keeps its size.
// One that cannot be loaded shows the placeholder, or an avatar its fallback, and is
// reported once.
func (e Element) BindImage(r Ref[string]) Element {
	return bindElement(e, r, Target[string]{Name: "src"})
}

// paintImagePlaceholder is what an Image without its picture shows: a muted panel with
// a picture icon, and its alternative text where there is room.
func (r *Renderer) paintImagePlaceholder(b Rect, radius float64, label string) {
	if b.W <= 0 || b.H <= 0 {
		return
	}
	if radius <= 0 {
		radius = 8
	}
	r.Fill(b, min(radius, b.W/2, b.H/2), r.Theme.Muted)
	icon := min(32, b.W*.5, b.H*.5)
	withLabel := label != "" && b.H >= 80 && b.W >= 64
	top := b.Y + (b.H-icon)/2
	if withLabel {
		top = b.Y + (b.H-56)/2
	}
	_ = r.DrawIcon(Rect{X: b.X + (b.W-icon)/2, Y: top, W: icon, H: icon}, lucide.Image, IconOptions{Color: r.Theme.MutedForeground})
	if withLabel {
		r.Text(Rect{X: b.X, Y: b.Y + b.H/2 + 12, W: b.W, H: 20}, label, 12, 400, r.Theme.MutedForeground, true)
	}
}

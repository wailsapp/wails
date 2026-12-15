package maps

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultUserAgent identifies FluidUI when requesting public map services.
// Applications should set their own product name and contact URL in TileSource
// and PhotonOptions.
const DefaultUserAgent = "AuroraMaps/0.1 (+https://github.com/leaanthony/aurora)"

// ErrTileUnavailable is returned by image-backed tile providers for a tile that
// was not supplied. Hosts can treat it like a transient network failure.
var ErrTileUnavailable = errors.New("map tile unavailable")

// TileSource describes a slippy-map raster endpoint. Template supports {z},
// {x}, {y} and an optional {s} subdomain placeholder. Attribution must remain
// visible wherever tiles are rendered.
type TileSource struct {
	Template       string
	Attribution    string
	AttributionURL string
	UserAgent      string
	Subdomains     []string
	TileSize       int
	MinZoom        int
	MaxZoom        int
}

// OpenStreetMap returns the standard OSM raster tile source. The service is
// intended for light, cacheable application use; see
// https://operations.osmfoundation.org/policies/tiles/.
func OpenStreetMap() TileSource {
	return TileSource{
		Template:       "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
		Attribution:    "© OpenStreetMap contributors",
		AttributionURL: "https://www.openstreetmap.org/copyright",
		UserAgent:      DefaultUserAgent,
		TileSize:       TileSize,
		MinZoom:        0,
		MaxZoom:        19,
	}
}

// Normalized applies safe defaults to the source.
func (s TileSource) Normalized() TileSource {
	if strings.TrimSpace(s.Template) == "" {
		s.Template = "https://tile.openstreetmap.org/{z}/{x}/{y}.png"
	}
	if strings.TrimSpace(s.Attribution) == "" {
		s.Attribution = "© OpenStreetMap contributors"
	}
	if strings.TrimSpace(s.AttributionURL) == "" {
		s.AttributionURL = "https://www.openstreetmap.org/copyright"
	}
	if strings.TrimSpace(s.UserAgent) == "" {
		s.UserAgent = DefaultUserAgent
	}
	if s.TileSize <= 0 {
		s.TileSize = TileSize
	}
	if s.MinZoom < 0 {
		s.MinZoom = 0
	}
	if s.MaxZoom < s.MinZoom {
		s.MaxZoom = s.MinZoom
	}
	if s.MaxZoom > MaxTileZoom {
		s.MaxZoom = MaxTileZoom
	}
	s.Subdomains = append([]string(nil), s.Subdomains...)
	return s
}

// TileZoom returns the tile level to request for an arbitrary camera zoom,
// respecting the source's advertised limits.
func (s TileSource) TileZoom(zoom float64) int {
	s = s.Normalized()
	return clamp(int(math.Floor(zoom)), s.MinZoom, s.MaxZoom)
}

// URL builds the tile URL, replacing {z}, {x}, {y} and {s}. Unknown placeholders
// are left untouched so a typo is visible in diagnostics.
func (s TileSource) URL(t TileID) string {
	s = s.Normalized()
	if !t.Valid() {
		return ""
	}
	url := s.Template
	url = strings.ReplaceAll(url, "{z}", strconv.Itoa(t.Z))
	url = strings.ReplaceAll(url, "{x}", strconv.Itoa(t.X))
	url = strings.ReplaceAll(url, "{y}", strconv.Itoa(t.Y))
	if len(s.Subdomains) > 0 {
		index := (t.X + t.Y) % len(s.Subdomains)
		url = strings.ReplaceAll(url, "{s}", s.Subdomains[index])
	}
	return url
}

// TileProvider loads one raster tile. Implementations should honor the context
// deadline and return an error for non-success responses.
type TileProvider interface {
	Tile(ctx context.Context, id TileID) (image.Image, error)
}

// TileProviderFunc adapts a function to TileProvider, which keeps tests and
// synthetic tile sets small.
type TileProviderFunc func(ctx context.Context, id TileID) (image.Image, error)

// Tile implements TileProvider.
func (f TileProviderFunc) Tile(ctx context.Context, id TileID) (image.Image, error) {
	if f == nil {
		return nil, ErrTileUnavailable
	}
	return f(ctx, id)
}

// ImageTiles is a fixed tile provider backed by decoded images. It is useful
// for offline hosts, documentation captures and HTML tests.
type ImageTiles map[TileID]image.Image

// Tile implements TileProvider.
func (t ImageTiles) Tile(_ context.Context, id TileID) (image.Image, error) {
	if img, ok := t[id]; ok && img != nil {
		return img, nil
	}
	return nil, ErrTileUnavailable
}

const maxTileBytes = 8 << 20

// OSMProvider fetches tiles over HTTP from a TileSource.
type OSMProvider struct {
	Source TileSource
	Client *http.Client
}

// NewOSMProvider creates a provider with a bounded default HTTP client.
func NewOSMProvider(source TileSource) *OSMProvider {
	return &OSMProvider{
		Source: source.Normalized(),
		Client: &http.Client{Timeout: 15 * time.Second},
	}
}

// Tile fetches and decodes one tile. Response bodies are bounded.
func (p *OSMProvider) Tile(ctx context.Context, id TileID) (image.Image, error) {
	if p == nil {
		return nil, ErrTileUnavailable
	}
	source := p.Source.Normalized()
	url := source.URL(id)
	if url == "" {
		return nil, fmt.Errorf("invalid map tile %s", id)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", source.UserAgent)
	request.Header.Set("Accept", "image/png,image/jpeg,image/gif;q=0.8")
	client := p.Client
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return nil, fmt.Errorf("map tile %s returned %s", id, response.Status)
	}
	if response.ContentLength > maxTileBytes {
		return nil, fmt.Errorf("map tile %s is too large", id)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxTileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxTileBytes {
		return nil, fmt.Errorf("map tile %s is too large", id)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode map tile %s: %w", id, err)
	}
	bounds := img.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 || bounds.Dx() > 2048 || bounds.Dy() > 2048 {
		return nil, fmt.Errorf("map tile %s has invalid dimensions", id)
	}
	return img, nil
}

// TileLoaderOptions bounds a TileLoader's memory, parallelism and retry policy.
type TileLoaderOptions struct {
	MaxTiles   int
	Parallel   int
	Timeout    time.Duration
	ErrorRetry time.Duration
}

// TileLoader is an in-memory, deduplicating, bounded cache around a
// TileProvider. Requests start background loads; UI hosts call Request for
// visible tiles and Poll for change notification. It is safe for concurrent use.
type TileLoader struct {
	provider TileProvider
	options  TileLoaderOptions

	mu      sync.Mutex
	entries map[TileID]*tileEntry
	closed  bool
	active  int
	version uint64
	polled  uint64
}

type tileEntry struct {
	image   image.Image
	err     error
	fetched time.Time
	used    time.Time
	loading bool
}

// NewTileLoader creates a loader. Zero options use 192 tiles, six parallel
// requests, a 15 second timeout and a 20 second error retry.
func NewTileLoader(provider TileProvider, options TileLoaderOptions) *TileLoader {
	if options.MaxTiles <= 0 {
		options.MaxTiles = 192
	}
	if options.Parallel <= 0 {
		options.Parallel = 6
	}
	if options.Timeout <= 0 {
		options.Timeout = 15 * time.Second
	}
	if options.ErrorRetry <= 0 {
		options.ErrorRetry = 20 * time.Second
	}
	if provider == nil {
		provider = TileProviderFunc(func(context.Context, TileID) (image.Image, error) {
			return nil, ErrTileUnavailable
		})
	}
	return &TileLoader{provider: provider, options: options, entries: make(map[TileID]*tileEntry)}
}

// Options returns the loader's normalized options.
func (l *TileLoader) Options() TileLoaderOptions { return l.options }

// Image returns a decoded tile, if cached, and marks it recently used.
func (l *TileLoader) Image(id TileID) image.Image {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	entry := l.entries[id]
	if entry == nil || entry.image == nil {
		return nil
	}
	entry.used = time.Now()
	return entry.image
}

// Error returns the last load error for a tile, if any.
func (l *TileLoader) Error(id TileID) error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if entry := l.entries[id]; entry != nil {
		return entry.err
	}
	return nil
}

// Request starts loading a tile if it is missing, stale after an error, or not
// already in flight. It never blocks. Excess requests beyond the parallelism
// bound are skipped and retried by the next Request; they are not queued.
func (l *TileLoader) Request(id TileID) {
	if l == nil || !id.Valid() {
		return
	}
	now := time.Now()
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return
	}
	entry := l.entries[id]
	if entry != nil {
		entry.used = now
		if entry.loading || entry.image != nil ||
			(entry.err != nil && now.Sub(entry.fetched) < l.options.ErrorRetry) {
			l.mu.Unlock()
			return
		}
	}
	if l.active >= l.options.Parallel {
		l.mu.Unlock()
		return
	}
	if entry == nil {
		entry = &tileEntry{used: now}
		l.entries[id] = entry
	}
	entry.loading, entry.used = true, now
	l.active++
	l.mu.Unlock()
	go l.load(id, entry)
}

func (l *TileLoader) load(id TileID, entry *tileEntry) {
	ctx, cancel := context.WithTimeout(context.Background(), l.options.Timeout)
	img, err := l.provider.Tile(ctx, id)
	cancel()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.active--
	entry.loading = false
	entry.fetched = time.Now()
	if l.closed {
		return
	}
	entry.image, entry.err = img, err
	l.version++
	l.evictLocked()
}

// Apply stores an already-loaded image or error. It is used by synchronous
// hosts and tests; a nil image with a nil error clears the tile.
func (l *TileLoader) Apply(id TileID, img image.Image, err error) {
	if l == nil || !id.Valid() {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	entry := l.entries[id]
	if entry == nil {
		entry = &tileEntry{}
		l.entries[id] = entry
	}
	entry.image, entry.err = img, err
	entry.fetched, entry.used, entry.loading = time.Now(), time.Now(), false
	l.version++
	l.evictLocked()
}

// Fetch loads a tile synchronously and stores it. It returns a cached image
// when possible; this is the path used by static HTML rendering.
func (l *TileLoader) Fetch(ctx context.Context, id TileID) (image.Image, error) {
	if l == nil {
		return nil, ErrTileUnavailable
	}
	if img := l.Image(id); img != nil {
		return img, nil
	}
	img, err := l.provider.Tile(ctx, id)
	l.Apply(id, img, err)
	return img, err
}

// Poll reports whether any tile completed since the previous call. UI hosts use
// it from their update loop to request a repaint for newly available tiles.
func (l *TileLoader) Poll() bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.version == l.polled {
		return false
	}
	l.polled = l.version
	return true
}

// Version returns the completion counter, useful for diagnostics and tests.
func (l *TileLoader) Version() uint64 {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.version
}

// Ready reports how many of the supplied tiles have decoded images.
func (l *TileLoader) Ready(ids []TileID) int {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	count := 0
	for _, id := range ids {
		if entry := l.entries[id]; entry != nil && entry.image != nil {
			count++
		}
	}
	return count
}

// Failed reports how many of the supplied tiles have a load error.
func (l *TileLoader) Failed(ids []TileID) int {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	count := 0
	for _, id := range ids {
		if entry := l.entries[id]; entry != nil && entry.err != nil && entry.image == nil {
			count++
		}
	}
	return count
}

// Loading reports the number of in-flight requests.
func (l *TileLoader) Loading() int {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.active
}

// Len reports the number of cached entries, including failures.
func (l *TileLoader) Len() int {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries)
}

// Close prevents further loads and releases cached images. A closed loader
// returns no images.
func (l *TileLoader) Close() {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
	for id, entry := range l.entries {
		if !entry.loading {
			delete(l.entries, id)
		}
	}
}

func (l *TileLoader) evictLocked() {
	limit := l.options.MaxTiles
	if len(l.entries) <= limit {
		return
	}
	for len(l.entries) > limit {
		var oldestTile TileID
		var oldest *tileEntry
		for id, entry := range l.entries {
			if entry.loading || entry.image == nil {
				continue
			}
			if oldest == nil || entry.used.Before(oldest.used) {
				oldestTile, oldest = id, entry
			}
		}
		if oldest == nil {
			return
		}
		delete(l.entries, oldestTile)
	}
}

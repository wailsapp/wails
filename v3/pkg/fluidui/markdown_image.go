package fluidui

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	defaultMarkdownImageWidth  = 480
	defaultMarkdownImageHeight = 360
	maxMarkdownImageBytes      = 32 << 20
	maxMarkdownImageSide       = 16384
	maxMarkdownImagePixels     = 16_000_000
)

// MarkdownImageOptions configures inline images. Local paths are resolved
// relative to BaseDir (the working directory when empty) and may not escape
// it. Data URLs are decoded in memory. Network sources are rejected unless
// AllowNetwork is set, and Load can replace the built-in loader for an
// application-owned source scheme. Load runs on a background goroutine.
type MarkdownImageOptions struct {
	// MaxWidth and MaxHeight cap the displayed size in logical points while
	// preserving the source aspect ratio. Zero uses 480x360. Images are never
	// enlarged beyond their intrinsic size.
	MaxWidth, MaxHeight float64
	// BaseDir anchors relative and file: sources. Paths outside it are
	// rejected. Empty uses the current working directory.
	BaseDir string
	// AllowNetwork permits http and https sources. It is off by default.
	AllowNetwork bool
	// Load optionally loads a source off the UI goroutine. Returning a nil
	// bitmap with a nil error is treated as a failure.
	Load func(source string) (*Bitmap, error)
}

func (o MarkdownImageOptions) normalized() (MarkdownImageOptions, error) {
	if o.MaxWidth < 0 || o.MaxHeight < 0 {
		return o, fmt.Errorf("markdown image limits must not be negative")
	}
	if o.MaxWidth == 0 {
		o.MaxWidth = defaultMarkdownImageWidth
	}
	if o.MaxHeight == 0 {
		o.MaxHeight = defaultMarkdownImageHeight
	}
	if o.BaseDir == "" {
		if directory, err := os.Getwd(); err == nil {
			o.BaseDir = directory
		}
	}
	if o.BaseDir != "" {
		absolute, err := filepath.Abs(o.BaseDir)
		if err != nil {
			return o, fmt.Errorf("markdown image base directory: %w", err)
		}
		o.BaseDir = absolute
	}
	return o, nil
}

type markdownImageStatus uint8

const (
	markdownImagePending markdownImageStatus = iota
	markdownImageReady
	markdownImageFailed
)

type markdownImageEntry struct {
	status markdownImageStatus
	bitmap *Bitmap
	err    error
}

// markdownImageCache decodes each source once per view. All decoding happens
// off the UI goroutine; the UI only takes the mutex long enough to read a
// completed entry or register a new request.
type markdownImageCache struct {
	options MarkdownImageOptions

	mu      sync.Mutex
	entries map[string]*markdownImageEntry
	pending int
	idle    chan struct{}
	version uint64
}

func newMarkdownImageCache(options MarkdownImageOptions) *markdownImageCache {
	return &markdownImageCache{options: options, entries: map[string]*markdownImageEntry{}}
}

// request returns the current entry, starting a load when this is the first
// request for source.
func (c *markdownImageCache) request(source string) *markdownImageEntry {
	c.mu.Lock()
	if entry := c.entries[source]; entry != nil {
		c.mu.Unlock()
		return entry
	}
	entry := &markdownImageEntry{status: markdownImagePending}
	c.entries[source] = entry
	if c.pending == 0 {
		c.idle = make(chan struct{})
	}
	c.pending++
	c.mu.Unlock()

	go c.load(source, entry)
	return entry
}

func (c *markdownImageCache) load(source string, entry *markdownImageEntry) {
	bitmap, err := c.decode(source)
	if err == nil && bitmap == nil {
		err = fmt.Errorf("image loader returned no bitmap")
	}
	c.finish(source, entry, bitmap, err)
}

func (c *markdownImageCache) decode(source string) (bitmap *Bitmap, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			bitmap, err = nil, fmt.Errorf("image load failed: %v", recovered)
		}
	}()
	if err := validateMarkdownImageSource(source, c.options); err != nil {
		return nil, err
	}
	if c.options.Load != nil {
		return c.options.Load(source)
	}
	return loadMarkdownImage(c.options, source)
}

func (c *markdownImageCache) finish(source string, entry *markdownImageEntry, bitmap *Bitmap, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if bitmap != nil && err == nil {
		entry.status, entry.bitmap = markdownImageReady, bitmap
	} else {
		entry.status, entry.err = markdownImageFailed, err
	}
	c.version++
	c.pending--
	if c.pending == 0 {
		close(c.idle)
	}
	// The map is keyed by source; keep the parameter referenced for clarity
	// if the cache is ever shared across views.
	_ = source
}

func (c *markdownImageCache) state(source string) (status markdownImageStatus, bitmap *Bitmap, err error) {
	entry := c.request(source)
	c.mu.Lock()
	defer c.mu.Unlock()
	return entry.status, entry.bitmap, entry.err
}

func (c *markdownImageCache) currentVersion() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.version
}

func (c *markdownImageCache) wait(ctx context.Context) error {
	for {
		c.mu.Lock()
		pending, idle := c.pending, c.idle
		c.mu.Unlock()
		if pending == 0 {
			return nil
		}
		select {
		case <-idle:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func validateMarkdownImageSource(source string, options MarkdownImageOptions) error {
	raw := strings.TrimSpace(source)
	if raw == "" {
		return fmt.Errorf("image source is empty")
	}
	if strings.ContainsAny(raw, "\x00\r\n\t") {
		return fmt.Errorf("image source contains control characters")
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "data:") {
		if !strings.HasPrefix(lower, "data:image/") {
			return fmt.Errorf("unsupported data image source")
		}
		return nil
	}
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		if !options.AllowNetwork {
			return fmt.Errorf("network images are disabled")
		}
		return nil
	}
	if strings.HasPrefix(raw, "//") {
		return fmt.Errorf("network-relative image sources are not supported")
	}
	if colon := strings.IndexByte(raw, ':'); colon > 0 {
		scheme := lower[:colon]
		if len(scheme) == 1 && colon == 1 {
			return nil // Windows drive letter.
		}
		switch scheme {
		case "file":
			if strings.HasPrefix(lower, "file://") {
				parsed, err := url.Parse(raw)
				if err != nil || parsed.Host != "" && parsed.Host != "localhost" {
					return fmt.Errorf("remote file image sources are not supported")
				}
			}
			return nil
		case "javascript", "vbscript", "about", "blob":
			return fmt.Errorf("unsupported image source scheme %q", scheme)
		default:
			return fmt.Errorf("unsupported image source scheme %q", scheme)
		}
	}
	return nil
}

func loadMarkdownImage(options MarkdownImageOptions, source string) (*Bitmap, error) {
	raw := strings.TrimSpace(source)
	lower := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(lower, "data:image/"):
		return loadMarkdownDataImage(raw)
	case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"):
		return loadMarkdownNetworkImage(raw)
	default:
		path, err := markdownImagePath(options.BaseDir, raw)
		if err != nil {
			return nil, err
		}
		return loadMarkdownImageFile(path)
	}
}

func loadMarkdownDataImage(source string) (*Bitmap, error) {
	header, payload, ok := strings.Cut(source, ",")
	if !ok || !strings.HasSuffix(strings.ToLower(header), ";base64") {
		return nil, fmt.Errorf("inline images require base64 data")
	}
	mime := strings.ToLower(strings.TrimSuffix(strings.SplitN(header, ";", 2)[0], ";"))
	switch mime {
	case "data:image/png", "data:image/jpeg", "data:image/gif", "data:image/svg+xml":
	default:
		return nil, fmt.Errorf("unsupported inline image type %q", mime)
	}
	if len(payload) > base64.StdEncoding.EncodedLen(maxMarkdownImageBytes) {
		return nil, fmt.Errorf("inline image exceeds 32 MiB")
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return nil, fmt.Errorf("decode inline image: %w", err)
	}
	return decodeMarkdownImage(data)
}

func loadMarkdownNetworkImage(source string) (*Bitmap, error) {
	request, err := http.NewRequest(http.MethodGet, source, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 10 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return nil, fmt.Errorf("image request returned %s", response.Status)
	}
	if response.ContentLength > maxMarkdownImageBytes {
		return nil, fmt.Errorf("image exceeds 32 MiB")
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxMarkdownImageBytes+1))
	if err != nil {
		return nil, err
	}
	return decodeMarkdownImage(data)
}

func loadMarkdownImageFile(path string) (*Bitmap, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("image source is not a regular file")
	}
	if info.Size() > maxMarkdownImageBytes {
		return nil, fmt.Errorf("image exceeds 32 MiB")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxMarkdownImageBytes+1))
	if err != nil {
		return nil, err
	}
	return decodeMarkdownImage(data)
}

func markdownImagePath(baseDir, source string) (string, error) {
	if strings.HasPrefix(strings.ToLower(source), "file:") {
		parsed, err := url.Parse(source)
		if err != nil {
			return "", fmt.Errorf("invalid file image source: %w", err)
		}
		if parsed.Host != "" && parsed.Host != "localhost" {
			return "", fmt.Errorf("remote file image sources are not supported")
		}
		return markdownContainedPath(baseDir, filepath.FromSlash(parsed.Path))
	}
	return markdownContainedPath(baseDir, filepath.FromSlash(source))
}

func markdownContainedPath(baseDir, source string) (string, error) {
	if baseDir == "" {
		return "", fmt.Errorf("image base directory is unavailable")
	}
	path := source
	if !filepath.IsAbs(path) {
		path = filepath.Join(baseDir, path)
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(baseDir, absolute)
	if err != nil {
		return "", err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("image path escapes the base directory")
	}
	return absolute, nil
}

func decodeMarkdownImage(data []byte) (*Bitmap, error) {
	if len(data) > maxMarkdownImageBytes {
		return nil, fmt.Errorf("image exceeds 32 MiB")
	}
	if isSVG(data) {
		return DecodeSVG(data)
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("unsupported image: %w", err)
	}
	switch format {
	case "png", "jpeg", "gif":
	default:
		return nil, fmt.Errorf("unsupported image format %q", format)
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxMarkdownImageSide || config.Height > maxMarkdownImageSide ||
		int64(config.Width)*int64(config.Height) > maxMarkdownImagePixels {
		return nil, fmt.Errorf("image dimensions exceed 16 megapixels or 16384 pixels per side")
	}
	return DecodeBitmap(bytes.NewReader(data))
}

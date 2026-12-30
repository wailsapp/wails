package viewdoc

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	maxAssetBytes  = 32 << 20
	maxAssetSide   = 16384
	maxAssetPixels = 16_000_000
)

type assetEntry struct {
	bitmap   *fluidui.Bitmap
	modified time.Time
	size     int64
}

// assetCache holds what a resolver has decoded. A view's images load off the UI
// thread, several at once, so it is locked; decoding is not, so loads overlap.
type assetCache struct {
	mu      sync.Mutex
	entries map[string]assetEntry
}

func (c *assetCache) get(key string) (assetEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	return entry, ok
}

func (c *assetCache) put(key string, entry assetEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = entry
}

// NewAssetResolver loads local PNG, JPEG and GIF assets relative to the project
// directory, plus inline base64 image data. It may be called from any goroutine.
// Successful decodes are shared; local files are refreshed when changed. Remote
// URLs return an explicit error so opening a project never starts downloads.
func NewAssetResolver(projectDir string) func(string) (*fluidui.Bitmap, error) {
	cache := &assetCache{entries: map[string]assetEntry{}}
	return func(source string) (*fluidui.Bitmap, error) {
		if strings.HasPrefix(source, "data:image/") {
			return resolveInlineAsset(source, cache)
		}
		path, err := assetPath(projectDir, source)
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() || info.Size() > maxAssetBytes {
			return nil, fmt.Errorf("asset must be a regular image file no larger than 32 MiB")
		}
		if old, ok := cache.get(path); ok && old.modified.Equal(info.ModTime()) && old.size == info.Size() {
			return old.bitmap, nil
		}
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, maxAssetBytes+1))
		if err != nil {
			return nil, err
		}
		bitmap, err := decodeAsset(data)
		if err != nil {
			return nil, err
		}
		cache.put(path, assetEntry{bitmap: bitmap, modified: info.ModTime(), size: info.Size()})
		return bitmap, nil
	}
}

// NewFSAssetResolver loads images for a running application from fsys, relative
// to dir, plus inline base64 image data. Like NewAssetResolver it never downloads,
// and may be called from any goroutine.
func NewFSAssetResolver(fsys fs.FS, dir string) func(string) (*fluidui.Bitmap, error) {
	cache := &assetCache{entries: map[string]assetEntry{}}
	return func(source string) (*fluidui.Bitmap, error) {
		if strings.HasPrefix(source, "data:image/") {
			return resolveInlineAsset(source, cache)
		}
		if u, err := url.Parse(source); err != nil || u.Scheme != "" || u.Host != "" {
			return nil, fmt.Errorf("image %q is not loaded; use a file beside the view", source)
		}
		name := path.Join(dir, source)
		if old, ok := cache.get(name); ok {
			return old.bitmap, nil
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		if len(data) > maxAssetBytes {
			return nil, fmt.Errorf("asset must be no larger than 32 MiB")
		}
		bitmap, err := decodeAsset(data)
		if err != nil {
			return nil, err
		}
		cache.put(name, assetEntry{bitmap: bitmap})
		return bitmap, nil
	}
}

func assetPath(projectDir, source string) (string, error) {
	if source == "" {
		return "", fmt.Errorf("image source is empty")
	}
	if filepath.IsAbs(source) {
		return filepath.Clean(source), nil
	}
	u, err := url.Parse(source)
	if err != nil {
		return "", err
	}
	if u.Scheme == "file" && (u.Host == "" || u.Host == "localhost") {
		return filepath.FromSlash(u.Path), nil
	}
	if u.Scheme != "" || u.Host != "" {
		return "", fmt.Errorf("remote image %q is not loaded; use a local project asset", source)
	}
	return filepath.Abs(filepath.Join(projectDir, source))
}

func resolveInlineAsset(source string, cache *assetCache) (*fluidui.Bitmap, error) {
	if old, ok := cache.get(source); ok {
		return old.bitmap, nil
	}
	data, err := inlineAssetData(source)
	if err != nil {
		return nil, err
	}
	bitmap, err := decodeAsset(data)
	if err != nil {
		return nil, err
	}
	cache.put(source, assetEntry{bitmap: bitmap})
	return bitmap, nil
}

func decodeAsset(data []byte) (*fluidui.Bitmap, error) {
	if err := validateAssetData(data); err != nil {
		return nil, err
	}
	return fluidui.DecodeBitmap(bytes.NewReader(data))
}

func inlineAssetData(source string) ([]byte, error) {
	header, payload, ok := strings.Cut(source, ",")
	if !ok || !strings.HasSuffix(header, ";base64") {
		return nil, fmt.Errorf("inline images require base64 data")
	}
	if len(payload) > base64.StdEncoding.EncodedLen(maxAssetBytes) {
		return nil, fmt.Errorf("inline image exceeds 32 MiB")
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return nil, err
	}
	if len(data) > maxAssetBytes {
		return nil, fmt.Errorf("inline image exceeds 32 MiB")
	}
	return data, nil
}

func validateAssetData(data []byte) error {
	if len(data) > maxAssetBytes {
		return fmt.Errorf("image exceeds 32 MiB")
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("not a supported image: %w", err)
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxAssetSide || config.Height > maxAssetSide || int64(config.Width)*int64(config.Height) > maxAssetPixels {
		return fmt.Errorf("image dimensions exceed 16 megapixels or 16384 pixels per side")
	}
	return nil
}

//go:build !js

package cjk

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// ErrNotCached means the font is not in the cache and downloading was not allowed.
var ErrNotCached = errors.New("cjk font: not in the local cache")

// CacheDir returns the directory holding downloaded fonts:
// os.UserCacheDir()/wails/fluidui/fonts.
func CacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "wails", "fluidui", "fonts"), nil
}

// Load returns the font from the local cache. A missing or corrupt cache file is
// downloaded from URL when download is true, verified against SHA256, and stored
// atomically; otherwise Load returns ErrNotCached. The returned bytes are
// immutable.
func Load(ctx context.Context, download bool) ([]byte, error) {
	dir, err := CacheDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, FileName)
	if data, err := os.ReadFile(path); err == nil && Verify(data) == nil {
		return data, nil
	}
	if !download {
		return nil, fmt.Errorf("%w (%s); set download to fetch it from %s", ErrNotCached, path, URL)
	}
	data, err := Download(ctx, URL)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(dir, FileName+".*.tmp")
	if err != nil {
		return nil, err
	}
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		os.Remove(tmp.Name())
		return nil, err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		os.Remove(tmp.Name())
		return nil, err
	}
	return data, nil
}

// Download fetches url and verifies the result against SHA256.
func Download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cjk font: %s: %s", url, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 2*Size))
	if err != nil {
		return nil, err
	}
	if err := Verify(data); err != nil {
		return nil, fmt.Errorf("%s: %w", url, err)
	}
	return data, nil
}

//go:build !js

package main

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed assets
var assets embed.FS

type fileStore struct{ path string }

func newStore() Store {
	return fileStore{filepath.Join(os.TempDir(), "wails-wasm-example.txt")}
}

func (s fileStore) Save(value string) error { return os.WriteFile(s.path, []byte(value), 0o600) }

func (s fileStore) Load() (string, error) {
	value, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(value), err
}

func assetOptions() application.AssetOptions {
	return application.AssetOptions{Handler: application.AssetFileServerFS(assets)}
}

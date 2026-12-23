package main

import (
	"bytes"
	"embed"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"sync"
)

// Fixed local photographs make the visual study reproducible and usable offline.
// Decode once; Renderer.DrawBitmap retains each image's GPU texture per backend.
//
//go:embed photos/*.jpg
var musicPhotoFiles embed.FS

var musicPhotos = sync.OnceValues(func() ([]*fluidui.Bitmap, error) {
	entries, err := musicPhotoFiles.ReadDir("photos")
	if err != nil {
		return nil, err
	}
	if len(entries) != 8 {
		return nil, fmt.Errorf("music study needs 8 bundled photographs, got %d", len(entries))
	}
	photos := make([]*fluidui.Bitmap, 0, len(entries))
	for _, entry := range entries {
		data, err := musicPhotoFiles.ReadFile("photos/" + entry.Name())
		if err != nil {
			return nil, err
		}
		photo, err := fluidui.DecodeBitmap(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("music photograph %s: %w", entry.Name(), err)
		}
		photos = append(photos, photo)
	}
	return photos, nil
})

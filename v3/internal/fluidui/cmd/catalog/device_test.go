package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
)

func TestCatalogCaptureRejectsUnsafeDeviceBeforeAccessingFrame(t *testing.T) {
	for _, device := range []gpudevice.Info{
		{},
		{Verified: true, Software: false, TestOnlySoftware: true},
		{Verified: false, Software: true, TestOnlySoftware: true},
		{Verified: true, Software: true, TestOnlySoftware: false},
	} {
		path := filepath.Join(t.TempDir(), "frame.png")
		if err := writeCapture(path, nil, device); err == nil || !strings.Contains(err.Error(), "verified software device") {
			t.Fatalf("device %+v: %v", device, err)
		}
		for _, name := range []string{path, path + ".json"} {
			if _, err := os.Stat(name); !os.IsNotExist(err) {
				t.Fatalf("rejected capture created %s: %v", name, err)
			}
		}
	}
}

package stage

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func writeNativePNG(t *testing.T, dir, name string, frame image.Image) {
	t.Helper()
	if dir == "" {
		return
	}
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr, closeErr := png.Encode(out, frame), out.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatalf("native capture: encode=%v close=%v", encodeErr, closeErr)
	}
}

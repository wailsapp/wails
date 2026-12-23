package viewdoc

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func assetPNG(t *testing.T, width int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, 3))
	img.SetNRGBA(0, 0, color.NRGBA{R: 200, G: 40, B: 60, A: 255})
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestAssetResolverCachesLocalFilesAndRefreshesChangedAssets(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "logo.png")
	if err := os.WriteFile(path, assetPNG(t, 2), 0600); err != nil {
		t.Fatal(err)
	}
	resolve := NewAssetResolver(directory)
	first, err := resolve("logo.png")
	if err != nil {
		t.Fatal(err)
	}
	second, err := resolve(path)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("relative and absolute source did not share immutable bitmap")
	}
	if err := os.WriteFile(path, assetPNG(t, 5), 0600); err != nil {
		t.Fatal(err)
	}
	changed, err := resolve("logo.png")
	if err != nil {
		t.Fatal(err)
	}
	width, height := changed.Size()
	if changed == first || width != 5 || height != 3 {
		t.Fatal("changed image did not invalidate asset cache")
	}
}

func TestAssetResolverInlineAndMissingFiles(t *testing.T) {
	resolve := NewAssetResolver(t.TempDir())
	source := "data:image/png;base64," + base64.StdEncoding.EncodeToString(assetPNG(t, 4))
	first, err := resolve(source)
	if err != nil {
		t.Fatal(err)
	}
	second, err := resolve(source)
	if err != nil || first != second {
		t.Fatal("inline image was not cached")
	}
	for _, source := range []string{"https://example.com/logo.png", "//example.com/logo.png", "file://remote/logo.png", "data:image/png;base64,invalid", "missing.png"} {
		if _, err := resolve(source); err == nil {
			t.Errorf("invalid source %q succeeded", source)
		}
	}
}

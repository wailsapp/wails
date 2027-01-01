package atlas

import (
	"image"
	"runtime"
	"testing"
	"weak"
)

func TestBrowserRecoveryUploadsFollowAtlasMoves(t *testing.T) {
	i := NewImage(4, 3, ImageTypeRegular)
	i.rememberBrowserPixels([]byte{1, 2, 3, 4, 5, 6, 7, 8}, image.Rect(1, 1, 3, 2))
	i.rememberBrowserPixels([]byte{9, 10, 11, 12}, image.Rect(2, 1, 3, 2))
	relocated := NewImage(4, 3, ImageTypeRegular)
	relocated.moveTo(i)
	if got := i.pixels[20:28]; string(got) != string([]byte{1, 2, 3, 4, 9, 10, 11, 12}) {
		t.Fatalf("pixels after migration: %v", got)
	}
	if i.pixels[0] != 0 || i.pixels[47] != 0 {
		t.Fatal("padding not clear")
	}
	i.forgetBrowserPixels()
	if i.pixels != nil {
		t.Fatal("disposed/drawn image retains upload buffer")
	}
	if _, ok := browserImages[weak.Make(i)]; ok {
		t.Fatal("disposed image retains registry entry")
	}
}

func TestBrowserRecoveryRegistryDoesNotOwnImages(t *testing.T) {
	makeImage := func() weak.Pointer[Image] {
		i := NewImage(8, 8, ImageTypeRegular)
		i.rememberBrowserPixels(make([]byte, 256), image.Rect(0, 0, 8, 8))
		return weak.Make(i)
	}
	key := makeImage()
	runtime.GC()
	if key.Value() != nil {
		t.Fatal("registry retained unreachable image and CPU upload")
	}
	RestoreBrowserPixels()
	if _, ok := browserImages[key]; ok {
		t.Fatal("dead registry entry not swept")
	}
}

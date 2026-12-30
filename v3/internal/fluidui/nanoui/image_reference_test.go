//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"image"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestImageContainFitsBoundsAndPreservesAspectRatio(t *testing.T) {
	bitmap := splitBitmap(t, 40, 20, color.NRGBA{R: 0xff, A: 0xff}, color.NRGBA{B: 0xff, A: 0xff})
	view, frame := renderImage(t, Light(), ImageProps{Image: bitmap}, 120, 120)
	bounds, ok := view.Bounds("image")
	if !ok || bounds.W != 120 || bounds.H != 120 {
		t.Fatalf("bounds = %+v, present=%t", bounds, ok)
	}
	// A 2:1 bitmap contained in a square occupies 120x60, centered vertically.
	if got := pixelAt(frame, 80, 25); got != fluidui.RGB(0xf5f5f7) {
		t.Fatalf("letterbox pixel = %v, want background", got)
	}
	if got := pixelAt(frame, 80, 115); got != fluidui.RGB(0xf5f5f7) {
		t.Fatalf("bottom letterbox pixel = %v, want background", got)
	}
	if got := pixelAt(frame, 40, 80); got != fluidui.RGB(0xff0000) {
		t.Fatalf("left half = %v, want red", got)
	}
	if got := pixelAt(frame, 120, 80); got != fluidui.RGB(0x0000ff) {
		t.Fatalf("right half = %v, want blue", got)
	}
}

func TestImageCoverFillsBoundsAndPreservesAspectRatio(t *testing.T) {
	bitmap := splitBitmap(t, 40, 20, color.NRGBA{R: 0xff, A: 0xff}, color.NRGBA{B: 0xff, A: 0xff})
	_, frame := renderImage(t, Light(), ImageProps{Image: bitmap, Fit: fluidui.ImageCover}, 120, 120)
	// Cover scales the 2:1 bitmap to 240x120 and crops the horizontal overflow.
	for _, tc := range []struct {
		x, y int
		want color.NRGBA
	}{
		{21, 21, fluidui.RGB(0xff0000)},
		{75, 80, fluidui.RGB(0xff0000)},
		{85, 80, fluidui.RGB(0x0000ff)},
		{139, 139, fluidui.RGB(0x0000ff)},
	} {
		if got := pixelAt(frame, tc.x, tc.y); got != tc.want {
			t.Errorf("pixel (%d,%d) = %v, want %v", tc.x, tc.y, got, tc.want)
		}
	}
}

func TestImageCornerRadiusClipsBitmap(t *testing.T) {
	bitmap := solidBitmap(t, 40, 20, color.NRGBA{G: 0xff, A: 0xff})
	_, frame := renderImage(t, Light(), ImageProps{Image: bitmap, Fit: fluidui.ImageCover, Radius: 24}, 120, 120)
	if got := pixelAt(frame, 21, 21); got != fluidui.RGB(0xf5f5f7) {
		t.Fatalf("rounded corner = %v, want background", got)
	}
	if got := pixelAt(frame, 80, 80); got != fluidui.RGB(0x00ff00) {
		t.Fatalf("image center = %v, want green", got)
	}
}

func TestImageOpacityBlendsWithBackground(t *testing.T) {
	bitmap := solidBitmap(t, 40, 20, color.NRGBA{R: 0xff, A: 0xff})
	opacity := 0.5
	_, frame := renderImage(t, Light(), ImageProps{Image: bitmap, Fit: fluidui.ImageFill, Opacity: &opacity}, 120, 120)
	got := pixelAt(frame, 80, 80)
	want := color.NRGBA{R: 0xfa, G: 0x7b, B: 0x7b, A: 0xff}
	if !nearColor(got, want, 4) {
		t.Fatalf("half-opacity pixel = %v, want approximately %v", got, want)
	}

	zero := 0.0
	_, frame = renderImage(t, Light(), ImageProps{Image: bitmap, Fit: fluidui.ImageFill, Opacity: &zero}, 120, 120)
	if got := pixelAt(frame, 80, 80); got != fluidui.RGB(0xf5f5f7) {
		t.Fatalf("zero-opacity pixel = %v, want background", got)
	}
}

func renderImage(t *testing.T, theme fluidui.Theme, props ImageProps, width, height float64) (*fluidui.UI, *image.RGBA) {
	t.Helper()
	image := NewImage("image", props).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(width), Height: fluidui.Px(height)})
	return draw(t, theme, image)
}

func splitBitmap(t *testing.T, width, height int, left, right color.NRGBA) *fluidui.Bitmap {
	t.Helper()
	source := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			fill := left
			if x >= width/2 {
				fill = right
			}
			source.Set(x, y, fill)
		}
	}
	bitmap, err := fluidui.NewBitmap(source)
	if err != nil {
		t.Fatal(err)
	}
	return bitmap
}

func nearColor(got, want color.NRGBA, tolerance int) bool {
	difference := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	return difference(got.R, want.R) <= tolerance &&
		difference(got.G, want.G) <= tolerance &&
		difference(got.B, want.B) <= tolerance &&
		difference(got.A, want.A) <= tolerance
}

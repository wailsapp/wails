package nanoui

import (
	"bytes"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
)

func TestImageDefaultsPreserveAspectRatio(t *testing.T) {
	bitmap := solidBitmap(t, 40, 20, color.NRGBA{R: 0xff, A: 0xff})
	image := NewImage("image", ImageProps{Image: bitmap})
	if image.Widget.Kind != fluidui.ImageKind {
		t.Fatalf("kind = %q", image.Widget.Kind)
	}
	if image.Widget.Image != bitmap {
		t.Fatal("image bitmap was not retained")
	}
	if image.Widget.ImageFit != fluidui.ImageContain {
		t.Fatalf("fit = %q, want contain", image.Widget.ImageFit)
	}
	if image.Widget.ImageRadius != 0 {
		t.Fatalf("radius = %v, want zero", image.Widget.ImageRadius)
	}
	if image.Widget.Opacity != nil {
		t.Fatalf("opacity = %v, want inherited 1", *image.Widget.Opacity)
	}
	options := image.Widget.Accessibility
	if options == nil || options.Role != fluidui.AccessibilityPresentation || options.Label != nil {
		t.Fatalf("accessibility = %#v", options)
	}
}

func TestImageAppliesFitRadiusOpacityAndSemantics(t *testing.T) {
	bitmap := solidBitmap(t, 10, 10, color.NRGBA{R: 0xff, A: 0xff})
	opacity := 0.4
	image := NewImage("image", ImageProps{
		Image:       bitmap,
		Fit:         fluidui.ImageCover,
		Radius:      24,
		Opacity:     &opacity,
		Label:       "A red square",
		Description: "Used to verify image semantics",
	})
	if image.Widget.ImageFit != fluidui.ImageCover || image.Widget.ImageRadius != 24 {
		t.Fatalf("fit/radius = %q/%v", image.Widget.ImageFit, image.Widget.ImageRadius)
	}
	if image.Widget.Opacity == nil || *image.Widget.Opacity != opacity {
		t.Fatalf("opacity = %v, want %v", image.Widget.Opacity, opacity)
	}
	options := image.Widget.Accessibility
	if options == nil || options.Role != fluidui.AccessibilityText ||
		options.Label == nil || *options.Label != "A red square" ||
		options.Description != "Used to verify image semantics" {
		t.Fatalf("accessibility = %#v", options)
	}
}

func TestImageNormalizesInvalidConfiguration(t *testing.T) {
	bitmap := solidBitmap(t, 4, 2, color.NRGBA{A: 0xff})
	opacity := 2.5
	image := NewImage("image", ImageProps{
		Image:   bitmap,
		Fit:     fluidui.ImageFit("unknown"),
		Radius:  -8,
		Opacity: &opacity,
	})
	if image.Widget.ImageFit != fluidui.ImageContain {
		t.Fatalf("fit = %q, want contain", image.Widget.ImageFit)
	}
	if image.Widget.ImageRadius != 0 {
		t.Fatalf("radius = %v, want zero", image.Widget.ImageRadius)
	}
	if image.Widget.Opacity == nil || *image.Widget.Opacity != 1 {
		t.Fatalf("opacity = %v, want 1", image.Widget.Opacity)
	}

	nan := math.NaN()
	image = NewImage("image", ImageProps{Image: bitmap, Radius: nan, Opacity: &nan})
	if image.Widget.ImageRadius != 0 || image.Widget.Opacity == nil || *image.Widget.Opacity != 1 {
		t.Fatalf("non-finite radius/opacity = %v/%v", image.Widget.ImageRadius, image.Widget.Opacity)
	}
}

func TestImageAcceptsNativelyDecodedBitmap(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 6, 3))
	for y := range 3 {
		for x := range 6 {
			source.SetRGBA(x, y, color.RGBA{R: uint8(x * 40), G: uint8(y * 60), B: 0x80, A: 0xff})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}
	bitmap, err := fluidui.DecodeBitmap(&encoded)
	if err != nil {
		t.Fatal(err)
	}
	if width, height := bitmap.Size(); width != 6 || height != 3 {
		t.Fatalf("decoded size = %dx%d", width, height)
	}
	image := NewImage("image", ImageProps{Image: bitmap})
	if image.Widget.Image != bitmap {
		t.Fatal("decoded bitmap was not retained")
	}
	if image.Widget.ImageFit != fluidui.ImageContain {
		t.Fatalf("fit = %q", image.Widget.ImageFit)
	}
}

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

func TestImageAccessibilityTreeExposesLabel(t *testing.T) {
	bitmap := solidBitmap(t, 8, 8, color.NRGBA{A: 0xff})
	view := fluidui.NewUI()
	image := NewImage("image", ImageProps{
		Image:       bitmap,
		Label:       "Project preview",
		Description: "A generated gradient",
	}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(80), Height: fluidui.Px(80)})
	if err := view.AddTree(image); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 120, H: 120}); err != nil {
		t.Fatal(err)
	}
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID != "image" {
			continue
		}
		if node.Role != fluidui.AccessibilityText || node.Name != "Project preview" || node.Description != "A generated gradient" {
			t.Fatalf("node = %#v", node)
		}
		return
	}
	t.Fatal("image is missing from the accessibility tree")
}

func TestImageDemoSectionsPreserveEarlierContent(t *testing.T) {
	for _, tc := range []struct {
		name string
		tree fluidui.Element
		ids  []string
	}{
		{
			name: "showcase",
			tree: NewShowcase(),
			ids: []string{
				"nanoui-card-overview", "nanoui-scrollview-title", "nanoui-divider-horizontal",
				"nanoui-text-title", "nanoui-rich-text-title",
				"nanoui-image-contain", "nanoui-image-cover", "nanoui-image-radius", "nanoui-image-opacity",
			},
		},
		{
			name: "demo",
			tree: NewDemo(),
			ids: []string{
				"text-scale-large", "scroll-view-focus", "rich-text-card-basic",
				"image-contain", "image-cover", "image-radius", "image-opacity",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := fluidui.NewUI()
			if err := view.AddTree(tc.tree); err != nil {
				t.Fatal(err)
			}
			if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
				t.Fatal(err)
			}
			for _, id := range tc.ids {
				widget, ok := view.Lookup(id)
				if !ok {
					t.Fatalf("%s is missing", id)
				}
				if bounds, ok := view.Bounds(id); !ok || bounds.W <= 0 || bounds.H <= 0 {
					t.Fatalf("%s bounds = %+v, present=%t", id, bounds, ok)
				}
				if id == "image-contain" || id == "image-cover" || id == "image-radius" || id == "image-opacity" ||
					id == "nanoui-image-contain" || id == "nanoui-image-cover" || id == "nanoui-image-radius" || id == "nanoui-image-opacity" {
					if widget.Kind != fluidui.ImageKind {
						t.Fatalf("%s kind = %q", id, widget.Kind)
					}
				}
			}
		})
	}
}

func renderImage(t *testing.T, theme fluidui.Theme, props ImageProps, width, height float64) (*fluidui.UI, *image.RGBA) {
	t.Helper()
	image := NewImage("image", props).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(width), Height: fluidui.Px(height)})
	return draw(t, theme, image)
}

func solidBitmap(t *testing.T, width, height int, fill color.NRGBA) *fluidui.Bitmap {
	t.Helper()
	source := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			source.Set(x, y, fill)
		}
	}
	bitmap, err := fluidui.NewBitmap(source)
	if err != nil {
		t.Fatal(err)
	}
	return bitmap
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

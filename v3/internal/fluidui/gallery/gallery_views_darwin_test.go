//go:build darwin

package gallery

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/skia"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

// These quiet shadow pixels distinguish opaque parent painting from transparent
// compositor tiles. Chrome 151 and 154 on macOS produce the same values; drawing
// every subtree directly, or putting every portal in a layer, changes them.
func TestMacOSReferenceCompositorShadowPixels(t *testing.T) {
	for _, tc := range []struct {
		view string
		x, y int
		gray uint8
	}{
		{"scroll", 403, 107, 10},
		{"dialog", 128, 194, 5},
		{"alertdialog", 128, 238, 5},
		{"sheet", 379, 20, 5},
		{"combobox", 30, 142, 9},
	} {
		t.Run(tc.view, func(t *testing.T) {
			r := testSkiaProfileRenderer(t, 772, 636, skia.ChromiumMacOS)
			r.Theme = NeutralDark()
			app, paint, err := GalleryView(tc.view, r.Theme)
			if err != nil {
				t.Fatal(err)
			}
			app.MeasureWidget = r.MeasureWidget
			if err := app.Layout(Rect{W: 772, H: 636}); err != nil {
				t.Fatal(err)
			}
			r.Clear()
			paint(r)
			app.Draw(r)
			want := color.RGBA{tc.gray, tc.gray, tc.gray, 255}
			if got := r.Image().RGBAAt(tc.x, tc.y); got != want {
				t.Fatalf("shadow at (%d,%d) = %v, browser reference %v", tc.x, tc.y, got, want)
			}
		})
	}
}

func testSkiaProfileRenderer(t *testing.T, width, height int, profile skia.Profile) *Renderer {
	t.Helper()
	library, err := filepath.Abs(filepath.Join("../native/skia/chromium", skia.LibraryName))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(library); os.IsNotExist(err) {
		t.Skip("build the local Skia library with scripts/build-fontations.py")
	} else if err != nil {
		t.Fatal(err)
	}
	r, err := NewSkiaRenderer(uihost.Key{}, width, height, 1, NeutralLight(), skia.Options{Library: library, FontFile: "../assets/Inter.ttf", Profile: profile})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	r.Clear()
	return r
}

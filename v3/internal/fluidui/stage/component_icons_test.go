package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func TestComponentIconsNativeOpacity(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			b, err := gpudraw.New(int(100*scale), int(48*scale), scale, "../assets/Inter.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, int(100*scale), int(48*scale), scale, theme, b)
			if err != nil {
				t.Fatal(err)
			}
			draw := func(icons fluidui.IconSlots) []byte {
				r.Clear()
				r.ButtonWithIcons(fluidui.Rect{X: 4, Y: 4, W: 36, H: 36}, "", fluidui.Ghost, fluidui.State{}, icons)
				r.ButtonWithIcons(fluidui.Rect{X: 52, Y: 4, W: 36, H: 36}, "", fluidui.Ghost, fluidui.State{Disabled: true}, icons)
				pix := make([]byte, int(100*scale)*int(48*scale)*4)
				b.Image().ReadPixels(pix)
				return pix
			}
			blank := draw(fluidui.IconSlots{})
			actual := draw(fluidui.IconSlots{Leading: lucide.Play})
			signal := func(left float64) float64 {
				sum := 0.
				for y := int(14 * scale); y < int(30*scale); y++ {
					for x := int(left * scale); x < int((left+16)*scale); x++ {
						i := (y*int(100*scale) + x) * 4
						for c := 0; c < 3; c++ {
							sum += math.Abs(float64(actual[i+c]) - float64(blank[i+c]))
						}
					}
				}
				return sum
			}
			normal, disabled := signal(14), signal(62)
			if normal < 1000 || math.Abs(disabled/normal-.5) > .04 {
				t.Fatalf("dark=%v scale=%g: missing icon or incorrect disabled opacity: %g %g", theme.Dark, scale, normal, disabled)
			}
			if b.Stats().TextureUploads != 0 {
				t.Fatal("component icon uploaded CPU pixels")
			}
			r.Close()
		}
	}
}

func TestComponentIconsNativeGallery(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			for _, size := range []image.Point{image.Pt(420, 636), image.Pt(1040, 900)} {
				b, err := gpudraw.New(int(float64(size.X)*scale), int(float64(size.Y)*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, int(float64(size.X)*scale), int(float64(size.Y)*scale), scale, theme, b)
				if err != nil {
					t.Fatal(err)
				}
				app, paint := gallery.FlexGallery(theme)
				app.MeasureWidget = r.MeasureWidget
				if err = app.Layout(fluidui.Rect{W: float64(size.X), H: float64(size.Y)}); err != nil {
					t.Fatal(err)
				}
				for _, scroll := range []float64{0, 700, 1e6} {
					if err = app.ScrollTo("body", 0, scroll); err != nil {
						t.Fatal(err)
					}
					r.Clear()
					paint(r)
					if scroll == 1e6 {
						if err = app.OpenContextMenu("choice-context", 120, 160); err != nil {
							t.Fatal(err)
						}
					}
					app.Draw(r)
					frame := image.NewRGBA(b.Image().Bounds())
					b.Image().ReadPixels(frame.Pix)
					if dir := os.Getenv("FLUIDUI_COMPONENT_CAPTURE_DIR"); dir != "" && scale == 1 && size.X == 1040 {
						mode := "light"
						if theme.Dark {
							mode = "dark"
						}
						path := filepath.Join(dir, fmt.Sprintf("components-icons-%s-%g.png", mode, scroll))
						f, err := os.Create(path)
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, frame)
						closeErr := f.Close()
						if err != nil {
							t.Fatal(err)
						}
						if closeErr != nil {
							t.Fatal(closeErr)
						}
					}
				}
				r.Close()
			}
		}
	}
}

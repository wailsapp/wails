package stage

import (
	"fmt"
	"image"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The studio's navigation, project and file rows paint their own glyphs; every page
// must draw at each viewport size, with an icon visible in each navigation item.
func TestApplicationDrawsNavigationIconsNative(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	pages := []string{"projects", "tasks", "files", "dynamic", "settings"}
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark-%t", dark), func(t *testing.T) {
			d, err := fluiduidemo.NewApplication(dark)
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			b, err := gpudraw.New(1280, 820, 1, "../assets/Inter.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 1280, 820, 1, fluiduidemo.ApplicationTheme(dark), b)
			if err != nil {
				b.Close()
				t.Fatal(err)
			}
			defer r.Close()
			r.Font = "Inter"
			d.UI.MeasureWidget = r.MeasureWidget
			for _, size := range []image.Point{{1280, 820}, {900, 680}, {680, 520}} {
				if err := r.Resize(size.X, size.Y); err != nil {
					t.Fatal(err)
				}
				if err := d.UI.Layout(fluidui.Rect{W: float64(size.X), H: float64(size.Y)}); err != nil {
					t.Fatal(err)
				}
				for _, page := range pages {
					if err := d.UI.SetTabsValue("studio-navigation", page); err != nil {
						t.Fatal(err)
					}
					r.Clear()
					d.UI.Draw(r)
					pixels := image.NewRGBA(b.Image().Bounds())
					b.Image().ReadPixels(pixels.Pix)
					for _, item := range pages {
						id := "studio-navigation::tab:" + item
						bounds, ok := d.UI.Bounds(id)
						if !ok {
							t.Fatalf("missing %s", id)
						}
						if n := navigationIconInk(pixels, bounds); n < 12 {
							t.Errorf("%dx%d %s page: the %s icon drew %d pixels", size.X, size.Y, page, item, n)
						}
					}
					saveEffectFrame(t, b, fmt.Sprintf("studio-%s-%dx%d-dark-%t.png", page, size.X, size.Y, dark))
				}
			}
		})
	}
}

// navigationIconInk counts the pixels in a navigation item's 16px icon box that differ
// from the item's own background, sampled from its padding left of the icon.
func navigationIconInk(pixels *image.RGBA, item fluidui.Rect) int {
	background := pixels.RGBAAt(int(item.X+4), int(item.Y+item.H/2))
	ink := 0
	for y := int(item.Y + 8); y < int(item.Y+24); y++ {
		for x := int(item.X + 12); x < int(item.X+28); x++ {
			c := pixels.RGBAAt(x, y)
			if channelDistance(c.R, background.R)+channelDistance(c.G, background.G)+channelDistance(c.B, background.B) > 96 {
				ink++
			}
		}
	}
	return ink
}

func channelDistance(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

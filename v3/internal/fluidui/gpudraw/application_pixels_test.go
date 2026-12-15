//go:build gpu_pixels

package gpudraw

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"testing"
)

func TestFluidUIApplicationGPU(t *testing.T) {
	for _, dark := range []bool{false, true} {
		d, err := fluiduidemo.NewApplication(dark)
		if err != nil {
			t.Fatal(err)
		}
		defer d.Close()
		b, err := New(1280, 820, 1, "../assets/Inter.ttf")
		if err != nil {
			t.Fatal(err)
		}
		r, err := fluidui.NewGPURenderer(uihost.Key{}, 1280, 820, 1, fluiduidemo.ApplicationTheme(dark), b)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		r.Font = "Inter"
		d.UI.MeasureWidget = r.MeasureWidget
		for _, size := range []image.Point{{1280, 820}, {900, 680}, {680, 520}} {
			if err = r.Resize(size.X, size.Y); err != nil {
				t.Fatal(err)
			}
			if err = d.UI.Layout(fluidui.Rect{W: float64(size.X), H: float64(size.Y)}); err != nil {
				t.Fatal(err)
			}
			for _, page := range []string{"projects", "tasks", "files", "settings"} {
				if err = d.UI.SetTabsValue("studio-navigation", page); err != nil {
					t.Fatal(err)
				}
				r.Clear()
				d.UI.Draw(r)
				saveFluidUI(t, textImagePixels(b.Image()), size, fmt.Sprintf("studio-%s-%dx%d-dark-%t", page, size.X, size.Y, dark))
			}
		}
	}
}

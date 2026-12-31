//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestMain verifies llvmpipe before any framebuffer readback.
func TestTabsGPU(t *testing.T) {
	for _, scale := range []float64{1, 2} {
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			t.Run(fmt.Sprintf("%gx/dark=%t", scale, theme.Dark), func(t *testing.T) {
				b, err := New(int(772*scale), int(640*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, b.width, b.height, scale, theme, b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app, _ := gallery.TabsGallery(theme)
				app.OnEvent = nil // Keep the status label stable while comparing panels.
				app.MeasureWidget = r.MeasureWidget
				paint := func() []byte {
					if err := app.Layout(fluidui.Rect{W: 772, H: 640}); err != nil {
						t.Fatal(err)
					}
					r.Clear()
					app.Draw(r)
					return textImagePixels(b.Image())
				}
				initial := paint()
				uploads := b.Stats().TextureUploads
				if !bytes.Equal(initial, paint()) || uploads != b.Stats().TextureUploads || b.Stats().DrawCalls == 0 {
					t.Fatal("unchanged tabs changed pixels, uploaded glyphs or submitted no draws")
				}
				if dir := os.Getenv("FLUIDUI_TABS_CAPTURE_DIR"); dir != "" {
					file, err := os.Create(filepath.Join(dir, fmt.Sprintf("tabs-%gx-%t.png", scale, theme.Dark)))
					if err != nil {
						t.Fatal(err)
					}
					err = png.Encode(file, &image.RGBA{Pix: initial, Stride: b.width * 4, Rect: image.Rect(0, 0, b.width, b.height)})
					closeErr := file.Close()
					if err != nil || closeErr != nil {
						t.Fatalf("save tabs frame: %v %v", err, closeErr)
					}
				}
				if err := app.SetTabsValue("profile-tabs", "password"); err != nil {
					t.Fatal(err)
				}
				if bytes.Equal(initial, paint()) {
					t.Fatal("panel selection left stale pixels")
				}
				if err := app.SetTabsValue("profile-tabs", "account"); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(initial, paint()) {
					t.Fatal("restoring selection did not restore the frame")
				}
				app.Focus("manual-overview")
				before := paint()
				app.KeyDown(fluidui.KeyDown, false)
				if value, _ := app.TabsValue("manual-tabs"); value != "overview" || app.Focused() != "manual-settings" {
					t.Fatal("manual arrow selected a panel")
				}
				app.KeyDown(fluidui.KeyEnter, false)
				if bytes.Equal(before, paint()) {
					t.Fatal("manual activation left stale pixels")
				}
			})
		}
	}
}

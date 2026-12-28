//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	components "github.com/wailsapp/wails/v3/internal/templates/fluid-components/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestMain verifies the configured test device before readback. The native demo never reads
// its hardware framebuffer.
func TestFluidUIGalleryGPU(t *testing.T) {
	for _, dark := range []bool{true, false} {
		t.Run(fmt.Sprintf("dark-%t", dark), func(t *testing.T) {
			demo, err := components.New(dark)
			if err != nil {
				t.Fatal(err)
			}
			theme := borealis.Light()
			if dark {
				theme = borealis.Dark()
			}
			b, err := New(1536, 1024, 1, "../assets/Manrope.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 1536, 1024, 1, theme, b)
			if err != nil {
				b.Close()
				t.Fatal(err)
			}
			defer r.Close()
			r.Font = "Manrope"
			demo.UI.MeasureWidget = r.MeasureWidget
			for _, size := range []image.Point{{1536, 1024}, {900, 680}, {680, 420}} {
				if err = r.Resize(size.X, size.Y); err != nil {
					t.Fatal(err)
				}
				if err = demo.UI.Layout(fluidui.Rect{W: float64(size.X), H: float64(size.Y)}); err != nil {
					t.Fatal(err)
				}
				_ = demo.UI.ScrollTo("gallery", 0, 0)
				paint := func() []byte { r.Clear(); demo.UI.Draw(r); return textImagePixels(b.Image()) }
				// The first paint may lazily upload glyph/icon atlases. Warm the
				// caches once, then require the next two static frames to be
				// byte-identical and upload-free.
				_ = paint()
				before := paint()
				uploads := b.Stats().TextureUploads
				if after := paint(); !bytes.Equal(before, after) || uploads != b.Stats().TextureUploads {
					t.Fatal("static gallery changed pixels or uploaded textures")
				}
				saveFluidUI(t, before, size, fmt.Sprintf("fluidui-%dx%d-dark-%t", size.X, size.Y, dark))
				if size.X == 1536 {
					if err = demo.UI.Focus("curve-gamma"); err != nil {
						t.Fatal(err)
					}
					saveFluidUI(t, paint(), size, fmt.Sprintf("fluidui-focus-dark-%t", dark))
					// Dismiss the focus tooltip, then bring a real primary
					// action into the viewport so hover/pressed are captured on
					// the control rather than at an off-screen coordinate.
					demo.UI.PointerDown(0, 0)
					demo.UI.PointerUp(0, 0)
					button, ok := demo.UI.Bounds("button-Primary")
					if !ok {
						t.Fatal("primary action is missing")
					}
					if err = demo.UI.ScrollTo("gallery", 0, max(0, button.Y-300)); err != nil {
						t.Fatal(err)
					}
					button, ok = demo.UI.Bounds("button-Primary")
					if !ok || button.Y < 90 || button.Y+button.H > float64(size.Y-36) {
						t.Fatalf("primary action is not in view after scrolling: %+v", button)
					}
					resting := paint()
					saveFluidUI(t, resting, size, fmt.Sprintf("fluidui-buttons-dark-%t", dark))
					x, y := button.X+button.W/2, button.Y+button.H/2
					demo.UI.PointerMove(x, y)
					// Pointer events set targets; the host advances the motion clock.
					demo.UI.Update(0)
					demo.UI.Update(150 * time.Millisecond)
					hover := paint()
					assertFluidUIControlChanged(t, resting, hover, size, button, "hover")
					saveFluidUI(t, hover, size, fmt.Sprintf("fluidui-hover-dark-%t", dark))
					demo.UI.PointerDown(x, y)
					demo.UI.Update(150 * time.Millisecond)
					demo.UI.Update(300 * time.Millisecond)
					pressed := paint()
					assertFluidUIControlChanged(t, hover, pressed, size, button, "pressed")
					saveFluidUI(t, pressed, size, fmt.Sprintf("fluidui-pressed-dark-%t", dark))
					demo.UI.PointerUp(x, y)
					demo.UI.PointerMove(0, 0)
					demo.UI.Update(300 * time.Millisecond)
					demo.UI.Update(450 * time.Millisecond)
					demo.UI.ReducedMotion = true
					resting = paint()
					demo.UI.PointerMove(x, y)
					demo.UI.Update(450 * time.Millisecond)
					hover = paint()
					assertFluidUIControlChanged(t, resting, hover, size, button, "reduced-motion hover")
					demo.UI.PointerDown(x, y)
					demo.UI.Update(450 * time.Millisecond)
					pressed = paint()
					assertFluidUIControlChanged(t, hover, pressed, size, button, "reduced-motion pressed")
					saveFluidUI(t, pressed, size, fmt.Sprintf("fluidui-reduced-pressed-dark-%t", dark))
					demo.UI.PointerUp(x, y)
					demo.UI.PointerMove(0, 0)
					demo.UI.Update(450 * time.Millisecond)
					demo.UI.ReducedMotion = false
					if err = demo.UI.ScrollTo("gallery", 0, 0); err != nil {
						t.Fatal(err)
					}
					if err = demo.UI.OpenOverlay("settings"); err != nil {
						t.Fatal(err)
					}
					modal := paint()
					if bytes.Equal(before, modal) {
						t.Fatal("dialog did not paint")
					}
					saveFluidUI(t, modal, size, fmt.Sprintf("fluidui-dialog-dark-%t", dark))
					_ = demo.UI.CloseOverlay("settings")
					if err = demo.UI.ScrollTo("gallery", 0, 10000); err != nil {
						t.Fatal(err)
					}
					end := paint()
					if bytes.Equal(before, end) {
						t.Fatal("gallery did not scroll")
					}
					saveFluidUI(t, end, size, fmt.Sprintf("fluidui-bottom-dark-%t", dark))
				}
			}
		})
	}
}
func assertFluidUIControlChanged(t *testing.T, before, after []byte, size image.Point, control fluidui.Rect, state string) {
	t.Helper()
	// Compare the control's interior, not unrelated gallery animations.
	bounds := image.Rect(int(control.X)+1, int(control.Y)+1, int(control.X+control.W)-1, int(control.Y+control.H)-1).Intersect(image.Rectangle{Max: size})
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		start, end := (y*size.X+bounds.Min.X)*4, (y*size.X+bounds.Max.X)*4
		if !bytes.Equal(before[start:end], after[start:end]) {
			return
		}
	}
	t.Fatalf("%s action lost its visual feedback", state)
}

func saveFluidUI(t *testing.T, pixels []byte, size image.Point, name string) {
	t.Helper()
	dir := os.Getenv("FLUIDUI_CAPTURE_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, &image.RGBA{Pix: pixels, Stride: size.X * 4, Rect: image.Rectangle{Max: size}})
	closeErr := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

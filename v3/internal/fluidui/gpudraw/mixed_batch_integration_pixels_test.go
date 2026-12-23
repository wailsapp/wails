//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type mixedBatchFixture struct {
	t                 *testing.T
	actual, reference *Backend
	tiles             [2]*gpu.Image
}

func newMixedBatchFixture(t *testing.T, scale float64) *mixedBatchFixture {
	t.Helper()
	b, err := NewWithOptions(int(420*scale), int(240*scale), scale, Options{FallbackFonts: []FontFile{{Path: "../../../pkg/fluidui/testdata/fonts/NotoSansArabic.ttf"}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	layer, err := b.NewLayer(b.width, b.height)
	if err != nil {
		t.Fatal(err)
	}
	f := &mixedBatchFixture{t: t, actual: b, reference: layer.(*Backend)}
	t.Cleanup(f.reference.Close)
	for i := range f.tiles {
		pixels := make([]byte, 16*16*4)
		for p := 0; p < len(pixels); p += 4 {
			alpha := byte(128 + (p/4+i)%128)
			pixels[p], pixels[p+1], pixels[p+2], pixels[p+3] = alpha/2, alpha/3, alpha, alpha
		}
		f.tiles[i] = gpu.NewImage(16, 16)
		f.tiles[i].WritePixels(pixels)
		t.Cleanup(f.tiles[i].Dispose)
	}
	return f
}

func (f *mixedBatchFixture) texture(b *Backend, tile *gpu.Image, source, destination fluidui.Rect) {
	f.t.Helper()
	if err := b.DrawTextureChanged(tile, source, destination, image.Rectangle{}, false); err != nil {
		f.t.Fatal(err)
	}
}

// The reference submits every logical primitive separately. It shares the
// actual backend's font atlas, keeping raster coverage and atlas placement equal.
func (f *mixedBatchFixture) draw(b *Backend, theme fluidui.Theme, phase int, flush bool) {
	emit := func(draw func()) {
		draw()
		if flush {
			b.Flush()
		}
	}
	b.Clear(theme.Background)
	emit(func() { b.Fill(fluidui.Rect{X: 8.25, Y: 8.5, W: 312.5, H: 190.25}, 8.5, theme.Card) })
	emit(func() { b.Border(fluidui.Rect{X: 8.25, Y: 8.5, W: 312.5, H: 190.25}, 8.5, 1, theme.Border) })
	emit(func() {
		b.Text(fluidui.Rect{X: 20.35, Y: 18.25, W: 240, H: 24}, "Office e\u0301 AV", 14, 400, theme.Foreground, false, .15)
	})
	emit(func() {
		b.Fill(fluidui.Rect{X: 63.5, Y: 24.25, W: 53, H: 18}, 3.25, color.NRGBA{R: 70, G: 120, B: 200, A: 95})
	})
	emit(func() {
		f.texture(b, f.tiles[0], fluidui.Rect{W: 16, H: 16}, fluidui.Rect{X: 254 / b.scale, Y: 18 / b.scale, W: 16 / b.scale, H: 16 / b.scale})
	})
	emit(func() {
		b.Line([][2]float64{{23.5, 53.25}, {71.25, 68.5}, {108.5, 49.75}}, 3.5, color.NRGBA{R: 155, G: 75, B: 200, A: 135})
	})
	emit(func() {
		f.texture(b, f.tiles[0], fluidui.Rect{X: 1.25, Y: .5, W: 10, H: 12}, fluidui.Rect{X: 135.35, Y: 48.25, W: 36, H: 28})
	})
	emit(func() {
		b.Polygon([][2]float64{{162.5, 52.5}, {206.25, 52.5}, {206.25, 65.25}, {179.5, 65.25}, {179.5, 84.25}, {162.5, 84.25}}, theme.Primary)
	})
	emit(func() {
		f.texture(b, f.tiles[1], fluidui.Rect{W: 16, H: 16}, fluidui.Rect{X: 212.25, Y: 49.75, W: 32, H: 28})
	})
	b.WithTextDirection(fluidui.RightToLeft, func() {
		emit(func() {
			b.Text(fluidui.Rect{X: 20.35, Y: 82.25, W: 270, H: 24}, "مرحبا Office", 14, 500, theme.Foreground, false, 0)
		})
	})
	b.WithItalic(true, func() {
		emit(func() {
			b.Text(fluidui.Rect{X: 20.35, Y: 110.25, W: 270, H: 24}, "Italic AV", 14, 600, theme.Foreground, false, 0)
		})
	})
	b.Clip(fluidui.Rect{X: 18.5, Y: 141.25, W: 268, H: 41.5}, 4.5, func() {
		emit(func() { b.Fill(fluidui.Rect{X: 11, Y: 139, W: 286, H: 48}, 0, theme.Secondary) })
		emit(func() {
			b.Text(fluidui.Rect{X: 7.35, Y: 146.25, W: 310, H: 24}, "Clipped selection / controls", 14, 400, theme.Foreground, false, .1)
		})
		emit(func() { b.Border(fluidui.Rect{X: 20.25, Y: 144.25, W: 248, H: 36}, 3, 1.25, theme.Primary) })
	})
	b.Opacity(.63, func() {
		emit(func() { b.Fill(fluidui.Rect{X: 25.5, Y: 192.25, W: 150, H: 30}, 5.5, theme.Primary) })
		emit(func() {
			b.Text(fluidui.Rect{X: 33.35, Y: 195.25, W: 160, H: 24}, "Opacity group", 12, 500, theme.PrimaryForeground, false, 0)
		})
		emit(func() { b.Fill(fluidui.Rect{X: 112.5, Y: 202.25, W: 60, H: 17}, 2.5, theme.Secondary) })
	})
	selection := theme.Primary
	if phase%2 != 0 {
		selection = theme.Secondary
	}
	emit(func() { b.Fill(fluidui.Rect{X: 270.25 + float64(phase), Y: 202.25, W: 38, H: 17}, 3.25, selection) })
	b.Flush()
}

func TestMixedBatchRetainedOrderAcrossResize(t *testing.T) {
	for _, scale := range []float64{.75, 1, 1.25, 1.5, 1.75, 2} {
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			t.Run(fmt.Sprintf("%gx/dark=%t", scale, theme.Dark), func(t *testing.T) {
				testMixedBatchRetainedCase(t, scale, theme)
			})
		}
	}
}

type mixedBatchStep struct{ width, height, phase int }

func testMixedBatchRetainedCase(t *testing.T, scale float64, theme fluidui.Theme) {
	t.Helper()
	f := newMixedBatchFixture(t, scale)
	f.draw(f.actual, theme, 0, false) // Warm the shared atlas before exact comparisons.
	whole, partial, unchanged := 0, 0, 0
	for frame, step := range []mixedBatchStep{{420, 240, 0}, {420, 240, 0}, {420, 240, 1}, {340, 220, 1}, {340, 220, 2}, {460, 260, 2}} {
		report := f.frame(theme, step, frame)
		if report.Whole {
			whole++
		} else if len(report.Regions) > 0 {
			partial++
		} else {
			unchanged++
		}
	}
	if whole < 2 || partial == 0 || unchanged == 0 {
		t.Fatalf("fixture missed retained paths: whole=%d partial=%d unchanged=%d", whole, partial, unchanged)
	}
}

func (f *mixedBatchFixture) frame(theme fluidui.Theme, step mixedBatchStep, frame int) FrameReport {
	f.t.Helper()
	f.resize(int(float64(step.width)*f.actual.scale), int(float64(step.height)*f.actual.scale))
	f.actual.BeginFrame()
	f.draw(f.actual, theme, step.phase, false)
	report := f.actual.EndFrame()
	actual := textImagePixels(f.actual.Image())
	f.capture(theme.Dark, frame, actual)
	if x, y, differences, _ := f.actual.VerifyFrame(); differences != 0 {
		f.t.Fatalf("frame %d retained/full mismatch: %d channels at %d,%d", frame, differences, x, y)
	}
	f.draw(f.reference, theme, step.phase, true)
	if !bytes.Equal(actual, textImagePixels(f.reference.Image())) {
		f.t.Fatalf("frame %d differs from separately submitted primitive reference", frame)
	}
	return report
}

func (f *mixedBatchFixture) resize(width, height int) {
	f.t.Helper()
	for _, b := range []*Backend{f.actual, f.reference} {
		if b.width != width || b.height != height {
			if err := b.Resize(width, height); err != nil {
				f.t.Fatal(err)
			}
		}
	}
}

func (f *mixedBatchFixture) capture(dark bool, frame int, pixels []byte) {
	f.t.Helper()
	scale := f.actual.scale
	f.t.Logf("FRAME scale=%g dark=%t index=%d width=%d height=%d sha256=%x", scale, dark, frame, f.actual.width, f.actual.height, sha256.Sum256(pixels))
	if directory := os.Getenv("FLUIDUI_MIXED_PIXELS_DIR"); directory != "" {
		if err := os.MkdirAll(directory, 0700); err != nil {
			f.t.Fatal(err)
		}
		name := fmt.Sprintf("scale_%g_dark_%t_frame_%d.rgba", scale, dark, frame)
		if err := os.WriteFile(filepath.Join(directory, name), pixels, 0600); err != nil {
			f.t.Fatal(err)
		}
	}
}

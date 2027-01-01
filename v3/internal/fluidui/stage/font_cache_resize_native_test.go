package stage

import (
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"math"
	"os"
	"runtime"
	"sync"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type fontCacheResizeNativeFixture struct {
	game    *Stage
	backend *gpudraw.Backend
	cache   gpudraw.FontCache
	options gpudraw.Options
	theme   fluidui.Theme
	density float64
	failure error
	pending func()
	leases  int
}

func newFontCacheResizeNativeFixture(t *testing.T, theme fluidui.Theme) *fontCacheResizeNativeFixture {
	t.Helper()
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" || os.Getenv("FLUIDUI_SYSTEM_FONT_TESTS") != "1" || runtime.GOOS != "darwin" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 and FLUIDUI_SYSTEM_FONT_TESTS=1 on macOS for lazy font replacement")
	}
	f := &fontCacheResizeNativeFixture{theme: theme, density: 1}
	f.options = gpudraw.Options{FontFile: "../assets/Inter.ttf", SystemFonts: true, FontCacheDir: t.TempDir(), FontCache: &f.cache}
	r, err := f.create(480, 112, 1)
	if err != nil {
		t.Fatal(err)
	}
	f.game = &Stage{UI: fluidui.NewUI(), Renderer: r, Width: 480, Height: 112, PaintOnDemand: true,
		ResizeRendererWithScale: f.create, DeviceScaleFactor: func() float64 { return f.density },
		GPUFrame: func() *gpu.Image { return f.backend.Image() }, Paint: paintFontCacheResizeNative,
		FrameObserver: func(m FrameMetrics) {
			if m.Repainted {
				f.release()
			}
		}}
	t.Cleanup(f.close)
	return f
}

func (f *fontCacheResizeNativeFixture) create(width, height int, scale float64) (*fluidui.Renderer, error) {
	f.leases++
	retained := f.cache.Retain()
	var once sync.Once
	release := func() { once.Do(func() { retained(); f.leases-- }) }
	if f.failure != nil {
		release()
		return nil, f.failure
	}
	w, h := int(math.Ceil(float64(width)*scale)), int(math.Ceil(float64(height)*scale))
	b, err := gpudraw.NewWithOptions(w, h, scale, f.options)
	if err != nil {
		release()
		return nil, err
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, w, h, scale, f.theme, b)
	if err != nil {
		b.Close()
		release()
		return nil, err
	}
	f.release()
	f.pending, f.backend = release, b
	return r, nil
}

func (f *fontCacheResizeNativeFixture) release() {
	if f.pending != nil {
		f.pending()
		f.pending = nil
	}
}

func (f *fontCacheResizeNativeFixture) close() {
	f.release()
	f.game.Renderer.Close()
}

func (f *fontCacheResizeNativeFixture) resize(scale float64, step int) error {
	f.density = scale

	f.game.layout(480, 112)
	f.game.layout(480, 112)
	return f.game.layoutError
}

func paintFontCacheResizeNative(r *fluidui.Renderer) {
	r.Text(fluidui.Rect{X: 16, Y: 16, W: 448, H: 80}, "日本語 مرحبا", 24, 400, r.Theme.Foreground, false)
}

func TestFontCacheResizeNativeLazyPaint(t *testing.T) {
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		f := newFontCacheResizeNativeFixture(t, theme)
		for i, scale := range []float64{1, 2, 1} {
			t.Run(fmt.Sprintf("dark-%t/%d-%gx", theme.Dark, i, scale), func(t *testing.T) {
				assertFontCacheResizeNativePaint(t, f, scale, i)
			})
		}
		f.close()
	}
}

func assertFontCacheResizeNativePaint(t *testing.T, f *fontCacheResizeNativeFixture, scale float64, step int) {
	t.Helper()
	old := f.backend
	if err := f.resize(scale, step); err != nil {
		t.Fatal(err)
	}
	if step > 0 {
		if _, err := old.NewLayer(1, 1); err == nil {
			t.Fatal("Game did not close the old backend before replacement paint")
		}
	}
	if f.backend.Stats().TextureUploads != 0 || f.leases != 1 {
		t.Fatal("replacement was warmed before first paint or has no handoff lease")
	}
	runtime.GC()
	runtime.GC()
	f.game.Draw(nil)
	if f.game.layoutError != nil || f.leases != 0 || f.pending != nil {
		t.Fatalf("replacement paint failed or kept its lease: %v", f.game.layoutError)
	}
	actual := fontFallbackNativePixels(f.backend)
	assertFontCacheNativeFrame(t, actual, fontCacheResizeNativeReference(t, scale, f.theme))
	if !fontFallbackNativeHasInk(actual) || f.backend.FontFallbackError() != nil {
		t.Fatalf("replacement lost installed fallback glyphs: %v", f.backend.FontFallbackError())
	}
	writeFontFallbackNativeCapture(t, fmt.Sprintf("resize-dark-%t-step-%d-%gx", f.theme.Dark, step, scale), actual)
}

func fontCacheResizeNativeReference(t *testing.T, scale float64, theme fluidui.Theme) *image.RGBA {
	t.Helper()
	b := newFontFallbackNativeBackend(t, scale, gpudraw.Options{FontFile: "../assets/Inter.ttf", SystemFonts: true, FontCacheDir: t.TempDir()})
	b.Clear(theme.Background)
	b.Text(fluidui.Rect{X: 16, Y: 16, W: 448, H: 80}, "日本語 مرحبا", 24, 400, theme.Foreground, false, 0)
	frame := fontFallbackNativePixels(b)
	b.Close()
	return frame
}

func TestFontCacheResizeNativeFailureAndShutdown(t *testing.T) {
	for _, fail := range []bool{true, false} {
		t.Run(fmt.Sprintf("factory-failure-%t", fail), func(t *testing.T) {
			f := newFontCacheResizeNativeFixture(t, fluidui.NeutralLight())
			f.game.Draw(nil)
			old := f.game.Renderer
			want := fontFallbackNativePixels(f.backend)
			if fail {
				f.failure = errors.New("replacement allocation failed")
			}
			err := f.resize(2, 1)
			if fail {
				if !errors.Is(err, f.failure) || f.game.Renderer != old || f.leases != 0 {
					t.Fatal("failed factory changed the current renderer or retained its new lease")
				}
				assertFontCacheNativeFrame(t, fontFallbackNativePixels(f.backend), want)
			} else if err != nil || f.leases != 1 {
				t.Fatal("unpainted replacement did not retain a lease")
			}
			f.close()
			f.close()
			if f.leases != 0 || f.pending != nil {
				t.Fatal("shutdown before paint retained a handoff lease")
			}
		})
	}
}

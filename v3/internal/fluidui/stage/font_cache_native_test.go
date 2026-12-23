package stage

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestFontCacheNativeIndependentBackendsAndLayers(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for shared font-cache lifetime pixel checks")
	}
	for _, scale := range []float64{1, 2} {
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			t.Run(fmt.Sprintf("%gx/dark-%t", scale, theme.Dark), func(t *testing.T) {
				assertFontCacheNativeLifetime(t, scale, theme)
			})
		}
	}
}

func assertFontCacheNativeLifetime(t *testing.T, scale float64, theme fluidui.Theme) {
	t.Helper()
	var cache gpudraw.FontCache
	options := fontFallbackNativeOptions()
	options.FontCache = &cache
	parent := newFontFallbackNativeBackend(t, scale, options)
	peer := newFontFallbackNativeBackend(t, scale, options)
	options.FontCache = nil
	uncached := newFontFallbackNativeBackend(t, scale, options)
	want := drawFontCacheNative(uncached, theme)
	if !fontFallbackNativeHasInk(want) {
		t.Fatal("font cache reference frame is blank")
	}
	for _, b := range []*gpudraw.Backend{parent, peer} {
		assertFontCacheNativeFrame(t, drawFontCacheNative(b, theme), want)
	}
	layer, err := parent.NewLayer(int(480*scale), int(112*scale))
	if err != nil {
		t.Fatal(err)
	}
	child := layer.(*gpudraw.Backend)
	t.Cleanup(child.Close)
	parent.Close()
	cache.Clear()
	assertFontCacheNativeFrame(t, drawFontCacheNative(peer, theme), want)
	assertFontCacheNativeFrame(t, drawFontCacheNative(child, theme), want)
	peer.Close()
	child.ResetStats()
	actual := drawFontCacheNative(child, theme)
	assertFontCacheNativeFrame(t, actual, want)
	if child.Stats().TextureUploads != 0 {
		t.Fatal("surviving layer uploaded already cached glyphs after other backends closed")
	}
	writeFontFallbackNativeCapture(t, fmt.Sprintf("cache-dark-%t-%gx", theme.Dark, scale), actual)
}

func drawFontCacheNative(b *gpudraw.Backend, theme fluidui.Theme) *image.RGBA {
	b.Clear(theme.Background)
	b.Text(fluidui.Rect{X: 16, Y: 16, W: 448, H: 80}, "AV مرحبا 日本語 e\u0301", 24, 400, theme.Foreground, false, 0)
	return fontFallbackNativePixels(b)
}

func assertFontCacheNativeFrame(t *testing.T, got, want *image.RGBA) {
	t.Helper()
	if got.Bounds() != want.Bounds() || !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("shared-cache loading, clearing or lifetime changed native glyph pixels")
	}
}

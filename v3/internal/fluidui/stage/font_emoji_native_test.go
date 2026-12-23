package stage

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Installed-font coverage is opt-in; these captures are native regression
// references, not portable golden images or a browser rendering comparison.
func TestFontFallbackNativeInstalledMacEmoji(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" || os.Getenv("FLUIDUI_SYSTEM_FONT_TESTS") != "1" || runtime.GOOS != "darwin" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 and FLUIDUI_SYSTEM_FONT_TESTS=1 on macOS for installed emoji")
	}
	if _, err := os.Stat("/System/Library/Fonts/Apple Color Emoji.ttc"); err != nil {
		t.Skip(err)
	}
	var cache gpudraw.FontCache
	options := gpudraw.Options{FontFile: "../assets/Inter.ttf", SystemFonts: true,
		FontCacheDir: t.TempDir(), FontCache: &cache}
	for _, scale := range []float64{1, 2} {
		b := newFontFallbackNativeBackend(t, scale, options)
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			for _, size := range []float64{14, 24, 48, 80} {
				for i, label := range []string{"👩🏽‍💻", "🇦🇺", "1️⃣", "❤️", "⌚", "☕"} {
					name := fmt.Sprintf("emoji-%d-%gpt-%gx-dark-%t", i, size, scale, theme.Dark)
					t.Run(name, func(t *testing.T) {
						assertNativeEmojiFrame(t, b, theme, size, label, name)
					})
				}
			}
		}
		b.Close()
	}
}

func assertNativeEmojiFrame(t *testing.T, b *gpudraw.Backend, theme fluidui.Theme, size float64, label, name string) {
	t.Helper()
	draw := func() {
		b.Clear(theme.Background)
		b.Text(fluidui.Rect{X: 16, Y: 8, W: 448, H: 104}, label, size, 400, theme.Foreground, false, 0)
	}
	draw()
	frame := fontFallbackNativePixels(b)
	colored := 0
	for at := 0; at < len(frame.Pix); at += 4 {
		if frame.Pix[at] != frame.Pix[at+1] || frame.Pix[at+1] != frame.Pix[at+2] {
			colored++
		}
	}
	width, height := b.Measure(label, size, 400)
	if colored == 0 || width <= 0 || height <= 0 || b.FontFallbackError() != nil {
		t.Fatalf("emoji fallback failed: width=%g height=%g colored=%d error=%v", width, height, colored, b.FontFallbackError())
	}
	b.ResetStats()
	draw()
	if !bytes.Equal(frame.Pix, fontFallbackNativePixels(b).Pix) || b.Stats().TextureUploads != 0 {
		t.Fatal("cached emoji pixels changed or glyph texture uploaded again")
	}
	writeFontFallbackNativeCapture(t, name, frame)
}

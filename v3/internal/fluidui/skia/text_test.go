//go:build linux || darwin || windows

package skia

import (
	"bytes"
	"golang.org/x/image/font/gofont/gomono"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestGrayscaleTextDoesNotContaminateCachedLCDText(t *testing.T) {
	library, _ := filepath.Abs(filepath.Join("../../native/skia/chromium", LibraryName))
	if _, err := os.Stat(library); os.IsNotExist(err) {
		t.Skip("build the local Skia library with scripts/build-fontations.py")
	}
	s, err := New(library, 180, 40)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	file, _ := filepath.Abs("../../assets/Inter.ttf")
	if err = s.FontReady(file); err != nil {
		t.Fatal(err)
	}
	draw := func() {
		s.Text(Box{X: 5, Y: 0, W: 170, H: 40}, "Inter", file, "TypeScript", 14, 400, 0xff0a0a0a, false)
	}
	s.Clear(0xffffffff)
	draw()
	lcd := s.Image()
	s.Clear(0xffffffff)
	s.WithGrayscale(draw)
	gray := s.Image()
	lcdPixels := 0
	for i := 0; i < len(gray.Pix); i += 4 {
		if gray.Pix[i] != gray.Pix[i+1] || gray.Pix[i+1] != gray.Pix[i+2] {
			t.Fatal("grayscale text retained RGB subpixel fringes")
		}
		if lcd.Pix[i] != lcd.Pix[i+1] || lcd.Pix[i+1] != lcd.Pix[i+2] {
			lcdPixels++
		}
	}
	if lcdPixels == 0 || bytes.Equal(gray.Pix, lcd.Pix) {
		t.Fatal("glyph antialiasing modes did not differ")
	}
	s.Clear(0xffffffff)
	draw()
	if !bytes.Equal(s.Image().Pix, lcd.Pix) {
		t.Fatal("grayscale mode changed a subsequent cached LCD draw")
	}
}

func TestEmbeddedMonoFontUsesSharedMemoryLoader(t *testing.T) {
	library, _ := filepath.Abs("../../native/skia/chromium/libskia.so")
	if _, err := os.Stat(library); os.IsNotExist(err) {
		t.Skip("build the optional Skia library with scripts/build-fontations.py")
	}
	s, err := New(library, 32, 32)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const key = "test:embedded-go-mono"
	if err := s.FontReadyData(key, gomono.TTF); err != nil {
		t.Fatal(err)
	}
	narrow, _ := s.MeasureText("Go Mono", key, "iiii", 14, 400)
	wide, _ := s.MeasureText("Go Mono", key, "WWWW", 14, 400)
	if narrow <= 0 || math.Abs(narrow-wide) > 1.0/64 {
		t.Fatalf("embedded mono font is not monospaced: %g vs %g", narrow, wide)
	}
	s.WithTextDirection(true, func() {
		if s.textDirection != 5 {
			t.Fatal("reference renderer did not set explicit RTL shaping direction")
		}
		if width, _ := s.MeasureText("Go Mono", key, "ABC (123)", 14, 400); width <= 0 {
			t.Fatal("reference renderer did not shape embedded font text")
		}
	})
	if s.textDirection != 0 {
		t.Fatal("reference text direction escaped its scope")
	}
}

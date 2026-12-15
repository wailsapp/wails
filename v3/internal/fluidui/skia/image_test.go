//go:build linux || darwin || windows

package skia

import (
	"image/color"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func imageTestSurface(t *testing.T, width, height int) *Surface {
	return profileTestSurface(t, width, height, DefaultProfile())
}

func profileTestSurface(t *testing.T, width, height int, profile Profile) *Surface {
	t.Helper()
	library, err := filepath.Abs(filepath.Join("../../native/skia/chromium", LibraryName))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(library); os.IsNotExist(err) {
		t.Skip("build the local Skia library with scripts/build-fontations.py")
	} else if err != nil {
		t.Fatal(err)
	}
	s, err := NewWithProfile(library, width, height, profile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func TestDrawRGBAChannelsAlphaStrideAndLifetime(t *testing.T) {
	s := imageTestSurface(t, 6, 2)
	s.Clear(0xffffffff)
	// Padding is not image data; the last row deliberately has no trailing padding.
	pixels := []byte{
		255, 0, 0, 255, 0, 128, 0, 128, 0, 0, 255, 255, 55, 66, 77, 88,
		0, 0, 0, 0, 20, 40, 60, 255, 255, 255, 255, 255,
	}
	if err := s.DrawRGBA(pixels, 3, 2, 16, Box{0, 0, 3, 2}, Box{0, 0, 3, 2}); err != nil {
		t.Fatal(err)
	}
	want := [][]color.RGBA{
		{{255, 0, 0, 255}, {127, 255, 127, 255}, {0, 0, 255, 255}},
		{{255, 255, 255, 255}, {20, 40, 60, 255}, {255, 255, 255, 255}},
	}
	// A caller can immediately reuse or release its pixels after the draw returns.
	clear(pixels)
	runtime.GC()
	img := s.Image()
	for y, row := range want {
		for x, expected := range row {
			if got := img.RGBAAt(x, y); got != expected {
				t.Errorf("pixel (%d,%d) = %v, want %v", x, y, got, expected)
			}
		}
	}
	pixels[0], pixels[3] = 128, 255
	if err := s.DrawRGBA(pixels, 3, 2, 16, Box{0, 0, 3, 2}, Box{3, 0, 3, 2}); err != nil {
		t.Fatal(err)
	}
	if got := s.Image().RGBAAt(3, 0); got != (color.RGBA{128, 0, 0, 255}) {
		t.Fatalf("second draw reused stale pixels: %v", got)
	}
}

func TestDrawRGBASourceCropAndBilinearSampling(t *testing.T) {
	s := imageTestSurface(t, 8, 4)
	s.Clear(0xffffffff)
	pixels := []byte{255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255}
	if err := s.DrawRGBA(pixels, 3, 1, 12, Box{1, 0, 1, 1}, Box{0, 0, 4, 4}); err != nil {
		t.Fatal(err)
	}
	img := s.Image()
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if got := img.RGBAAt(x, y); got != (color.RGBA{0, 255, 0, 255}) {
				t.Errorf("crop sampled outside its source at (%d,%d): %v", x, y, got)
			}
		}
	}
	pixels = []byte{255, 0, 0, 255, 0, 0, 255, 255}
	if err := s.DrawRGBA(pixels, 2, 1, 8, Box{0, 0, 2, 1}, Box{4, 0, 4, 4}); err != nil {
		t.Fatal(err)
	}
	img = s.Image()
	want := []color.RGBA{{255, 0, 0, 255}, {191, 0, 64, 255}, {64, 0, 191, 255}, {0, 0, 255, 255}}
	for x, expected := range want {
		if got := img.RGBAAt(x+4, 2); got != expected {
			t.Errorf("bilinear pixel %d = %v, want %v", x, got, expected)
		}
	}
}

func TestDrawRGBARejectsInvalidInput(t *testing.T) {
	s := imageTestSurface(t, 2, 2)
	unit := Box{0, 0, 1, 1}
	for _, test := range []struct {
		name                  string
		pixels                []byte
		width, height, stride int
		source, destination   Box
	}{
		{"empty buffer", nil, 1, 1, 4, unit, unit},
		{"zero width", []byte{0, 0, 0, 0}, 0, 1, 4, unit, unit},
		{"huge width", []byte{0, 0, 0, 0}, 1 << 29, 1, 4, unit, unit},
		{"negative height", []byte{0, 0, 0, 0}, 1, -1, 4, unit, unit},
		{"short stride", []byte{0, 0, 0, 0}, 1, 1, 3, unit, unit},
		{"unaligned stride", []byte{0, 0, 0, 0}, 1, 1, 5, unit, unit},
		{"short last row", []byte{0, 0, 0, 0, 0, 0, 0}, 1, 2, 4, unit, unit},
		{"overflow row offset", []byte{0, 0, 0, 0}, 1, 3, math.MaxInt - 3, unit, unit},
		{"outside source", []byte{0, 0, 0, 0}, 1, 1, 4, Box{1, 0, 1, 1}, unit},
		{"negative source", []byte{0, 0, 0, 0}, 1, 1, 4, Box{-1, 0, 1, 1}, unit},
		{"empty source", []byte{0, 0, 0, 0}, 1, 1, 4, Box{}, unit},
		{"nan source", []byte{0, 0, 0, 0}, 1, 1, 4, Box{0, 0, math.NaN(), 1}, unit},
		{"infinite destination", []byte{0, 0, 0, 0}, 1, 1, 4, unit, Box{0, 0, math.Inf(1), 1}},
		{"float32 overflow", []byte{0, 0, 0, 0}, 1, 1, 4, unit, Box{0, 0, math.MaxFloat64, 1}},
		{"empty destination", []byte{0, 0, 0, 0}, 1, 1, 4, unit, Box{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := s.DrawRGBA(test.pixels, test.width, test.height, test.stride, test.source, test.destination); err == nil {
				t.Fatal("invalid image draw unexpectedly succeeded")
			}
		})
	}
	s.Close()
	if err := s.DrawRGBA([]byte{0, 0, 0, 0}, 1, 1, 4, unit, unit); err == nil {
		t.Fatal("draw to closed surface unexpectedly succeeded")
	}
}
